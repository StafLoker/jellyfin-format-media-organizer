// Package identify says what a video is: it reads its names, then asks TMDB, then reads the file.
package identify

import (
	"context"
	"sync"

	"jfmo/internal/metadata"
	"jfmo/internal/models"
)

// Identifier is safe for concurrent use.
type Identifier struct {
	TMDB *metadata.TMDB
}

// Download identifies a video of the downloads. root is the download it came in: a folder, or the
// video itself. A video that cannot be named is returned as its names leave it, without a search.
func (i *Identifier) Download(ctx context.Context, path, root string) models.VideoInfo {
	names := readDownloadName(path, root).findings()
	info := models.Merge(names...)
	if info.SkipReason == "" && info.IsNameable() {
		info = i.complete(ctx, path, names)
	}
	return info
}

// Movie identifies a video of the movie library.
func (i *Identifier) Movie(ctx context.Context, name LibraryName) models.VideoInfo {
	info, isWritten := name.info("")
	info.TV = false
	if info.Title != "" {
		info = i.completeLibraryName(ctx, name.path, info, isWritten)
	}
	return info
}

// Show identifies a show folder of the TV library.
func (i *Identifier) Show(ctx context.Context, name LibraryName) models.VideoInfo {
	info, isWritten := name.info("")
	info.TV = true
	return i.completeLibraryName(ctx, name.path, info, isWritten)
}

// Episode identifies a video of the TV library. show is the one its folder was identified as, nil
// for a loose file; season is the one its season folder states.
func (i *Identifier) Episode(ctx context.Context, name LibraryName, show *models.VideoInfo, season string) models.VideoInfo {
	info, isWritten := name.info(season)
	info.TV = true
	// The episodes of one show stay together.
	if show != nil {
		info.Title, info.Year, info.TMDBID = show.Title, show.Year, show.TMDBID
	}
	if info.IsNameable() {
		info = i.completeLibraryName(ctx, name.path, info, isWritten || show != nil)
	}
	return info
}

// Reset drops what was learned and loaded on the way: the answers of TMDB and the models.
func (i *Identifier) Reset() {
	i.TMDB.Reset()
}

// completeLibraryName keeps what is already written in the library: TMDB only fills what it lacks.
func (i *Identifier) completeLibraryName(ctx context.Context, path string, info models.VideoInfo, isWritten bool) models.VideoInfo {
	name := models.Finding{Source: models.FromFileName, Info: info}

	if isWritten {
		name.Source = models.FromLibraryName
	}
	return i.complete(ctx, path, []models.Finding{name})
}

// complete is what every video goes through once its names are read: TMDB and the file itself are
// asked, both at once because they are slow, and the findings are merged by how much each source is
// believed for each field (see models.Merge).
func (i *Identifier) complete(ctx context.Context, path string, names []models.Finding) models.VideoInfo {
	var (
		wg         sync.WaitGroup
		named      = models.Merge(names...)
		tmdb, file models.Finding
	)

	// TMDB has nothing to add to a complete name.
	if named.Title == "" || named.Year == "" || named.TMDBID == "" {
		wg.Go(func() { tmdb = models.Finding{Source: models.FromTMDB, Info: i.TMDB.Find(ctx, named)} })
	}
	wg.Go(func() { file = videoFile(path).finding() })
	wg.Wait()
	info := models.Merge(append(names, tmdb, file)...)
	// A show called "1923" must not read "1923 (1923)".
	if info.TV && info.Title == info.Year {
		info.Year = ""
	}
	return info
}
