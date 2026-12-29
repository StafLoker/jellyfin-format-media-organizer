package watcher

import (
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"jfmo/internal/utils/files"
)

// A file is complete once its size stays the same over this many scans.
const stableScans = 2

// What download clients call a file they have not finished.
// oml-ignore: global-state -- read-only
var unfinishedExtensions = []string{".part", ".!qb", ".crdownload", ".aria2"}

type sizeHistory struct {
	bytes     int64
	unchanged int
}

// fileSizes are the sizes the videos of one download had at the last scans.
type fileSizes map[string]sizeHistory

// isComplete scans the download at path. A folder without videos is not complete, its download may
// not have written one yet; nor is one with an unfinished file.
func (s fileSizes) isComplete(path string) bool {
	var (
		videos  int
		growing int
	)

	root, err := filepath.EvalSymlinks(path)
	if err == nil {
		err = filepath.WalkDir(root, func(file string, entry fs.DirEntry, err error) error {
			switch {
			case err != nil || entry.IsDir():
			case slices.Contains(unfinishedExtensions, strings.ToLower(filepath.Ext(file))):
				growing++
			case files.IsVideo(file):
				var isSteady bool
				isSteady, err = s.isSteady(file)
				videos++
				if !isSteady {
					growing++
				}
			}
			return err
		})
	}
	if err != nil {
		slog.Warn("cannot check entry", "path", path, "error", err)
	}
	return err == nil && videos > 0 && growing == 0
}

func (s fileSizes) isSteady(file string) (bool, error) {
	info, err := os.Stat(file)
	if err != nil {
		return false, err
	}
	last, seen := s[file]
	if seen && last.bytes == info.Size() {
		last.unchanged++
	} else {
		last = sizeHistory{bytes: info.Size()}
	}
	s[file] = last
	return last.unchanged >= stableScans, nil
}
