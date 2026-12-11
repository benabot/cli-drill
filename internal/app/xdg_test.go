//go:build unix

package app

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/benabot/clisati/internal/progress"
	"github.com/benabot/clisati/internal/storage"
)

func TestCLIWithoutAbsoluteDataHome(t *testing.T) {
	dir := t.TempDir()
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(cwd); err != nil {
			t.Error(err)
		}
	})
	t.Setenv("HOME", "")
	t.Setenv("XDG_DATA_HOME", "relative")

	for _, tc := range []struct {
		args     []string
		wantFail bool
		wantWarn bool
	}{
		{args: []string{"--help"}},
		{args: []string{"chapters"}},
		{args: []string{"completion", "fish"}},
		{args: []string{"prefs"}, wantWarn: true},
		{args: []string{"stats"}, wantFail: true},
		{args: []string{"train"}, wantFail: true},
		{args: []string{"reset", "--yes"}, wantFail: true},
		{args: []string{"prefs", "--language", "fr"}, wantFail: true},
		{args: []string{"--progress", "custom/progress.json", "stats"}, wantWarn: true},
		{args: []string{"--progress", "custom/progress.json", "reset", "--yes"}, wantWarn: true},
		{args: []string{"--progress", "custom/progress.json", "train"}, wantWarn: true},
	} {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			var out, diagnostics bytes.Buffer
			cmd := NewRootCommandWithPreferences(Options{
				DefaultFS: fstest.MapFS{"lesson.yaml": {Data: []byte(embeddedTestChapter("Lesson", "pwd"))}},
				Out:       &out, In: strings.NewReader("pwd\n"),
			})
			cmd.SetErr(&diagnostics)
			cmd.SetArgs(tc.args)
			err := cmd.Execute()
			if tc.wantFail {
				if err == nil || !strings.Contains(err.Error(), "XDG_DATA_HOME") {
					t.Errorf("expected a diagnostic naming the invalid data base, got %v", err)
				}
			} else if err != nil {
				t.Errorf("unexpected command error: %v", err)
			}
			if tc.wantWarn && !strings.Contains(diagnostics.String(), "XDG_DATA_HOME") {
				t.Errorf("expected a preference warning, got %s", &diagnostics)
			}
		})
	}
	for _, dir := range []string{"clisati", "cli-drill", "relative"} {
		if _, err := os.Stat(dir); !os.IsNotExist(err) {
			t.Errorf("unexpected implicit storage %q (%v)", dir, err)
		}
	}
	path := filepath.Join("custom", "progress.json")
	if _, err := os.Stat(path); err != nil {
		t.Errorf("training did not save to the explicit relative path: %v", err)
	}
}

