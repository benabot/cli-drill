package app

import (
	"io"
	"strings"
	"testing"
	"time"
)

func TestCapturePasteDiscardsAcrossLongGaps(t *testing.T) {
	for _, payload := range []string{"", "\x02\r\n\x16h\x03", strings.Repeat("é\x01", 32768)} {
		input := "\x1b[200~" + payload + "\x1b[20\x1b[201~\x16"
		pos := 0
		next := func(wait time.Duration) (byte, error) {
			if pos == len(input) || (pos >= len("\x1b[200~") && pos < len(input)-1 && wait > 0) {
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
