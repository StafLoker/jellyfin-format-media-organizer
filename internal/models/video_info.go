// Package models holds the things jfmo works with.
package models

import (
	"cmp"
	"regexp"
	"strings"
)

// oml-ignore: global-state -- read-only
var (
	// What a file name cannot hold: a title may come from TMDB.
	forbidden      = strings.NewReplacer("/", " ", "\\", " ", ":", " ", "*", " ", "?", " ", "\"", " ", "<", " ", ">", " ", "|", " ")
	bracketedEmpty = regexp.MustCompile(`\s*(?:\([^)]*\{[^}]+\}[^)]*\)|\[[^\]]*\{[^}]+\}[^\]]*\])`)
	doubleDash     = regexp.MustCompile(`\s+-(?:\s+-)+(\s|$)`)
	leftover       = regexp.MustCompile(`\{[^}]+\}`)
	edgeDash       = regexp.MustCompile(`\s*-\s*$|^\s*-\s*`)
)

// VideoInfo is what is known about a video. An empty field was not found.
type VideoInfo struct {
	Title        string
	Year         string
	Season       string
	Episode      string
	Quality      string
	Source       string
	Codec        string
	HDR          string
	Service      string
	ReleaseGroup string
	TMDBID       string
	Extension    string
	TV           bool
	SkipReason   string
}

// BuildName fills the {tokens} of a naming pattern. A token without a value disappears, with the
// brackets or the dash that held it: "{title} ({year}) - {quality}" without a year or a quality
// is just the title.
func (i VideoInfo) BuildName(pattern string) string {
	var replacements []string

	for token, value := range i.valuesByToken() {
		if value != "" {
			replacements = append(replacements, "{"+token+"}", forbidden.Replace(value))
		}
	}
	out := strings.NewReplacer(replacements...).Replace(pattern)
	for _, empty := range []*regexp.Regexp{bracketedEmpty, leftover} {
		out = empty.ReplaceAllString(out, "")
	}
	// An empty token between two dashes leaves both behind.
	out = edgeDash.ReplaceAllString(doubleDash.ReplaceAllString(out, " -$1"), "")
	return strings.Join(strings.Fields(out), " ")
}

// IsNameable says whether there is enough to build a name: a title, and for an episode its number.
func (i VideoInfo) IsNameable() bool {
	return i.Title != "" && (!i.TV || i.IsNumbered())
}

// IsNumbered says whether an episode can be told apart from the others.
func (i VideoInfo) IsNumbered() bool {
	return i.Season != "" && i.Episode != ""
}

func (i VideoInfo) valuesByToken() map[string]string {
	return map[string]string{
		"title":         i.Title,
		"year":          i.Year,
		"season":        i.Season,
		"episode":       i.Episode,
		"quality":       i.Quality,
		"tmdb_id":       i.TMDBID,
		"source":        i.Source,
		"codec":         i.Codec,
		"hdr":           i.HDR,
		"service":       i.Service,
		"release_group": i.ReleaseGroup,
	}
}

// filledWith returns i with the fields it lacks taken from other.
func (i VideoInfo) filledWith(other VideoInfo) VideoInfo {
	return VideoInfo{
		Title:        cmp.Or(i.Title, other.Title),
		Year:         cmp.Or(i.Year, other.Year),
		Season:       cmp.Or(i.Season, other.Season),
		Episode:      cmp.Or(i.Episode, other.Episode),
		Quality:      cmp.Or(i.Quality, other.Quality),
		Source:       cmp.Or(i.Source, other.Source),
		Codec:        cmp.Or(i.Codec, other.Codec),
		HDR:          cmp.Or(i.HDR, other.HDR),
		Service:      cmp.Or(i.Service, other.Service),
		ReleaseGroup: cmp.Or(i.ReleaseGroup, other.ReleaseGroup),
		TMDBID:       cmp.Or(i.TMDBID, other.TMDBID),
		Extension:    cmp.Or(i.Extension, other.Extension),
		SkipReason:   cmp.Or(i.SkipReason, other.SkipReason),
		TV:           i.TV || other.TV,
	}
}
