package commands

import (
	"context"
	"errors"
	"fmt"

	"github.com/schollz/progressbar/v3"

	"jfmo/internal/batch"
	"jfmo/internal/library"
)

func Rename(ctx context.Context, renamer *library.Renamer) error {
	var (
		report renameReport
		bar    *progressbar.ProgressBar
	)

	if renamer.DryRun {
		printDryRunBanner()
	}
	// One bar for the movies and another for the shows while they are identified.
	renamer.OnProgress = func(label string, done, total int) {
		if done == 0 {
			bar = newProgressBar(total, label)
		} else {
			_ = bar.Set(done)
		}
	}
	changes, err := renamer.Rename(ctx)
	for _, change := range changes {
		report.change(change)
	}
	printTotals(fmt.Sprintf("%d renames  |  %d failed", report.renamed, report.failed), renamer.DryRun)
	if report.failed > 0 {
		err = errors.Join(err, fmt.Errorf("%w: %d", errFailed, report.failed))
	}
	return err
}

// renameReport prints each change and counts how they went.
type renameReport struct {
	renamed int
	failed  int
}

func (r *renameReport) change(c batch.Change) {
	tick := "✓"

	if c.Err != nil {
		tick = fmt.Sprintf("✗ %v", c.Err)
		r.failed++
	} else {
		r.renamed++
	}
	fmt.Printf("  %s\n         → %s  %s\n\n", c.From, c.To, tick)
}
