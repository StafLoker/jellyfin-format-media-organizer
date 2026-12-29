// Package video reads the video track of MKV and MP4 files.
package video

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/Eyevinn/mp4ff/hevc"
)

// Transfer characteristics of ITU-T H.273 that mean HDR.
const (
	transferUnspecified = 2
	transferPQ          = 16
	transferHLG         = 18
)

var (
	ErrUnsupported = errors.New("only MKV and MP4 files are read")
	ErrNoStream    = errors.New("no readable video stream")

	errNoMovie = errors.New("no movie header")
	errNoTrack = errors.New("no video track")
)

// Properties are what a file says about its picture. An empty field is unknown.
type Properties struct {
	Quality string
	Codec   string
	HDR     string
}

type track struct {
	codec    string
	width    int
	height   int
	transfer int
	dolby    bool
}

// Read says what the video track of a file is, from its headers only: the video data is not read.
func Read(path string) (properties Properties, err error) {
	var (
		read func(io.ReadSeeker) (track, error)
		t    track
	)

	switch strings.ToLower(filepath.Ext(path)) {
	case ".mkv":
		read = readMKV
	case ".mp4", ".m4v", ".mov":
		read = readMP4
	default:
		return properties, ErrUnsupported
	}
	f, err := os.Open(path)
	if err != nil {
		return properties, err
	}
	// Closing a file only read has nothing to report.
	defer func() { _ = f.Close() }()
	// The file is whatever was downloaded: a broken one must not stop the daemon.
	defer func() {
		if broken := recover(); broken != nil {
			err = fmt.Errorf("%w: %v", ErrNoStream, broken)
		}
	}()

	if t, err = read(f); err != nil {
		return properties, fmt.Errorf("%w: %w", ErrNoStream, err)
	}
	return t.properties(), nil
}

func hevcTransfer(sps [][]byte) int {
	transfer := transferUnspecified

	for _, unit := range sps {
		if parsed, err := hevc.ParseSPSNALUnit(unit); err == nil && parsed.VUI != nil {
			transfer = int(parsed.VUI.TransferCharacteristics)
		}
	}
	return transfer
}

// lacksTransfer says whether the container leaves the transfer to the video stream.
func (t track) lacksTransfer() bool {
	return t.transfer == 0 || t.transfer == transferUnspecified
}

func (t track) properties() Properties {
	properties := Properties{Quality: t.quality(), Codec: t.codec}

	switch {
	case t.dolby:
		properties.HDR = "DV"
	case t.transfer == transferPQ:
		properties.HDR = "HDR10"
	case t.transfer == transferHLG:
		properties.HDR = "HLG"
	}
	return properties
}

// quality goes by the width first: cinema formats cut the height of a 1080p picture to about 800.
func (t track) quality() string {
	var quality string

	switch {
	case t.width >= 7000:
		quality = "[4320p]"
	case t.width >= 3200:
		quality = "[2160p]"
	case t.width >= 1800 || t.height >= 1000:
		quality = "[1080p]"
	case t.width >= 1200 || t.height >= 700:
		quality = "[720p]"
	case t.height >= 560:
		quality = "[576p]"
	case t.height > 0:
		quality = "[480p]"
	}
	return quality
}
