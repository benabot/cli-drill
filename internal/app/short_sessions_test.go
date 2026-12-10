package app

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/benabot/cli-drill/data"
	"github.com/benabot/cli-drill/internal/chapter"
	"github.com/benabot/cli-drill/internal/progress"
	"github.com/benabot/cli-drill/internal/xdg"
)

func TestTextTrainingSeparatesQuestionsInShortSessionAndRetry(t *testing.T) {
	isolateChapterHome(t)
	t.Setenv("NO_COLOR", "1")
	t.Cleanup(stubTerminalDetector(func(fd uintptr) bool { return fd == 42 }))
	oldSize := terminalSize
	terminalSize = func(uintptr) (int, int, error) { return 24, 12, nil }
	t.Cleanup(func() { terminalSize = oldSize })

	for _, tc := range []struct {
		name  string
		cols  int
		isTTY bool
	}{
		{"narrow TTY", 24, true},
		{"redirected", 40, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "progress.json")
			var out interface {
				io.Writer
				fmt.Stringer
			} = &strings.Builder{}
			if tc.isTTY {
				out = &fdBuffer{fd: 42}
			}
			cmd := NewRootCommand(data.Chapters())
			cmd.SetArgs([]string{"--progress", path, "train"})
			cmd.SetOut(out)
			cmd.SetIn(strings.NewReader("faux\n\nls\nls -a\ncd docs\ncd ..\ncd /atelier\nr\npwd\nq\n"))
			if err := cmd.Execute(); err != nil {
				t.Fatal(err)
			}
			got := out.String()
			rule := strings.Repeat("-", tc.cols)
			for n := 2; n <= 6; n++ {
				if want := fmt.Sprintf("\n%s\n\nExercise %d/6\n", rule, n); strings.Count(got, want) != 1 {
					t.Fatalf("missing or repeated separator for question %d:\n%s", n, got)
				}
			}
			for _, want := range []string{"Exercise 1/1", "Correct answers: 5/6", "Correct answers: 1/1"} {
				if !strings.Contains(got, want) || strings.Contains(got, "\x1b") {
					t.Fatalf("missing %q or unexpected ANSI:\n%s", want, got)
				}
			}
			state, err := progress.Load(path)
			if err != nil || state.ChapterScores["00-premiers-pas"] != (progress.ChapterScore{Attempts: 7, Correct: 6}) {
				t.Fatalf("unexpected progress: %#v (%v)", state, err)
			}
		})
	}
}

func TestShortTrainingContinuesAndReviewsOnlyErrors(t *testing.T) {
	isolateChapterHome(t)
	path := filepath.Join(t.TempDir(), "progress.json")
	input := "pwd\nls\nls -a\ncd docs\nfaux\ncd /atelier\nr\ncd ..\nc\nmkdir essais\n"
	output, err := runSessionCLI(path, input, "train")
	for _, want := range []string{"Exercise 6/6", "Batch summary\nCorrect answers: 5/6",
		"Review summary\nCorrect answers: 1/1", "Exercise 1/6", "Cumulative acquired (history): 7"} {
		if err != nil || !strings.Contains(output, want) {
			t.Fatalf("missing %q: %v\n%s", want, err, output)
		}
	}
	state, err := progress.Load(path)
	if err != nil || state.ChapterScores["00-premiers-pas"] != (progress.ChapterScore{Attempts: 8, Correct: 7}) ||
		!slices.Contains(state.CompletedExercises, "00-premiers-pas/cd-parent") || len(state.CompletedExercises) != 7 {
		t.Fatalf("unexpected progression: %#v (%v)", state, err)
	}
	resumed, err := runSessionCLI(path, "", "train")
	if err != nil || !strings.Contains(resumed, "Exercise 1/5") || strings.Contains(resumed, "sans changer de dossier") {
		t.Fatalf("unexpected restart: %v\n%s", err, resumed)
	}
}

func TestGitDefaultRespectsExistingPreferences(t *testing.T) {
	isolateChapterHome(t)
	path := xdg.PreferencesFile()
	out, err := runPreferencesCLI(t, "prefs")
	if err != nil || !strings.Contains(out, "git: enabled") {
		t.Fatalf("fresh defaults: %v\n%s", err, out)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("reading defaults wrote preferences: %v", err)
	}
	trainingPath := filepath.Join(t.TempDir(), "progress.json")
	out, err = runSessionCLI(trainingPath, "", "train", "10-workflows-dotfiles", "--all")
	if err != nil || !strings.Contains(out, "Exercise 1/10") {
		t.Fatalf("Git chapter not available with fresh defaults: %v\n%s", err, out)
	}
	if _, err := runPreferencesCLI(t, "prefs", "--disable", "git"); err != nil {
		t.Fatal(err)
	}
	if out, err := runPreferencesCLI(t, "prefs"); err != nil || !strings.Contains(out, "git: disabled") {
		t.Fatalf("explicit disable did not persist: %v\n%s", err, out)
	}
	for _, fixture := range []string{`{"version":1}`, `{"version":1,"enabled_tools":[]}`, `{"version":1,"enabled_tools":["fd"]}`} {
		before := writeAppTestFileContent(t, path, fixture)
		out, err = runPreferencesCLI(t, "prefs")
		if err != nil || !strings.Contains(out, "git: disabled") {
			t.Fatalf("saved preferences %s: %v\n%s", fixture, err, out)
		}
		assertPreferencesBytes(t, path, before)
	}
}

func TestStatsIgnoresHistoricalChaptersWithoutAttempts(t *testing.T) {
	isolateChapterHome(t)
	path := filepath.Join(t.TempDir(), "progress.json")
	before := writeAppTestFileContent(t, path, `{"version":1,"chapter_scores":{"old":{"attempts":0},"retired":{"attempts":4,"correct":2}}}`)
	out, err := runSessionCLI(path, "", "stats")
	if err != nil || !strings.Contains(out, "Chapters with attempts: 1") {
		t.Fatalf("stats: %v\n%s", err, out)
	}
	assertPreferencesBytes(t, path, before)
}

func TestAllAcquiredOffersReviewWithoutChangingProgress(t *testing.T) {
	isolateChapterHome(t)
	chapters, err := chapter.LoadFS(data.Chapters(), "*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	ch := chapters[0]
	filter := chapter.SessionFilter{Difficulty: chapter.DifficultyBeginner}
	path := filepath.Join(t.TempDir(), "progress.json")
	state := progress.Default()
	for _, item := range filter.EligibleItems(ch, chapter.TextExercises) {
		state.MarkCompleted(ch.ID, item.ID, true)
	}
	if _, err := progress.Save(path, func(saved *progress.Progress) error { *saved = state; return nil }); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ mode, want string }{
		{"learn", "all exercises in this filter are acquired. Choose review with --mode review"},
		{"review", "Exercise 1/6"},
	} {
		out, err := runSessionCLI(path, "", "train", ch.ID, "--mode", tc.mode)
		if err != nil || !strings.Contains(out, tc.want) {
			t.Fatalf("%s: %v\n%s", tc.mode, err, out)
		}
		assertPreferencesBytes(t, path, before)
	}
}
