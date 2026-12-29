package downloads

import (
	"log/slog"
	"os"
	"path/filepath"
	"slices"

	"jfmo/internal/identify"
	"jfmo/internal/metadata"
	"jfmo/internal/models"
	"jfmo/internal/parser"
	"jfmo/internal/utils/files"
)

const inLibrary = "already in the library"

// holdings is what the libraries held when a batch began, under whatever names: another tool may
// have written them. A download joins what is there instead of standing next to it.
type holdings struct {
	moviesRoot string
	movies     []held
	shows      []held
}

// readHoldings lists what it can: what cannot be read is logged and taken as absent.
func readHoldings(movies, tv string) holdings {
	found := holdings{moviesRoot: filepath.Clean(movies)}

	videos, err := files.FindVideos(movies)
	if err != nil {
		slog.Error("movie library not read", "path", movies, "error", err)
	}
	for _, path := range videos {
		found.movies = append(found.movies, readHeld(path))
	}
	entries, err := os.ReadDir(tv)
	if err != nil {
		slog.Error("TV library not read", "path", tv, "error", err)
	}
	for _, entry := range entries {
		found.shows = append(found.shows, readHeld(filepath.Join(tv, entry.Name())))
	}
	return found
}

// place is where a video goes, given where it would go in an empty library. A skip reason says the
// library already has it.
func (h holdings) place(info models.VideoInfo, source, target string) (to, skipReason string) {
	var copies []held

	to = target
	if info.TV {
		if i := slices.IndexFunc(h.shows, func(show held) bool { return show.isWork(info) }); i >= 0 {
			to, copies = h.shows[i].placeEpisode(info, target)
		}
	} else {
		for _, movie := range h.movies {
			if movie.isWork(info) {
				copies = append(copies, movie)
			}
		}
		// Another version goes into the folder of the movie. One lying loose has none to share.
		if i := slices.IndexFunc(copies, func(movie held) bool { return filepath.Dir(movie.path) != h.moviesRoot }); i >= 0 {
			folder, name := filepath.Dir(copies[i].path), filepath.Base(target)
			// Jellyfin takes a file for a version only when its name starts with that of the folder.
			if info.Quality != "" {
				name = filepath.Base(folder) + " - " + info.Quality + info.Extension
			}
			to = filepath.Join(folder, name)
		}
	}
	// The same name is not a second copy: linking replaces it.
	if slices.ContainsFunc(copies, func(other held) bool { return other.path != to && other.isCopyOf(source, info.Quality) }) {
		skipReason = inLibrary
	}
	return to, skipReason
}

// held is a video or a show folder of a library.
type held struct {
	path string
	info models.VideoInfo
}

// oml-ignore: one-line-function -- called from three places
func readHeld(path string) held {
	return held{path: path, info: identify.ReadLibraryName(path).Info()}
}

// isWork compares the TMDB ids when both have one, and else the title and the year.
func (h held) isWork(info models.VideoInfo) bool {
	same := h.info.TMDBID == info.TMDBID

	if h.info.TMDBID == "" || info.TMDBID == "" {
		same = metadata.Title(h.info.Title).SameAs(info.Title) &&
			(h.info.Year == info.Year || h.info.Year == "" || info.Year == "")
	}
	return same
}

// isCopyOf says whether h is the file source, or one as good.
func (h held) isCopyOf(source, quality string) bool {
	mine, mineErr := os.Stat(h.path)
	theirs, theirsErr := os.Stat(source)
	return mineErr == nil && theirsErr == nil && os.SameFile(mine, theirs) ||
		h.info.Quality == quality || h.info.Quality == "" || quality == ""
}

// placeEpisode puts an episode in the show folder that exists, and in its season folder if it has
// one. It also returns the files that already hold that episode.
func (h held) placeEpisode(info models.VideoInfo, target string) (to string, copies []held) {
	var (
		season       = filepath.Base(filepath.Dir(target))
		entries, err = os.ReadDir(h.path)
		videos       []string
	)

	for _, entry := range entries {
		if entry.IsDir() && parser.SeasonFromFolder(entry.Name()) == info.Season {
			season = entry.Name()
		}
	}
	if err == nil {
		videos, err = files.FindVideos(h.path)
	}
	if err != nil {
		slog.Error("show not read", "path", h.path, "error", err)
	}
	for _, path := range videos {
		if found := readHeld(path); found.info.Season == info.Season && found.info.Episode == info.Episode {
			copies = append(copies, found)
		}
	}
	return filepath.Join(h.path, season, filepath.Base(target)), copies
}
