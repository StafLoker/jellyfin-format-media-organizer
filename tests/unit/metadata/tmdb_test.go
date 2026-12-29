package metadata_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"jfmo/internal/metadata"
	"jfmo/internal/models"
	"jfmo/internal/transliteration"
)

const dunes = `{"results":[
	{"id":1,"title":"Dune","release_date":"1984-12-14","popularity":90},
	{"id":2,"title":"Dune: Part Two","release_date":"2021-02-01","popularity":80},
	{"id":3,"title":"Dune","release_date":"2021-10-22","popularity":10}]}`

// answer stands for TMDB at the network edge.
type answer string

func (a answer) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(string(a)))}, nil
}

func TestTMDB_Find_PrefersTheYearThenTheTitle(t *testing.T) {
	if got := client(t, dunes).Find(context.Background(), models.VideoInfo{Title: "dune", Year: "2021"}); got.TMDBID != "3" {
		t.Errorf("Find() = %+v", got)
	}
}

func TestTMDB_Find_TakesTheRussianTitleThatReadsTheSame(t *testing.T) {
	c := client(t, `{"results":[
		{"id":1,"name":"Ферма Кларксона","popularity":99},
		{"id":318604,"name":"Большая фарма","original_name":"Большая фарма","first_air_date":"2026-01-01","popularity":1}]}`)

	found := c.Find(context.Background(), models.VideoInfo{TV: true, Title: "Bolshaya farma"})
	if found.Title != "Большая фарма" || found.TMDBID != "318604" || found.Year != "2026" {
		t.Errorf("Find() = %+v", found)
	}
}

func TestTMDB_Find_RejectsAMovieOfAnotherYear(t *testing.T) {
	c := client(t, `{"results":[{"id":1,"title":"Dune","release_date":"1984-12-14"}]}`)

	found := c.Find(context.Background(), models.VideoInfo{Title: "dune", Year: "2021"})
	if found != (models.VideoInfo{Year: "2021"}) {
		t.Errorf("Find() = %+v", found)
	}
}

// The detector takes "Ronin" for Russian, and it is searched for as "Ронин" too.
func TestTMDB_Find_AnOriginalTitleBeatsAWrongGuessAtRussian(t *testing.T) {
	c := client(t, `{"results":[{"id":8195,"title":"Ронин","original_title":"Ronin","release_date":"1998-09-25"}]}`)

	found := c.Find(context.Background(), models.VideoInfo{Title: "Ronin"})
	if found.TMDBID != "8195" || found.Title != "Ronin" {
		t.Errorf("Find() = %+v", found)
	}
}

func TestTMDB_Find_StopsAfterThreeFailures(t *testing.T) {
	c, requests := countedClient(t, http.StatusServiceUnavailable)

	search(c, "one", "two", "three", "four", "five")
	if requests.count.Load() != 3 {
		t.Errorf("requests = %d", requests.count.Load())
	}
}

func TestTMDB_Find_StopsAtARejectedKey(t *testing.T) {
	c, requests := countedClient(t, http.StatusUnauthorized)

	search(c, "one", "two")
	if requests.count.Load() != 1 {
		t.Errorf("requests = %d", requests.count.Load())
	}
}

func TestTMDB_Find_ACancelledSearchIsNoFailure(t *testing.T) {
	c, requests := countedClient(t, http.StatusOK)
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()

	for _, title := range []string{"one", "two", "three"} {
		c.Find(cancelled, models.VideoInfo{Title: title})
	}
	search(c, "four")
	if requests.count.Load() != 4 {
		t.Errorf("requests = %d", requests.count.Load())
	}
}

func TestTMDB_Find_AsksAgainAfterTooManyRequests(t *testing.T) {
	c := clientOver(t, &busy{refusals: 1, wait: "0"})

	if got := c.Find(context.Background(), models.VideoInfo{Title: "dune", Year: "1984"}); got.TMDBID != "1" {
		t.Errorf("Find() = %+v", got)
	}
}

