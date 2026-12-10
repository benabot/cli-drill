package progress

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"time"

	"github.com/benabot/cli-drill/internal/storage"
)

type Progress struct {
	Version            int                     `json:"version"`
	CompletedExercises []string                `json:"completed_exercises"`
	ChapterScores      map[string]ChapterScore `json:"chapter_scores"`
	LastSession        *time.Time              `json:"last_session"`
	Streak             int                     `json:"streak"`
}

type ChapterScore struct {
	Attempts int `json:"attempts"`
	Correct  int `json:"correct"`
}

func (p Progress) ChaptersWithAttempts() int {
	count := 0
	for _, score := range p.ChapterScores {
		if score.Attempts > 0 {
			count++
		}
	}
	return count
}

func Default() Progress {
	return Progress{
		Version:            1,
		CompletedExercises: []string{},
		ChapterScores:      map[string]ChapterScore{},
		LastSession:        nil,
		Streak:             0,
	}
}

// These decoding-only types reject nulls that encoding/json otherwise silently
// turns into zero values. Omitted fields and nullable v1 containers stay valid.
type nonNullJSON struct{}

func (*nonNullJSON) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return errors.New("null is not allowed for a scalar progress value")
	}
	return nil
}

type scoreJSON struct {
	Attempts nonNullJSON `json:"attempts"`
	Correct  nonNullJSON `json:"correct"`
}

func (score *scoreJSON) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return errors.New("chapter score must be an object, got null")
	}
	type fields scoreJSON
	return json.Unmarshal(data, (*fields)(score))
}

// Allow substantial growth beyond the current corpus while bounding each read.
const maxProgressBytes = 16 << 20

func Load(path string) (Progress, error) {
	data, snapshot, err := storage.Read(path, maxProgressBytes)
	if err != nil {
		return Progress{}, &os.PathError{Op: "load progress", Path: path, Err: err}
	}
	if !snapshot.Exists() {
		return Default(), nil
	}
	state, err := decodeProgress(data)
	if err != nil {
		return Progress{}, &os.PathError{Op: "load progress", Path: path, Err: storage.ErrFormat}
	}
	return state, nil
}

func decodeProgress(data []byte) (Progress, error) {
	var structure struct {
		Version            nonNullJSON          `json:"version"`
		CompletedExercises []nonNullJSON        `json:"completed_exercises"`
		ChapterScores      map[string]scoreJSON `json:"chapter_scores"`
		Streak             nonNullJSON          `json:"streak"`
	}
	if err := json.Unmarshal(data, &structure); err != nil {
		return Progress{}, fmt.Errorf("invalid JSON structure: %w", err)
	}

	initial := Default()
	progress := &initial
	if err := json.Unmarshal(data, &progress); err != nil {
		return Progress{}, fmt.Errorf("invalid JSON: %w", err)
	}
	if progress == nil {
		return Progress{}, errors.New("expected a JSON object, got null")
	}
	if progress.Version != 1 {
		return Progress{}, fmt.Errorf("unsupported version %d (expected 1)", progress.Version)
	}
	if progress.ChapterScores == nil {
		progress.ChapterScores = map[string]ChapterScore{}
	}
	return *progress, nil
}

// Save calculates the next state from the same observation that authorizes
// replacement. The edit is called once, after the current format is recognized.
func Save(path string, edit func(*Progress) error, protected ...string) (Progress, error) {
	state, err := save(path, edit, protectedPath(protected))
	if err != nil {
		return state, &os.PathError{Op: "save progress", Path: path, Err: err}
	}
	return state, nil
}

func protectedPath(paths []string) string {
	if len(paths) == 0 {
		return ""
	}
	return paths[0]
}

func save(path string, edit func(*Progress) error, protected string) (Progress, error) {
	if err := storage.CheckDistinct(path, protected); err != nil {
		return Progress{}, err
	}
	data, snapshot, err := storage.ReadForUpdate(path, maxProgressBytes)
	if err != nil {
		return Progress{}, err
	}
	state := Default()
	if snapshot.Exists() {
		state, err = recognizeProgress(data)
		if err != nil {
			return Progress{}, err
		}
	}
	if err := edit(&state); err != nil {
		return Progress{}, err
	}
	data, err = json.MarshalIndent(state, "", "  ")
	if err != nil {
		return Progress{}, fmt.Errorf("encode progress: %w", storage.ErrFormat)
	}
	data = append(data, '\n')
	if len(data) > maxProgressBytes {
		return Progress{}, storage.ErrTooLarge
	}
	if _, err := recognizeProgress(data); err != nil {
		return Progress{}, err
	}
	_, err = snapshot.Replace(data, 0o700, protected)
	if err != nil && !storage.WasPublished(err) {
		return Progress{}, err
	}
	return state, err
}

// RecordAnswer persists one submitted answer using the v1 counting rules.
func RecordAnswer(path, chapterID, itemID string, correct bool, protected ...string) (Progress, error) {
	return Save(path, func(state *Progress) error {
		if state.ChapterScores[chapterID].Attempts == math.MaxInt {
			return storage.ErrCounterLimit
		}
		state.MarkCompleted(chapterID, itemID, correct)
		return nil
	}, protected...)
}

func (p *Progress) MarkCompleted(chapterID, itemID string, correct bool) {
	if p.Version == 0 {
		*p = Default()
	}
	if p.ChapterScores == nil {
		p.ChapterScores = map[string]ChapterScore{}
	}

	key := chapterID + "/" + itemID
	if correct && !contains(p.CompletedExercises, key) {
		p.CompletedExercises = append(p.CompletedExercises, key)
	}

	score := p.ChapterScores[chapterID]
	score.Attempts++
	if correct {
		score.Correct++
	}
	p.ChapterScores[chapterID] = score

	now := time.Now().UTC()
	p.LastSession = &now
}

func contains(values []string, needle string) bool {
	for _, value := range values {
		if value == needle {
			return true
		}
	}
	return false
}
