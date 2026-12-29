package metadata

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"jfmo/internal/models"
	"jfmo/internal/transliteration"
)

const (
	baseURL = "https://api.themoviedb.org/3"
	timeout = 15 * time.Second
	// Failures in a row after which TMDB is taken as down.
	maxFailures = 3
	// Attempts at a request that TMDB refuses for coming too soon, and the wait between them.
	maxAttempts      = 3
	defaultRetryWait = time.Second
	maxRetryWait     = 10 * time.Second
)

var errUnauthorized = errors.New("TMDB rejected the API key")

// cachedSearch makes the files of one show ask TMDB once between them.
type cachedSearch struct {
	mu      sync.Mutex
	done    bool
	results []candidate
}

// TMDB searches TMDB and remembers the answers. A client without a key finds nothing.
// It is safe for concurrent use.
type TMDB struct {
	minConfidence float64
	http          *http.Client
	// What tells a Russian title typed in Latin letters and writes it back in Cyrillic.
	russian *transliteration.Models

	mu       sync.Mutex
	key      string
	failures int
	cache    map[query]*cachedSearch
}

func NewTMDB(key string, minConfidence float64, russian *transliteration.Models) *TMDB {
	if key == "" {
		slog.Warn("TMDB API key not configured, TMDB integration disabled")
	}
	return &TMDB{key: key, minConfidence: minConfidence, russian: russian, http: &http.Client{Timeout: timeout}, cache: map[query]*cachedSearch{}}
}

// Find looks up the title of what is known, in whatever language it is written. What it returns
// has a TMDBID when there is a match, and then a Title only when TMDB spells the same one: a wrong
// match must not rename. Without a match the Title is the Russian one the models wrote, if any.
func (c *TMDB) Find(ctx context.Context, known models.VideoInfo) models.VideoInfo {
	var (
		wanted     = c.spell(known)
		found      = models.VideoInfo{Year: wanted.year}
		spellings  = wanted.spellings()
		highest    float64
		match      models.VideoInfo
		confidence float64
		isAccepted bool
	)

	// TMDB searches original, translated and alternative names whatever the language.
	// The Russian spelling is asked first. The other is asked only while no result has given a title.
	for i := 0; i < len(spellings) && found.Title == ""; i++ {
		match, confidence, isAccepted = c.ask(ctx, query{wanted.endpoint(), spellings[i], wanted.year, wanted.language()}, wanted)
		if isAccepted && (match.Title != "" || found.TMDBID == "" || confidence > highest) {
			found, highest = match, confidence
		}
	}
	if found.TMDBID == "" {
		// Without a key nothing was asked: there is no match to miss.
		if c.usableKey() != "" {
			slog.Warn("no TMDB match", "title", wanted.latin, "year", wanted.year)
		}
		// The models are good enough on their own: TMDB only confirms or corrects them. A name in
		// two languages is left as written: which one to keep, only TMDB can tell.
		if !wanted.isBilingual {
			found.Title = wanted.cyrillic
		}
	}
	return found
}

// Reset forgets the answers, the failures and the models.
func (c *TMDB) Reset() {
	c.russian.Release()
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cache, c.failures = map[query]*cachedSearch{}, 0
}

// spell is how the title of what is known is searched for. A Russian one is also written in
// Cyrillic, as it is or typed back from Latin letters.
func (c *TMDB) spell(known models.VideoInfo) spelled {
	wanted := spelled{tv: known.TV, latin: known.Title, year: known.Year}

	russian, other, isBilingual := splitLanguages(known.Title)
	switch {
	case isBilingual:
		wanted.cyrillic, wanted.latin, wanted.isBilingual = russian, other, true
	case transliteration.IsCyrillic(known.Title):
		wanted.cyrillic = known.Title
	case c.russian.IsRussian(known.Title):
		wanted.cyrillic = c.russian.ToRussian(known.Title)
	}
	return wanted
}

// ask searches one spelling and says whether its best candidate is sure enough.
func (c *TMDB) ask(ctx context.Context, q query, wanted spelled) (match models.VideoInfo, confidence float64, isAccepted bool) {
	var (
		results = c.search(ctx, q)
		best    candidate
	)

	// A release may be a year off, and TMDB filters by the exact one: confidence weighs it instead.
	if len(results) == 0 && q.year != "" {
		q.year = ""
		results = c.search(ctx, q)
	}

	if len(results) > 0 {
		best = slices.MaxFunc(results, func(a, b candidate) int {
			return cmp.Or(cmp.Compare(a.confidence(wanted), b.confidence(wanted)), cmp.Compare(a.Popularity, b.Popularity))
		})
		match, confidence = best.match(wanted), best.confidence(wanted)
		isAccepted = confidence >= c.minConfidence
		if isAccepted {
			slog.Info("TMDB match", "title", q.title, "id", match.TMDBID, "year", match.Year, "confidence", confidence)
		} else {
			slog.Info("TMDB match rejected", "title", q.title, "candidate", cmp.Or(best.Title, best.Name), "confidence", confidence, "minimum", c.minConfidence)
		}
	}
	return match, confidence, isAccepted
}

