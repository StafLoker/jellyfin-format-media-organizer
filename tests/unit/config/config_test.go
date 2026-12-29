package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"jfmo/internal/config"
)

func TestConfig_Load_ReportsEveryInvalidValue(t *testing.T) {
	var (
		message string
		path    = filepath.Join(t.TempDir(), "config.yaml")
		yaml    = "logging:\n  file_level: LOUD\n  console_level: QUIET\nwatch:\n  interval: 1\nworkers:\n  titles: 0\n  videos_per_title: -1\nnaming:\n  tv:\n    season: \"{title}\"\ntmdb:\n  min_confidence: 2\n"
	)

	if err := os.WriteFile(path, []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := config.Load(path)
	if err != nil {
		message = err.Error()
	}
	for _, want := range []string{"directories.downloads.path", "watch.interval", "workers.titles", "workers.videos_per_title", "naming.tv.season", "file_level", "console_level", "tmdb.min_confidence"} {
		if !strings.Contains(message, want) {
			t.Errorf("Load() error %q lacks %q", message, want)
		}
	}
}

func TestConfig_Load_AcceptsTheKeysOfVersion3(t *testing.T) {
	cfg := load(t, "logging:\n  log_level: DEBUG\ndaemon:\n  interval: 90\n")

	if cfg.Logging.FileLevel != "DEBUG" || cfg.Watch.Interval != 90 {
		t.Errorf("Load() = %+v, %+v", cfg.Logging, cfg.Watch)
	}
}

func TestConfig_Load_MissingFile(t *testing.T) {
	if _, err := config.Load(filepath.Join(t.TempDir(), "none.yaml")); err == nil {
		t.Fatal("Load() of a missing file succeeded")
	}
}

// load reads settings added to the directories every configuration needs.
func load(t *testing.T, settings string) config.Config {
	t.Helper()
	var (
		dir  = t.TempDir()
		path = filepath.Join(dir, "config.yaml")
		yaml = settings + "directories:\n  downloads:\n    path: " + dir + "\n  media:\n    movies: " + dir + "\n    tv: " + dir + "\n"
	)

	if err := os.WriteFile(path, []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}
