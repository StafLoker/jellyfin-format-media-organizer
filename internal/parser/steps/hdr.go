package steps

import "jfmo/internal/utils/regex"

// oml-ignore: global-state -- read-only
var hdrPattern = regex.Compile(`(?i)\b(HDR10\+|(?:Dolby[.\s]?Vision|DoVi|HDR10Plus|HDR10|HDR|DV|SDR)\b)`)

func (r *ReleaseName) ReadHDR() {
	r.Info.HDR, r.unread = regex.Extract(hdrPattern, r.unread)
}
