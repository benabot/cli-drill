package progress

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestLoadMissingFileDoesNotWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "progress.json")
	got, err := Load(path)
	if err != nil || !reflect.DeepEqual(got, Default()) {
		t.Fatalf("Load missing file = %#v, %v", got, err)
	}
	if _, err := os.Stat(filepath.Dir(path)); !os.IsNotExist(err) {
		t.Fatalf("Load created a directory: %v", err)
	}
}

func TestSaveAndLoadProgress(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	progress := Default()
	progress.MarkCompleted("01-raccourcis-terminal", "ctrl-a", true)

	if err := saveTestState(path, progress); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if len(loaded.CompletedExercises) != 1 {
		t.Fatalf("expected 1 completed exercise, got %#v", loaded.CompletedExercises)
	}
	if loaded.ChapterScores["01-raccourcis-terminal"].Correct != 1 {
		t.Fatalf("unexpected score: %#v", loaded.ChapterScores)
	}
}

func TestLoadHistoricalDefaults(t *testing.T) {
	for _, input := range []string{`{}`, `{"version":1}`, `{"version":1,"chapter_scores":null}`} {
		t.Run(input, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "progress.json")
			writeFixture(t, path, []byte(input))
			got, err := Load(path)
			if err != nil || !reflect.DeepEqual(got, Default()) {
				t.Fatalf("Load sparse historical JSON = %#v, %v", got, err)
			}
			assertFileBytes(t, path, []byte(input))
		})
	}
}

func TestHistoricalProgressRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	when := time.Date(2026, 6, 6, 12, 30, 0, 0, time.UTC)
	want := Progress{
		Version:            1,
		CompletedExercises: []string{"retired-chapter/old-item", "01-raccourcis-terminal/ctrl-a"},
		ChapterScores: map[string]ChapterScore{
			"retired-chapter":        {Attempts: 7, Correct: 3},
			"01-raccourcis-terminal": {Attempts: 2, Correct: 1},
		},
		LastSession: &when,
		Streak:      4,
	}
	// Literal version-1 data, independent of the current serializer.
	original := []byte(`{"version":1,"completed_exercises":["retired-chapter/old-item","01-raccourcis-terminal/ctrl-a"],"chapter_scores":{"retired-chapter":{"attempts":7,"correct":3},"01-raccourcis-terminal":{"attempts":2,"correct":1}},"last_session":"2026-06-06T12:30:00Z","streak":4}`)
	writeFixture(t, path, original)
	loaded, err := Load(path)
	if err != nil || !reflect.DeepEqual(loaded, want) {
		t.Fatalf("historical Load = %#v, %v", loaded, err)
	}
	assertFileBytes(t, path, original)
	if err := saveTestState(path, loaded); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("round trip lost historical fields: %#v, %v", got, err)
	}
	written, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(written, &fields); err != nil || len(fields) != 5 {
		t.Fatalf("JSON schema changed: %s (%v)", written, err)
	}
	if !bytes.HasSuffix(written, []byte("\n")) {
		t.Fatal("missing historical trailing newline")
	}
	assertNoTemporaryFiles(t, filepath.Dir(path), "progress.json")
}

func TestInvalidProgressIsNeverOverwritten(t *testing.T) {
	for _, input := range []string{"", "{", "null", "[]", `{"version":2}`, `{"version":0}`, `{"version":1,"chapter_scores":"wrong type"}`, `{"version":1} {}`} {
		t.Run(input, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "progress.json")
			writeFixture(t, path, []byte(input))
			if _, err := Load(path); err == nil || !strings.Contains(err.Error(), path) {
				t.Errorf("Load must return a contextual error: %v", err)
			}
			if err := saveTestState(path, Default()); err == nil {
				t.Error("Save must refuse an invalid existing file")
			}
			assertFileBytes(t, path, []byte(input))
			assertNoTemporaryFiles(t, dir, "progress.json")
		})
	}
}

func TestReadErrorDoesNotRemovePath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("expected a read error for a directory")
	}
	if err := saveTestState(path, Default()); err == nil {
		t.Fatal("expected a save error for a directory")
	}
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		t.Fatalf("directory was removed: %v", err)
	}
}

func TestSaveErrorsBeforeReplacement(t *testing.T) {
	for _, invalidVersion := range []int{0, 2} {
		t.Run("version="+strconv.Itoa(invalidVersion), func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "progress.json")
			original := []byte(emptyProgressV1)
			writeFixture(t, path, original)
			invalid := Default()
			invalid.Version = invalidVersion
			if err := saveTestState(path, invalid); err == nil {
				t.Error("expected unsupported version error")
			}
			assertFileBytes(t, path, original)
			assertNoTemporaryFiles(t, filepath.Dir(path), "progress.json")
		})
	}
	t.Run("serialization", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "progress.json")
		original := []byte(emptyProgressV1)
		writeFixture(t, path, original)
		invalid := Default()
		when := time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)
		invalid.LastSession = &when
		if err := saveTestState(path, invalid); err == nil {
			t.Fatal("expected JSON serialization error")
		}
		assertFileBytes(t, path, original)
		assertNoTemporaryFiles(t, filepath.Dir(path), "progress.json")
	})
	t.Run("parent is a file", func(t *testing.T) {
		parent := filepath.Join(t.TempDir(), "parent")
		writeFixture(t, parent, []byte("keep"))
		if err := saveTestState(filepath.Join(parent, "progress.json"), Default()); err == nil {
			t.Fatal("expected path error")
		}
		assertFileBytes(t, parent, []byte("keep"))
	})
}

func TestSaveCreatesParentDirectories(t *testing.T) {
	base := filepath.Join(t.TempDir(), "existing")
	if err := os.Mkdir(base, 0o750); err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(base)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(base, "new", "nested", "progress.json")
	if err := saveTestState(path, Default()); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil || !reflect.DeepEqual(got, Default()) {
		t.Fatalf("creation: %#v, %v", got, err)
	}
	assertNoTemporaryFiles(t, filepath.Dir(path), "progress.json")
	for target, allowed := range map[string]os.FileMode{
		base: before.Mode().Perm(), filepath.Join(base, "new"): 0o700,
		filepath.Dir(path): 0o700, path: 0o600,
	} {
		info, err := os.Stat(target)
		if err != nil {
			t.Fatal(err)
		}
		if mode := info.Mode().Perm(); mode != allowed {
			t.Errorf("%s has mode %04o, want %04o", target, mode, allowed)
		}
	}
}

func saveTestState(path string, value Progress) error {
	_, err := Save(path, func(state *Progress) error {
		*state = value
		return nil
	})
	return err
}

func writeFixture(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func assertFileBytes(t *testing.T, path string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("original file changed: got %q, want %q (%v)", got, want, err)
	}
}

func assertNoTemporaryFiles(t *testing.T, dir string, want ...string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != len(want) {
		t.Fatalf("unexpected directory entries: %v, want %v", entries, want)
	}
	for i, entry := range entries {
		if entry.Name() != want[i] {
			t.Fatalf("unexpected directory entries: %v, want %v", entries, want)
		}
	}
}
