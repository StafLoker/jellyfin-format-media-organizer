package library

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"jfmo/internal/utils/files"
)

// videoPath is a video of a library, seen with the files that go with it.
type videoPath string

// sidecarSuffixes lists what each file of the video adds to its stem: ".en.srt", "-thumb.jpg".
func (v videoPath) sidecarSuffixes() ([]string, error) {
	var (
		stem     = files.TrimExtension(filepath.Base(string(v)))
		suffixes []string
	)

	siblings, err := os.ReadDir(filepath.Dir(string(v)))
	longer := v.longerStems(siblings)
	for _, sibling := range siblings {
		suffix, shared := strings.CutPrefix(sibling.Name(), stem)
		owned := slices.ContainsFunc(longer, func(other string) bool { return strings.HasPrefix(sibling.Name(), other) })
		if shared && !owned && !files.IsVideo(sibling.Name()) && isSidecar(suffix) {
			suffixes = append(suffixes, suffix)
		}
	}
	return suffixes, err
}

// isSidecar says whether what follows the stem of a video is something of that video: ".en.srt",
// ".nfo" or one of the images Jellyfin names after it.
func isSidecar(suffix string) bool {
	kinds := []string{".", "-thumb.", "-poster.", "-fanart.", "-backdrop.", "-banner.", "-logo."}

	return slices.ContainsFunc(kinds, func(kind string) bool { return strings.HasPrefix(suffix, kind) })
}

// longerStems lists the videos whose names start with that of v: they own the files that match them.
func (v videoPath) longerStems(siblings []os.DirEntry) []string {
	var (
		stem   = files.TrimExtension(filepath.Base(string(v)))
		longer []string
	)

	for _, sibling := range siblings {
		other := files.TrimExtension(sibling.Name())
		if files.IsVideo(sibling.Name()) && other != stem && strings.HasPrefix(other, stem+".") {
			longer = append(longer, other+".")
		}
	}
	return longer
}
