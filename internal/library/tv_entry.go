package library

import (
	"path/filepath"

	"jfmo/internal/identify"
	"jfmo/internal/models"
)

// tvEntry is what an entry of the TV library was identified as: a show folder or a loose episode.
type tvEntry struct {
	name     identify.LibraryName
	isShow   bool
	show     models.VideoInfo
	episodes []episode
	err      error
}

// split separates the episodes of the season folders from the loose ones of the show folder.
func (e tvEntry) split() (inSeasons, loose []episode) {
	dir := e.name.Path()

	for _, found := range e.episodes {
		if filepath.Dir(found.path) == dir {
			loose = append(loose, found)
		} else {
			inSeasons = append(inSeasons, found)
		}
	}
	return inSeasons, loose
}

type episode struct {
	path string
	info models.VideoInfo
	// The season the folder states, empty when it is not a season folder.
	folderSeason string
	isRenamable  bool
}

type folderRename struct{ old, name string }
