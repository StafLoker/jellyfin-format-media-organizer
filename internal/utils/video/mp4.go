package video

import (
	"io"

	"github.com/Eyevinn/mp4ff/hevc"
	"github.com/Eyevinn/mp4ff/mp4"
)

// readMP4 reads the description of the first video track from the movie box of an MP4 file.
func readMP4(file io.ReadSeeker) (track, error) {
	var (
		entry *mp4.VisualSampleEntryBox
		found track
		n     int
	)

	parsed, err := mp4.DecodeFile(file, mp4.WithDecodeMode(mp4.DecModeLazyMdat))
	if err != nil {
		return found, err
	}
	if parsed.Moov == nil {
		return found, errNoMovie
	}
	for traks := parsed.Moov.Traks; n < len(traks) && entry == nil; n++ {
		for _, child := range traks[n].Mdia.Minf.Stbl.Stsd.Children {
			if video, ok := child.(*mp4.VisualSampleEntryBox); ok {
				entry = video
			}
		}
	}
	if entry == nil {
		return found, errNoTrack
	}
	return sampleTrack(entry), nil
}

func sampleTrack(entry *mp4.VisualSampleEntryBox) track {
	s := track{
		codec:  map[string]string{"avc1": "H.264", "avc3": "H.264", "hvc1": "HEVC", "hev1": "HEVC", "dvh1": "HEVC", "dvhe": "HEVC", "av01": "AV1", "vp09": "VP9"}[entry.Type()],
		width:  int(entry.Width),
		height: int(entry.Height),
		dolby:  entry.DoViConfig != nil,
	}

	for _, child := range entry.Children {
		if colour, ok := child.(*mp4.ColrBox); ok {
			s.transfer = int(colour.TransferCharacteristics)
		}
	}
	if entry.HvcC != nil && s.lacksTransfer() {
		s.transfer = hevcTransfer(entry.HvcC.GetNalusForType(hevc.NALU_SPS))
	}
	return s
}
