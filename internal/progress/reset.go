package progress

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"
)

var (
	ErrResetTarget      = errors.New("reset requires a valid path to a regular file with one link")
	ErrResetFormat      = errors.New("target is not recognized as CLI-Drill v1 progress")
	ErrResetChanged     = errors.New("target changed during reset")
	ErrResetUnavailable = errors.New("secure reset is unavailable on this platform")
)

func recognizeResetProgress(data []byte) error {
	if !utf8.Valid(data) {
		return ErrResetFormat
	}
	// Load's defaults and acceptance of unknown keys are for reading only.
	state, err := decodeProgress(data)
	if err != nil {
		return ErrResetFormat
	}
	fields, ok := resetObject(data)
	if !ok || (fields["completed_exercises"] == nil && fields["chapter_scores"] == nil) {
		return ErrResetFormat
	}
	for name := range fields {
		switch name {
		case "version", "completed_exercises", "chapter_scores", "last_session", "streak":
		default:
			return ErrResetFormat
		}
	}
	for _, key := range state.CompletedExercises {
		chapterID, itemID, _ := strings.Cut(key, "/")
		if chapterID == "" || itemID == "" {
			return ErrResetFormat
		}
	}
	if len(state.ChapterScores) > 0 {
		chapters, ok := resetObject(fields["chapter_scores"])
		if !ok {
			return ErrResetFormat
		}
		for chapterID, raw := range chapters {
			score, ok := resetObject(raw)
			if !ok || chapterID == "" {
				return ErrResetFormat
			}
			for name := range score {
				if name != "attempts" && name != "correct" {
					return ErrResetFormat
				}
			}
		}
	}
	return nil
}

// decodeProgress has already validated the JSON and its field types. Keep the
// raw keys here so reset can reject duplicates and non-canonical field names.
func resetObject(data []byte) (map[string]json.RawMessage, bool) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	if token, err := decoder.Token(); err != nil || token != json.Delim('{') {
		return nil, false
	}
	fields := make(map[string]json.RawMessage)
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return nil, false
		}
		name, ok := token.(string)
		if !ok || fields[name] != nil {
			return nil, false
		}
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return nil, false
		}
		fields[name] = value
	}
	return fields, true
}
