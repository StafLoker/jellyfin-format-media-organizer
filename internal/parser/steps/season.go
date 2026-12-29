package steps

import (
	"github.com/dlclark/regexp2/v2"

	"jfmo/internal/utils/regex"
)

// oml-ignore: global-state -- read-only
var (
	seasonRange   = regex.Compile(`[Ss]([0-9]{1,2})[Ee]([0-9]{1,3})(?:-[Ee]?|[Ee])([0-9]{1,3})(?![0-9])`)
	seasonEpisode = regex.Compile(`[Ss]([0-9]{1,2})\.?[Ee]([0-9]{1,3})`)
	seasonCross   = regex.Compile(`(?<![0-9])([0-9]{1,2})[xX]([0-9]{1,2})(?![0-9])`)
	seasonOnly    = regex.Compile(`\b[Ss]([0-9]{1,2})\b`)
)

// ReadSeason reads the season from "S01E02", "1x02" or a lone "S01". It keeps the episode marker,
// as "E02", for ReadEpisode.
func (r *ReleaseName) ReadSeason() {
	var (
		pattern *regexp2.Regexp
		match   *regexp2.Match
	)

	patterns := []*regexp2.Regexp{seasonRange, seasonEpisode, seasonCross}
	for n := 0; n < len(patterns) && match == nil; n++ {
		pattern = patterns[n]
		match = regex.Find(pattern, r.unread)
	}

	switch {
	case match != nil:
		marker := "E" + match.GroupByNumber(2).String()
		if pattern == seasonRange {
			marker += "-E" + match.GroupByNumber(3).String()
		}
		r.Info.Season = PadNumber(match.GroupByNumber(1).String())
		r.unread = regex.Replace(pattern, r.unread, marker, 1)
	case r.Info.Season == "":
		if m := regex.Find(seasonOnly, r.unread); m != nil {
			r.Info.Season = PadNumber(m.GroupByNumber(1).String())
			r.unread = regex.Remove(seasonOnly, r.unread, -1)
		}
	}
}
