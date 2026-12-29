package identify

import (
	"path/filepath"
	"regexp"
	"strings"
	"unicode"

	"jfmo/internal/models"
	"jfmo/internal/parser"
	"jfmo/internal/parser/steps"
	"jfmo/internal/utils/files"
)

// oml-ignore: global-state -- read-only
var (
	bracketed = regexp.MustCompile(`\s*\[[^\]]*\]`)
	// A name jfmo, or another tool following Jellyfin, has already written: "Title (Year) …",
	// "Title [tmdbid-1]" or "Title S01E02 …".
	writtenName = regexp.MustCompile(`^(.+?)(?: \((\d{4})\)| \[tmdbid-\d+\]| S\d{2}E\d{2,3}(?:-E\d{2,3})?)(.*)$`)
	tmdbID      = regexp.MustCompile(`\[tmdbid-(\d+)\]`)
	// What a written name carries after its title, release tags aside, that the pattern rebuilds.
	rebuildable = regexp.MustCompile(`(?i)\[tmdbid-\d+\]|S\d{2}E\d{2,3}(-E\d{2,3})?`)
)

// LibraryName is the name of a video or a show folder that is already in a library.
type LibraryName struct {
	path string
	// The name of a video without its extension, and that of a folder whole.
	stem string
	// The parts of a name already written, nil for any other.
	written []string
	// What the parser reads in the name on its own.
	parsed models.VideoInfo
}

func ReadLibraryName(path string) LibraryName {
	stem := filepath.Base(path)

	if files.IsVideo(stem) {
		stem = files.TrimExtension(stem)
	}
	return LibraryName{path: path, stem: stem, written: writtenName.FindStringSubmatch(stem), parsed: parser.ParseName(path, "")}
}

func (n LibraryName) Path() string {
	return n.path
}

// Info is what the name holds, without asking TMDB or reading the file.
func (n LibraryName) Info() models.VideoInfo {
	info, _ := n.info("")
	return info
}

// Label is what a written name carries that a rename would lose, such as "[Extended]", "[imdbid-tt1]"
// or "- Directors Cut". Empty when there is nothing.
func (n LibraryName) Label() string {
	var (
		title, isPlain = n.plainTitle(n.parsed)
		carried, label string
	)

	switch {
	case n.written != nil:
		carried = n.written[3]
	case isPlain:
		carried = strings.Join(bracketed.FindAllString(title, -1), "")
	}
	if strings.ContainsFunc(steps.WithoutTags(rebuildable.ReplaceAllString(carried, "")), unicode.IsLetter) {
		label = strings.TrimSpace(carried)
	}
	return label
}

// info is what the name holds. A name already written is taken as it is, never parsed as a release
// name. season is the one its folder states; isWritten says its title is one somebody chose.
func (n LibraryName) info(season string) (info models.VideoInfo, isWritten bool) {
	var (
		name  = filepath.Base(n.path)
		plain = bracketed.ReplaceAllString(name, "")
	)

	info = n.parsed
	// A season changes how the parser reads a name.
	if season != "" {
		info = parser.ParseName(n.path, season)
	}
	title, isPlain := n.plainTitle(info)
	switch {
	case n.written != nil:
		info.Title, info.Year, isWritten = n.written[1], n.written[2], true
		if id := tmdbID.FindStringSubmatch(n.stem); id != nil {
			info.TMDBID = id[1]
		}
	// Nothing the parser finds in a plain title is a release tag: "Spider-Man" has no group "Man".
	case isPlain && files.IsVideo(name):
		info, isWritten = models.VideoInfo{Title: title, Quality: info.Quality, Extension: info.Extension}, true
	case isPlain:
		info.Title = title
	case plain != name:
		// The brackets jfmo writes would otherwise end up in the title.
		info.Title = parser.ParseName(filepath.Join(filepath.Dir(n.path), plain), season).Title
	}
	return info, isWritten
}

// plainTitle is the name without the quality jfmo adds, when the rest is nothing but a title. A
// release name has no spaces, or states its quality some other way.
func (n LibraryName) plainTitle(parsed models.VideoInfo) (title string, isPlain bool) {
	title = strings.TrimSuffix(n.stem, " - "+parsed.Quality)
	isPlain = (strings.Contains(title, " ") || !strings.ContainsAny(title, "._")) &&
		parsed.Year+parsed.Season == "" && (parsed.Quality == "" || title != n.stem)
	return title, isPlain
}
