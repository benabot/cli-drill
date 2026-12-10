package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/benabot/cli-drill/internal/chapter"
	"github.com/benabot/cli-drill/internal/progress"
	"github.com/benabot/cli-drill/internal/tui"
)

const recordingHistory = `{"version":1,"completed_exercises":["retired/item"],"chapter_scores":{"retired":{"attempts":7,"correct":3}},"last_session":"2026-06-06T12:00:00Z","streak":4}`

func recordingFS() fstest.MapFS {
	var text strings.Builder
	text.WriteString("id: text\ntitle: Text\nitems:\n")
	for _, kind := range []string{"free-answer", "scenario", "multiple-choice", "simple-shell-sim"} {
		text.WriteString("  - id: " + kind + "\n    type: concept\n    exercise_type: " + kind + "\n    prompt: Command?\n    choices: [pwd, wrong]\n    answer:\n      primary: pwd\n")
	}
	return fstest.MapFS{
		"01-text.yaml": {Data: []byte(text.String())},
		"02-keys.yaml": {Data: []byte("id: keys\ntitle: Keys\nitems:\n  - id: ctrl-a\n    type: shortcut\n    exercise_type: key-sequence\n    prompt: Press Ctrl+A\n    answer:\n      primary: Ctrl+A\n")},
	}
}

func runRecordingCLI(path string, input io.Reader, args ...string) (string, error) {
	cmd := NewRootCommand(recordingFS())
	var output bytes.Buffer
	cmd.SetIn(input)
	cmd.SetOut(&output)
	cmd.SetErr(&output)
	cmd.SetArgs(append([]string{"--progress", path}, args...))
	err := cmd.Execute()
	return output.String(), err
}

func assertRecordingScore(t *testing.T, path, chapterID string, attempts, correct int, acquired ...string) progress.Progress {
	t.Helper()
	state, err := progress.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := state.ChapterScores[chapterID]; got != (progress.ChapterScore{Attempts: attempts, Correct: correct}) {
		t.Fatalf("%s: got %#v, want %d attempts/%d correct", chapterID, got, attempts, correct)
	}
	if state.ChapterScores["retired"] != (progress.ChapterScore{Attempts: 7, Correct: 3}) || state.Streak != 4 {
		t.Fatalf("historical results changed: %#v", state)
	}
	want := append([]string{"retired/item"}, acquired...)
	if !slices.Equal(state.CompletedExercises, want) {
		t.Fatalf("acquisitions: got %q, want %q", state.CompletedExercises, want)
	}
	return state
}

func TestCLIRecordsOnlySubmittedText(t *testing.T) {
	for _, tc := range []struct {
		name, input       string
		attempts, correct int
		acquired          []string
	}{
		{"empty EOF", "", 0, 0, nil},
		{"blank lines", "\n \n", 0, 0, nil},
		{"nonempty EOF", "pwd", 1, 1, []string{"text/free-answer"}},
		{"incorrect EOF", "wrong", 1, 0, nil},
		{"partial session", "pwd\n", 1, 1, []string{"text/free-answer"}},
		{"all text types", "pwd\nwrong\npwd\nwrong\n", 4, 2, []string{"text/free-answer", "text/multiple-choice"}},
		{"repeated enter", "\n\npwd\n\n\n", 1, 1, []string{"text/free-answer"}},
		{"escape before answer", "\x1b", 0, 0, nil},
		{"ctrl c before answer", "\x03", 0, 0, nil},
		{"escape after answer", "pwd\nunfinished\x1b\npwd\n", 1, 1, []string{"text/free-answer"}},
		{"ctrl c after answer", "pwd\nunfinished\x03", 1, 1, []string{"text/free-answer"}},
		{"ctrl c on a line", "pwd\nunfinished\x03\npwd\n", 1, 1, []string{"text/free-answer"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "progress.json")
			if err := os.WriteFile(path, []byte(recordingHistory), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := runRecordingCLI(path, strings.NewReader(tc.input), "train"); err != nil {
				t.Fatal(err)
			}
			assertRecordingScore(t, path, "text", tc.attempts, tc.correct, tc.acquired...)
			if tc.attempts == 0 {
				got, err := os.ReadFile(path)
				if err != nil || string(got) != recordingHistory {
					t.Fatalf("consultation/abandon rewrote history: %q (%v)", got, err)
				}
			}
		})
	}
}

