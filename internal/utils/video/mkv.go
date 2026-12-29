package video

import (
	"errors"
	"io"
	"slices"

	"github.com/Eyevinn/mp4ff/hevc"
	"github.com/at-wat/ebml-go"
)

const (
	videoTrack = 1
	// Block addition types that carry a Dolby Vision configuration: "dvcC" and "dvvC".
	dolbyVision7 = 0x64766343
	dolbyVision8 = 0x64767643
)

type mkvTrack struct {
	TrackType    uint64 `ebml:"TrackType"`
	CodecID      string `ebml:"CodecID"`
	CodecPrivate []byte `ebml:"CodecPrivate"`
	Video        struct {
		PixelWidth  uint64 `ebml:"PixelWidth"`
		PixelHeight uint64 `ebml:"PixelHeight"`
		Colour      struct {
			TransferCharacteristics uint64 `ebml:"TransferCharacteristics"`
		} `ebml:"Colour"`
	} `ebml:"Video"`
	Additions []struct {
		Type uint64 `ebml:"BlockAddIDType"`
	} `ebml:"BlockAdditionMapping"`
}

// readMKV reads the header of a Matroska file up to its tracks and takes the first video one.
func readMKV(file io.ReadSeeker) (track, error) {
	var (
		header struct {
			Segment struct {
				Tracks struct {
					TrackEntry []mkvTrack `ebml:"TrackEntry"`
				} `ebml:"Tracks,stop"` // the video data follows: no need to read it
			} `ebml:"Segment"`
		}
		found track
		n     int
	)

	err := ebml.Unmarshal(file, &header, ebml.WithIgnoreUnknown(true))
	if errors.Is(err, ebml.ErrReadStopped) {
		err = nil
	}
	tracks := header.Segment.Tracks.TrackEntry
	n = slices.IndexFunc(tracks, func(t mkvTrack) bool { return t.TrackType == videoTrack })
	if err == nil && n < 0 {
		err = errNoTrack
	}
	if err == nil {
		found = tracks[n].track()
	}
	return found, err
}

func (t mkvTrack) track() track {
	s := track{
		codec:    map[string]string{"V_MPEG4/ISO/AVC": "H.264", "V_MPEGH/ISO/HEVC": "HEVC", "V_AV1": "AV1", "V_VP9": "VP9"}[t.CodecID],
		width:    int(t.Video.PixelWidth),
		height:   int(t.Video.PixelHeight),
		transfer: int(t.Video.Colour.TransferCharacteristics),
	}

	for _, addition := range t.Additions {
		s.dolby = s.dolby || slices.Contains([]uint64{dolbyVision7, dolbyVision8}, addition.Type)
	}
	if s.codec == "HEVC" && s.lacksTransfer() {
		// A record that cannot be read is empty: the transfer stays unspecified.
		record, _ := hevc.DecodeHEVCDecConfRec(t.CodecPrivate)
		s.transfer = hevcTransfer(record.GetNalusForType(hevc.NALU_SPS))
	}
	return s
}
