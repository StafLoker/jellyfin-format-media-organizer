package transliteration_test

import (
	"testing"

	"jfmo/internal/transliteration"
)

func TestModels_IsRussian_Title(t *testing.T) {
	var models transliteration.Models

	if !models.IsRussian("Bolshaya farma") {
		t.Error("not taken as Russian")
	}
}

func TestModels_IsRussian_EnglishTitle(t *testing.T) {
	var models transliteration.Models

	if models.IsRussian("The Accountant") {
		t.Error("taken as Russian")
	}
}

func TestModels_ToRussian_SoftSignLatinLettersDrop(t *testing.T) {
	assertRussian(t, "Poslednii bogatyr 2", "Последний богатырь 2")
}

func TestModels_ToRussian_RomanNumeral(t *testing.T) {
	assertRussian(t, "Chuzhoy II", "Чужой II")
}

func TestModels_Release_ModelsWorkAgain(t *testing.T) {
	var models transliteration.Models

	models.IsRussian("Bolshaya farma")
	models.ToRussian("BRAT 2")
	models.Release()
	if !models.IsRussian("Bolshaya farma") {
		t.Error("not taken as Russian")
	}
	if got := models.ToRussian("BRAT 2"); got != "БРАТ 2" {
		t.Errorf("ToRussian() = %q", got)
	}
}

func assertRussian(t *testing.T, latin, want string) {
	t.Helper()
	var models transliteration.Models
	if got := models.ToRussian(latin); got != want {
		t.Errorf("ToRussian(%q) = %q, want %q", latin, got, want)
	}
}
