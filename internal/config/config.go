package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

const (
	minInterval    = 30
	defaultWorkers = 4
)

type Config struct {
	Logging struct {
		FileLevel    string `yaml:"file_level"`
		ConsoleLevel string `yaml:"console_level"`
	} `yaml:"logging"`
	Daemon struct {
		Interval int `yaml:"interval"`
	} `yaml:"daemon"`
	// How many are processed at once.
	Workers struct {
		Downloads         int `yaml:"downloads"`
		VideosPerDownload int `yaml:"videos_per_download"`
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
	} `yaml:"tmdb"`
}

type Naming struct {
	Movie struct {
		File string `yaml:"file"`
	} `yaml:"movie"`
	TV struct {
		Folder string `yaml:"folder"`
		Season string `yaml:"season"`
		File   string `yaml:"file"`
	} `yaml:"tv"`
}

func Load(path string) (Config, error) {
	var c Config

	c.Logging.FileLevel = "INFO"
	c.Logging.ConsoleLevel = "WARNING"
	c.Daemon.Interval = minInterval
	c.Workers.Downloads = defaultWorkers
	c.Workers.VideosPerDownload = defaultWorkers
	c.Naming.Movie.File = "{title} ({year}) [tmdbid-{tmdb_id}] - {quality}"
	c.Naming.TV.Folder = "{title} ({year}) [tmdbid-{tmdb_id}]"
	c.Naming.TV.Season = "Season {season}"
	c.Naming.TV.File = "{title} S{season}E{episode} - {quality}"

	data, err := os.ReadFile(path)
	if err != nil {
		return c, fmt.Errorf("read config: %w", err)
	}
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
	return time.Duration(c.Daemon.Interval) * time.Second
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
	if c.Daemon.Interval < minInterval {
		errs = append(errs, fmt.Errorf("daemon.interval must be >= %d, got %d", minInterval, c.Daemon.Interval))
	}
	for _, workers := range []struct {
		key   string
		count int
	}{
		{"workers.downloads", c.Workers.Downloads},
		{"workers.videos_per_download", c.Workers.VideosPerDownload},
	} {
		if workers.count < 1 {
			errs = append(errs, fmt.Errorf("%s must be >= 1, got %d", workers.key, workers.count))
		}
	}
	if _, _, err := c.LogLevels(); err != nil {
		errs = append(errs, err)
	}
	errs = append(errs, c.Naming.validate()...)
	return errors.Join(errs...)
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

func (n Naming) validate() []error {
	var errs []error

	token := regexp.MustCompile(`\{(\w+)\}`)
	file := []string{"title", "quality", "source", "codec", "hdr", "service", "release_group"}
	for _, p := range []struct {
		key, pattern string
		allowed      []string
	}{
		{"naming.movie.file", n.Movie.File, append([]string{"year", "tmdb_id"}, file...)},
		{"naming.tv.folder", n.TV.Folder, []string{"title", "year", "tmdb_id"}},
		{"naming.tv.season", n.TV.Season, []string{"season"}},
		{"naming.tv.file", n.TV.File, append([]string{"season", "episode"}, file...)},
	} {
		for _, used := range token.FindAllStringSubmatch(p.pattern, -1) {
			if !slices.Contains(p.allowed, used[1]) {
				errs = append(errs, fmt.Errorf("%s: invalid token {%s} (allowed: %s)", p.key, used[1], strings.Join(p.allowed, ", ")))
			}
		}
	}
	return errs
}
