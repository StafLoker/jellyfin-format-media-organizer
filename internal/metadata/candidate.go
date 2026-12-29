package metadata

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"jfmo/internal/models"
	"jfmo/internal/transliteration"
)

// What the title and the year of a candidate add to its confidence.
const (
	titleWeight = 0.5
	sameYear    = 0.5
	nextYear    = 0.4
	unknownYear = 0.1
	// A season is often named with its own year, not with that of the first episode.
	otherYearOfShow  = 0.1
	otherYearOfMovie = -0.1
)

type candidate struct {
	ID           int     `json:"id"`
	Title        string  `json:"title"`
	Name         string  `json:"name"`
	Original     string  `json:"original_title"`
	OriginalName string  `json:"original_name"`
	ReleaseDate  string  `json:"release_date"`
	FirstAirDate string  `json:"first_air_date"`
	Popularity   float64 `json:"popularity"`
}

// confidence goes from 0 to 1: how sure it is that this result is what was asked for. It adds two
// halves: how much its title reads like the wanted one and how close its year is. The configured
// minimum decides whether it is used.
func (c candidate) confidence(wanted spelled) float64 {
	var similarity float64

	for _, name := range c.names() {
		similarity = max(similarity, Title(name).Similarity(wanted.latin), Title(name).Similarity(wanted.cyrillic))
	}
	// Squared: half a title is worth much less than half.
	return max(0, titleWeight*similarity*similarity+c.yearScore(wanted))
}

func (c candidate) match(wanted spelled) models.VideoInfo {
	return models.VideoInfo{TMDBID: strconv.Itoa(c.ID), Title: c.titleReadingAs(wanted), Year: cmp.Or(c.year(), wanted.year)}
}

func (c candidate) names() []string {
	return []string{c.Title, c.Name, c.Original, c.OriginalName}
}

func (c candidate) yearScore(wanted spelled) float64 {
	var (
		asked, askedErr = strconv.Atoi(wanted.year)
		had, hadErr     = strconv.Atoi(c.year())
		score           = otherYearOfMovie
	)

	switch {
	case askedErr != nil || hadErr != nil:
		score = unknownYear
	case asked == had:
		score = sameYear
	case asked-had == 1 || had-asked == 1:
		score = nextYear
	case wanted.tv:
		score = otherYearOfShow
	}
	return score
}

// titleReadingAs is the name of c that reads as the wanted title. Empty when c is called otherwise.
// Cyrillic is taken for a Russian work, for a title already written so, and for a foreign one the
// name did not call by its original: "Chuzhoy" is Alien named in Russian. "Ronin" is just Ronin.
func (c candidate) titleReadingAs(wanted spelled) string {
	var (
		original = c.Original + c.OriginalName
		// The reading of a title in another script, such as Japanese, cannot be compared.
		otherScript    = strings.ContainsFunc(original, func(r rune) bool { return unicode.IsLetter(r) && !unicode.Is(unicode.Latin, r) })
		namedInRussian = !wanted.isBilingual && wanted.cyrillic != "" && original != "" && !otherScript && !Title(original).SameAs(wanted.latin)
		allowsCyrillic = transliteration.IsCyrillic(original) || transliteration.IsCyrillic(wanted.latin) || namedInRussian
		same           = slices.DeleteFunc(c.names(), func(name string) bool {
			return !wanted.readsAs(name) || transliteration.IsCyrillic(name) && !allowsCyrillic
		})
		inCyrillic = slices.IndexFunc(same, transliteration.IsCyrillic)
		title      string
	)

	switch {
	case wanted.cyrillic != "" && inCyrillic >= 0:
		title = same[inCyrillic]
	case len(same) > 0:
		title = same[0]
	}
	return title
}

// year takes either date: a movie has only a release date and a show only a first air date.
func (c candidate) year() string {
	var (
		date = c.ReleaseDate + c.FirstAirDate
		year string
	)

	if len(date) >= 4 {
		year = date[:4]
	}
	return year
}
