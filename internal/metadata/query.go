package metadata

import "net/url"

// query is one search request.
type query struct{ endpoint, title, year, language string }

func (q query) params() url.Values {
	params := url.Values{"query": {q.title}, "include_adult": {"false"}, "language": {q.language}, "page": {"1"}}
	if q.year != "" {
		params.Set("year", q.year)
	}
	return params
}
