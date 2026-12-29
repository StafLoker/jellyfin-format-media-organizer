package metadata

import (
	"strings"
	"unicode"
)

// oml-ignore: global-state -- read-only
var passport = strings.NewReplacer(
	"а", "a", "б", "b", "в", "v", "г", "g", "д", "d", "е", "e", "ё", "e", "ж", "zh", "з", "z", "и", "i",
	"й", "y", "к", "k", "л", "l", "м", "m", "н", "n", "о", "o", "п", "p", "р", "r", "с", "s", "т", "t",
	"у", "u", "ф", "f", "х", "h", "ц", "ts", "ч", "ch", "ш", "sh", "щ", "sch", "ъ", "", "ы", "y", "ь", "",
	"э", "e", "ю", "yu", "я", "ya",
)

// oml-ignore: global-state -- read-only
var variants = strings.NewReplacer("shch", "sch", "kh", "h", "ju", "yu", "ja", "ya", "jo", "e", "yo", "e")

// Title is a name of a work, compared by how it reads: in Cyrillic or in any romanization of it.
type Title string

// SameAs tells whether both read the same.
func (t Title) SameAs(other string) bool {
	return string(t.key()) == string(Title(other).key())
}

// Similarity is 1 for titles that read the same, down to 0.
func (t Title) Similarity(other string) float64 {
	var (
		from, to   = t.key(), Title(other).key()
		similarity float64
	)

	if len(from) > 0 && len(to) > 0 {
		similarity = 1 - float64(from.editDistance(to))/float64(max(len(from), len(to)))
	}
	return similarity
}

// key is the title as compared: written in Latin by the passport table, with the spellings that
// differ between romanizations made one, and without spaces, punctuation or the letters y, i and j,
// which each romanization places differently. "Бригада" and "Brigada" give the same key.
func (t Title) key() titleKey {
	return titleKey(strings.Map(func(r rune) rune {
		if strings.ContainsRune("yij", r) || !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return -1
		}
		return r
	}, variants.Replace(passport.Replace(strings.ToLower(string(t))))))
}

// titleKey is what is left of a title to compare.
type titleKey []rune

// editDistance is the Levenshtein distance: how many letters must be added, removed or changed to
// turn one key into the other. Only the last row of the table is kept.
func (from titleKey) editDistance(to titleKey) int {
	var (
		row                    = make([]int, len(to)+1)
		diagonal, substitution int
	)

	for j := range row {
		row[j] = j
	}
	for i, removed := range from {
		diagonal, row[0] = row[0], i+1
		for j, added := range to {
			substitution = diagonal
			if removed != added {
				substitution++
			}
			diagonal, row[j+1] = row[j+1], min(substitution, row[j]+1, row[j+1]+1)
		}
	}
	return row[len(to)]
}
