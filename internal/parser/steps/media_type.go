package steps

import "jfmo/internal/utils/regex"

// oml-ignore: global-state -- read-only
var (
	ambiguousEpisode  = regex.Compile(`(?i)[Ee]pisode[. ]([0-9]{1,2})`)
	ambiguousNumber   = regex.Compile(`(?<![0-9])([0-9]{1})([0-9]{2})(?![0-9])`)
	resolutionOrCodec = regex.Compile(`(?i)\b([0-9]{3,4}[pрi]|[xh]\.?26[45])\b`)
	ambiguousDate     = regex.Compile(`(19|20)[0-9]{2}[.-][0-9]{2}[.-][0-9]{2}`)
	movieWithQuality  = regex.Compile(`(?i)(19|20)[0-9]{2}.*\b(480|576|720|1080|2160)[pр]\b`)
)

// DetectMediaType tells an episode from a movie, or why the name cannot be told apart.
func (r *ReleaseName) DetectMediaType() {
	hasEpisodeMarker := regex.Find(seasonEpisode, r.original) != nil || regex.Find(seasonCross, r.original) != nil
	if !hasEpisodeMarker {
		r.Info.SkipReason = r.ambiguity()
	}
	r.Info.TV = r.Info.SkipReason == "" && (r.Info.Season != "" || r.Info.Episode != "" || hasEpisodeMarker)
}

// ambiguity is why the name cannot be told apart, empty when it can.
func (r *ReleaseName) ambiguity() string {
	var (
		name   = r.original
		reason string
	)

	// The "720" of "1280x720" and the "264" of "x264" are not episode numbers.
	numbers := regex.Remove(resolutionOrCodec, regex.Remove(customResolution, name, -1), -1)
	switch {
	case regex.Find(ambiguousEpisode, name) != nil:
		reason = "Episode X format"
	case regex.Find(ambiguousNumber, numbers) != nil && regex.Find(movieWithQuality, name) == nil:
		reason = "Combined season/episode (NNN)"
	case regex.Find(ambiguousDate, name) != nil:
		reason = "Date-based format"
	}
	if reason != "" {
		reason = "ambiguous pattern: " + reason
	}
	return reason
}