func TestCLIHistoricalDataDirectory(t *testing.T) {
	const prefsV1 = `{"version":1,"language":"fr","enabled_tools":["git"],"default_difficulty":"beginner"}`
	for _, tc := range []struct {
		name            string
		legacy, current bool
		preferences     bool
		currentProgress bool
		wantHistory     bool
		wantCoexistence string
	}{
		{name: "fresh install"},
		{name: "legacy only", legacy: true, wantHistory: true},
		{name: "current only with preferences only", current: true, preferences: true},
		{name: "current only with progress only", current: true, currentProgress: true, wantHistory: true},
		{name: "coexistence with empty current", legacy: true, current: true, wantCoexistence: "also exists"},
		{name: "coexistence in French", legacy: true, current: true, preferences: true, wantCoexistence: "existe aussi"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			isolateChapterHome(t)
			base := os.Getenv("XDG_DATA_HOME")
			oldDir, newDir := filepath.Join(base, "cli-drill"), filepath.Join(base, "clisati")
			oldProgress := filepath.Join(oldDir, "progress.json")
			oldPrefs := filepath.Join(oldDir, "preferences.json")
			selected, wantLanguage, totals := newDir, "en", "Completed exercises: "
			if tc.legacy {
				writeAppTestFileContent(t, oldProgress, cliHistory)
				writeAppTestFileContent(t, oldPrefs, prefsV1)
			}
			if tc.current {
				if err := os.MkdirAll(newDir, 0o700); err != nil {
					t.Fatal(err)
				}
			}
			if tc.preferences {
				writeAppTestFileContent(t, filepath.Join(newDir, "preferences.json"), prefsV1)
			}
			if tc.currentProgress {
				writeAppTestFileContent(t, filepath.Join(newDir, "progress.json"), cliHistory)
			}
			if tc.legacy && !tc.current {
				selected = oldDir
			}
			if tc.preferences || selected == oldDir {
				wantLanguage, totals = "fr", "Exercices acquis : "
			}
			for _, args := range [][]string{{"--help"}, {"chapters"}, {"completion", "fish"}} {
				_, diagnostics, err := runDataDirectoryCommand(t, args...)
				if err != nil || diagnostics != "" {
					t.Fatalf("%v: unexpected diagnostic %q (%v)", args, diagnostics, err)
				}
			}
			out, diagnostics, err := runDataDirectoryCommand(t, "stats")
			want := totals + "0"
			if tc.wantHistory {
				want = totals + "1"
			}
			if err != nil || !strings.Contains(out, want) {
				t.Fatalf("stats = %q (%v), want %q", out, err, want)
			}
			if tc.wantCoexistence != "" {
				for _, want := range []string{tc.wantCoexistence, "cli-drill", "clisati", "--progress"} {
					if !strings.Contains(diagnostics, want) {
						t.Errorf("warning %q missing %q", diagnostics, want)
					}
				}
			} else if diagnostics != "" {
				t.Errorf("unexpected warning %q", diagnostics)
			}
			if !tc.current {
				assertDataPathAbsent(t, newDir)
			}
			out, _, err = runDataDirectoryCommand(t, "prefs")
			if err != nil || !strings.Contains(out, " "+wantLanguage+"\n") {
				t.Fatalf("prefs = %q (%v), want language %s", out, err, wantLanguage)
			}
			progressPath := filepath.Join(selected, "progress.json")
			if _, _, err := runDataDirectoryCommand(t, "train"); err != nil {
				t.Fatal(err)
			}
			state, err := progress.Load(progressPath)
			if err != nil || !slices.Contains(state.CompletedExercises, "embedded/pwd") || slices.Contains(state.CompletedExercises, "retired/item") != tc.wantHistory {
				t.Fatalf("training saved unexpected progress in %s: %+v (%v)", progressPath, state, err)
			}
			if _, _, err := runDataDirectoryCommand(t, "prefs", "--difficulty", "advanced"); err != nil {
				t.Fatal(err)
			}
			prefs, err := loadPreferences(filepath.Join(selected, "preferences.json"))
			if err != nil || prefs.effectiveLanguage() != wantLanguage || prefs.DefaultDifficulty != "advanced" {
				t.Fatalf("unexpected saved preferences: %+v (%v)", prefs, err)
			}
			if tc.wantCoexistence != "" {
				selectedPrefs := filepath.Join(selected, "preferences.json")
				before, err := os.ReadFile(selectedPrefs)
				if err != nil {
					t.Fatal(err)
				}
				if _, _, err := runDataDirectoryCommand(t, "--progress", selectedPrefs, "reset", "--yes"); !errors.Is(err, storage.ErrCollision) {
					t.Fatalf("reset did not refuse the preferences path: %v", err)
				}
				assertPreferencesBytes(t, selectedPrefs, before)
				if _, _, err := runDataDirectoryCommand(t, "reset", "--yes"); err != nil {
					t.Fatal(err)
				}
				assertDataPathAbsent(t, progressPath)
				out, _, err := runDataDirectoryCommand(t, "stats")
				if err != nil || !strings.Contains(out, totals+"0") {
					t.Fatalf("reset exposed the old progress: %q (%v)", out, err)
				}
				out, _, err = runDataDirectoryCommand(t, "--progress", oldProgress, "stats")
				if err != nil || !strings.Contains(out, totals+"1") {
					t.Fatalf("explicit historical progress: %q (%v)", out, err)
				}
				assertPreferencesBytes(t, oldProgress, []byte(cliHistory))
				assertPreferencesBytes(t, oldPrefs, []byte(prefsV1))
			}
		})
	}
}

