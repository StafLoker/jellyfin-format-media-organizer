package metadata

import "slices"

// spelled is what is searched for: a title in the letters it can be written in.
type spelled struct {
	tv       bool
	latin    string
	cyrillic string
	year     string
	// The name gave both titles, the Russian and the other.
	isBilingual bool
}

// spellings are what to ask for, the Russian one first.
func (s spelled) spellings() []string {
	return slices.DeleteFunc(slices.Compact([]string{s.cyrillic, s.latin}), func(spelling string) bool { return spelling == "" })
}

func (s spelled) readsAs(name string) bool {
	return name != "" && (Title(name).SameAs(s.latin) || Title(name).SameAs(s.cyrillic))
}

// language is the one TMDB is asked to answer in.
func (s spelled) language() string {
	language := "en-US"

	if s.cyrillic != "" {
		language = "ru-RU"
	}
	return language
}

func (s spelled) endpoint() string {
	if s.tv {
		return "search/tv"
	}
	return "search/movie"
}
