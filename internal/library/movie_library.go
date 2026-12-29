package library

import (
	"context"
	"errors"
	"path/filepath"

	"jfmo/internal/identify"
	"jfmo/internal/layout"
	"jfmo/internal/models"
	"jfmo/internal/utils/files"
	"jfmo/internal/utils/parallel"
)

// renameMovies identifies every movie before the first one is renamed.
func (p *pass) renameMovies(ctx context.Context) error {
	paths, err := files.FindVideos(p.Config.Directories.Media.Movies)
	targets := make([]string, 0, len(paths))
	p.OnProgress("Movies", 0, len(paths))
	parallel.Stream(paths, p.Config.Workers.Titles,
		func(path string) string { return p.movieTarget(ctx, path) },
		func(target string) {
			targets = append(targets, target)
			p.OnProgress("Movies", len(targets), len(paths))
		})
	for i := 0; i < len(paths) && ctx.Err() == nil; i++ {
		if targets[i] != "" {
			p.applyWithSidecars(ctx, paths[i], targets[i])
		}
	}
	return errors.Join(err, ctx.Err())
}

// movieTarget is where a movie is to be renamed to, empty when it stays. It only reads.
func (p *pass) movieTarget(ctx context.Context, path string) string {
	var (
		name   = identify.ReadLibraryName(path)
		info   models.VideoInfo
		target string
	)

	if ctx.Err() == nil && !p.isLabelled(name) {
		info = p.Identifier.Movie(ctx, name)
	}
	// A name that is only its title, with nothing learned about it, stays: building it again could
	// only alter it.
	unlearned := models.VideoInfo{Title: files.TrimExtension(filepath.Base(path)), Extension: info.Extension}
	if info.Title != "" && info != unlearned {
		dir := filepath.Dir(path)
		// A movie lying among the others gets its own folder; one that has a folder stays in it.
		if dir == filepath.Clean(p.Config.Directories.Media.Movies) {
			dir = filepath.Join(dir, info.BuildName(p.Config.Naming.Movie.Folder))
		}
		target = filepath.Join(dir, layout.Layout(p.Config).FileName(info))
	}
	return target
}