// search does not remember a failed request, so the next file asks again.
func (c *TMDB) search(ctx context.Context, q query) []candidate {
	var (
		found struct {
			Results []candidate `json:"results"`
		}
		entry *cachedSearch
		key   string
		err   error
	)

	entry = c.cached(q)
	entry.mu.Lock()
	defer entry.mu.Unlock()
	// Read after the wait: another search may have just found TMDB down.
	key = c.usableKey()
	if !entry.done && key != "" {
		err = c.get(ctx, key, q, &found)
		c.record(ctx, q.title, err)
		if err == nil {
			entry.results, entry.done = found.Results, true
		}
	}
	return entry.results
}

func (c *TMDB) cached(q query) *cachedSearch {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.cache[q]
	if !ok {
		entry = &cachedSearch{}
		c.cache[q] = entry
	}
	return entry
}

// usableKey is empty when there is no point in asking.
func (c *TMDB) usableKey() string {
	var key string

	c.mu.Lock()
	defer c.mu.Unlock()
	if c.failures < maxFailures {
		key = c.key
	}
	return key
}

// record keeps count of how TMDB answers. A search that was cancelled says nothing about it.
func (c *TMDB) record(ctx context.Context, title string, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	switch {
	case err == nil:
		c.failures = 0
	case errors.Is(err, errUnauthorized):
		if c.key != "" {
			slog.Error("TMDB integration disabled", "error", err)
			c.key = ""
		}
	case ctx.Err() == nil:
		slog.Error("TMDB search failed", "title", title, "error", err)
		c.failures++
		if c.failures == maxFailures {
			slog.Warn("TMDB keeps failing, not asking it for now", "failures", c.failures)
		}
	}
}

func (c *TMDB) get(ctx context.Context, key string, q query, into any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/"+q.endpoint+"?"+q.params().Encode(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+key)

	res, err := c.send(req)
	if err != nil {
		return err
	}
	// Closing a read body has nothing to report.
	defer func() { _ = res.Body.Close() }()

	switch res.StatusCode {
	case http.StatusOK:
		return json.NewDecoder(res.Body).Decode(into)
	case http.StatusUnauthorized:
		return errUnauthorized
	default:
		return fmt.Errorf("TMDB answered %s", res.Status)
	}
}

// send asks again while TMDB says the request came too soon.
func (c *TMDB) send(req *http.Request) (*http.Response, error) {
	var (
		res, err = c.http.Do(req)
		wait     time.Duration
	)

	for attempt := 1; attempt < maxAttempts && err == nil && res.StatusCode == http.StatusTooManyRequests; attempt++ {
		wait = retryWait(res.Header.Get("Retry-After"))
		// Nothing of a refusal is read.
		_ = res.Body.Close()
		select {
		case <-req.Context().Done():
			res, err = nil, req.Context().Err()
		case <-time.After(wait):
			res, err = c.http.Do(req)
		}
	}
	return res, err
}

// retryWait is what a Retry-After header asks for, within reason.
func retryWait(header string) time.Duration {
	wait := defaultRetryWait

	if seconds, err := strconv.Atoi(header); err == nil && seconds >= 0 {
		wait = time.Duration(min(seconds, int(maxRetryWait/time.Second))) * time.Second
	}
	return wait
}

// splitLanguages reads a name that gives the Russian title and then the other one. Words without
// letters, such as a number, stay with the Russian title.
func splitLanguages(title string) (russian, other string, isBilingual bool) {
	words := strings.Fields(title)
	first := slices.IndexFunc(words, func(word string) bool {
		return !transliteration.IsCyrillic(word) && strings.ContainsFunc(word, unicode.IsLetter)
	})
	if first > 0 {
		russian, other = strings.Join(words[:first], " "), strings.Join(words[first:], " ")
		isBilingual = transliteration.IsCyrillic(russian) && !transliteration.IsCyrillic(other)
	}
	return russian, other, isBilingual
}