func TestCLITextInputIgnoresEscapeSequences(t *testing.T) {
	for _, tc := range []struct{ name, line string }{
		{"left arrow", "\x1b[D\r\n"},
		{"right arrow", "\x1b[C\n"},
		{"up arrow", "\x1b[A\n"},
		{"down arrow", "\x1b[B\n"},
		{"application arrow", "\x1bOD\n"},
		{"modified arrow in an answer", "p\x1b[1;5Dwd\n"},
		{"function key", "\x1bOP\n"},
		{"meta key", "\x1bx\n"},
		{"terminal response", "\x1b]11;rgb:0000/0000/0000\x1b\\\n"},
		{"incomplete sequence", "\x1b[\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "progress.json")
			writeAppTestFileContent(t, path, recordingHistory)
			input := "pwd\n" + tc.line + "\npwd\n\x1b\npwd\n"
			out, err := runRecordingCLI(path, strings.NewReader(input), "train")
			if err != nil || !strings.Contains(out, "Session interrupted.\n") ||
				!strings.Contains(out, "Batch summary\nCorrect answers: 2/2") {
				t.Fatalf("unexpected text session: %v\n%s", err, out)
			}
			state := assertRecordingScore(t, path, "text", 2, 2, "text/free-answer", "text/scenario")
			if state.Version != 1 {
				t.Fatalf("unexpected progress version: %d", state.Version)
			}
		})
	}
}

func TestCLITextBatchMenuIgnoresEscapeSequences(t *testing.T) {
	for _, tc := range []struct{ name, action string }{
		{"explicit retry", "r\n"},
		{"blank line defaults to retry", "\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "progress.json")
			writeAppTestFileContent(t, path, recordingHistory)
			input := "wrong\npwd\npwd\npwd\n\x1b[D\nq\x1b[C\n" + tc.action + "pwd\n"
			out, err := runRecordingCLI(path, strings.NewReader(input), "train")
			if err != nil || !strings.Contains(out, "Batch summary\nCorrect answers: 3/4") ||
				!strings.Contains(out, "Review summary\nCorrect answers: 1/1") {
				t.Fatalf("unexpected batch menu: %v\n%s", err, out)
			}
			assertRecordingScore(t, path, "text", 5, 4, "text/scenario", "text/multiple-choice",
				"text/simple-shell-sim", "text/free-answer")
		})
	}
}

type recordingReader func([]byte) (int, error)

func (read recordingReader) Read(data []byte) (int, error) { return read(data) }

func TestCLIRecordsBeforeReadingAgain(t *testing.T) {
	allowSimulatedCapture(t)
	for _, chapterID := range []string{"text", "keys"} {
		t.Run(chapterID, func(t *testing.T) {
			acquired := "text/free-answer"
			if chapterID == "keys" {
				acquired = "keys/ctrl-a"
			}
			path := filepath.Join(t.TempDir(), "progress.json")
			if err := os.WriteFile(path, []byte(recordingHistory), 0o600); err != nil {
				t.Fatal(err)
			}
			interrupted := errors.New("input interrupted")
			reads := 0
			input := recordingReader(func(data []byte) (int, error) {
				reads++
				if reads == 1 {
					if chapterID == "keys" {
						return copy(data, "\x01"), nil
					}
					return copy(data, "pwd\n"), nil
				}
				assertRecordingScore(t, path, chapterID, 1, 1, acquired)
				return 0, interrupted
			})
			if _, err := runRecordingCLI(path, input, "train", chapterID); !errors.Is(err, interrupted) {
				t.Fatalf("lost input error: %v", err)
			}
			assertRecordingScore(t, path, chapterID, 1, 1, acquired)
		})
	}
}

func TestCLIKeyRecordingDoesNotCountControls(t *testing.T) {
	allowSimulatedCapture(t)
	for _, tc := range []struct {
		name, input       string
		attempts, correct int
	}{
		{"help and enter", "h\n\x1b", 0, 0},
		{"validated then escape", "\x01\x1b", 1, 1},
		{"retry and solution", "Xsr\x01\x1b", 2, 1},
		{"review missed", "X\n\n\x01\x1b", 2, 1},
		{"repeated feedback enter", "\x01\n\n\n", 1, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "progress.json")
			if err := os.WriteFile(path, []byte(recordingHistory), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := runRecordingCLI(path, strings.NewReader(tc.input), "train", "keys"); err != nil {
				t.Fatal(err)
			}
			var acquired []string
			if tc.correct > 0 {
				acquired = []string{"keys/ctrl-a"}
			}
			assertRecordingScore(t, path, "keys", tc.attempts, tc.correct, acquired...)
		})
	}
}

