// Package batch applies planned changes, source to destination, by linking or by renaming.
package batch

import (
	"cmp"
	"context"
	"log/slog"
)

// action is what a batch does with a change.
type action interface {
	// names are the action in the log: done, and failed.
	names() (done, failed string)
	// conflict is why to cannot be taken by from; claimedBy is the source this batch gave it to.
	conflict(from, to, claimedBy string) error
	perform(from, to string) error
}

// Batch applies changes one at a time and remembers the names it gave, so two files cannot take
// one, not even in a dry run. It is not safe for concurrent use: changes are planned in parallel
// and applied in order.
type Batch struct {
	action     action
	dryRun     bool
	sourceByTo map[string]string
}

func NewLink(dryRun bool) *Batch {
	return &Batch{action: link{}, dryRun: dryRun, sourceByTo: map[string]string{}}
}

func NewRename(dryRun bool) *Batch {
	return &Batch{action: rename{}, dryRun: dryRun, sourceByTo: map[string]string{}}
}

// Conflict is why from could not take the name to, nil when it can.
func (b *Batch) Conflict(from, to string) error {
	return b.action.conflict(from, to, b.sourceByTo[to])
}

// Apply carries out a planned change and returns what came of it. One planned with an error is
// only logged.
func (b *Batch) Apply(ctx context.Context, change Change) Change {
	done, failed := b.action.names()

	if change.Err == nil {
		change.Err = cmp.Or(b.Conflict(change.From, change.To), ctx.Err())
	}
	if change.Err == nil && !b.dryRun {
		change.Err = b.action.perform(change.From, change.To)
	}
	if change.Err != nil {
		slog.Error(failed, "from", change.From, "to", change.To, "error", change.Err)
	} else {
		b.sourceByTo[change.To] = change.From
		slog.Info(done, "from", change.From, "to", change.To, "dry_run", b.dryRun)
	}
	return change
}
