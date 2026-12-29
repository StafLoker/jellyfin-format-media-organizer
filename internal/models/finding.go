package models

import (
	"cmp"
	"slices"
)

// Source is where a piece of information comes from.
type Source int

const (
	FromVideoFile Source = iota + 1
	FromFolderName
	FromFileName
	FromTMDB
	// A name already written in a library was chosen before.
	FromLibraryName
)

// Which source is believed when two say different things, most trusted first. A name already in a
// library always comes first. Quality and codec follow pictureOrder: the video knows them better
// than the name of a download. Everything else follows namesOrder, HDR too: the readers cannot
// tell HDR10+, nor two formats at once.
// oml-ignore: global-state -- read-only
var (
	namesOrder   = []Source{FromLibraryName, FromTMDB, FromFileName, FromFolderName, FromVideoFile}
	pictureOrder = []Source{FromLibraryName, FromVideoFile, FromTMDB, FromFileName, FromFolderName}
)

// Finding is what one source says about a video. An empty field says nothing.
type Finding struct {
	Source Source
	Info   VideoInfo
}

// findings are what the sources say about one video.
type findings []Finding

// Merge joins what every source says.
func Merge(said ...Finding) VideoInfo {
	var (
		merged  = findings(said).believed(namesOrder)
		picture = findings(said).believed(pictureOrder)
	)

	merged.Quality, merged.Codec = picture.Quality, picture.Codec
	return merged
}

// believed takes each field from the first source of order that fills it.
func (f findings) believed(order []Source) VideoInfo {
	var (
		info    VideoInfo
		byTrust = slices.Clone(f)
	)

	slices.SortStableFunc(byTrust, func(a, b Finding) int {
		return cmp.Compare(slices.Index(order, a.Source), slices.Index(order, b.Source))
	})
	for _, finding := range byTrust {
		info = info.filledWith(finding.Info)
	}
	return info
}
