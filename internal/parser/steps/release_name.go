// Package steps holds the steps that read a release name, one per file.
package steps

import (
	"path/filepath"
	"strings"

	"jfmo/internal/models"
)

// titleEnd marks in unread where a year or an episode was: what follows is not the title.
const titleEnd = "\x00"

// ReleaseName is a name being read: every step takes its field into Info and removes it from
// unread.
type ReleaseName struct {
	Info     models.VideoInfo
	original string
	unread   string
}

func NewReleaseName(path, season string) *ReleaseName {
	// An underscore is a word character for \b: as a separator it must be a dot.
	original := strings.ReplaceAll(filepath.Base(path), "_", ".")
	return &ReleaseName{Info: models.VideoInfo{Season: season}, original: original, unread: original}
}
