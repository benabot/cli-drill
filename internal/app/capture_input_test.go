package app

import (
	"io"
	"strings"
	"testing"
	"time"
)

func TestCapturePasteDiscardsWithinDeadline(t *testing.T) {
	for _, payload := range []string{"", "\x02\r\n\x16h\x03", strings.Repeat("é\x01", 32768)} {
		input := "\x1b[200~" + payload + "\x1b[20\x1b[201~\x16"
		pos := 0
		next := func(wait time.Duration) (byte, error) {
			if pos == len(input) {
				return 0, io.EOF
			}
			b := input[pos]
			pos++
			return b, nil
		}
		if got, err := readCaptureKey(next); got != "" || err != nil || pos != len(input)-1 {
			t.Fatalf("paste was not drained (cursor %d of %d, key %q, err %v)", pos, len(input)-1, got, err)
		}
		if got, err := readCaptureKey(next); got != "Ctrl+V" || err != nil {
			t.Fatalf("actual shortcut after paste: %q, %v", got, err)
		}
	}
}

func TestCapturePasteInterruptedDoesNotResume(t *testing.T) {
	for _, input := range []string{"\x1b[20", "\x1b[200~", "\x1b[200~\x02\r\x1b[201"} {
		reader := strings.NewReader(input)
		if got, err := readCaptureKey(func(time.Duration) (byte, error) { return reader.ReadByte() }); got != "" || err == nil {
			t.Fatalf("incomplete frame was treated as safe to resume: %q, %v", got, err)
		}
	}
}

func TestCaptureTimedOutFrameNeverProducesNextKey(t *testing.T) {
	for _, input := range []string{"\x1b[200~", "\x1b]title", "\x1b[111111"} {
		reader := strings.NewReader(input + "\x02\r")
		read := 0
		got, err := readCaptureKey(func(wait time.Duration) (byte, error) {
			if read >= len(input) && wait > 0 {
				return 0, errCaptureTimeout
			}
			read++
			return reader.ReadByte()
		})
		if got != "" || err == nil || read != len(input) {
			t.Errorf("expected an interrupted sequence at %d bytes, got %q and %v after %d", len(input), got, err, read)
		}
	}
}
