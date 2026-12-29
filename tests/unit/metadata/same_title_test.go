package metadata_test

import (
	"testing"

	"jfmo/internal/metadata"
)

func TestTitle_SameAs_OneTitleTwoRomanizations(t *testing.T) {
	if !metadata.Title("Kukhnja").SameAs("Кухня") {
		t.Error("told apart")
	}
}

func TestTitle_SameAs_SequelIsAnotherTitle(t *testing.T) {
	if metadata.Title("Brat").SameAs("Брат 2") {
		t.Error("taken as one")
	}
}
