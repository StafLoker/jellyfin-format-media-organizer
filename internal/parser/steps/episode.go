package steps

import (
	"github.com/dlclark/regexp2/v2"

	"jfmo/internal/utils/regex"
)

// episodePatterns go in order of trust: "E02", "Episode 2" and a bare number at the end of the name.
// oml-ignore: global-state -- read-only
var episodePatterns = []*regexp2.Regexp{
	// The marker ends the word: the "e7" of "Se7en" is not an episode.
	regex.Compile(`[Ee]([0-9]{1,3})(?:-[Ee]?([0-9]{1,3}))?(?![A-Za-z0-9])`),
	regex.Compile(`(?i)[Ee]pisode[.\s-]*([0-9]{1,3})`),
	regex.Compile(`(?:^|[.\s_-])([0-9]{1,2})(?:\.[^.]+)?$`),
}

func (r *ReleaseName) ReadEpisode() {
	// The last pattern, a bare number, is an episode only in a known season: "District 9" is a film.
	patterns := episodePatterns
	if r.Info.Season == "" {
		patterns = patterns[:len(patterns)-1]
	}
	for n := 0; n < len(patterns) && r.Info.Episode == ""; n++ {
		if m := regex.Find(patterns[n], r.unread); m != nil {
			r.Info.Episode = PadNumber(m.GroupByNumber(1).String())
			// Jellyfin writes a file with several episodes as E01-E02.
			if n == 0 && m.GroupByNumber(2).RuneLength > 0 {
				r.Info.Episode += "-E" + PadNumber(m.GroupByNumber(2).String())
			}
			// A bare number ends the name: there is nothing after it to cut.
			r.unread = regex.Replace(patterns[n], r.unread, titleEnd, 1)
		}
	}
}

func PadNumber(number string) string {
	if len(number) == 1 {
		number = "0" + number
	}
	return number
}
