package integration_test

import (
	"context"
	"os"
	"testing"

	"jfmo/internal/watcher"
)

// A video is linked at the third scan that finds its size unchanged.
func TestWatcher_Scan_WaitsForStableVideo(t *testing.T) {
	o, root := newOrganizer(t)
	w := watcher.New(o)
	dest := root + "/movies/Inception (2010).mkv"

	write(t, root+"/downloads/Inception.2010.mkv", "video")
	scan(w, 2)
	if _, err := os.Stat(dest); err == nil {
		t.Fatal("linked before the size was stable")
	}
	scan(w, 1)
	if _, err := os.Stat(dest); err != nil {
		t.Fatal(err)
	}
}

func TestWatcher_Scan_WaitsForTheWholeSeasonPack(t *testing.T) {
	o, root := newOrganizer(t)
	w := watcher.New(o)
	first := root + "/tv/Show/Season 01/Show S01E01.mkv"

	write(t, root+"/downloads/Show.S01/Show.S01E01.mkv", "video")
	write(t, root+"/downloads/Show.S01/Show.S01E02.mkv.part", "half")
	scan(w, 4)
	if _, err := os.Stat(first); err == nil {
		t.Fatal("linked while an episode was downloading")
	}
	if err := os.Rename(root+"/downloads/Show.S01/Show.S01E02.mkv.part", root+"/downloads/Show.S01/Show.S01E02.mkv"); err != nil {
		t.Fatal(err)
	}
	scan(w, 3)
	if _, err := os.Stat(root + "/tv/Show/Season 01/Show S01E02.mkv"); err != nil {
		t.Fatal(err)
	}
}

func TestWatcher_Scan_TriesAFailedEntryAgain(t *testing.T) {
	// Three scans to be complete and fail once.
	if err := linkAfterFailures(t, 3); err != nil {
		t.Fatal(err)
	}
}

func TestWatcher_Scan_GivesUpAfterThreeFailures(t *testing.T) {
	// Three scans to be complete and fail once, then two more attempts of three scans each.
	if err := linkAfterFailures(t, 9); err == nil {
		t.Fatal("tried a fourth time")
	}
}

func TestWatcher_Scan_ATakenNameIsNotTriedAgain(t *testing.T) {
	o, root := newOrganizer(t)
	w := watcher.New(o)
	dest := root + "/movies/Inception (2010).mkv"

	write(t, root+"/downloads/one/Inception.2010.mkv", "first")
	write(t, root+"/downloads/two/Inception.2010.mkv", "second")
	scan(w, 3)
	if err := os.Remove(dest); err != nil {
		t.Fatal(err)
	}
	scan(w, 3)
	if _, err := os.Stat(dest); err == nil {
		t.Fatal("tried again")
	}
}

func TestWatcher_Watch_LeavesTheDownloadsThatWereThere(t *testing.T) {
	o, root := newOrganizer(t)
	w := watcher.New(o)
	stopped, stop := context.WithCancel(context.Background())
	stop()

	write(t, root+"/downloads/Inception.2010.mkv", "video")
	if err := w.Watch(stopped); err != nil {
		t.Fatal(err)
	}
	scan(w, 3)
	if _, err := os.Stat(root + "/movies/Inception (2010).mkv"); err == nil {
		t.Fatal("imported what was there at the start")
	}
}

// linkAfterFailures scans a video whose link fails, then removes what was in the way, scans again
// and reports whether it was linked.
func linkAfterFailures(t *testing.T, failingScans int) error {
	t.Helper()
	o, root := newOrganizer(t)
	w := watcher.New(o)

	// A file where the library should be makes the link fail.
	if err := os.Remove(root + "/movies"); err != nil {
		t.Fatal(err)
	}
	write(t, root+"/movies", "in the way")
	write(t, root+"/downloads/Inception.2010.mkv", "video")
	scan(w, failingScans)
	if err := os.Remove(root + "/movies"); err != nil {
		t.Fatal(err)
	}
	scan(w, 3)
	_, err := os.Stat(root + "/movies/Inception (2010).mkv")
	return err
}

func scan(w *watcher.Watcher, times int) {
	for range times {
		w.Scan(context.Background())
	}
}
