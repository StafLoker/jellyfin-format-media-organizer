// Package library renames what is already in the movie and TV libraries: find the videos,
// identify each one, plan its new name, rename and report.
package library

import (
	"context"
	"errors"

	"jfmo/internal/batch"
	"jfmo/internal/config"
	"jfmo/internal/identify"
)

type Renamer struct {
	Config     config.Config
	Identifier *identify.Identifier
	DryRun     bool
	// OnProgress is told how many movies or shows are identified: before the first, and after each.
	OnProgress func(label string, done, total int)
}

func New(cfg config.Config, identifier *identify.Identifier, dryRun bool) *Renamer {
	return &Renamer{Config: cfg, Identifier: identifier, DryRun: dryRun, OnProgress: func(string, int, int) {}}
}

// Rename renames both libraries as one batch and returns the changes in the order they were made.
func (r *Renamer) Rename(ctx context.Context) ([]batch.Change, error) {
	p := &pass{Renamer: r, batch: batch.NewRename(r.DryRun)}
	movieErr := p.renameMovies(ctx)
	showErr := p.renameShows(ctx)
	return p.changes, errors.Join(movieErr, showErr)
}
