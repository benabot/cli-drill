//go:build darwin || linux

package progress

import (
	"encoding/json"
	"errors"
	"io"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/benabot/cli-drill/internal/storage"
)

func TestSaveReplacesFileWithoutTruncatingPreviousInode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	original := []byte(emptyProgressV1)
	writeFixture(t, path, original)
	reader, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	if err := saveTestState(path, Default()); err != nil {
		t.Fatal(err)
	}
	oldBytes, err := io.ReadAll(reader)
	if err != nil || string(oldBytes) != string(original) {
		t.Fatalf("old inode was truncated: %q (%v)", oldBytes, err)
	}
	oldInfo, err := reader.Stat()
	if err != nil {
		t.Fatal(err)
	}
	newInfo, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if os.SameFile(oldInfo, newInfo) {
		t.Fatal("Save did not atomically replace the file")
	}
}

func TestSaveRefusesSymlinkWithoutChangingItsTarget(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target.json")
	path := filepath.Join(dir, "progress.json")
	original := []byte(emptyProgressV1)
	writeFixture(t, target, original)
	if err := os.Symlink("target.json", path); err != nil {
		t.Fatal(err)
	}
	if err := saveTestState(path, Default()); err == nil {
		t.Fatal("expected explicit error for symlink destination")
	}
	link, err := os.Readlink(path)
	if err != nil || link != "target.json" {
		t.Fatalf("link was replaced: %q (%v)", link, err)
	}
	assertFileBytes(t, target, original)
}

func TestPermissionErrorsPreserveData(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root bypasses Unix permission checks")
	}
	for _, mode := range []os.FileMode{0o400, 0o444} {
		t.Run("read only "+mode.String(), func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "progress.json")
			original := []byte(emptyProgressV1)
			writeFixture(t, path, original)
			if err := os.Chmod(path, mode); err != nil {
				t.Fatal(err)
			}
			if _, err := Load(path); err != nil {
				t.Fatalf("read-only file must remain readable: %v", err)
			}
			if err := saveTestState(path, Default()); !errors.Is(err, os.ErrPermission) {
				t.Errorf("Save must respect write permission: %v", err)
			}
			assertFileBytes(t, path, original)
			assertNoTemporaryFiles(t, filepath.Dir(path), "progress.json")
		})
	}
	t.Run("read", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "progress.json")
		original := []byte(emptyProgressV1)
		writeFixture(t, path, original)
		if err := os.Chmod(path, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(path, 0o600) })
		if _, err := Load(path); !errors.Is(err, os.ErrPermission) {
			t.Fatalf("expected read permission error: %v", err)
		}
		if err := saveTestState(path, Default()); !errors.Is(err, os.ErrPermission) {
			t.Fatalf("Save must refuse an unreadable file: %v", err)
		}
		if err := os.Chmod(path, 0o600); err != nil {
			t.Fatal(err)
		}
		assertFileBytes(t, path, original)
		assertNoTemporaryFiles(t, filepath.Dir(path), "progress.json")
	})
	t.Run("create temporary file", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "progress.json")
		original := []byte(emptyProgressV1)
		writeFixture(t, path, original)
		if err := os.Chmod(dir, 0o500); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
		if err := saveTestState(path, Default()); !errors.Is(err, os.ErrPermission) {
			t.Fatalf("expected write permission error: %v", err)
		}
		assertFileBytes(t, path, original)
		assertNoTemporaryFiles(t, dir, "progress.json")
	})
}

func TestSavePermissions(t *testing.T) {
	t.Run("new file is private", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "progress.json")
		if err := saveTestState(path, Default()); err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Fatalf("new file permissions = %o, want 600", info.Mode().Perm())
		}
	})
	for _, mode := range []os.FileMode{0o600, 0o640, 0o644} {
		t.Run(mode.String(), func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "progress.json")
			writeFixture(t, path, []byte(emptyProgressV1))
			if err := os.Chmod(path, mode); err != nil {
				t.Fatal(err)
			}
			if err := saveTestState(path, Default()); err != nil {
				t.Fatal(err)
			}
			info, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			if info.Mode().Perm() != mode {
				t.Fatalf("permissions changed: %o, want %o", info.Mode().Perm(), mode)
			}
		})
	}
}

