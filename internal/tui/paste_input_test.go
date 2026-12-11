package tui

import (
	"bufio"
	"bytes"
	"io"
	"strings"
	"testing"
	"testing/iotest"
	"unicode/utf8"

	"github.com/benabot/clisati/internal/terminalinput"
)

func TestTerminalInputPreservesFragmentedUTF8(t *testing.T) {
	reader := &pasteInput{src: bufio.NewReader(iotest.OneByteReader(strings.NewReader("é")))}
	var dst [256]byte
	n, err := reader.read(dst[:])
	if got := string(dst[:n]); err != nil || got != "é" {
		t.Fatalf("ordinary input split a rune: %q, %v", got, err)
	}
}

func TestTerminalInputAssemblesFragmentedPaste(t *testing.T) {
	frame := terminalinput.PasteStart + "wd" + terminalinput.PasteEnd
	// Force a read boundary after each byte, including between ESC and '['.
	reader := &pasteInput{src: bufio.NewReader(iotest.OneByteReader(strings.NewReader(frame + "\r")))}
	var dst [256]byte
	n, err := reader.read(dst[:])
	if got := string(dst[:n]); err != nil || got != frame {
		t.Fatalf("fragmented paste = %q, %v; want %q", got, err, frame)
	}
	n, err = reader.read(dst[:])
	if got := string(dst[:n]); err != nil || got != "\r" {
		t.Fatalf("key after fragmented paste = %q, %v; want Enter", got, err)
	}
}

func FuzzPasteInput(f *testing.F) {
	f.Add([]byte("printf 'été' | wc -l"))
	f.Add([]byte("\xff\x1b[20\r\n\x03"))
	f.Add(bytes.Repeat([]byte("é"), terminalinput.AnswerRunes))
	f.Add(bytes.Repeat([]byte("é"), terminalinput.AnswerRunes+1))
	f.Fuzz(func(t *testing.T, data []byte) {
		// Avoid an embedded end marker, which is an actual frame boundary.
		if bytes.Contains(data, []byte(terminalinput.PasteEnd)) {
			return
		}
		body := data
		source := terminalinput.PasteStart + string(body) + terminalinput.PasteEnd + "q"
		reader := &pasteInput{src: bufio.NewReaderSize(strings.NewReader(source), 128)}
		var dst [256]byte
		var forwarded bytes.Buffer
		for {
			n, err := reader.read(dst[:])
			forwarded.Write(dst[:n])
			if err == io.EOF {
				break
			}
			if err != nil || n == 0 || forwarded.Len() > terminalinput.AnswerBytes+13 {
				t.Fatalf("unexpected stream: %d bytes, %v", forwarded.Len(), err)
			}
		}
		want := string(body)
		switch {
		case len(body) > terminalinput.AnswerBytes:
			want = pasteSizeSignal
		case !utf8.Valid(body) || strings.ContainsRune(want, utf8.RuneError) || want == pasteSizeSignal || want == pasteTimeSignal:
			want = "\x00"
		}
		if forwarded.String() != terminalinput.PasteStart+want+terminalinput.PasteEnd+"q" {
			t.Fatalf("framing lost the payload or the following key")
		}
	})
}
