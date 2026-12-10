//go:build unix

package app

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/benabot/cli-drill/internal/xdg"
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
				DefaultFS:       fstest.MapFS{"lesson.yaml": {Data: []byte(embeddedTestChapter("Lesson", "pwd"))}},
				PreferencesPath: xdg.PreferencesFile(),
				Out:             &out, In: strings.NewReader("pwd\n"),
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
	for _, dir := range []string{"cli-drill", "relative"} {
		if _, err := os.Stat(dir); !os.IsNotExist(err) {
			t.Errorf("unexpected implicit storage %q (%v)", dir, err)
		}
	}
	path := filepath.Join("custom", "progress.json")
	if _, err := os.Stat(path); err != nil {
		t.Errorf("training did not save to the explicit relative path: %v", err)
	}
}
