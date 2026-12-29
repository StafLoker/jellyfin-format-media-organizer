// Package files finds, names and links video files.
package files

import (
	"path/filepath"
	"slices"
	"strings"
)

// oml-ignore: global-state -- read-only
var videoExtensions = []string{".mkv", ".mp4", ".avi", ".mov", ".wmv", ".flv", ".m4v", ".ts", ".m2ts"}

// oml-ignore: one-line-function -- called from several packages
func IsVideo(name string) bool {
	return slices.Contains(videoExtensions, strings.ToLower(filepath.Ext(name)))
}

// oml-ignore: one-line-function -- called from several packages
func TrimExtension(name string) string {
	return strings.TrimSuffix(name, filepath.Ext(name))
}
