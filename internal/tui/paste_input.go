package tui

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"time"
	"unicode/utf8"

	"github.com/benabot/cli-drill/internal/terminalinput"
)

var (
	errInputDeadline = errors.New("terminal sequence deadline")
	errPasteEOF      = errors.New("terminal input ended during a bracketed paste")
)

// These payloads are reserved inside the adapter. A raw payload equal to a
// reserved value is replaced by a generic control rejection.
const (
	pasteSizeSignal = "\x01"
	pasteTimeSignal = "\x02"
)

// pasteInput assembles frames before Bubble Tea sees the opener. It forwards
// ordinary reads and bounded complete frames on separate Read calls.
type pasteInput struct {
	src      *bufio.Reader
	deadline time.Time
	output   []byte
	draining bool
	end      terminalinput.Marker
}

func (p *pasteInput) read(dst []byte) (int, error) {
	if len(p.output) > 0 {
		return p.flush(dst), nil
	}
	p.deadline = time.Time{}
	if p.draining {
		if err := p.discardPaste(); err != nil {
			return 0, pasteReadError(err)
		}
	}

	first, err := p.src.Peek(1)
	if err != nil {
		return 0, err
	}
	if first[0] != '\x1b' {
		return p.ordinary(dst, 0), nil
	}
	started := time.Now()
	p.deadline = started.Add(terminalinput.EscapeGap)
	for size := 2; size <= len(terminalinput.PasteStart); size++ {
		prefix, err := p.src.Peek(size)
		if err != nil {
			if size == 2 && (errors.Is(err, errInputDeadline) || errors.Is(err, io.EOF)) {
				// A lone Escape is a key and remains responsive.
				return p.ordinary(dst, 1), nil
			}
			if errors.Is(err, errInputDeadline) {
				_, _ = p.src.Discard(len(prefix))
				p.draining = true
				return p.frame(dst, pasteTimeSignal), nil
			}
			return 0, pasteReadError(err)
		}
		if prefix[size-1] != terminalinput.PasteStart[size-1] {
			return p.ordinary(dst, 1), nil
		}
		p.deadline = started.Add(terminalinput.PasteGap)
	}
	_, _ = p.src.Discard(len(terminalinput.PasteStart))
	p.deadline = started.Add(terminalinput.PasteTime)
	return p.receivePaste(dst)
}

// start skips the first ESC when forwarding a non-paste escape sequence.
func (p *pasteInput) ordinary(dst []byte, start int) int {
	buffer, _ := p.src.Peek(p.src.Buffered())
	if index := bytes.IndexByte(buffer[start:], '\x1b'); index >= 0 {
		buffer = buffer[:start+index]
	} else {
		buffer = p.finishRune(buffer, start)
	}
	n := copy(dst, buffer)
	_, _ = p.src.Discard(n)
	return n
}

// Keep a UTF-8 rune together across terminal reads. Only an incomplete
// codepoint may wait, and any earlier complete keys can be delivered first.
func (p *pasteInput) finishRune(buffer []byte, start int) []byte {
	runeAt := len(buffer) - 1
	for runeAt > start && !utf8.RuneStart(buffer[runeAt]) {
		runeAt--
	}
	if runeAt < start || utf8.FullRune(buffer[runeAt:]) {
		return buffer
	}
	if runeAt > start {
		return buffer[:runeAt]
	}
	p.deadline = time.Now().Add(terminalinput.EscapeGap)
	for !utf8.FullRune(buffer[runeAt:]) {
		extended, err := p.src.Peek(len(buffer) + 1)
		if err != nil || extended[len(buffer)] == '\x1b' {
			break
		}
		buffer = extended
	}
	return buffer
}

func (p *pasteInput) receivePaste(dst []byte) (int, error) {
	var body [terminalinput.AnswerBytes + len(terminalinput.PasteEnd)]byte
	for n := 0; ; n++ {
		if !time.Now().Before(p.deadline) {
			p.draining = true
			return p.frame(dst, pasteTimeSignal), nil
		}
		b, err := p.src.ReadByte()
		if errors.Is(err, errInputDeadline) {
			p.draining = true
			return p.frame(dst, pasteTimeSignal), nil
		}
		if err != nil {
			return 0, pasteReadError(err)
		}
		body[n] = b
		closed := p.end.Match(terminalinput.PasteEnd, b)
		if !time.Now().Before(p.deadline) {
			p.draining = !closed
			return p.frame(dst, pasteTimeSignal), nil
		}
		if closed {
			payload := body[:n+1-len(terminalinput.PasteEnd)]
			if !utf8.Valid(payload) || bytes.Contains(payload, []byte("\uFFFD")) || bytes.Equal(payload, []byte(pasteSizeSignal)) || bytes.Equal(payload, []byte(pasteTimeSignal)) {
				// Bubble Tea silently removes malformed UTF-8. Reject it as
				// a whole here, using a control the model already rejects.
				return p.frame(dst, "\x00"), nil
			}
			return p.frame(dst, string(payload)), nil
		}
		if n+1-int(p.end) > terminalinput.AnswerBytes {
			p.draining = true
			err := p.discardPaste()
			if errors.Is(err, errInputDeadline) {
				return p.frame(dst, pasteTimeSignal), nil
			}
			if err != nil {
				return 0, pasteReadError(err)
			}
			return p.frame(dst, pasteSizeSignal), nil
		}
	}
}

func (p *pasteInput) discardPaste() error {
	for {
		if !p.deadline.IsZero() && !time.Now().Before(p.deadline) {
			return errInputDeadline
		}
		b, err := p.src.ReadByte()
		if err != nil {
			return err
		}
		if p.end.Match(terminalinput.PasteEnd, b) {
			p.draining = false
			return nil
		}
	}
}

func (p *pasteInput) frame(dst []byte, payload string) int {
	p.output = []byte(terminalinput.PasteStart + payload + terminalinput.PasteEnd)
	return p.flush(dst)
}

func (p *pasteInput) flush(dst []byte) int {
	n := copy(dst, p.output)
	p.output = p.output[n:]
	return n
}

func pasteReadError(err error) error {
	if errors.Is(err, io.EOF) {
		// Bubble Tea ignores EOF. Terminate on an incomplete frame instead
		// of leaving an unusable input loop behind.
		return errPasteEOF
	}
	return err
}
