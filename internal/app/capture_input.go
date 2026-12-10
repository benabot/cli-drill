package app

import (
	"errors"
	"io"
	"time"

	"github.com/benabot/cli-drill/internal/exercise"
	"github.com/benabot/cli-drill/internal/i18n"
	"github.com/benabot/cli-drill/internal/terminalinput"
)

const captureSequenceBytes = 4096

var (
	errIncompleteCapturePaste    = errors.New("incomplete bracketed paste")
	errIncompleteCaptureSequence = errors.New("incomplete or oversized terminal sequence")
	errCaptureTimeout            = errors.New("terminal sequence deadline")
)

// A zero wait blocks for a key. A positive wait returns errCaptureTimeout on an inter-byte
// timeout (or a real EOF). An empty key means the input was consumed but isn't a drill answer.
func readCaptureKey(next func(time.Duration) (byte, error)) (string, error) {
	b, err := next(0)
	if err != nil {
		return "", err
	}
	switch b {
	case '\x1b':
		return readCaptureEscape(next)
	case '\r', '\n':
		return "Enter", nil
	case 0x1f, 0x7f:
		// The corpus accepts these literal bytes. Display names are separate.
		return string(b), nil
	}
	if notation, ok := exercise.KeyByteNotation(b); ok {
		return notation, nil
	}
	if b >= ' ' && b <= '~' {
		return string(b), nil
	}
	return "", nil
}

func readCaptureEscape(read func(time.Duration) (byte, error)) (string, error) {
	deadline := time.Now().Add(terminalinput.PasteTime)
	next := func(wait time.Duration) (byte, error) {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return 0, errCaptureTimeout
		}
		return read(min(wait, remaining))
	}
	b, err := next(terminalinput.EscapeGap)
	if errors.Is(err, io.EOF) || errors.Is(err, errCaptureTimeout) {
		return "Esc", nil
	}
	unmodified := true
	for i := 1; err == nil && b == '\x1b'; i++ {
		// Alt-modified special keys can have an extra ESC prefix.
		if i >= captureSequenceBytes {
			return "", incompleteCaptureSequence()
		}
		unmodified = false
		b, err = next(terminalinput.EscapeGap)
	}
	if errors.Is(err, errCaptureTimeout) {
		return "", incompleteCaptureSequence()
	}
	if err != nil {
		return "", err
	}
	var key string
	switch b {
	case '\x03':
		return "Ctrl+C", nil
	case '[', 'O':
		key, err = readCaptureCSI(next, b == '[', unmodified)
	case ']', 'P', 'X', '^', '_':
		err = discardCaptureString(next, b == ']')
	default:
		// A Meta key, or an escape sequence with intermediate bytes.
		for i := 1; err == nil && b >= 0x20 && b <= 0x2f; i++ {
			if i >= captureSequenceBytes {
				return "", incompleteCaptureSequence()
			}
			b, err = next(terminalinput.EscapeGap)
		}
	}
	if errors.Is(err, errCaptureTimeout) {
		return "", incompleteCaptureSequence()
	}
	return key, err
}

func readCaptureCSI(next func(time.Duration) (byte, error), csi, unmodified bool) (string, error) {
	pasteStart := terminalinput.PasteStart[2:]
	const plainPress = "1;1:1"
	var prefix [len(plainPress)]byte
	for i := 0; i < captureSequenceBytes; i++ {
		// Once CSI starts, allow a slower delivery of a possible paste
		// opener. A timeout on that prefix must stop this capture.
		possiblePaste := csi && i < len(pasteStart) && string(prefix[:i]) == pasteStart[:i]
		wait := terminalinput.EscapeGap
		if possiblePaste {
			wait = terminalinput.PasteGap
		}
		b, err := next(wait)
		if possiblePaste && (errors.Is(err, io.EOF) || errors.Is(err, errCaptureTimeout)) {
			return "", incompleteCapturePaste()
		}
		if err != nil {
			return "", err
		}
		if i < len(prefix) {
			prefix[i] = b
		}
		if csi && i == 0 && b == '[' {
			// Linux console F1–F5 use ESC [ [ followed by a final byte.
			continue
		}
		if b >= 0x40 && b <= 0x7e {
			if csi && i == len(pasteStart)-1 && string(prefix[:len(pasteStart)]) == pasteStart {
				return "", discardCapturePaste(next)
			}
			if unmodified && (b == 'C' || b == 'D') && i <= len(prefix) {
				params := string(prefix[:i])
				if params == "" || csi && (params == "1" || params == "1;1" || params == plainPress) {
					if b == 'D' {
						return "←", nil
					}
					return "→", nil
				}
			}
			return "", nil
		}
	}
	return "", incompleteCaptureSequence()
}

func discardCaptureString(next func(time.Duration) (byte, error), osc bool) error {
	escaped := false
	for i := 0; i < captureSequenceBytes; i++ {
		b, err := next(terminalinput.EscapeGap)
		if err != nil {
			return err
		}
		if (osc && b == '\a') || (escaped && b == '\\') {
			return nil
		}
		escaped = b == '\x1b'
	}
	return incompleteCaptureSequence()
}

func discardCapturePaste(next func(time.Duration) (byte, error)) error {
	var end terminalinput.Marker
	for {
		// The caller clamps this wait to the absolute sequence deadline.
		b, err := next(terminalinput.PasteTime)
		if errors.Is(err, io.EOF) || errors.Is(err, errCaptureTimeout) {
			return incompleteCapturePaste()
		}
		if err != nil {
			return err
		}
		if end.Match(terminalinput.PasteEnd, b) {
			return nil
		}
	}
}

func incompleteCaptureSequence() error {
	return terminalOperationError{kind: i18n.CaptureSequenceIncomplete, cause: errIncompleteCaptureSequence}
}

func incompleteCapturePaste() error {
	return terminalOperationError{kind: i18n.CapturePasteIncomplete, cause: errIncompleteCapturePaste}
}

func capturedKeyLabel(key string) string {
	switch key {
	case "\x7f":
		return "DEL (Retour arrière)"
	case "\x1f":
		return "Ctrl+_"
	case "Ctrl+I":
		return "Tab (Ctrl+I)"
	default:
		return key
	}
}
