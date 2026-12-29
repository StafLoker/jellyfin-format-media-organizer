// Package regex wraps regexp2, used instead of the standard regexp because the patterns need
// lookarounds and Unicode word boundaries.
package regex

import (
	"fmt"

	"github.com/dlclark/regexp2/v2"
)

// oml-ignore: one-line-function -- keeps the pattern tables readable
func Compile(pattern string) *regexp2.Regexp {
	return regexp2.MustCompile(pattern)
}

// Find panics where regexp2 fails, and so do the calls below: only on a match timeout, which no
// pattern sets, or past a backtracking limit that a file name is far too short to reach.
func Find(pattern *regexp2.Regexp, s string) *regexp2.Match {
	m, err := pattern.FindStringMatch(s)
	if err != nil {
		panic(fmt.Sprintf("match %q: %v", s, err))
	}
	return m
}

// Replace takes count -1 to replace every match. replacement must not contain "$".
func Replace(pattern *regexp2.Regexp, s, replacement string, count int) string {
	out, err := pattern.Replace(s, replacement, -1, count)
	if err != nil {
		panic(fmt.Sprintf("replace in %q: %v", s, err))
	}
	return out
}

// ReplaceFunc replaces every match with what replacement says of it.
func ReplaceFunc(pattern *regexp2.Regexp, s string, replacement regexp2.MatchEvaluator) string {
	out, err := pattern.ReplaceFunc(s, replacement, -1, -1)
	if err != nil {
		panic(fmt.Sprintf("replace in %q: %v", s, err))
	}
	return out
}

// oml-ignore: one-line-function -- called all over the parser
func Remove(pattern *regexp2.Regexp, s string, count int) string {
	return Replace(pattern, s, "", count)
}

// Extract returns the first match and s without it.
func Extract(pattern *regexp2.Regexp, s string) (match, rest string) {
	rest = s
	if m := Find(pattern, s); m != nil {
		match = m.String()
		rest = Remove(pattern, s, 1)
	}
	return match, rest
}