func TestRecordingKeepsV1StatsAndReset(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	if err := os.WriteFile(path, []byte(recordingHistory), 0o600); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := runRecordingCLI(path, strings.NewReader("pwd\npwd\npwd\npwd\n"), "train", "text", "--all"); err != nil {
			t.Fatal(err)
		}
	}
	assertRecordingScore(t, path, "text", 8, 8,
		"text/free-answer", "text/scenario", "text/multiple-choice", "text/simple-shell-sim")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil || len(fields) != 5 || string(fields["version"]) != "1" {
		t.Fatalf("v1 schema changed: %s (%v)", data, err)
	}
	stats, err := runRecordingCLI(path, strings.NewReader(""), "stats")
	if err != nil || stats != "Active acquired (beginner, enabled CLI modules): 4/5\nHistorical totals (all sessions)\nCompleted exercises: 5\nChapters with attempts: 2\nStreak: 4\n" {
		t.Fatalf("stats: %q (%v)", stats, err)
	}
	if _, err := runRecordingCLI(path, strings.NewReader(""), "reset"); err == nil {
		t.Fatal("reset must require confirmation")
	}
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, data) {
		t.Fatalf("unconfirmed reset changed progress: %v", err)
	}
	if _, err := runRecordingCLI(path, strings.NewReader(""), "reset", "--yes"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("confirmed reset: %v", err)
	}
}

func TestCLIPropagatesSaveFailure(t *testing.T) {
	allowSimulatedCapture(t)
	for _, tc := range []struct{ chapter, input string }{{"text", "pwd\n"}, {"keys", "\x01"}} {
		t.Run(tc.chapter, func(t *testing.T) {
			dir := t.TempDir()
			path, target := filepath.Join(dir, "progress.json"), filepath.Join(dir, "target.json")
			if err := os.WriteFile(target, []byte(recordingHistory), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(target, path); err != nil {
				t.Fatal(err)
			}
			output, err := runRecordingCLI(path, strings.NewReader(tc.input), "train", tc.chapter)
			if err == nil || !strings.Contains(err.Error(), "Progress could not be loaded") {
				t.Fatalf("lost storage error: %v", err)
			}
			if strings.Contains(output, "Correct.") {
				t.Fatal("success feedback appeared before a failed save")
			}
			if got, err := os.ReadFile(target); err != nil || string(got) != recordingHistory {
				t.Fatalf("save failure changed target: %q (%v)", got, err)
			}
		})
	}
}

func TestCLIAbandonDoesNotCreateProgress(t *testing.T) {
	allowSimulatedCapture(t)
	for _, tc := range []struct{ chapter, input string }{
		{"text", ""}, {"text", "\n \n"}, {"text", "\x1b"}, {"text", "\x03"},
		{"keys", ""}, {"keys", "h\n\x1b"},
	} {
		t.Run(tc.chapter+"/"+tc.input, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "new", "progress.json")
			if _, err := runRecordingCLI(path, strings.NewReader(tc.input), "train", tc.chapter); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(filepath.Dir(path)); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("abandon created a progress directory: %v", err)
			}
		})
	}
}

func TestTUIKeyIntentPersistsBeforeReturningToTUI(t *testing.T) {
	allowSimulatedCapture(t)
	path := filepath.Join(t.TempDir(), "progress.json")
	if err := os.WriteFile(path, []byte(recordingHistory), 0o600); err != nil {
		t.Fatal(err)
	}
	calls := 0
	restore := stubTUIRunner(func(opts tui.Options) (tui.Result, error) {
		calls++
		if opts.ProgressPath != path {
			t.Fatalf("TUI progress path changed: %s", opts.ProgressPath)
		}
		if calls == 1 {
			selected, _ := findChapter(opts.Chapters, "keys")
			filter := chapter.SessionFilter{Difficulty: chapter.DifficultyBeginner}
			return tui.Result{CaptureChapter: filter.Prepare(selected, chapter.KeyExercises, "", nil)}, nil
		}
		assertRecordingScore(t, path, "keys", 1, 1, "keys/ctrl-a")
		return tui.Result{}, nil
	})
	defer restore()
	if _, err := runRecordingCLI(path, strings.NewReader("\x01\x1b")); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("expected a return to TUI, got %d launches", calls)
	}
}

func TestCLIRefusesForeignProgressOnAnswer(t *testing.T) {
	isolateChapterHome(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "training.backup")
	foreign := `{"version":1,"other":"FOREIGN-PAYLOAD"}`
	writeAppTestFileContent(t, path, foreign)
	writeAppTestFileContent(t, filepath.Join(dir, "neighbor"), "untouched")
	before, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	out, err := runRecordingCLI(path, strings.NewReader("pwd\n"), "train")
	if err == nil || !strings.Contains(err.Error(), "not recognized") ||
		strings.Contains(out+err.Error(), "FOREIGN-PAYLOAD") || strings.Contains(out, "Batch summary") {
		t.Fatalf("unexpected result: %v\n%s", err, out)
	}
	after, err := os.Lstat(path)
	if err != nil || !os.SameFile(before, after) {
		t.Fatalf("destination identity changed: %v", err)
	}
	assertPreferencesBytes(t, path, []byte(foreign))
	assertPreferencesBytes(t, filepath.Join(dir, "neighbor"), []byte("untouched"))
	if _, err := os.Lstat(filepath.Join(dir, "preferences.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected preferences: %v", err)
	}
}
