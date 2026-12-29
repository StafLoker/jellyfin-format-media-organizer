package parser_test

import (
	"testing"

	"jfmo/internal/models"
	"jfmo/internal/parser"
)

func TestParseName_Episode_WithReleaseTags(t *testing.T) {
	assertParse(t, "The.Office.S03E07.720p.BluRay.mkv", models.VideoInfo{Title: "The Office", Season: "03", Episode: "07", Quality: "[720p]", Source: "BluRay", Extension: ".mkv", TV: true})
}

func TestParseName_Movie_WithReleaseGroup(t *testing.T) {
	assertParse(t, "White.Bird.2023.2160p.WEB-DL.DV-TheEqualizer.mp4", models.VideoInfo{Title: "White Bird", Year: "2023", Quality: "[2160p]", Source: "WEB-DL", HDR: "DV", ReleaseGroup: "TheEqualizer", Extension: ".mp4"})
}

func TestParseName_Movie_YearInTheTitle(t *testing.T) {
	assertParse(t, "Blade.Runner.2049.2017.mkv", models.VideoInfo{Title: "Blade Runner 2049", Year: "2017", Extension: ".mkv"})
}

func TestParseName_Movie_TitleIsAYear(t *testing.T) {
	assertParse(t, "2012.mkv", models.VideoInfo{Title: "2012", Extension: ".mkv"})
}

func TestParseName_Episode_ShowNamedAsAYear(t *testing.T) {
	assertParse(t, "1923.S01E01.mkv", models.VideoInfo{Title: "1923", Season: "01", Episode: "01", Extension: ".mkv", TV: true})
}

func TestParseName_Movie_Resolution1920x1080(t *testing.T) {
	assertParse(t, "Heat.1995.1920x1080.mkv", models.VideoInfo{Title: "Heat", Year: "1995", Quality: "[1080p]", Extension: ".mkv"})
}

func TestParseName_Movie_CodecIsNotAnEpisode(t *testing.T) {
	assertParse(t, "Movie.2005.DVDRip.x264-GRP.mkv", models.VideoInfo{Title: "Movie", Year: "2005", Source: "DVDRip", Codec: "x264", ReleaseGroup: "GRP", Extension: ".mkv"})
}

func TestParseName_Movie_HyphenIsNotAReleaseGroup(t *testing.T) {
	assertParse(t, "Spider-Man.mkv", models.VideoInfo{Title: "Spider Man", Extension: ".mkv"})
}

func TestParseName_Movie_PartAfterTheYear(t *testing.T) {
	assertParse(t, "Dune.2021.Part.Two.1080p.mkv", models.VideoInfo{Title: "Dune Part Two", Year: "2021", Quality: "[1080p]", Extension: ".mkv"})
}

func TestParseName_Season_Folder(t *testing.T) {
	assertParse(t, "Breaking.Bad.S02", models.VideoInfo{Title: "Breaking Bad", Season: "02", TV: true})
}

func TestParseName_Episode_TwoMarkers(t *testing.T) {
	assertParse(t, "Show.S01E01E02.mkv", models.VideoInfo{Title: "Show", Season: "01", Episode: "01-E02", Extension: ".mkv", TV: true})
}

func TestParseName_Ambiguous_CombinedNumber(t *testing.T) {
	assertSkipped(t, "Show.308.mkv")
}

func assertParse(t *testing.T, name string, want models.VideoInfo) {
	t.Helper()
	if got := parser.ParseName("/downloads/"+name, ""); got != want {
		t.Errorf("ParseName(%q) = %+v, want %+v", name, got, want)
	}
}

func assertSkipped(t *testing.T, name string) {
	t.Helper()
	if parser.ParseName(name, "").SkipReason == "" {
		t.Errorf("ParseName(%q) was not skipped", name)
	}
}
