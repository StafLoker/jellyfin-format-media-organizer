package steps

import (
	"github.com/dlclark/regexp2/v2"

	"jfmo/internal/utils/regex"
)

// oml-ignore: global-state -- read-only
var (
	standardQuality = regex.Compile(`(?i)(480|576|720|1080|1440|2160|4320)[pр]`)
	namedQualities  = []struct {
		pattern *regexp2.Regexp
		quality string
	}{
		{regex.Compile(`1920\s*[xX]\s*1080`), "1080p"},
		{regex.Compile(`1280\s*[xX]\s*720`), "720p"},
		{regex.Compile(`3840\s*[xX]\s*2160`), "2160p"},
		{regex.Compile(`7680\s*[xX]\s*4320`), "4320p"},
		{regex.Compile(`720\s*[xX]\s*480`), "480p"},
		{regex.Compile(`720\s*[xX]\s*576`), "576p"},
		{regex.Compile(`(?i)\bSD\b`), "480p"},
		{regex.Compile(`(?i)\bFHD\b`), "1080p"},
		{regex.Compile(`(?i)\bQHD\b`), "1440p"},
		{regex.Compile(`(?i)\bUHD\b|\b4K\b`), "2160p"},
		{regex.Compile(`(?i)\b8K\b`), "4320p"},
		{regex.Compile(`(?i)\bHD\b`), "720p"},
	}
	customResolution = regex.Compile(`(?i)[0-9]{3,4}x[0-9]{3,4}`)
	// The quality marker and everything after it: audio tags, language codes. "р" is Cyrillic.
	qualityAndTail = regex.Compile(`(?i)\b(480|576|720|1080|1440|2160|4320)[pр]\b.*|\b(SD|HD|FHD|QHD|UHD|4K|8K)\b.*|[0-9]{3,4}\s*[xX]\s*[0-9]{3,4}.*`)
)

// ReadQuality takes "1080p" as written, else names it from a size such as "1920x1080" or a label
// such as "UHD", and drops it with everything after it.
func (r *ReleaseName) ReadQuality() {
	if m := regex.Find(standardQuality, r.unread); m != nil {
		r.Info.Quality = "[" + m.GroupByNumber(1).String() + "p]"
	}
	for n := 0; n < len(namedQualities) && r.Info.Quality == ""; n++ {
		if regex.Find(namedQualities[n].pattern, r.unread) != nil {
			r.Info.Quality = "[" + namedQualities[n].quality + "]"
		}
	}
	if r.Info.Quality == "" && regex.Find(customResolution, r.unread) != nil {
		r.Info.Quality = "[custom]"
	}
	if r.Info.Quality != "" {
		r.unread = regex.Remove(qualityAndTail, r.unread, -1)
	}
}
