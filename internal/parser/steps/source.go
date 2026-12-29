package steps

import "jfmo/internal/utils/regex"

// oml-ignore: global-state -- read-only
var sourcePattern = regex.Compile(`(?i)\b(WEB-DL|WEBDL|WEB-?Rip|WEBRip|BluRay|BDRip|BRRip|DVDRip|HDTV|PDTV|SDTV|CAM|TS|TC|SCR|R5|DVDScr)\b`)

func (r *ReleaseName) ReadSource() {
	r.Info.Source, r.unread = regex.Extract(sourcePattern, r.unread)
}
