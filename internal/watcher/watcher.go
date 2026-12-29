// Package watcher organizes each new download once it is complete.
package watcher

import (
	"context"
	"errors"
	"log/slog"
	"maps"
	"time"

	"jfmo/internal/downloads"
	"jfmo/internal/utils/files"
)

// A download that fails is tried again, this many times in all.
const attempts = 3

// downloadState is what the watcher remembers of one download.
type downloadState struct {
	// Nothing more is to be done with it.
	isHandled bool
	sizes     fileSizes
	failures  int
}

type Watcher struct {
	organizer *downloads.Organizer
	downloads map[string]*downloadState
}

func New(o *downloads.Organizer) *Watcher {
	return &Watcher{organizer: o, downloads: map[string]*downloadState{}}
}

// Watch scans until ctx ends. The downloads present at the start are left alone.
func (w *Watcher) Watch(ctx context.Context) error {
	dir := w.organizer.Config.Directories.Downloads.Path

	paths, err := files.ListDownloads(dir)
	if err != nil {
		return err
	}
	for _, path := range paths {
		w.downloads[path] = &downloadState{isHandled: true}
	}
	slog.Info("watching", "directory", dir, "existing", len(paths))

	ticker := time.NewTicker(w.organizer.Config.ScanInterval())
	defer ticker.Stop()
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
		case <-ticker.C:
			w.Scan(ctx)
		}
	}
	return nil
}

// Scan looks at the downloads once and organizes those that became complete.
func (w *Watcher) Scan(ctx context.Context) {
	paths, err := files.ListDownloads(w.organizer.Config.Directories.Downloads.Path)
	if err != nil {
		slog.Error("scan failed", "error", err)
		return
	}
	w.organize(ctx, w.takeCompleted(paths))
	// An idle daemon keeps no models, and what TMDB lacks today it may have at the next scan.
	w.organizer.Identifier.Reset()
	w.forgetRemoved(paths)
}

func (w *Watcher) takeCompleted(paths []string) []string {
	var completed []string

	for _, path := range paths {
		state := w.downloads[path]
		if state == nil {
			state = &downloadState{sizes: fileSizes{}}
			w.downloads[path] = state
		}
		if !state.isHandled && state.sizes.isComplete(path) {
			// The sizes start over, for a download that fails and is tried again.
			state.isHandled, state.sizes = true, fileSizes{}
			completed = append(completed, path)
		}
	}
	return completed
}

// organize organizes them as one batch and leaves the failed ones to be tried again.
func (w *Watcher) organize(ctx context.Context, paths []string) {
	for _, path := range paths {
		slog.Info("new entry", "path", path)
	}
	w.organizer.Organize(ctx, paths, func(download downloads.Download) {
		if !w.isFinished(download) {
			state := w.downloads[download.Path]
			state.failures++
			state.isHandled = state.failures >= attempts
			if state.isHandled {
				slog.Error("given up", "path", download.Path, "attempts", attempts)
			}
		}
	})
}

// isFinished reports whether there is nothing left to try again.
func (w *Watcher) isFinished(download downloads.Download) bool {
	var (
		linked   int
		failed   int
		finished = download.Err == nil
	)

	for _, video := range download.Videos {
		switch {
		case video.Err != nil:
			failed++
			// Trying again cannot fix a name that lacks something, or a taken one.
			isPermanent := errors.Is(video.Err, downloads.ErrNoTitle) || errors.Is(video.Err, downloads.ErrNoEpisode) || errors.Is(video.Err, files.ErrTaken)
			finished = finished && isPermanent
		case video.SkipReason == "":
			linked++
		}
	}
	if download.Err != nil {
		slog.Error("processing failed", "path", download.Path, "error", download.Err)
	} else {
		slog.Info("processed", "path", download.Path, "linked", linked, "failed", failed)
	}
	return finished
}

// forgetRemoved makes a removed download new again if it comes back.
func (w *Watcher) forgetRemoved(paths []string) {
	present := map[string]bool{}
	for _, path := range paths {
		present[path] = true
	}
	maps.DeleteFunc(w.downloads, func(path string, _ *downloadState) bool { return !present[path] })
}
