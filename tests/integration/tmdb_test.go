package integration_test

import (
	"io"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	"jfmo/internal/downloads"
	"jfmo/internal/metadata"
	"jfmo/internal/transliteration"
)

func TestOrganizer_Organize_WritesARussianTitleTMDBConfirms(t *testing.T) {
	got := importMovie(t, "Brat.1997.mkv", `{"results":[{"id":20992,"title":"Брат","original_title":"Брат","release_date":"1997-12-12"}]}`)
	if got != "Брат (1997) [tmdbid-20992].mkv" {
		t.Errorf("movie = %q", got)
	}
}

// answer stands for TMDB at the network edge.
type answer string

func (a answer) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(string(a)))}, nil
}

// counter counts the requests that reach TMDB.
type counter struct {
	next  http.RoundTripper
	count atomic.Int32
}

func (c *counter) RoundTrip(req *http.Request) (*http.Response, error) {
	c.count.Add(1)
	return c.next.RoundTrip(req)
}

// importMovie organizes a movie and returns the name it took, case included: some disks find a
// file whatever the case of the name asked for.
func importMovie(t *testing.T, file, body string) string {
	t.Helper()
	o, root := organizerWithTMDB(t, body)
	write(t, root+"/downloads/"+file, "video")

	if got := organize(o, root+"/downloads/"+file)[0]; got.Err != nil {
		t.Fatal(got.Err)
	}
	movies, err := os.ReadDir(root + "/movies")
	if err != nil || len(movies) != 1 {
		t.Fatalf("movies = %v, %v", movies, err)
	}
	return movies[0].Name()
}

// organizerWithTMDB is newOrganizer with a TMDB that always answers body.
func organizerWithTMDB(t *testing.T, body string) (*downloads.Organizer, string) {
	t.Helper()
	previous := http.DefaultTransport
	http.DefaultTransport = answer(body)
	t.Cleanup(func() { http.DefaultTransport = previous })

	o, root := newOrganizer(t)
	o.Identifier.TMDB = metadata.NewTMDB("key", o.Config.TMDB.MinConfidence, &transliteration.Models{})
	return o, root
}
