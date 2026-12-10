// Package terminalinput defines the limits and framing shared by input paths.
package terminalinput

import (
	"time"
	"unicode"
)

const (
	AnswerRunes = 1024
	AnswerBytes = 2048
	FilterRunes = 128
	FilterBytes = 256

	PasteStart = "\x1b[200~"
	PasteEnd   = "\x1b[201~"
	EscapeGap  = 50 * time.Millisecond
	PasteGap   = time.Second
	PasteTime  = 3 * time.Second
)

// Marker advances the match for a delimiter whose only ESC is its first byte.
// A successful match resets the prefix length.
type Marker int

func (m *Marker) Match(delimiter string, b byte) bool {
	switch {
	case b == delimiter[*m]:
		*m = *m + 1
		if int(*m) == len(delimiter) {
			*m = 0
			return true
		}
	case b == delimiter[0]:
		*m = 1
	default:
		*m = 0
	}
	return false
}

// UnsafeRune is a terminal control or a formatting character that can hide
// the order or boundary of dynamic text. Accents, emoji and joiners are valid.
func UnsafeRune(r rune) bool {
	return unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) || r == '\u2028' || r == '\u2029'
}
