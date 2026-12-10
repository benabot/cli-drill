// Package storage implements bounded file access shared by the two JSON stores.
// The caller owns the format and must authorize each mutation before committing.
package storage

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"unicode/utf8"
)

var (
	ErrTarget       = errors.New("expected a regular file with one link")
	ErrFormat       = errors.New("file format is not recognized")
	ErrTooLarge     = errors.New("storage file exceeds the size limit")
	ErrUncertain    = errors.New("publication could not be verified; restart and inspect the saved file")
	ErrChanged      = errors.New("destination changed on disk; reload before saving")
	ErrCollision    = errors.New("progress and preferences refer to the same destination")
	ErrUnavailable  = errors.New("secure storage is unavailable on this platform")
	ErrCounterLimit = errors.New("chapter attempt counter is full")
	ErrMetadata     = errors.New("file permissions or ownership cannot be preserved")
)

func readBounded(r io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if int64(len(data)) > limit {
		return nil, ErrTooLarge
	}
	return data, err
}

// Object accepts one JSON object with unique, case-sensitive decoded keys.
func Object(data []byte) (map[string]json.RawMessage, error) {
	if !validJSONText(data) {
		return nil, ErrFormat
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	if token, err := decoder.Token(); err != nil || token != json.Delim('{') {
		return nil, ErrFormat
	}
	fields := make(map[string]json.RawMessage)
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return nil, ErrFormat
		}
		name, ok := token.(string)
		if !ok || fields[name] != nil {
			return nil, ErrFormat
		}
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return nil, ErrFormat
		}
		fields[name] = value
	}
	if token, err := decoder.Token(); err != nil || token != json.Delim('}') {
		return nil, ErrFormat
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, ErrFormat
	}
	return fields, nil
}

// encoding/json substitutes U+FFFD for unpaired UTF-16 escapes. Such inputs
// are unsuitable for a rewrite because an identifier could change silently.
func validJSONText(data []byte) bool {
	if !utf8.Valid(data) {
		return false
	}
	for i := 0; i+1 < len(data); i++ {
		if data[i] != '\\' {
			continue
		}
		i++
		if data[i] != 'u' || i+4 >= len(data) {
			continue // The JSON decoder diagnoses other malformed escapes.
		}
		unit, err := strconv.ParseUint(string(data[i+1:i+5]), 16, 16)
		i += 4
		if err != nil || unit >= 0xDC00 && unit <= 0xDFFF {
			return false
		}
		if unit < 0xD800 || unit > 0xDBFF {
			continue
		}
		if i+6 >= len(data) || string(data[i+1:i+3]) != "\\u" {
			return false
		}
		low, err := strconv.ParseUint(string(data[i+3:i+7]), 16, 16)
		if err != nil || low < 0xDC00 || low > 0xDFFF {
			return false
		}
		i += 6
	}
	return true
}

// PublishedError means the published entry was confirmed but removal of its
// temporary link failed. A submitted change must never be retried as unsaved.
type PublishedError struct{ cause error }

func (e *PublishedError) Error() string { return "file saved, but temporary link cleanup failed" }
func (e *PublishedError) Unwrap() error { return e.cause }

func WasPublished(err error) bool {
	var published *PublishedError
	return errors.As(err, &published)
}
