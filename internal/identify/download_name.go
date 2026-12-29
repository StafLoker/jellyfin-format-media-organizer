package identify

import (
	"cmp"
	"path/filepath"

	"jfmo/internal/models"
	"jfmo/internal/parser"
)

// downloadName is what the names of a downloaded video say: its own and its folders'.
type downloadName struct {
	file   models.VideoInfo
	folder models.VideoInfo
}

// readDownloadName takes a video with a season or an episode, in its name or its folders, for an
// episode, and any other for a movie.
func readDownloadName(path, root string) downloadName {
	var (
		name   downloadName
		season string
	)

	if path != root {
		name.folder = parser.ParseName(root, "")
		// The season the folders state: that of its own folder, else that of the download.
		if dir := filepath.Dir(path); dir != filepath.Clean(root) {
			season = parser.SeasonFromFolder(filepath.Base(dir))
		}
		season = cmp.Or(season, name.folder.Season)
	}
	name.file = parser.ParseName(path, season)
	return name
}

func (n downloadName) findings() []models.Finding {
	said := models.VideoInfo{Title: n.folder.Title}

	// A movie folder often says what its file leaves out.
	if !n.file.TV {
		said.Year, said.Quality = n.folder.Year, n.folder.Quality
	}
	return []models.Finding{{Source: models.FromFileName, Info: n.file}, {Source: models.FromFolderName, Info: said}}
}
