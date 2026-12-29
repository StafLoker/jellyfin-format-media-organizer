package steps

import (
	"strings"

	"jfmo/internal/utils/regex"
)

// oml-ignore: global-state -- read-only
var releaseGroupPattern = regex.Compile(`-([A-Za-z][A-Za-z0-9]+)$`)

// ReadReleaseGroup reads the "-GROUP" that ends a release name.
func (r *ReleaseName) ReadReleaseGroup() {
	r.unread = strings.TrimSpace(r.unread)
	// Without release tags the last word of "Spider-Man" is part of the title.
	isRelease := r.Info.Source != "" || r.Info.Codec != "" || r.Info.HDR != "" || regex.Find(qualityAndTail, r.unread) != nil
	if m := regex.Find(releaseGroupPattern, r.unread); m != nil && isRelease {
		r.Info.ReleaseGroup = m.GroupByNumber(1).String()
		r.unread = regex.Remove(releaseGroupPattern, r.unread, 1)
	}
}
