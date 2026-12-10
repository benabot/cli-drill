package storage

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestReadBounded(t *testing.T) {
	for _, size := range []int{0, 7, 8, 9} {
		input := strings.NewReader(strings.Repeat("x", size))
		data, err := readBounded(input, 8)
		if size > 8 {
			if !errors.Is(err, ErrTooLarge) || data != nil {
				t.Fatalf("oversized reader: %d bytes, %v", len(data), err)
			}
		} else if err != nil || len(data) != size {
			t.Fatalf("length %d: read %d bytes, %v", size, len(data), err)
		}
	}

	// The stream can contain more data than the size seen during inspection.
	stream := strings.NewReader(strings.Repeat("x", 1024))
	if _, err := readBounded(stream, 8); !errors.Is(err, ErrTooLarge) || stream.Len() != 1024-9 {
		t.Fatalf("bounded reader consumed more than limit plus one: %d bytes left, %v", stream.Len(), err)
	}
}

func FuzzReadBounded(f *testing.F) {
	f.Add([]byte("abcd"), uint16(4))
	f.Add([]byte("abcd"), uint16(3))
	f.Fuzz(func(t *testing.T, data []byte, limit uint16) {
		reader := bytes.NewReader(data)
		got, err := readBounded(reader, int64(limit))
		if len(data) <= int(limit) {
			if err != nil || !bytes.Equal(got, data) {
				t.Fatalf("bounded read lost bytes: %v", err)
			}
		} else if !errors.Is(err, ErrTooLarge) || got != nil || len(data)-reader.Len() != int(limit)+1 {
			t.Fatal("bounded read exceeded limit or returned partial bytes")
		}
	})
}
