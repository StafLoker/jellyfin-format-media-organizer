package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"jfmo/internal/commands"
	"jfmo/internal/config"
	"jfmo/internal/downloads"
	"jfmo/internal/identify"
	"jfmo/internal/library"
	"jfmo/internal/logger"
	"jfmo/internal/metadata"
	"jfmo/internal/transliteration"
	"jfmo/internal/watcher"
)

const (
	exitConfig = 1
	exitUsage  = 2
	exitSystem = 5
)

func main() {
	var (
		configPath, cmd, apply  = parseCLI()
		console                 = io.Discard
		cfg                     config.Config
		err                     error
		code                    = 0
		dryRun                  = !apply
		fileLevel, consoleLevel slog.Level
		identifier              *identify.Identifier
		organizer               *downloads.Organizer
	)

	if cfg, err = config.Load(configPath); err != nil {
		fmt.Fprintf(os.Stderr, "jfmo: %v\n", err)
		os.Exit(exitConfig)
	}
	if cmd == "watch" {
		console = os.Stderr
	}
	// Load has already validated the level.
	fileLevel, consoleLevel, _ = cfg.LogLevels()
	logger.Init(console, consoleLevel, fileLevel)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	identifier = &identify.Identifier{TMDB: metadata.NewTMDB(cfg.TMDB.APIKey, cfg.TMDB.MinConfidence, &transliteration.Models{})}
	organizer = downloads.New(cfg, identifier, cmd != "watch" && dryRun)
	switch cmd {
	case "import":
		err = commands.Import(ctx, organizer)
	case "watch":
		err = watcher.New(organizer).Watch(ctx)
	case "rename":
		err = commands.Rename(ctx, library.New(cfg, identifier, dryRun))
	}
	stop()

	if err != nil {
		slog.Error("command failed", "command", cmd, "error", err)
		fmt.Fprintf(os.Stderr, "jfmo: %v\n", err)
		code = exitSystem
	}
	os.Exit(code)
}
