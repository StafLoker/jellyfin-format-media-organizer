package steps

import (
	"strconv"
	"time"

	"github.com/dlclark/regexp2/v2"

	"jfmo/internal/utils/regex"
)

// oml-ignore: global-state -- read-only
var yearPattern = regex.Compile(`\b(19\d{2}|20\d{2})\b`)

// ReadYear takes the last year that is not in the future, so "1917" and "2049" in a title stay.
func (r *ReleaseName) ReadYear() {
	var (
		year   *regexp2.Match
		latest = strconv.Itoa(time.Now().Year() + 1)
	)

	for m := regex.Find(yearPattern, r.unread); m != nil; m, _ = yearPattern.FindNextMatch(m) {
		if m.String() <= latest {
			year = m
		}
	}
	if year != nil {
		r.Info.Year = year.String()
		r.unread = regex.Replace(regex.Compile(`\b`+r.Info.Year+`\b`), r.unread, titleEnd, -1)
	}
}