// Named in Russian, so TMDB confirms the Cyrillic though the work is foreign.
func TestTMDB_Find_WritesAForeignWorkNamedInRussian(t *testing.T) {
	c := client(t, `{"results":[{"id":348,"title":"Чужой","original_title":"Alien","release_date":"1979-05-25"}]}`)

	if got := c.Find(context.Background(), models.VideoInfo{Title: "Chuzhoy", Year: "1979"}); got.Title != "Чужой" {
		t.Errorf("Find() = %+v", got)
	}
}

func TestTMDB_Find_KeepsOneTitleOfABilingualName(t *testing.T) {
	c := client(t, `{"results":[{"id":5994,"title":"The Family Man","original_title":"The Family Man","release_date":"2000-12-12"}]}`)

	if got := c.Find(context.Background(), models.VideoInfo{Title: "Семьянин The Family Man", Year: "2000"}); got.Title != "The Family Man" {
		t.Errorf("Find() = %+v", got)
	}
}

func TestTMDB_Find_AsksAgainWithoutTheYear(t *testing.T) {
	c := clientOver(t, withoutYear(`{"results":[{"id":751171,"title":"Чебурашка","release_date":"2023-01-01"}]}`))

	if got := c.Find(context.Background(), models.VideoInfo{Title: "Cheburashka", Year: "2022"}); got.TMDBID != "751171" {
		t.Errorf("Find() = %+v", got)
	}
}

func TestTMDB_Find_WritesTheRussianTitleWithoutAMatch(t *testing.T) {
	c := client(t, `{"results":[]}`)

	if got := c.Find(context.Background(), models.VideoInfo{Title: "Bolshaya farma"}); got.Title != "Большая фарма" {
		t.Errorf("Find() = %+v", got)
	}
}

// withoutYear answers only the searches that do not filter by year.
type withoutYear string

func (a withoutYear) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Query().Has("year") {
		return answer(`{"results":[]}`).RoundTrip(req)
	}
	return answer(a).RoundTrip(req)
}

// busy answers "too many requests" the first times, then one movie.
type busy struct {
	refusals int32
	wait     string
	count    atomic.Int32
}

func (b *busy) RoundTrip(req *http.Request) (*http.Response, error) {
	if b.count.Add(1) <= b.refusals {
		return &http.Response{
			StatusCode: http.StatusTooManyRequests,
			Header:     http.Header{"Retry-After": {b.wait}},
			Body:       io.NopCloser(strings.NewReader("")),
		}, nil
	}
	return answer(`{"results":[{"id":1,"title":"Dune","release_date":"1984-12-14"}]}`).RoundTrip(req)
}

// status answers every request with one status and no results, and counts them.
type status struct {
	code  int
	count atomic.Int32
}

func (s *status) RoundTrip(req *http.Request) (*http.Response, error) {
	s.count.Add(1)
	if err := req.Context().Err(); err != nil {
		return nil, err
	}
	return &http.Response{StatusCode: s.code, Body: io.NopCloser(strings.NewReader("{}"))}, nil
}

func search(c *metadata.TMDB, titles ...string) {
	for _, title := range titles {
		c.Find(context.Background(), models.VideoInfo{Title: title})
	}
}

func client(t *testing.T, body string) *metadata.TMDB {
	t.Helper()
	return clientOver(t, answer(body))
}

func countedClient(t *testing.T, code int) (*metadata.TMDB, *status) {
	t.Helper()
	requests := &status{code: code}
	return clientOver(t, requests), requests
}

// clientOver is a client whose requests go to transport.
func clientOver(t *testing.T, transport http.RoundTripper) *metadata.TMDB {
	t.Helper()
	previous := http.DefaultTransport
	http.DefaultTransport = transport
	t.Cleanup(func() { http.DefaultTransport = previous })
	return metadata.NewTMDB("key", 0.5, &transliteration.Models{})
}
