package models_test

import (
	"strings"
	"testing"

	"jfmo/internal/models"
)

func TestVideoInfo_BuildName_EveryTokenFilled(t *testing.T) {
	assertName(t, models.VideoInfo{Title: "Inception", Year: "2010", TMDBID: "27205", Quality: "[1080p]"},
		"{title} ({year}) [tmdbid-{tmdb_id}] - {quality}", "Inception (2010) [tmdbid-27205] - [1080p]")
}

func TestVideoInfo_BuildName_EmptyBrackets(t *testing.T) {
	assertName(t, models.VideoInfo{Title: "Inception"}, "{title} ({year}) [tmdbid-{tmdb_id}] - {quality}", "Inception")
}

// A title comes from TMDB or a file name: it must not add a folder to the path.
func TestVideoInfo_BuildName_ATitleCannotLeaveItsFolder(t *testing.T) {
	info := models.VideoInfo{Title: `../Face/Off\\`, Year: "1997"}
	if got := info.BuildName("{title} ({year})"); strings.ContainsAny(got, `/\\`) {
		t.Errorf("BuildName() = %q", got)
	}
}

func assertName(t *testing.T, info models.VideoInfo, pattern, want string) {
	t.Helper()
	if got := info.BuildName(pattern); got != want {
		t.Errorf("BuildName(%q) = %q, want %q", pattern, got, want)
	}
}
