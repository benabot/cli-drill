package app

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/benabot/cli-drill/internal/tui"
	"github.com/benabot/cli-drill/internal/xdg"
)

func TestEffectiveLanguageReachesCLIAndTUI(t *testing.T) {
	for _, tc := range []struct {
		name, preferences, home, feedback, warning string
	}{
		{"absent", "", "Start training", "Incorrect answer.\nExpected answer: pwd", ""},
		{"historical v1", `{"version":1}`, "Start training", "Incorrect answer.\nExpected answer: pwd", ""},
		{"explicit en", `{"version":1,"language":"en"}`, "Start training", "Incorrect answer.\nExpected answer: pwd", ""},
		{"explicit fr", `{"version":1,"language":"fr"}`, "Commencer", "Réponse incorrecte.\nRéponse attendue : pwd", ""},
		{"invalid", `{"version":1,"language":null}`, "Start training", "Incorrect answer.\nExpected answer: pwd", "Preferences unavailable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			isolateChapterHome(t)
			t.Setenv("LANG", "fr_FR.UTF-8")
			path := xdg.PreferencesFile()
			if tc.preferences != "" {
				writeAppTestFile(t, filepath.Dir(path), filepath.Base(path), tc.preferences)
			}
			calls := 0
			defer stubTUIRunner(func(opts tui.Options) (tui.Result, error) {
				calls++
				if got := opts.Messages.Home().StartTraining.Title; got != tc.home {
					t.Errorf("TUI language: %q, want %q", got, tc.home)
				}
				return tui.Result{}, nil
			})()
			chapters := fstest.MapFS{
				"embedded.yaml": &fstest.MapFile{Data: []byte(embeddedTestChapter("Test chapter", "pwd"))},
			}
			run := func(input string, args ...string) string {
				t.Helper()
				var out bytes.Buffer
				cmd := NewRootCommand(chapters)
				cmd.SetArgs(args)
				cmd.SetIn(strings.NewReader(input))
				cmd.SetOut(&out)
				cmd.SetErr(&out)
				if err := cmd.Execute(); err != nil {
					t.Fatalf("%v: %v\n%s", args, err, out.String())
				}
				if tc.warning != "" && !strings.Contains(out.String(), tc.warning) {
					t.Fatalf("missing diagnostic: %q", out.String())
				}
				return out.String()
			}
			run("")
			if calls != 1 {
				t.Fatalf("TUI runner called %d times", calls)
			}
			if _, err := os.Stat(xdg.ProgressFile()); !os.IsNotExist(err) {
				t.Fatalf("opening the TUI wrote progress: %v", err)
			}
			marker := filepath.Join(t.TempDir(), "command-must-not-run")
			out := run(fmt.Sprintf("touch %q\nq\n", marker), "train", "embedded")
			if !strings.Contains(out, tc.feedback) || !strings.Contains(out, func() string {
				if tc.home == "Commencer" {
					return "Bonnes réponses : 0/1"
				}
				return "Correct answers: 0/1"
			}()) {
				t.Fatalf("CLI correction: %q", out)
			}
			if _, err := os.Stat(marker); !os.IsNotExist(err) {
				t.Fatalf("training executed the submitted command: %v", err)
			}
			if tc.preferences == "" {
				if _, err := os.Stat(path); !os.IsNotExist(err) {
					t.Fatalf("preferences created implicitly: %v", err)
				}
			} else {
				assertPreferencesBytes(t, path, []byte(tc.preferences))
			}
		})
	}
}
