package progress

import (
	"os"
	"strings"

	"github.com/benabot/cli-drill/internal/storage"
)

var (
	ErrResetTarget      = storage.ErrTarget
	ErrResetFormat      = storage.ErrFormat
	ErrResetChanged     = storage.ErrChanged
	ErrResetUnavailable = storage.ErrUnavailable
)

func recognizeResetProgress(data []byte) error {
	_, err := recognizeProgress(data)
	return err
}

func recognizeProgress(data []byte) (Progress, error) {
	fields, err := storage.Object(data)
	if err != nil || len(fields) != 5 || fields["version"] == nil ||
		fields["completed_exercises"] == nil || fields["chapter_scores"] == nil ||
		fields["last_session"] == nil || fields["streak"] == nil {
		return Progress{}, storage.ErrFormat
	}
	state, err := decodeProgress(data)
	if err != nil || state.Streak < 0 {
		return Progress{}, storage.ErrFormat
	}
	for _, key := range state.CompletedExercises {
		// Historical chapter and item IDs could themselves contain slashes.
		if len(key) < 3 || !strings.Contains(key[1:len(key)-1], "/") {
			return Progress{}, storage.ErrFormat
		}
	}
	if string(fields["chapter_scores"]) == "null" {
		return state, nil
	}
	chapters, err := storage.Object(fields["chapter_scores"])
	if err != nil {
		return Progress{}, storage.ErrFormat
	}
	for chapterID, raw := range chapters {
		score, err := storage.Object(raw)
		counters := state.ChapterScores[chapterID]
		if err != nil || chapterID == "" || len(score) != 2 || score["attempts"] == nil || score["correct"] == nil ||
			counters.Correct < 0 || counters.Correct > counters.Attempts {
			return Progress{}, storage.ErrFormat
		}
	}
	return state, nil
}

// Reset checks the format explicitly before deleting. Absence is idempotent.
func Reset(path string, protected ...string) error {
	if err := storage.Remove(path, maxProgressBytes, protectedPath(protected), recognizeResetProgress); err != nil {
		return &os.PathError{Op: "reset progress", Path: path, Err: err}
	}
	return nil
}
