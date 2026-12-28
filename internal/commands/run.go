// Package commands runs "run" and "format" and prints what they did.
package commands

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"jfmo/internal/downloads"
	"jfmo/internal/utils/files"

	"jfmo/internal/models"
)

const width = 51

var errFailed = errors.New("some videos failed")

type downloadOutcome struct {
	path    string
	results []models.LinkResult
	err     error
}

type totals struct {
	linked  int
	failed  int
	skipped int
}

func Run(ctx context.Context, o *downloads.Organizer) error {
	var (
		total totals
		noun  = "entries"
		verb  = "linked"
		batch = o.NewBatch()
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

	// The paths are processed together and reported in order.
	pending := make([]chan downloadOutcome, len(paths))
	for i, path := range paths {
		pending[i] = make(chan downloadOutcome, 1)
		go func() {
			results, err := batch.Organize(ctx, path)
			pending[i] <- downloadOutcome{path, results, err}
		}()
	}
	for _, done := range pending {
		total.report(<-done)
	}

	fmt.Printf("  %s\n  %d %s  |  %d skipped  |  %d failed\n\n",
		strings.Repeat("─", width), total.linked, verb, total.skipped, total.failed)
	if o.DryRun {
		printDryRunBanner()
	}
	err = ctx.Err()
	if err == nil && total.failed > 0 {
		err = fmt.Errorf("%w: %d", errFailed, total.failed)
	}
	return err
}

func (t *totals) report(o downloadOutcome) {
	kind := "file"
	if info, err := os.Stat(o.path); err == nil && info.IsDir() {
		kind = "directory"
	}
	fmt.Printf("  ▶ %s (%s)\n\n", filepath.Base(o.path), kind)

	switch {
	case o.err != nil:
		slog.Error("processing failed", "path", o.path, "error", o.err)
		fmt.Printf("  ✗ %v\n\n", o.err)
		t.failed++
	}
	for _, r := range o.results {
		if r.SkipReason == "" {
			t.reportLink(r)
		} else {
			t.skipped++
			fmt.Printf("  %-6s %s\n         → %s\n\n", "Skip", r.Source, r.SkipReason)
		}
	}
}

func (t *totals) reportLink(r models.LinkResult) {
	mediaKind, tick := "Movie", "✓"
	if r.TV {
		mediaKind = "TV"
	}
	if r.Err != nil {
		tick = fmt.Sprintf("✗ %v", r.Err)
		t.failed++
	} else {
		t.linked++
	}
	fmt.Printf("  %-6s %s\n         → %s  %s\n\n", mediaKind, r.Source, r.DestName, tick)
}
