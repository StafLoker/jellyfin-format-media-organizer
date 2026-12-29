package models_test

import (
	"testing"

	"jfmo/internal/models"
)

func TestMerge_TheMostTrustedSourceWins(t *testing.T) {
	got := models.Merge(
		models.Finding{Source: models.FromTMDB, Info: models.VideoInfo{Year: "2010", TMDBID: "27205"}},
		models.Finding{Source: models.FromFileName, Info: models.VideoInfo{Title: "Inception", Year: "2009", TV: true}},
		models.Finding{Source: models.FromVideoFile, Info: models.VideoInfo{Quality: "[1080p]"}},
		models.Finding{Source: models.FromFolderName, Info: models.VideoInfo{Title: "ignored", Quality: "[720p]"}},
	)

	want := models.VideoInfo{Title: "Inception", Year: "2010", TMDBID: "27205", Quality: "[1080p]", TV: true}
	if got != want {
		t.Errorf("Merge() = %+v, want %+v", got, want)
	}
}

func TestMerge_ALibraryNameKeepsItsQualityAndCodec(t *testing.T) {
	name := models.VideoInfo{Quality: "[720p]", Codec: "x265"}
	assertMerged(t, name, models.VideoInfo{Quality: "[1080p]", Codec: "H.264"}, name)
}

func TestMerge_TheFileKnowsQualityAndCodecBetterThanADownload(t *testing.T) {
	file := models.VideoInfo{Quality: "[1080p]", Codec: "H.264"}

	got := models.Merge(
		models.Finding{Source: models.FromFileName, Info: models.VideoInfo{Quality: "[720p]", Codec: "x265"}},
		models.Finding{Source: models.FromVideoFile, Info: file},
	)
	if got != file {
		t.Errorf("Merge() = %+v, want %+v", got, file)
	}
}

// assertMerged joins what a library name and the video say.
func assertMerged(t *testing.T, name, file, want models.VideoInfo) {
	t.Helper()
	got := models.Merge(models.Finding{Source: models.FromVideoFile, Info: file}, models.Finding{Source: models.FromLibraryName, Info: name})
	if got != want {
		t.Errorf("Merge() = %+v, want %+v", got, want)
	}
}
