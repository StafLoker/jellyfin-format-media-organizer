package library

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"slices"

	"jfmo/internal/identify"
	"jfmo/internal/layout"
	"jfmo/internal/models"
	"jfmo/internal/parser"
	"jfmo/internal/utils/files"
	"jfmo/internal/utils/parallel"
)

// renameShows identifies the whole TV library before renaming the first file.
func (p *pass) renameShows(ctx context.Context) error {
	root := p.Config.Directories.Media.TV
	entries, err := os.ReadDir(root)
	identified := make([]tvEntry, 0, len(entries))
	p.OnProgress("Shows", 0, len(entries))
	parallel.Stream(entries, p.Config.Workers.Titles,
		func(entry os.DirEntry) tvEntry { return p.identifyEntry(ctx, filepath.Join(root, entry.Name())) },
		func(entry tvEntry) {
			identified = append(identified, entry)
			p.OnProgress("Shows", len(identified), len(entries))
		})
	for i := 0; i < len(identified) && ctx.Err() == nil; i++ {
		err = errors.Join(err, identified[i].err)
		p.renameEntry(ctx, identified[i])
	}
	return errors.Join(err, ctx.Err())
}

func (p *pass) identifyEntry(ctx context.Context, path string) tvEntry {
	var entry tvEntry

	// Stat follows a show that is a symlink.
	stat, statErr := os.Stat(path)
	switch {
	case ctx.Err() != nil:
	case statErr == nil && stat.IsDir():
		entry = p.identifyShow(ctx, path)
	case files.IsVideo(path):
		entry.episodes = []episode{p.identifyEpisode(ctx, path, nil, "")}
	}
	return entry
}

// identifyShow identifies the folder first: its episodes take its title, year and id.
func (p *pass) identifyShow(ctx context.Context, dir string) tvEntry {
	paths, err := files.FindVideos(dir)
	entry := tvEntry{err: err, isShow: len(paths) > 0}

	if entry.isShow {
		entry.name = identify.ReadLibraryName(dir)
		entry.show = p.Identifier.Show(ctx, entry.name)
		entry.episodes = parallel.Map(paths, p.Config.Workers.VideosPerTitle, func(path string) episode {
			var folderSeason string

			// Only a direct child that names a season and no episode is a season folder.
			if parent := filepath.Dir(path); filepath.Dir(parent) == dir {
				folderSeason = parser.SeasonFromFolder(filepath.Base(parent))
			}
			return p.identifyEpisode(ctx, path, &entry.show, folderSeason)
		})
	}
	return entry
}

// identifyEpisode does not ask about a labelled episode: it keeps its name anyway. It only reads.
func (p *pass) identifyEpisode(ctx context.Context, path string, show *models.VideoInfo, season string) episode {
	var (
		name  = identify.ReadLibraryName(path)
		found = episode{path: path, folderSeason: season}
	)

	if ctx.Err() == nil && !p.isLabelled(name) {
		found.info = p.Identifier.Episode(ctx, name, show, season)
		found.isRenamable = found.info.IsNameable()
		if !found.isRenamable {
			slog.Warn("left alone", "path", path, "reason", "no show, season or episode in the name")
		}
	}
	return found
}

func (p *pass) renameEntry(ctx context.Context, entry tvEntry) {
	switch {
	case entry.isShow:
		p.renameShow(ctx, entry)
	case len(entry.episodes) > 0 && entry.episodes[0].isRenamable:
		loose := entry.episodes[0]
		p.applyWithSidecars(ctx, loose.path, layout.Layout(p.Config).Path(loose.info))
	}
}

// renameShow renames a show from the inside out, so that no path changes before it is used: the
// episodes, then their season folders, then the show folder itself. When another folder already
// has the name of the show, the episodes move into it instead.
func (p *pass) renameShow(ctx context.Context, entry tvEntry) {
	var (
		dir                  = entry.name.Path()
		show                 = entry.show
		inSeasons, looseOnes = entry.split()
		// Where the episodes end up: their own folder, or the one that already has the name of the show.
		home   = dir
		target string
	)

	// A labelled folder keeps its name.
	if name := layout.Layout(p.Config).ShowFolder(show); !p.isLabelled(entry.name) && name != "" && show.Title != "" {
		target = filepath.Join(filepath.Dir(dir), name)
		// A library with a folder per season: the later ones move into the first.
		if p.batch.Conflict(dir, target) != nil {
			home = target
		}
	}

	// Season folders take their new names before loose episodes move in, or "Season 1" could not
	// become the "Season 01" they create.
	for _, group := range [][]episode{inSeasons, looseOnes} {
		for _, folder := range p.renameEpisodes(ctx, dir, home, group) {
			p.apply(ctx, folder.old, filepath.Join(dir, folder.name))
		}
	}
	if target != "" && home == dir {
		p.apply(ctx, dir, target)
	}
}

// renameEpisodes returns the new name of each season folder: they are renamed after their files.
func (p *pass) renameEpisodes(ctx context.Context, dir, home string, episodes []episode) []folderRename {
	var (
		names   = layout.Layout(p.Config)
		folders []folderRename
		parent  string
		renamed folderRename
	)

	for i := 0; i < len(episodes) && ctx.Err() == nil; i++ {
		if found := episodes[i]; found.isRenamable {
			parent = filepath.Dir(found.path)
			if found.folderSeason == found.info.Season && home == dir {
				renamed = folderRename{parent, names.SeasonFolder(found.info)}
				if !slices.Contains(folders, renamed) {
					folders = append(folders, renamed)
				}
			} else {
				parent = filepath.Join(home, names.SeasonFolder(found.info))
			}
			p.applyWithSidecars(ctx, found.path, filepath.Join(parent, names.FileName(found.info)))
		}
	}
	return folders
}
