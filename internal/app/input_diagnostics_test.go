package app

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/benabot/cli-drill/data"
	"github.com/benabot/cli-drill/internal/exercise"
)

func TestTextInputBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name, line string
		accepted   bool
	}{
		{"rune limit", strings.Repeat("x", 1024), true},
		{"byte limit", strings.Repeat("é", 1024), true},
		{"over rune limit", strings.Repeat("x", 1025), false},
		{"over byte limit", strings.Repeat("界", 683), false},
		{"oversize across reads", strings.Repeat("x", 16384) + "\x03", false},
		{"framed multiline", "\x1b[200~pwd\r\nq\n\x03\x1b[201~", false},
		{"bidi control", "pw\u202ed", false},
		{"legitimate text", "printf '\u00e9' | wc -l\t", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reader := bufio.NewReaderSize(strings.NewReader(tc.line+"\r\npwd"), 16)
			opts := Options{Out: io.Discard}
			got, aborted, err := readTrainingInput(opts, reader, exercise.TypeFreeAnswer)
			want := ""
			if tc.accepted {
				want = tc.line + "\r\n"
			}
			if got != want || aborted || err != nil {
				t.Fatalf("first line: length %d, want %d, aborted %t, %v", len(got), len(want), aborted, err)
			}
			got, aborted, err = readTrainingInput(opts, reader, exercise.TypeFreeAnswer)
			if got != "pwd" || aborted || !errors.Is(err, io.EOF) {
				t.Fatalf("following input: %q, aborted %t, %v", got, aborted, err)
			}
		})
	}
}

func TestCommandDiagnosticsNeutralizeTerminalControls(t *testing.T) {
	isolateChapterHome(t)
	payload := "été\x1b[2J\u009b31m\u202e\n\r"
	for _, args := range [][]string{{"train", payload}, {"stats", payload}, {"--" + payload}, {"help", payload}} {
		var out bytes.Buffer
		cmd := NewRootCommand(data.Chapters())
		cmd.SetArgs(args)
		cmd.SetOut(&out)
		cmd.SetErr(&out)
		err := cmd.Execute()
		if err != nil {
			out.WriteString(err.Error())
		}
		got := out.String()
		if strings.ContainsAny(got, "\x1b\u009b\u202e\r") || !strings.Contains(got, "été") ||
			!strings.Contains(got, `\n`) {
			t.Errorf("unsafe or unreadable diagnostic: %q", got)
		}
	}
}

func TestCompletionRejectsControlArgumentsBeforeCobra(t *testing.T) {
	isolateChapterHome(t)
	for _, name := range []string{"__complete", "__completeNoDesc"} {
		var out bytes.Buffer
		cmd := NewRootCommand(data.Chapters())
		cmd.SetArgs([]string{name, "train", "--été\x1b[2J", ""})
		cmd.SetOut(&out)
		cmd.SetErr(&out)
		err := cmd.Execute()
		if err == nil || !strings.Contains(err.Error(), "control characters") ||
			strings.Contains(out.String(), "\x1b") {
			t.Errorf("completion received a control argument: %v, %q", err, out.String())
		}
	}
}

func TestForeignStorageDiagnosticKeepsSafePathAndHidesContents(t *testing.T) {
	isolateChapterHome(t)
	path := filepath.Join(t.TempDir(), "été\x1b[2J\u009b31m\u202e\n.json")
	const foreign = `{"version":"synthetic private value"}`
	if err := os.WriteFile(path, []byte(foreign), 0600); err != nil {
		t.Fatal(err)
	}
	for _, lang := range []string{"en", "fr"} {
		prefs := filepath.Join(t.TempDir(), "prefs.json")
		if err := os.WriteFile(prefs, []byte(`{"version":1,"language":"`+lang+`"}`), 0600); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		cmd := NewRootCommandWithPreferences(Options{DefaultFS: data.Chapters(), PreferencesPath: prefs})
		cmd.SetOut(&out)
		cmd.SetErr(&out)
		cmd.SetArgs([]string{"stats", "--progress", path})
		err := cmd.Execute()
		if err == nil {
			t.Fatal("foreign progress was accepted")
		}
		got := err.Error() + out.String()
		if !strings.Contains(got, "été\\x1b[2J") || !strings.Contains(got, "\\u202e") ||
			strings.ContainsAny(got, "\x1b\u009b\u202e") || strings.Contains(got, "synthetic private value") {
			t.Errorf("%s: unsafe progress diagnostic %q", lang, got)
		}
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != foreign {
		t.Fatalf("foreign file changed: %q, %v", got, err)
	}
}