func TestCLIDoesNotReselectDefaultDirectory(t *testing.T) {
	isolateChapterHome(t)
	base := os.Getenv("XDG_DATA_HOME")
	oldDir, newDir := filepath.Join(base, "cli-drill"), filepath.Join(base, "clisati")
	oldProgress := filepath.Join(oldDir, "progress.json")
	writeAppTestFileContent(t, oldProgress, cliHistory)
	cmd := NewRootCommandWithPreferences(Options{DefaultFS: dataDirectoryLesson()})
	writeAppTestFileContent(t, filepath.Join(newDir, "progress.json"), cliHistory)
	cmd.SetArgs([]string{"reset", "--yes"})
	cmd.SetOut(&bytes.Buffer{})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	assertDataPathAbsent(t, oldProgress)
	assertPreferencesBytes(t, filepath.Join(newDir, "progress.json"), []byte(cliHistory))
}

func TestCLIBlockedDataDirectoryDoesNotFallBack(t *testing.T) {
	for _, blocked := range []string{"file", "broken link", "inaccessible", "legacy file", "shared directory"} {
		t.Run(blocked, func(t *testing.T) {
			isolateChapterHome(t)
			base := os.Getenv("XDG_DATA_HOME")
			oldDir, newDir := filepath.Join(base, "cli-drill"), filepath.Join(base, "clisati")
			bad, good := newDir, oldDir
			if blocked == "legacy file" {
				bad, good = oldDir, newDir
			}
			history := filepath.Join(good, "progress.json")
			writeAppTestFileContent(t, history, cliHistory)
			switch blocked {
			case "file", "legacy file":
				writeAppTestFileContent(t, bad, "not a directory")
			case "broken link":
				if err := os.Symlink(filepath.Join(base, "missing"), bad); err != nil {
					t.Fatal(err)
				}
			case "shared directory":
				if err := os.Symlink(good, bad); err != nil {
					t.Fatal(err)
				}
			case "inaccessible":
				if os.Geteuid() == 0 {
					t.Skip("requires an unprivileged user")
				}
				if err := os.Mkdir(bad, 0); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = os.Chmod(bad, 0o700) })
			}
			for _, args := range [][]string{{"stats"}, {"train"}, {"reset", "--yes"}, {"prefs", "--language", "fr"}} {
				_, _, err := runDataDirectoryCommand(t, args...)
				if err == nil || !strings.Contains(err.Error(), bad) {
					t.Errorf("%v: want an error naming %s, got %v", args, bad, err)
				}
			}
			for _, args := range [][]string{{"--help"}, {"chapters"}, {"completion", "fish"}, {"prefs"}, {"--progress", history, "stats"}} {
				if _, _, err := runDataDirectoryCommand(t, args...); err != nil {
					t.Errorf("%v: %v", args, err)
				}
			}
			assertPreferencesBytes(t, history, []byte(cliHistory))
		})
	}
}

func dataDirectoryLesson() fstest.MapFS {
	return fstest.MapFS{"lesson.yaml": {Data: []byte(embeddedTestChapter("Lesson", "pwd"))}}
}

func runDataDirectoryCommand(t *testing.T, args ...string) (string, string, error) {
	t.Helper()
	var out, diagnostics bytes.Buffer
	cmd := NewRootCommandWithPreferences(Options{DefaultFS: dataDirectoryLesson(), Out: &out, In: strings.NewReader("pwd\n")})
	cmd.SetErr(&diagnostics)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), diagnostics.String(), err
}

func assertDataPathAbsent(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected %s to be absent: %v", path, err)
	}
}
