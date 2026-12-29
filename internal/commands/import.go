package commands

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"jfmo/internal/downloads"
	"jfmo/internal/utils/files"
)

func Import(ctx context.Context, o *downloads.Organizer) error {
	var (
		report importReport
		noun   = "entries"
		verb   = "linked"
	)

	paths, err := files.ListDownloads(o.Config.Directories.Downloads.Path)
	if err != nil {
		return err
	}
	if o.DryRun {
		printDryRunBanner()
		verb = "would link"
	}
	if len(paths) == 1 {
		noun = "entry"
	}
	fmt.Printf("Processing %d %s...\n\n", len(paths), noun)

	bar := newProgressBar(len(paths), "Organizing")
	o.Organize(ctx, paths, func(download downloads.Download) {
		// The bar is taken off the screen so it does not mix with what is printed.
		_ = bar.Clear()
		report.download(download)
		_ = bar.Add(1)
	})

	printTotals(fmt.Sprintf("%d %s  |  %d skipped  |  %d failed", report.linked, verb, report.skipped, report.failed), o.DryRun)
	err = ctx.Err()
	if err == nil && report.failed > 0 {
		err = fmt.Errorf("%w: %d", errFailed, report.failed)
	}
	return err
}

// importReport prints each download and counts what became of its videos.
type importReport struct {
	linked  int
	failed  int
	skipped int
}

func (r *importReport) download(d downloads.Download) {
	kind := "file"
	if info, err := os.Stat(d.Path); err == nil && info.IsDir() {
		kind = "directory"
	}
	fmt.Printf("  ▶ %s (%s)\n\n", filepath.Base(d.Path), kind)

	if d.Err != nil {
		slog.Error("processing failed", "path", d.Path, "error", d.Err)
		fmt.Printf("  ✗ %v\n\n", d.Err)
		r.failed++
	}
	for _, video := range d.Videos {
		if video.SkipReason == "" {
			r.video(video)
		} else {
			r.skipped++
			fmt.Printf("  %-6s %s\n         → %s\n\n", "Skip", filepath.Base(video.From), video.SkipReason)
		}
	}
}

func (r *importReport) video(v downloads.Video) {
	mediaKind, tick, name := "Movie", "✓", ""
	if v.TV {
		mediaKind = "TV"
	}
	if v.Err != nil {
		tick = fmt.Sprintf("✗ %v", v.Err)
		r.failed++
	} else {
		r.linked++
	}
	if v.To != "" {
		name = filepath.Base(v.To)
	}
	fmt.Printf("  %-6s %s\n         → %s  %s\n\n", mediaKind, filepath.Base(v.From), name, tick)
}
