package identify_test

import (
	"testing"

	"jfmo/internal/identify"
)

// The tags the parser reads can be written again from the pattern: they are no label.
func TestLibraryName_Label_ATagTheParserReadsIsNoLabel(t *testing.T) {
	if got := identify.ReadLibraryName("Heat (1995) [DVDRip].mkv").Label(); got != "" {
		t.Errorf("Label() = %q", got)
	}
}
