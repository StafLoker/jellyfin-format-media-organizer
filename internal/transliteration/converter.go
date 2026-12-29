package transliteration

import (
	"bytes"
	"cmp"
	"compress/gzip"
	_ "embed"
	"encoding/binary"
	"errors"
	"io"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/dlclark/regexp2/v2"

	"jfmo/internal/utils/regex"
)

// Settings of the embedded model, chosen in huggingface/converter/notebooks/media_titles_transliterated_russian_converter.ipynb.
const (
	// Beginnings of a word kept at each of its letters.
	beam = 4
	// Cost of dropping the first letter of an n-gram the model lacks.
	backoff      = 4
	longestGram  = 7
	longestPiece = 4
	// "^" pads the start of a word and "$" ends it. The model writes a letter as its place here.
	modelLetters = "$^абвгдежзийклмнопрстуфхцчшщъыьэюя"
	consonants   = "бвгдзклмнпрстфхцчшщж"
)

// oml-ignore: global-state -- go:embed needs a package variable
var (
	//go:embed assets/cyrillic.bin.gz
	cyrillicData []byte
)

var errTruncatedModel = errors.New("truncated model")

// oml-ignore: global-state -- read-only
var (
	// An apostrophe is a soft or hard sign, unless it ends a word after a vowel: then it closes a quote.
	latinWordPattern = regex.Compile(`[A-Za-z](?:[A-Za-z]|'(?=[A-Za-z])|(?<![aeiouyAEIOUY])')*`)
	wordFollows      = regexp.MustCompile(`^[ ._]+[A-Za-z]`)
)

// pieces are the Cyrillic letters each Latin spelling can stand for.
// oml-ignore: global-state -- read-only
var pieces = map[string]string{
	"a": "а", "b": "б", "v": "в", "g": "г", "d": "д", "e": "еэ", "z": "з", "i": "ий", "j": "й",
	"k": "к", "l": "л", "m": "м", "n": "н", "o": "о", "p": "п", "r": "р", "s": "с", "t": "т",
	"u": "у", "f": "ф", "h": "х", "c": "ц", "y": "йы", "w": "в", "q": "к", "'": "ьъ",
	"zh": "ж", "kh": "х", "ts": "ц", "ch": "ч", "sh": "ш", "shch": "щ", "sch": "щ",
	"yu": "ю", "ya": "я", "yo": "е", "ju": "ю", "ja": "я", "jo": "е",
}

// converter writes in Cyrillic a Russian word typed in Latin letters. One spelling has many
// readings ("e" is "е" or "э", "sh" is "ш" or "с" followed by "х"), so it builds them all, letter
// by letter, and gives each a cost: how unusual its letter sequences are in Russian, as counted in
// Russian titles. The cheapest reading wins. For "mat'" it compares "мать", "матъ" and "мат", and
// "мать" is by far the most usual.
//
// This is a character n-gram model searched with a beam: only the few cheapest beginnings are
// kept at each position, or the readings would grow exponentially.
type converter struct {
	costs    map[string]uint8
	readings readingTable
}

// newConverter loads the embedded model: a gzip with the number of n-grams and then three columns,
// in this order: their lengths, their letters and their costs. The n-grams are sorted, so each one
// stores only what differs from the one before it, which keeps the file small.
func newConverter() (*converter, error) {
	var (
		built           = converter{costs: map[string]uint8{}, readings: newReadingTable()}
		letters         = []rune(modelLetters)
		gram            []rune
		number          int
		lengths, places []byte
	)

	zipped, err := gzip.NewReader(bytes.NewReader(cyrillicData))
	if err != nil {
		return nil, err
	}
	model, err := io.ReadAll(zipped)
	if err != nil {
		return nil, err
	}
	if len(model) >= 4 {
		number = int(binary.BigEndian.Uint32(model))
	}
	if number == 0 || len(model) < 4+2*number {
		return nil, errTruncatedModel
	}

	lengths, places = model[4:4+number], model[4+number:len(model)-number]
	for i, cost := range model[len(model)-number:] {
		// A length is the letters shared with the previous n-gram and the new ones, 4 bits each.
		shared, added := min(int(lengths[i]>>4), len(gram)), min(int(lengths[i]&15), len(places))
		gram = gram[:shared]
		for _, place := range places[:added] {
			gram = append(gram, letters[place])
		}
		places = places[added:]
		built.costs[string(gram)] = cost
	}
	return &built, nil
}

