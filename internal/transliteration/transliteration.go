// Package transliteration tells Russian typed in Latin letters and writes it back in Cyrillic.
package transliteration

import (
	"fmt"
	"runtime/debug"
	"strings"
	"sync"
	"unicode"
)

// Models loads each of its two models on first use. The zero value is ready, and safe for concurrent use.
type Models struct {
	detector  lazy[detector]
	converter lazy[converter]
}

// IsRussian tells whether a title is Russian typed in Latin letters.
func (m *Models) IsRussian(title string) bool {
	return m.detector.get(newDetector).isRussian(title)
}

// ToRussian writes in Cyrillic a Russian title typed in Latin letters.
func (m *Models) ToRussian(title string) string {
	return m.converter.get(newConverter).toRussian(title)
}

// Release forgets the models until they are needed again.
func (m *Models) Release() {
	detectorDropped, converterDropped := m.detector.drop(), m.converter.drop()
	if detectorDropped || converterDropped {
		// An idle daemon would otherwise give the memory back only minutes later.
		debug.FreeOSMemory()
	}
}

// oml-ignore: one-line-function -- asked from several packages
func IsCyrillic(text string) bool {
	return strings.ContainsFunc(text, func(r rune) bool { return unicode.Is(unicode.Cyrillic, r) })
}

// lazy keeps a model from its first use until it is dropped.
type lazy[T any] struct {
	mu    sync.Mutex
	model *T
}

// get locks only to load, so titles are read in parallel.
func (l *lazy[T]) get(load func() (*T, error)) *T {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.model == nil {
		model, err := load()
		// The models are embedded: one that does not load means a broken build.
		if err != nil {
			panic(fmt.Sprintf("transliteration: load embedded model: %v", err))
		}
		l.model = model
	}
	return l.model
}

// drop tells whether there was a model to forget.
func (l *lazy[T]) drop() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	dropped := l.model != nil
	l.model = nil
	return dropped
}
