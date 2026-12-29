package integration_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"jfmo/internal/config"
	"jfmo/internal/downloads"
	"jfmo/internal/identify"
	"jfmo/internal/metadata"
	"jfmo/internal/transliteration"
	"jfmo/internal/utils/files"
)

func TestOrganizer_Organize_LinksSeasonDirectory(t *testing.T) {
	o, root := newOrganizer(t)
	write(t, root+"/downloads/Breaking.Bad/S02/Breaking.Bad.E05.1080p.mkv", "video")

	got := organize(o, root+"/downloads/Breaking.Bad")[0]
	if got.Err != nil || len(got.Videos) != 1 || got.Videos[0].Err != nil {
		t.Fatalf("Organize() = %+v", got)
	}
	if _, err := os.Stat(root + "/tv/Breaking Bad/Season 02/Breaking Bad S02E05 - [1080p].mkv"); err != nil {
		t.Fatal(err)
	}
}

func TestOrganizer_Organize_MovieFolder(t *testing.T) {
	o, root := newOrganizer(t)
	write(t, root+"/downloads/Inception.2010.1080p/inception.mkv", "video")
	write(t, root+"/downloads/Inception.2010.1080p/sample.mkv", "sample")

	got := organize(o, root+"/downloads/Inception.2010.1080p")[0]
	if got.Err != nil || len(got.Videos) != 1 || got.Videos[0].TV || got.Videos[0].Err != nil {
		t.Fatalf("Organize() = %+v", got)
	}
	if _, err := os.Stat(root + "/movies/inception (2010) - [1080p].mkv"); err != nil {
		t.Fatal(err)
	}
}

func TestOrganizer_Organize_ReplacesOtherFile(t *testing.T) {
	o, root := newOrganizer(t)
	dest := root + "/movies/Inception (2010).mkv"
	write(t, root+"/downloads/Inception.2010.mkv", "new")
	write(t, dest, "old")

	got := organize(o, root+"/downloads/Inception.2010.mkv")[0]
	if got.Err != nil || len(got.Videos) != 1 || got.Videos[0].Err != nil {
		t.Fatalf("Organize() = %+v", got)
	}
	if got, err := os.ReadFile(dest); err != nil || string(got) != "new" {
		t.Fatalf("dest = %q, %v", got, err)
	}
}

func TestOrganizer_Organize_ReportsWhyAFileIsSkipped(t *testing.T) {
	o, root := newOrganizer(t)
	write(t, root+"/downloads/Show.308.mkv", "video")

	got := organize(o, root+"/downloads/Show.308.mkv")[0]
	if got.Err != nil || len(got.Videos) != 1 || got.Videos[0].SkipReason == "" || got.Videos[0].Err != nil {
		t.Errorf("Organize() = %+v", got)
	}
}

func TestOrganizer_Organize_EpisodeWithoutNumberIsRefused(t *testing.T) {
	assertRefused(t, "Show.S01.Special.mkv", downloads.ErrNoEpisode)
}

func TestOrganizer_Organize_NameWithoutTitleIsRefused(t *testing.T) {
	assertRefused(t, "S01E01.mkv", downloads.ErrNoTitle)
}

func TestOrganizer_Organize_ADryRunSeesATakenNameAndLinksNothing(t *testing.T) {
	o, root := newOrganizer(t)
	o.DryRun = true
	write(t, root+"/downloads/Inception.2010.mkv", "first")
	write(t, root+"/downloads/other/Inception.2010.mkv", "second")

	got := organize(o, root+"/downloads/Inception.2010.mkv", root+"/downloads/other")
	if got[0].Videos[0].Err != nil || !errors.Is(got[1].Videos[0].Err, files.ErrTaken) {
		t.Fatalf("Organize() = %+v", got)
	}
	if movies, err := os.ReadDir(root + "/movies"); err != nil || len(movies) != 0 {
		t.Fatalf("movies = %v, %v", movies, err)
	}
}

func TestOrganizer_Organize_CancelledLinksNothing(t *testing.T) {
	o, root := newOrganizer(t)
	write(t, root+"/downloads/Inception.2010/Inception.2010.mkv", "movie")
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()

	o.Organize(cancelled, []string{root + "/downloads/Inception.2010"}, func(got downloads.Download) {
		if !errors.Is(got.Err, context.Canceled) {
			t.Errorf("Organize() = %+v", got)
		}
	})
}

func assertRefused(t *testing.T, file string, want error) {
	t.Helper()
	o, root := newOrganizer(t)
	write(t, root+"/downloads/"+file, "video")

	got := organize(o, root+"/downloads/"+file)[0]
	if got.Err != nil || len(got.Videos) != 1 || !errors.Is(got.Videos[0].Err, want) {
		t.Errorf("Organize() = %+v", got)
	}
}

func newOrganizer(t *testing.T) (*downloads.Organizer, string) {
	t.Helper()
	var (
		root = t.TempDir()
		path = filepath.Join(root, "config.yaml")
		// Movies lie flat, so that the tests about names read them in one place.
		yaml = "naming:\n  movie:\n    folder: \"\"\ndirectories:\n  downloads:\n    path: " + root + "/downloads\n  media:\n    movies: " + root + "/movies\n    tv: " + root + "/tv\n"
	)

	for _, dir := range []string{"downloads", "movies", "tv"} {
		if err := os.Mkdir(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write(t, path, yaml)
	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return downloads.New(cfg, &identify.Identifier{TMDB: metadata.NewTMDB("", cfg.TMDB.MinConfidence, &transliteration.Models{})}, false), root
}

// organize links the downloads at paths as one batch.
func organize(o *downloads.Organizer, paths ...string) []downloads.Download {
	var got []downloads.Download

	o.Organize(context.Background(), paths, func(d downloads.Download) { got = append(got, d) })
	return got
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