func TestRecordAnswerRefusesUnrecognizedFiles(t *testing.T) {
	for name, content := range map[string]string{
		"text":                    "data",
		"foreign JSON":            `{"project":"sample"}`,
		"empty object":            `{}`,
		"version alone":           `{"version":1}`,
		"unknown field":           `{"version":1,"completed_exercises":[],"chapter_scores":{},"last_session":null,"streak":0,"notes":[]}`,
		"duplicate field":         `{"version":1,"completed_exercises":[],"chapter_scores":{},"last_session":null,"streak":0,"streak":1}`,
		"duplicate score field":   `{"version":1,"completed_exercises":[],"chapter_scores":{"old":{"attempts":2,"correct":1,"correct":0}},"last_session":null,"streak":0}`,
		"partial":                 `{"version":1,"completed_exercises":[]}`,
		"unknown version":         `{"version":2,"completed_exercises":[],"chapter_scores":{},"last_session":null,"streak":0}`,
		"preferences":             `{"version":1,"enabled_tools":["git"],"default_difficulty":"beginner","language":"fr"}`,
		"invalid escaped Unicode": `{"version":1,"completed_exercises":["old/\uD800"],"chapter_scores":{},"last_session":null,"streak":0}`,
		"inconsistent counters":   `{"version":1,"completed_exercises":[],"chapter_scores":{"old":{"attempts":1,"correct":2}},"last_session":null,"streak":0}`,
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "training.backup")
			writeFixture(t, path, []byte(content))
			neighbor := filepath.Join(dir, "neighbor")
			writeFixture(t, neighbor, []byte("neighbor"))
			before, err := os.Lstat(path)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := RecordAnswer(path, "lesson", "item", true); !errors.Is(err, storage.ErrFormat) {
				t.Fatalf("unexpected result: %v", err)
			}
			after, err := os.Lstat(path)
			if err != nil || !os.SameFile(before, after) {
				t.Fatalf("changed file identity: %v", err)
			}
			assertFileBytes(t, path, []byte(content))
			assertFileBytes(t, neighbor, []byte("neighbor"))
			assertNoTemporaryFiles(t, dir, "neighbor", "training.backup")
		})
	}
}

func TestSaveRejectsConflictingRecordAnswer(t *testing.T) {
	path := filepath.Join(t.TempDir(), "training")
	writeFixture(t, path, []byte(emptyProgressV1))
	_, err := Save(path, func(state *Progress) error {
		state.MarkCompleted("lesson", "first", true)
		_, err := RecordAnswer(path, "lesson", "second", true)
		return err
	})
	if !errors.Is(err, storage.ErrChanged) {
		t.Fatalf("stale edit: %v", err)
	}
	saved, err := Load(path)
	if err != nil || !reflect.DeepEqual(saved.CompletedExercises, []string{"lesson/second"}) ||
		saved.ChapterScores["lesson"] != (ChapterScore{Attempts: 1, Correct: 1}) {
		t.Fatalf("concurrent answer was lost: %#v (%v)", saved, err)
	}
}

func TestRecordAnswerRefusesSaturatedCounter(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress")
	value := Default()
	value.ChapterScores["old"] = ChapterScore{Attempts: math.MaxInt, Correct: math.MaxInt}
	if err := saveTestState(path, value); err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, correct := range []bool{false, true} {
		if _, err := RecordAnswer(path, "old", "new", correct); !errors.Is(err, storage.ErrCounterLimit) {
			t.Fatalf("counter overflow guard: %v", err)
		}
		assertFileBytes(t, path, original)
	}
}

func TestRecordAnswerPreservesHistoricalNullableContainers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress")
	writeFixture(t, path, []byte(`{"version":1,"completed_exercises":null,"chapter_scores":null,"last_session":null,"streak":8}`))
	got, err := RecordAnswer(path, "lesson", "item", false)
	if err != nil || got.ChapterScores["lesson"] != (ChapterScore{Attempts: 1}) ||
		got.CompletedExercises != nil || got.LastSession == nil || got.Streak != 8 {
		t.Fatalf("historical state changed unexpectedly: %#v (%v)", got, err)
	}
}

func FuzzRecognizeProgress(f *testing.F) {
	f.Add([]byte(emptyProgressV1))
	f.Add([]byte(`{"version":1,"completed_exercises":["retired/\uD83D\uDE00"],"chapter_scores":{"retired":{"attempts":1,"correct":1}},"last_session":null,"streak":0}`))
	f.Add([]byte(`{"version":1,"completed_exercises":[]}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		state, err := recognizeProgress(data)
		if err != nil {
			return
		}
		encoded, err := json.Marshal(state)
		if err != nil {
			t.Fatal(err)
		}
		loaded, err := recognizeProgress(encoded)
		if err != nil || !reflect.DeepEqual(state, loaded) {
			t.Fatalf("accepted state does not round trip: %v", err)
		}
	})
}

func TestProgressStorageLimit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "training")
	content := emptyProgressV1 + strings.Repeat(" ", maxProgressBytes-len(emptyProgressV1))
	writeFixture(t, path, []byte(content))
	if _, err := Load(path); err != nil {
		t.Fatalf("progress exactly at limit: %v", err)
	}
	if err := os.Truncate(path, maxProgressBytes+1); err != nil {
		t.Fatal(err)
	}
	before, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	_, loadErr := Load(path)
	_, saveErr := RecordAnswer(path, "lesson", "item", true)
	for _, err := range []error{loadErr, saveErr, Reset(path)} {
		if !errors.Is(err, storage.ErrTooLarge) {
			t.Fatalf("progress exceeds the limit: %v", err)
		}
	}
	after, err := os.Lstat(path)
	if err != nil || !os.SameFile(before, after) || after.Size() != maxProgressBytes+1 {
		t.Fatalf("oversized file was changed: %v", err)
	}
}
