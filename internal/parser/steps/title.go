package steps

import (
	"strings"

	"github.com/dlclark/regexp2/v2"

	"jfmo/internal/utils/regex"
)

// oml-ignore: global-state -- read-only
var (
	brackets = regex.Compile(`\[[^\]]*\]`)
	parens   = regex.Compile(`\([^)]*\)`)
	date     = regex.Compile(`(19|20)[0-9]{2}[.\-][0-9]{1,2}[.\-][0-9]{1,2}`)
	// "Part Two" after the year still tells one film from another.
	part       = regex.Compile(`(?i)^[\s._\-)\]]*((?:part|pt|vol|volume|chapter|часть|chast)[\s._]+(?:[0-9]{1,2}|[ivx]+|one|two|three|four|five))\b`)
	separators = regex.Compile(`[._\-]`)
)

// ReadTitle is the last step: what is left unread is the title.
func (r *ReleaseName) ReadTitle() {
	if r.Info.SkipReason != "" {
		return
	}
	// A name may start with a year or an episode: the title ends at the first mark after some text.
	text := strings.TrimLeft(r.unread, titleEnd+" ._-([")
	title, rest, _ := strings.Cut(text, titleEnd)
	r.unread = title
	if m := regex.Find(part, rest); m != nil && !r.Info.TV {
		r.unread = strings.TrimRight(title, " ._-([") + " " + m.GroupByNumber(1).String()
	}
	for _, noise := range []*regexp2.Regexp{brackets, parens, date} {
		r.unread = regex.Remove(noise, r.unread, -1)
	}
	r.Info.Title = strings.Trim(strings.Join(strings.Fields(regex.Replace(separators, r.unread, " ", -1)), " "), " ([{")
	// A film called "2012", or the show "1923", has nothing left once the year is read.
	if r.Info.Title == "" {
		r.Info.Title, r.Info.Year = r.Info.Year, ""
	}
}
