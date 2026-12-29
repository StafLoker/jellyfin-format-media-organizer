package downloads

import (
	"fmt"
	"os"

	"jfmo/internal/batch"
	"jfmo/internal/utils/files"
)

// Download is one entry of the downloads, a video file or a folder, and what became of its videos.
type Download struct {
	Path   string
	Videos []Video
	// Why its videos could not all be found, or were not all organized.
	Err error
}

// findVideos returns the file itself, or the videos inside the folder.
func (d Download) findVideos() (videos []string, err error) {
	stat, err := os.Stat(d.Path)
	switch {
	case err != nil:
	case !stat.IsDir():
		videos = []string{d.Path}
	default:
		if videos, err = files.FindVideos(d.Path); err != nil {
			err = fmt.Errorf("walk %s: %w", d.Path, err)
		}
	}
	return videos, err
}

// Video is one video of a download. With no SkipReason its Change says whether it was linked.
type Video struct {
	batch.Change
	TV bool
	// Why the video was left alone.
	SkipReason string
}
