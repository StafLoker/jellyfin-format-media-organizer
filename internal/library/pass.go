package library

import (
	"context"
	"log/slog"

	"jfmo/internal/batch"
	"jfmo/internal/identify"
	"jfmo/internal/utils/files"
)

// pass is one run of a Renamer over the libraries.
type pass struct {
	*Renamer
	batch   *batch.Batch
	changes []batch.Change
}

// isLabelled says whether a name carries something a rename would lose, and logs that it stays.
func (p *pass) isLabelled(name identify.LibraryName) bool {
	label := name.Label()

	if label != "" {
		slog.Info("left alone", "path", name.Path(), "reason", "labelled name", "label", label)
	}
	return label != ""
}

// apply records the change and reports whether it was done, or would be in a dry run.
func (p *pass) apply(ctx context.Context, from, to string) bool {
	if from == to || ctx.Err() != nil {
		return false
	}
	change := p.batch.Apply(ctx, batch.Change{From: from, To: to})
	p.changes = append(p.changes, change)
	return change.Err == nil
}

func (p *pass) applyWithSidecars(ctx context.Context, from, to string) {
	// A flat library is listed only for the videos that move.
	if from == to {
		return
	}
	suffixes, err := videoPath(from).sidecarSuffixes()
	if !p.apply(ctx, from, to) {
		return
	}
	if err != nil {
		slog.Error("sidecars not renamed", "path", from, "error", err)
		return
	}
	for _, suffix := range suffixes {
		p.apply(ctx, files.TrimExtension(from)+suffix, files.TrimExtension(to)+suffix)
	}
}
