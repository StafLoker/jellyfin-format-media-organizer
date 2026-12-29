package steps

import (
	"github.com/dlclark/regexp2/v2"

	"jfmo/internal/utils/regex"
)

// WithoutTags is text without the quality, source, codec and HDR that the steps read.
func WithoutTags(text string) string {
	for _, tag := range []*regexp2.Regexp{sourcePattern, codecPattern, hdrPattern, standardQuality} {
		text = regex.Remove(tag, text, -1)
	}
	return text
}
