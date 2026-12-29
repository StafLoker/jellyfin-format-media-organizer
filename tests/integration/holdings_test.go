package integration_test

import (
	"context"
	"os"
	"testing"

	"jfmo/internal/library"
)

func TestOrganizer_Organize_SkipsAMovieTheLibraryHas(t *testing.T) {
	folder := "movies/Moneyball (2011) [tmdbid-60308]/"
	assertSkips(t, folder+"Moneyball (2011) [tmdbid-60308] - [Bluray-1080p].mkv", "Moneyball.2011.1080p.mkv")
}

func TestOrganizer_Organize_SkipsAnEpisodeTheShowHas(t *testing.T) {
	assertSkips(t, "tv/Silo (2023)/Season 01/Silo - S01E01 - Freedom Day [WEBDL-1080p].mkv", "Silo.S01E01.1080p.mkv")
}

func TestOrganizer_Organize_JoinsAShowAnotherToolNamed(t *testing.T) {
	season := "tv/The Mentalist (2008) [tvdbid-82459]/Season 1/"
	assertJoins(t, season+"The Mentalist - S01E01 - Pilot [WEBDL-1080p].mkv", "The.Mentalist.S01E02.1080p.mkv", season+"The Mentalist S01E02 - [1080p].mkv")
}

func TestOrganizer_Organize_NamesAnotherVersionAfterTheMovieFolder(t *testing.T) {
	folder := "movies/Heat (1995) [tmdbid-949]/"
	assertJoins(t, folder+"Heat (1995) [tmdbid-949] - [Bluray-1080p].mkv", "Heat.1995.2160p.mkv", folder+"Heat (1995) [tmdbid-949] - [2160p].mkv")
}

func TestLibrary_Rename_MovesALooseMovieIntoItsFolder(t *testing.T) {
	o, root := newOrganizer(t)
	o.Config.Naming.Movie.Folder = "{title} ({year})"
	write(t, root+"/movies/Heat (1995) - [1080p].mkv", "movie")
	write(t, root+"/movies/Heat (1995) - [1080p].es.srt", "subtitle")

	if changes, err := library.New(o.Config, o.Identifier, false).Rename(context.Background()); err != nil || len(changes) != 2 {
		t.Fatalf("Rename() = %+v, %v", changes, err)
	}
	for _, path := range []string{"Heat (1995) - [1080p].mkv", "Heat (1995) - [1080p].es.srt"} {
		if _, err := os.Stat(root + "/movies/Heat (1995)/" + path); err != nil {
			t.Error(err)
		}
	}
}

// assertJoins organizes download into libraries that hold held, and expects the new video at want.
func assertJoins(t *testing.T, held, download, want string) {
	t.Helper()
	o, root := newOrganizer(t)
	write(t, root+"/"+held, "old")
	write(t, root+"/downloads/"+download, "new")

	got := organize(o, root+"/downloads/"+download)[0]
	if _, err := os.Stat(root + "/" + want); err != nil {
		t.Fatalf("%v: %+v", err, got)
	}
}

// assertSkips organizes download into libraries that hold held, and expects it to be left out.
func assertSkips(t *testing.T, held, download string) {
	t.Helper()
	o, root := newOrganizer(t)
	write(t, root+"/"+held, "old")
	write(t, root+"/downloads/"+download, "new")

	got := organize(o, root+"/downloads/"+download)[0]
	if got.Err != nil || len(got.Videos) != 1 || got.Videos[0].SkipReason == "" {
		t.Errorf("Organize() = %+v", got)
	}
}
