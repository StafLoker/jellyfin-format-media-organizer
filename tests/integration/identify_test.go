package integration_test

import (
	"context"
	"os"
	"testing"

	"jfmo/internal/models"
)

func TestIdentifier_Download_TheFileWinsOnQualityAndCodec(t *testing.T) {
	got := identifyCopy(t, "h264.mkv", "Movie.2010.720p.x265.mkv")
	if got.Quality != "[1080p]" || got.Codec != "H.264" {
		t.Errorf("Download() = %+v", got)
	}
}

// identifyCopy identifies a copy of a video of testdata under another name.
func identifyCopy(t *testing.T, source, name string) models.VideoInfo {
	t.Helper()
	o, root := newOrganizer(t)
	data, err := os.ReadFile("../unit/utils/video/testdata/" + source)
	if err != nil {
		t.Fatal(err)
	}
	path := root + "/downloads/" + name
	write(t, path, string(data))
	return o.Identifier.Download(context.Background(), path, path)
}
