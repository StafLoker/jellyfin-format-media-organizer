// Package layout says what a video is called and where it goes, following the configuration.
package layout

import (
	"path/filepath"

	"jfmo/internal/config"
	"jfmo/internal/models"
)

// Layout is the configuration, seen as what it says about names and places.
type Layout config.Config

// FileName is the new name of a video, extension included.
func (l Layout) FileName(info models.VideoInfo) string {
	pattern := l.Naming.Movie.File

	if info.TV {
		pattern = l.Naming.TV.File
	}
	return info.BuildName(pattern) + info.Extension
}

// Path is where a video goes in the libraries.
func (l Layout) Path(info models.VideoInfo) string {
	// An empty movie folder adds nothing: movies then lie directly in the library.
	path := filepath.Join(l.Directories.Media.Movies, info.BuildName(l.Naming.Movie.Folder), l.FileName(info))

	if info.TV {
		path = filepath.Join(l.Directories.Media.TV, l.ShowFolder(info), l.SeasonFolder(info), l.FileName(info))
	}
	return path
}

func (l Layout) ShowFolder(info models.VideoInfo) string {
	return info.BuildName(l.Naming.TV.Folder)
}

func (l Layout) SeasonFolder(info models.VideoInfo) string {
	return info.BuildName(l.Naming.TV.Season)
}
