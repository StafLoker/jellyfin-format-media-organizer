package steps

import "jfmo/internal/utils/regex"

// oml-ignore: global-state -- read-only
var codecPattern = regex.Compile(`(?i)\b(x264|x265|H\.?264|H\.?265|HEVC|AVC|VP9|AV1)\b`)

func (r *ReleaseName) ReadCodec() {
	r.Info.Codec, r.unread = regex.Extract(codecPattern, r.unread)
}
