package video_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"jfmo/internal/utils/video"
)

// The files of testdata are one black frame each, made with ffmpeg.

func TestRead_MatroskaH264(t *testing.T) {
	assertVideo(t, "h264.mkv", video.Properties{Quality: "[1080p]", Codec: "H.264"})
}

func TestRead_MP4HDR10(t *testing.T) {
	assertVideo(t, "hdr10.mp4", video.Properties{Quality: "[2160p]", Codec: "HEVC", HDR: "HDR10"})
}

func TestRead_OtherContainer(t *testing.T) {
	if _, err := video.Read("video.avi"); !errors.Is(err, video.ErrUnsupported) {
		t.Errorf("Read() error = %v", err)
	}
}

func TestRead_BrokenMatroska(t *testing.T) {
	assertNoStream(t, "broken.mkv")
}

func TestRead_BrokenMP4(t *testing.T) {
	assertNoStream(t, "broken.mp4")
}

func assertVideo(t *testing.T, name string, want video.Properties) {
	t.Helper()
	if got, err := video.Read(filepath.Join("testdata", name)); err != nil || got != want {
		t.Errorf("Read(%s) = %+v, %v, want %+v", name, got, err, want)
	}
}

func assertNoStream(t *testing.T, name string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte("not a video at all"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := video.Read(path); !errors.Is(err, video.ErrNoStream) {
		t.Errorf("Read(%s) error = %v", name, err)
	}
}
