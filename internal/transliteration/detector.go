package transliteration

import (
	"bufio"
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"slices"
	"strings"
	"unicode"
)

// Settings of the models that tell Russian from English, chosen in huggingface/detector/notebooks/media_titles_transliterated_russian_detector.ipynb.
const (
	order    = 4
	alpha    = 0.1
	alphabet = 100
)

// oml-ignore: global-state -- go:embed needs package variables
var (
	//go:embed assets/ru.bin.gz
	russianData []byte
	//go:embed assets/en.bin.gz
	englishData []byte
)

// detector tells a Russian title typed in Latin letters from an English one. It has a model of
// each language, which says how often each character follows the previous ones, scores the title
// with both and takes the higher: "shch" or "zh" are usual in the first, "th" in the second.
type detector struct {
	russian countTable
	english countTable
}

func newDetector() (*detector, error) {
	russian, err := newCountTable(russianData)
	if err != nil {
		return nil, fmt.Errorf("russian: %w", err)
	}
	english, err := newCountTable(englishData)
	if err != nil {
		return nil, fmt.Errorf("english: %w", err)
	}
	return &detector{russian: russian, english: english}, nil
}

func (d *detector) isRussian(title string) bool {
	// Cyrillic and accented titles are not Russian typed in Latin letters.
	latin := len(title) >= 2 && !strings.ContainsFunc(title, func(r rune) bool { return r > unicode.MaxASCII })
	return latin && d.russian.score(title) > d.english.score(title)
}

// countTable says how often each character followed each context.
type countTable map[string]contextCounts

// newCountTable loads an embedded model: a gzip of records, one per context, each with its length,
// its characters, the number of characters seen after it and, for each, the character and its count.
// Numbers are variable-length integers.
func newCountTable(data []byte) (countTable, error) {
	var (
		table = countTable{}
		err   error
	)

	zipped, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	in := bufio.NewReader(zipped)
	for err == nil {
		err = table.readRecord(in)
	}
	if !errors.Is(err, io.EOF) {
		return nil, err
	}
	return table, nil
}

// readRecord returns io.EOF only when there is no further record.
func (t countTable) readRecord(in *bufio.Reader) error {
	var (
		seen    contextCounts
		key     []byte
		length  uint64
		entries uint64
		err     error
	)

	if length, err = binary.ReadUvarint(in); err != nil {
		return err
	}
	key = make([]byte, length)
	if _, err = io.ReadFull(in, key); err != nil {
		return fmt.Errorf("truncated context: %v", err)
	}
	if entries, err = binary.ReadUvarint(in); err != nil {
		return fmt.Errorf("truncated entry count: %v", err)
	}
	seen.next = make([]charCount, entries)
	for i := 0; i < len(seen.next) && err == nil; i++ {
		char, charErr := binary.ReadUvarint(in)
		count, countErr := binary.ReadUvarint(in)
		err = errors.Join(charErr, countErr)
		seen.next[i] = charCount{char: rune(char), count: uint32(count)}
		seen.total += count
	}
	if err != nil {
		return fmt.Errorf("truncated entry: %v", err)
	}
	t[string(key)] = seen
	return nil
}

// score is the mean log probability per character.
// The leading spaces give the first characters a context, so short titles count too.
func (t countTable) score(text string) float64 {
	var sum float64

	runes := []rune(strings.Repeat(" ", order) + strings.ToLower(text) + " ")
	for i := order; i < len(runes); i++ {
		sum += t[string(runes[i-order:i])].logProbability(runes[i])
	}
	return sum / float64(len(runes)-order)
}

type contextCounts struct {
	total uint64
	next  []charCount
}

// logProbability is smoothed with add-alpha: a character never seen is unlikely, not impossible.
func (c contextCounts) logProbability(char rune) float64 {
	var count uint32

	if i := slices.IndexFunc(c.next, func(seen charCount) bool { return seen.char == char }); i >= 0 {
		count = c.next[i].count
	}
	return math.Log((float64(count) + alpha) / (float64(c.total) + alpha*alphabet))
}

type charCount struct {
	char  rune
	count uint32
}