// toRussian converts the Latin words of a title. The numerals of sequels stay, and so does the rest.
func (c *converter) toRussian(title string) string {
	runes := []rune(title)
	return regex.ReplaceFunc(latinWordPattern, title, func(m regexp2.Match) string {
		word := latinWord{text: m.String(), rest: string(runes[m.RuneIndex+m.RuneLength:])}
		written := word.text
		if !word.isNumeral() {
			written = word.capitalizeAs(c.convertWord(strings.ToLower(word.text)))
		}
		return written
	})
}

// convertWord is the search. reached[n] holds the beginnings that account for the first n bytes of
// the Latin word. From each of the cheapest ones it tries every Latin piece that follows ("s",
// "sh", "shch"…) and stores the result at the position where that piece ends.
func (c *converter) convertWord(latin string) string {
	reached := make([]beginnings, len(latin)+1)
	for at := range reached {
		reached[at] = beginnings{}
	}
	reached[0][""] = 0
	for at := range len(latin) {
		for _, begun := range reached[at].cheapest() {
			for end := at + 1; end <= min(at+longestPiece, len(latin)); end++ {
				c.extend(begun, latin[at:end], reached[end])
			}
		}
	}
	// How a word ends costs too.
	for written := range reached[len(latin)] {
		reached[len(latin)][written] += c.lastLetterCost(written + "$")
	}
	return reached[len(latin)].cheapest()[0].written
}

// extend adds to reached every reading of piece after what is begun.
func (c *converter) extend(begun beginning, piece string, reached beginnings) {
	for _, reading := range c.readings[piece] {
		written, cost := begun.written, begun.cost
		for _, letter := range reading {
			written += string(letter)
			cost += c.lastLetterCost(written)
		}
		reached.offer(written, cost)
	}
}

// lastLetterCost is the price of writing the last letter of written after the ones before it:
// lower the more usual it is. It looks up the longest n-gram first. When the model never saw it,
// it drops the oldest letter, pays backoff for that, and tries the shorter one.
func (c *converter) lastLetterCost(written string) int {
	var paid int

	// "^" stands for "before the word", so its first letters have a context too.
	gram := []rune(strings.Repeat("^", longestGram-1) + written)
	gram = gram[len(gram)-longestGram:]
	cost, known := c.costs[string(gram)]
	for !known && len(gram) > 1 {
		gram = gram[1:]
		paid += backoff
		cost, known = c.costs[string(gram)]
	}
	return paid + int(cost)
}

// readingTable has the ways to write in Cyrillic each Latin spelling.
type readingTable map[string][]string

// newReadingTable lists, for each Latin spelling, every Cyrillic text it can stand for. Latin
// spellings often drop the soft and hard signs, so each consonant is also offered with them and
// the costs decide.
func newReadingTable() readingTable {
	readings := readingTable{"x": {"кс"}}
	for latin, letters := range pieces {
		for _, letter := range letters {
			readings[latin] = append(readings[latin], string(letter))
			if strings.ContainsRune(consonants, letter) {
				readings[latin] = append(readings[latin], string(letter)+"ь", string(letter)+"ъ")
			}
		}
	}
	return readings
}

// beginnings are the ways found to write the start of a word, each with its lowest cost.
type beginnings map[string]int

func (b beginnings) offer(written string, cost int) {
	if known, ok := b[written]; !ok || cost < known {
		b[written] = cost
	}
}

// cheapest puts ties in alphabetical order, as the notebook does.
func (b beginnings) cheapest() []beginning {
	found := make([]beginning, 0, len(b))
	for written, cost := range b {
		found = append(found, beginning{written, cost})
	}
	slices.SortFunc(found, func(first, second beginning) int {
		return cmp.Or(cmp.Compare(first.cost, second.cost), strings.Compare(first.written, second.written))
	})
	return found[:min(beam, len(found))]
}

type beginning struct {
	written string
	cost    int
}

// latinWord is a word of a title, with what follows it there.
type latinWord struct {
	text string
	rest string
}

// isNumeral tells the II of a sequel from a word. A single I or V before another word is "и" or "в".
func (w latinWord) isNumeral() bool {
	return strings.Trim(w.text, "IVX") == "" && (len(w.text) > 1 || w.text == "X" || !wordFollows.MatchString(w.rest))
}

// capitalizeAs gives the Cyrillic writing the capitals of the word.
func (w latinWord) capitalizeAs(cyrillic string) string {
	letters := []rune(cyrillic)
	switch {
	case len(w.text) > 1 && w.text == strings.ToUpper(w.text):
		return strings.ToUpper(cyrillic)
	case unicode.IsUpper([]rune(w.text)[0]):
		letters[0] = unicode.ToUpper(letters[0])
	}
	return string(letters)
}
