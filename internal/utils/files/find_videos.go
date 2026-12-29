package files

import (
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// oml-ignore: global-state -- read-only
var (
	sample = regexp.MustCompile(`(?i)^sample([-._ ]|$)|-sample$|(\d{3,4}p|x26[45]).*[._ -]sample$|-trailer$`)
	// Folders Jellyfin reads as extras of their parent: their files keep their names.
	extraFolders = []string{"extras", "trailers", "featurettes", "behind the scenes", "deleted scenes", "interviews", "scenes", "sample", "samples", "shorts", "theme-music", "backdrops"}
)

// ListDownloads returns the folders and video files directly inside dir.
func ListDownloads(dir string) ([]string, error) {
	var paths []string

	entries, err := os.ReadDir(dir)
	for _, entry := range entries {
		path := filepath.Join(dir, entry.Name())
		// Stat follows symlinks, unlike the directory entry.
		info, statErr := os.Stat(path)
		if statErr == nil && (info.IsDir() || info.Mode().IsRegular() && IsVideo(path)) {
			paths = append(paths, path)
		}
	}
	return paths, err
}

// FindVideos returns every video under root, without samples, trailers and extras.
func FindVideos(root string) ([]string, error) {
	var paths []string

	// The separator makes the walk follow a root that is a symlink.
	err := filepath.WalkDir(root+string(filepath.Separator), func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !IsVideo(path) {
			return err
		}
		within, err := filepath.Rel(root, path)
		switch {
		case err != nil:
		case isExtra(within):
			slog.Info("skipped", "path", path, "reason", "sample, trailer or extra")
		default:
			paths = append(paths, path)
		}
		return err
	})
	return paths, err
}

func isExtra(within string) bool {
	folders := strings.Split(strings.ToLower(filepath.ToSlash(filepath.Dir(within))), "/")
	name := filepath.Base(within)
	return sample.MatchString(TrimExtension(name)) ||
		slices.ContainsFunc(folders, func(folder string) bool { return slices.Contains(extraFolders, folder) })
}
