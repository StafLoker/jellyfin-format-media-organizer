package commands

import (
	"context"
	"errors"
	"fmt"

	"jfmo/internal/config"
	"jfmo/internal/identify"
	"jfmo/internal/library"
)

func Format(ctx context.Context, cfg config.Config, identifier *identify.Identifier, dryRun bool) error {
	var failed int

	if dryRun {
		printDryRunBanner()
	}
	changes, err := library.Format(ctx, cfg, identifier, dryRun)
	for _, c := range changes {
		tick := "✓"
		if c.Err != nil {
			tick = fmt.Sprintf("✗ %v", c.Err)
			failed++
		}
		fmt.Printf("  %s\n         → %s  %s\n\n", c.From, c.To, tick)
	}
	fmt.Printf("  %d renames  |  %d failed\n", len(changes)-failed, failed)
	if failed > 0 {
		err = errors.Join(err, fmt.Errorf("%w: %d", errFailed, failed))
	}
	return err
}
