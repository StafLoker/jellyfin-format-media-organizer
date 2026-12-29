package integration_test

import (
	"context"
	"errors"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"

	"jfmo/internal/batch"
	"jfmo/internal/library"
	"jfmo/internal/utils/files"
)

const nobody = `{"results":[{"id":31011,"title":"Mr. Nobody","release_date":"2009-09-11"}]}`

func TestLibrary_Rename_RenamesOldNamesOnce(t *testing.T) {
	o, root := newOrganizer(t)
	write(t, root+"/movies/Inception.2010.1080p.BluRay.mkv", "movie")
	write(t, root+"/movies/Inception.2010.1080p.BluRay.ru.srt", "subtitle")
	write(t, root+"/tv/Breaking.Bad/tvshow.nfo", "info")
	write(t, root+"/tv/Breaking.Bad/Season 1/Breaking.Bad.S01E02.720p.mkv", "episode")

	changes, err := library.New(o.Config, o.Identifier, false).Rename(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{
		"/movies/Inception (2010) - [1080p].mkv",
		"/movies/Inception (2010) - [1080p].ru.srt",
		"/tv/Breaking Bad/tvshow.nfo",
		"/tv/Breaking Bad/Season 01/Breaking Bad S01E02 - [720p].mkv",
	} {
		if _, err := os.Stat(root + path); err != nil {
			t.Errorf("%v (changes: %+v)", err, changes)
		}
	}
	if again, err := library.New(o.Config, o.Identifier, false).Rename(context.Background()); err != nil || len(again) != 0 {
		t.Fatalf("second pass = %+v, %v", again, err)
	}
}

func TestLibrary_Rename_NeverOverwrites(t *testing.T) {
	o, root := newOrganizer(t)
	write(t, root+"/movies/Inception (2010).mkv", "kept")
	write(t, root+"/movies/Inception.2010.mkv", "other")

	changes, err := library.New(o.Config, o.Identifier, false).Rename(context.Background())
	if err != nil || len(changes) != 1 || !errors.Is(changes[0].Err, files.ErrTaken) {
		t.Fatalf("Rename() = %+v, %v", changes, err)
	}
	if got, err := os.ReadFile(root + "/movies/Inception (2010).mkv"); err != nil || string(got) != "kept" {
		t.Fatalf("existing file = %q, %v", got, err)
	}
}

func TestLibrary_Rename_LeavesCorrectNames(t *testing.T) {
	o, root := newOrganizer(t)
	for _, name := range []string{
		"Se7en (1995).mkv", "Spider-Man.mkv", "WALL-E (2008).mkv", "Alien (1979) - Directors Cut.mkv",
		"Inception (2010) - [1080p].mkv", "Heat (1995) [tmdbid-949] - [2160p].mkv",
	} {
		write(t, root+"/movies/"+name, name)
	}
	write(t, root+"/tv/Show/Season 01/Show S01E01E02.mkv", "double")
	write(t, root+"/tv/Show/Season 01/Show S02E01.mkv", "stray")

	if _, err := library.New(o.Config, o.Identifier, false).Rename(context.Background()); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{
		"/movies/Se7en (1995).mkv", "/movies/Spider-Man.mkv", "/movies/WALL-E (2008).mkv",
		"/movies/Alien (1979) - Directors Cut.mkv", "/movies/Inception (2010) - [1080p].mkv",
		"/tv/Show/Season 01/Show S01E01E02.mkv", "/tv/Show/Season 02/Show S02E01.mkv",
	} {
		if _, err := os.Stat(root + path); err != nil {
			t.Error(err)
		}
	}
}

func TestLibrary_Rename_GivesSidecarsToTheirVideo(t *testing.T) {
	o, root := newOrganizer(t)
	write(t, root+"/movies/Dune.2021.mkv", "one")
	write(t, root+"/movies/Dune.2021.Part.Two.mkv", "two")
	write(t, root+"/movies/Dune.2021.Part.Two.en.srt", "two")

	changes, err := library.New(o.Config, o.Identifier, false).Rename(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range changes {
		if strings.HasSuffix(c.To, "Dune (2021).Part.Two.en.srt") {
			t.Fatalf("subtitle of the other movie moved: %+v", c)
		}
	}
}

func TestLibrary_Rename_KeepsEditionLabel(t *testing.T) {
	assertMovieKept(t, "Movie (2019) [Extended].mkv")
}

// Neither TMDB nor the file says anything: the name is not even rebuilt.
func TestLibrary_Rename_LeavesAPlainNameWithoutAMatch(t *testing.T) {
	o, root := organizerWithTMDB(t, `{"results":[{"id":1,"title":"Other Film","release_date":"2015-01-01"}]}`)
	for _, name := range []string{"Mr. Nobody.mkv", "Spider-Man.mkv", "Who?.mkv", "Bolshaya farma.mkv", "Alien - Directors Cut.mkv"} {
		write(t, root+"/movies/"+name, "movie")
	}

	if changes, err := library.New(o.Config, o.Identifier, false).Rename(context.Background()); err != nil || len(changes) != 0 {
		t.Fatalf("Rename() = %+v, %v", changes, err)
	}
}

func TestLibrary_Rename_CompletesAPlainNameOnce(t *testing.T) {
	assertRenamedOnce(t, nobody, "Mr. Nobody (2009) [tmdbid-31011] - [1080p].mkv")
}

func TestLibrary_Rename_MergesTheSeasonFoldersOfOneShow(t *testing.T) {
	o, root := newOrganizer(t)
	write(t, root+"/tv/Show.S01.1080p/Show.S01E01.mkv", "one")
	write(t, root+"/tv/Show.S02.1080p/Show.S02E01.mkv", "two")

	for _, dryRun := range []bool{true, false} {
		changes, err := library.New(o.Config, o.Identifier, dryRun).Rename(context.Background())
		if err != nil || slices.ContainsFunc(changes, func(c batch.Change) bool { return c.Err != nil }) {
			t.Fatalf("Rename() = %+v, %v", changes, err)
		}
	}
	for _, path := range []string{"Season 01/Show S01E01.mkv", "Season 02/Show S02E01.mkv"} {
		if _, err := os.Stat(root + "/tv/Show/" + path); err != nil {
			t.Error(err)
		}
	}
}

// The files, then their season folder, then the loose episodes, and the show folder last.
func TestLibrary_Rename_ADryRunListsTheChangesInOrderAndTouchesNothing(t *testing.T) {
	var (
		o, root = newOrganizer(t)
		got     []string
	)

	write(t, root+"/tv/The.Show/Season 1/The.Show.S01E01.mkv", "one")
	write(t, root+"/tv/The.Show/The.Show.S01E02.mkv", "two")

	changes, err := library.New(o.Config, o.Identifier, true).Rename(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range changes {
		got = append(got, strings.TrimPrefix(c.From, root+"/tv/"))
	}
	want := []string{"The.Show/Season 1/The.Show.S01E01.mkv", "The.Show/Season 1", "The.Show/The.Show.S01E02.mkv", "The.Show"}
	if !slices.Equal(got, want) {
		t.Fatalf("changes = %q", got)
	}
	if _, err := os.Stat(root + "/tv/The.Show/Season 1/The.Show.S01E01.mkv"); err != nil {
		t.Fatal(err)
	}
}

func TestLibrary_Rename_CancelledRenamesNothing(t *testing.T) {
	var (
		o, root           = organizerWithTMDB(t, "{}")
		requests          = &counter{next: answer("{}")}
		cancelled, cancel = context.WithCancel(context.Background())
	)

	http.DefaultTransport = requests
	cancel()
	write(t, root+"/movies/Inception.2010.mkv", "movie")
	write(t, root+"/tv/Show/Season 1/Show.S01E01.mkv", "episode")
	write(t, root+"/tv/Show.S01E02.mkv", "loose")

	changes, err := library.New(o.Config, o.Identifier, false).Rename(cancelled)
	if !errors.Is(err, context.Canceled) || len(changes) != 0 || requests.count.Load() != 0 {
		t.Fatalf("Rename() = %+v, %v, %d requests", changes, err, requests.count.Load())
	}
	if _, err := os.Stat(root + "/movies/Inception.2010.mkv"); err != nil {
		t.Fatal(err)
	}
}

func TestLibrary_Rename_PutsALooseEpisodeInItsShow(t *testing.T) {
	o, root := newOrganizer(t)
	write(t, root+"/tv/Show.S01E01.mkv", "episode")

	changes, err := library.New(o.Config, o.Identifier, false).Rename(context.Background())
	if _, statErr := os.Stat(root + "/tv/Show/Season 01/Show S01E01.mkv"); err != nil || statErr != nil {
		t.Fatalf("Rename() = %+v, %v, %v", changes, err, statErr)
	}
}

// assertRenamedOnce renames a readable "Mr. Nobody.mkv" twice: only the first pass changes it.
func assertRenamedOnce(t *testing.T, body, want string) {
	t.Helper()
	o, root := organizerWithTMDB(t, body)
	data, err := os.ReadFile("../unit/utils/video/testdata/h264.mkv")
	if err != nil {
		t.Fatal(err)
	}
	write(t, root+"/movies/Mr. Nobody.mkv", string(data))

	if _, err := library.New(o.Config, o.Identifier, false).Rename(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(root + "/movies/" + want); err != nil {
		t.Fatal(err)
	}
	if again, err := library.New(o.Config, o.Identifier, false).Rename(context.Background()); err != nil || len(again) != 0 {
		t.Fatalf("second pass = %+v, %v", again, err)
	}
}

func assertMovieKept(t *testing.T, name string) {
	t.Helper()
	o, root := newOrganizer(t)
	write(t, root+"/movies/"+name, "movie")

	if changes, err := library.New(o.Config, o.Identifier, false).Rename(context.Background()); err != nil || len(changes) != 0 {
		t.Fatalf("Rename() = %+v, %v", changes, err)
	}
}
