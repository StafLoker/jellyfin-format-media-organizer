package config

import (
	"cmp"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	"go.yaml.in/yaml/v4"
)

const (
	minInterval    = 30
	defaultWorkers = 4

	defaultMinConfidence = 0.5
)

type Config struct {
	Logging struct {
		FileLevel    string `yaml:"file_level"`
		ConsoleLevel string `yaml:"console_level"`
	} `yaml:"logging"`
	Watch struct {
		Interval int `yaml:"interval"`
	} `yaml:"watch"`
	// How many are processed at once.
	Workers struct {
		Titles         int `yaml:"titles"`
		VideosPerTitle int `yaml:"videos_per_title"`
	} `yaml:"workers"`
	Directories struct {
		Downloads struct {
			Path string `yaml:"path"`
		} `yaml:"downloads"`
		Media struct {
			Movies string `yaml:"movies"`
			TV     string `yaml:"tv"`
		} `yaml:"media"`
	} `yaml:"directories"`
	Naming Naming `yaml:"naming"`
	TMDB   struct {
		APIKey string `yaml:"api_key"`
		// How sure a TMDB match must be, from 0 to 1.
		MinConfidence float64 `yaml:"min_confidence"`
	} `yaml:"tmdb"`
}

func Load(path string) (Config, error) {
	var c Config

	c.Logging.FileLevel = "INFO"
	c.Logging.ConsoleLevel = "WARNING"
	c.Watch.Interval = minInterval
	c.Workers.Titles = defaultWorkers
	c.Workers.VideosPerTitle = defaultWorkers
	c.TMDB.MinConfidence = defaultMinConfidence
	c.Naming.Movie.Folder = "{title} ({year}) [tmdbid-{tmdb_id}]"
	c.Naming.Movie.File = "{title} ({year}) [tmdbid-{tmdb_id}] - {quality}"
	c.Naming.TV.Folder = "{title} ({year}) [tmdbid-{tmdb_id}]"
	c.Naming.TV.Season = "Season {season}"
	c.Naming.TV.File = "{title} S{season}E{episode} - {quality}"

	data, err := os.ReadFile(path)
	if err != nil {
		return c, fmt.Errorf("read config: %w", err)
	}
	// The current keys are read after the old ones, so they win.
	c.readVersion3Keys(data)
	if err := yaml.Unmarshal(data, &c); err != nil {
		return c, fmt.Errorf("invalid YAML in config file: %w", err)
	}
	return c, c.validate()
}

func (c Config) LogLevels() (file, console slog.Level, err error) {
	file, fileErr := parseLogLevel("logging.file_level", c.Logging.FileLevel)
	console, consoleErr := parseLogLevel("logging.console_level", c.Logging.ConsoleLevel)
	return file, console, errors.Join(fileErr, consoleErr)
}

func (c Config) ScanInterval() time.Duration {
	return time.Duration(c.Watch.Interval) * time.Second
}

// readVersion3Keys takes the settings that were renamed since version 3.
func (c *Config) readVersion3Keys(data []byte) {
	var old struct {
		Logging struct {
			Level string `yaml:"log_level"`
		} `yaml:"logging"`
		Daemon struct {
			Interval int `yaml:"interval"`
		} `yaml:"daemon"`
	}

	// A file that cannot be read is reported when the current keys are read.
	_ = yaml.Unmarshal(data, &old)
	c.Logging.FileLevel = cmp.Or(old.Logging.Level, c.Logging.FileLevel)
	c.Watch.Interval = cmp.Or(old.Daemon.Interval, c.Watch.Interval)
}

func (c Config) validate() error {
	var errs []error

	for _, dir := range []struct{ key, path string }{
		{"directories.downloads.path", c.Directories.Downloads.Path},
		{"directories.media.movies", c.Directories.Media.Movies},
		{"directories.media.tv", c.Directories.Media.TV},
	} {
		info, err := os.Stat(dir.path)
		switch {
		case dir.path == "":
			errs = append(errs, fmt.Errorf("%s is not configured", dir.key))
		case err != nil:
			errs = append(errs, fmt.Errorf("%s: %w", dir.key, err))
		case !info.IsDir():
			errs = append(errs, fmt.Errorf("%s: %q is not a directory", dir.key, dir.path))
		}
	}
	if c.Watch.Interval < minInterval {
		errs = append(errs, fmt.Errorf("watch.interval must be >= %d, got %d", minInterval, c.Watch.Interval))
	}
	for _, workers := range []struct {
		key   string
		count int
	}{
		{"workers.titles", c.Workers.Titles},
		{"workers.videos_per_title", c.Workers.VideosPerTitle},
	} {
		if workers.count < 1 {
			errs = append(errs, fmt.Errorf("%s must be >= 1, got %d", workers.key, workers.count))
		}
	}
	errs = append(errs, c.validateMinConfidence())
	_, _, levelErr := c.LogLevels()
	errs = append(errs, levelErr)
	errs = append(errs, c.Naming.validate()...)
	return errors.Join(errs...)
}

func (c Config) validateMinConfidence() error {
	var (
		sure = c.TMDB.MinConfidence
		err  error
	)

	// NaN compares false with everything, so it is asked for by name.
	if math.IsNaN(sure) || sure < 0 || sure > 1 {
		err = fmt.Errorf("tmdb.min_confidence must be between 0 and 1, got %v", sure)
	}
	return err
}

func parseLogLevel(key, name string) (slog.Level, error) {
	var parsed slog.Level

	upper := strings.ToUpper(name)
	if known, ok := map[string]string{"TRACE": "DEBUG", "SUCCESS": "INFO", "WARNING": "WARN", "CRITICAL": "ERROR"}[upper]; ok {
		upper = known
	}
	err := parsed.UnmarshalText([]byte(upper))
	if err != nil {
		err = fmt.Errorf("%s: unknown level %q", key, name)
	}
	return parsed, err
}

type Naming struct {
	Movie struct {
		Folder string `yaml:"folder"`
		File   string `yaml:"file"`
	} `yaml:"movie"`
	TV struct {
		Folder string `yaml:"folder"`
		Season string `yaml:"season"`
		File   string `yaml:"file"`
	} `yaml:"tv"`
}

func (n Naming) validate() []error {
	var errs []error

	token := regexp.MustCompile(`\{(\w+)\}`)
	file := []string{"title", "quality", "source", "codec", "hdr", "service", "release_group"}
	for _, p := range []struct {
		key, pattern string
		allowed      []string
	}{
		{"naming.movie.folder", n.Movie.Folder, []string{"title", "year", "tmdb_id"}},
		{"naming.movie.file", n.Movie.File, append([]string{"year", "tmdb_id"}, file...)},
		{"naming.tv.folder", n.TV.Folder, []string{"title", "year", "tmdb_id"}},
		{"naming.tv.season", n.TV.Season, []string{"season"}},
		{"naming.tv.file", n.TV.File, append([]string{"season", "episode"}, file...)},
	} {
		// Without a movie folder, movies go directly in the library.
		if strings.TrimSpace(p.pattern) == "" && p.key != "naming.movie.folder" {
			errs = append(errs, fmt.Errorf("%s is empty", p.key))
		}
		for _, used := range token.FindAllStringSubmatch(p.pattern, -1) {
			if !slices.Contains(p.allowed, used[1]) {
				errs = append(errs, fmt.Errorf("%s: invalid token {%s} (allowed: %s)", p.key, used[1], strings.Join(p.allowed, ", ")))
			}
		}
	}
	return errs
}
