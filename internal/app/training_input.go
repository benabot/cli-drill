package app

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/benabot/cli-drill/internal/exercise"
	"github.com/benabot/cli-drill/internal/i18n"
	"github.com/benabot/cli-drill/internal/terminalinput"
)

var errTextPasteIncomplete = errors.New("incomplete bracketed paste in text input")

// Read a complete line, even after it exceeds the budget. A marked paste in
// the line owns all of its bytes through the closing delimiter, including LF.
func readTextInput(opts Options, reader *bufio.Reader) (string, bool, error) {
	var line [terminalinput.AnswerBytes + len("\r\n")]byte
	var size int
	var open, close terminalinput.Marker
	var framed, inPaste, tooLong bool
	var readErr error
	var deadline time.Time
	for {
		if inPaste {
			if !time.Now().Before(deadline) {
				return "", false, incompleteTextPaste()
			}
			if reader.Buffered() == 0 {
				err := waitForPasteLine(opts.In, deadline)
				if errors.Is(err, errCaptureTimeout) {
					return "", false, incompleteTextPaste()
				}
				if err != nil {
					return "", false, err
				}
			}
		}
		b, err := reader.ReadByte()
		if err != nil {
			if inPaste && errors.Is(err, io.EOF) {
				return "", false, incompleteTextPaste()
			}
			readErr = err
			break
		}
		if inPaste {
			inPaste = !close.Match(terminalinput.PasteEnd, b)
			continue
		}
		if !framed && open.Match(terminalinput.PasteStart, b) {
			framed, inPaste = true, true
			deadline = time.Now().Add(terminalinput.PasteTime)
			continue
		}
		if !framed {
			if size == len(line) {
				tooLong = true
			} else {
				line[size] = b
				size++
			}
		}
		if b == '\n' {
			break
		}
	}

	input := string(line[:size])
	content := strings.TrimSuffix(strings.TrimSuffix(input, "\n"), "\r")
	// Preserve the existing single-byte answers for textual shortcut exercises.
	_, shortcut := exercise.KeyByteNotation(line[0])
	var notice string
	switch {
	case framed:
		notice = opts.Messages.UI().PasteControls
	case tooLong || len(content) > terminalinput.AnswerBytes || utf8.RuneCountInString(content) > terminalinput.AnswerRunes:
		notice = opts.Messages.InputTooLong(terminalinput.AnswerRunes, terminalinput.AnswerBytes)
	case strings.ContainsRune(content, '\x03') || strings.HasSuffix(content, "\x1b") && strings.Count(content, "\x1b") == 1:
		return input, true, readErr
	case shortcut && len(content) == 1:
		return input, false, readErr
	case !utf8.ValidString(content) || strings.ContainsFunc(content, func(r rune) bool {
		return r != '\t' && terminalinput.UnsafeRune(r)
	}):
		notice = opts.Messages.UI().PasteControls
	default:
		return input, false, readErr
	}
	if opts.Out != nil {
		_, _ = fmt.Fprintln(opts.Out, "\n"+notice)
	}
	return "", false, readErr
}

func incompleteTextPaste() error {
	return terminalOperationError{kind: i18n.TerminalPasteIncomplete, cause: errTextPasteIncomplete}
}
