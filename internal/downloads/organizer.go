// Package downloads links what was downloaded into the libraries, under its new name: find the
// videos, identify each one, plan where it goes, link and report.
package downloads

import (
	"cmp"
	"context"
	"errors"
	"log/slog"

	"jfmo/internal/batch"
	"jfmo/internal/config"
	"jfmo/internal/identify"
	"jfmo/internal/layout"
	"jfmo/internal/utils/parallel"
)

var (
	ErrNoTitle   = errors.New("no title in the name")
	ErrNoEpisode = errors.New("no season or episode number in the name")
)

type Organizer struct {
	Config     config.Config
	Identifier *identify.Identifier
	DryRun     bool
}

func New(cfg config.Config, identifier *identify.Identifier, dryRun bool) *Organizer {
	return &Organizer{Config: cfg, Identifier: identifier, DryRun: dryRun}
}

// Organize links the videos of the downloads at paths, as one batch: two of them cannot take one
// name. The downloads are identified in parallel; each is linked and reported in the order of
// paths, as soon as it and those before it are identified.
func (o *Organizer) Organize(ctx context.Context, paths []string, report func(Download)) {
	links := batch.NewLink(o.DryRun)
	library := readHoldings(o.Config.Directories.Media.Movies, o.Config.Directories.Media.TV)

	parallel.Stream(paths, o.Config.Workers.Titles,
		func(path string) Download { return o.plan(ctx, path, library) },
		func(download Download) {
			for i, video := range download.Videos {
				if video.SkipReason == "" {
					download.Videos[i].Change = links.Apply(ctx, video.Change)
				}
			}
			download.Err = cmp.Or(download.Err, ctx.Err())
			report(download)
		})
}

// plan finds the videos of a download and where each one goes. It only reads.
func (o *Organizer) plan(ctx context.Context, path string, library holdings) Download {
	download := Download{Path: path}

	videos, err := download.findVideos()
	download.Err = err
	// Several videos are planned at once: TMDB and the disk are slow.
	download.Videos = parallel.Map(videos, o.Config.Workers.VideosPerTitle, func(video string) Video {
		return o.planVideo(ctx, video, path, library)
	})
	return download
}

func (o *Organizer) planVideo(ctx context.Context, path, root string, library holdings) Video {
	var (
		info  = o.Identifier.Download(ctx, path, root)
		video = Video{Change: batch.Change{From: path}, TV: info.TV, SkipReason: info.SkipReason}
	)

	switch {
	case info.SkipReason != "":
		slog.Info("skipped", "path", path, "reason", info.SkipReason)
	case info.Title == "":
		video.Err = ErrNoTitle
	case info.TV && !info.IsNumbered():
		video.Err = ErrNoEpisode
	default:
		video.To, video.SkipReason = library.place(info, path, layout.Layout(o.Config).Path(info))
		if video.SkipReason != "" {
			slog.Info("skipped", "path", path, "reason", video.SkipReason)
		}
	}
	return video
}
