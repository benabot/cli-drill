package app

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/benabot/clisati/internal/chapter"
	"github.com/benabot/clisati/internal/exercise"
	"github.com/benabot/clisati/internal/i18n"
	"github.com/benabot/clisati/internal/progress"
	"github.com/benabot/clisati/internal/tui"
)

func TestTUILanguageStoragePreservesPreferencesAndProgress(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "preferences.json")
	history := filepath.Join(dir, "progress.json")
	original := `{"version":1,"enabled_tools":["retired-cli","fd"],"default_difficulty":"advanced"}`
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(history, []byte(cliHistory), 0600); err != nil {
		t.Fatal(err)
	}
	ui := tuiOptions(nil, Options{ProgressPath: history, PreferencesPath: path})
	tools, level, language, err := ui.LoadPreferences()
	if err != nil || language != "" {
		t.Fatalf("old preference: %q %v", language, err)
	}
	assertPreferencesBytes(t, path, []byte(original))
	if err := ui.SavePreferences(tools, chapter.DifficultyIntermediate, language); err != nil {
		t.Fatal(err)
	}
	saved, err := os.ReadFile(path)
	if err != nil || bytes.Contains(saved, []byte(`"language"`)) {
		t.Fatal("unrelated update added language")
	}
	_, _, _, _ = ui.LoadPreferences()
	for _, choice := range []string{"fr", "en", "fr"} {
		if err := ui.SavePreferences(tools, level, choice); err != nil {
			t.Fatal(err)
		}
		p, err := loadPreferences(path)
		if err != nil || p.Language != choice || p.Version != 1 || p.DefaultDifficulty != chapter.DifficultyAdvanced || !slices.Equal(p.EnabledTools, tools) {
			t.Fatalf("lost preferences: %+v %v", p, err)
		}
		assertPreferencesBytes(t, history, []byte(cliHistory))
	}
	// The existing conflict detection still protects an external change.
	_, _, _, _ = ui.LoadPreferences()
	newer := `{"version":1,"language":"en","enabled_tools":["external"]}`
	if err := os.WriteFile(path, []byte(newer), 0600); err != nil {
		t.Fatal(err)
	}
	if err := ui.SavePreferences(tools, level, "fr"); err == nil {
		t.Fatal("overwrote an external change")
	}
	assertPreferencesBytes(t, path, []byte(newer))
	invalid := `{"version":1,"language":null}`
	if err := os.WriteFile(path, []byte(invalid), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := ui.LoadPreferences(); err == nil {
		t.Fatal("accepted invalid language")
	}
	if err := ui.SavePreferences(tools, level, "fr"); err == nil {
		t.Fatal("repaired invalid preferences")
	}
	assertPreferencesBytes(t, path, []byte(invalid))
	assertPreferencesBytes(t, history, []byte(cliHistory))
}

func TestTextSessionAndCaptureMessagesBilingual(t *testing.T) {
	for _, lang := range []string{"en", "fr"} {
		t.Run(lang, func(t *testing.T) {
			messages := i18n.New(lang)
			ch := chapter.Chapter{ID: "synthetic", Title: "Titre pédagogique conservé"}
			for i := range 7 {
				ch.Items = append(ch.Items, chapter.Item{ID: fmt.Sprintf("item-%d", i), ExerciseType: exercise.TypeSimpleShellSim, Prompt: "Consigne pédagogique conservée", Explanation: "Explication du corpus conservée", Answer: exercise.Answer{Primary: "pwd"}})
			}
			var out bytes.Buffer
			path := filepath.Join(t.TempDir(), "progress.json")
			opts := Options{Messages: messages, In: strings.NewReader("wrong\npwd\npwd\npwd\npwd\npwd\nr\npwd\nc\npwd\n"), Out: &out, ProgressPath: path}
			if err := runTraining(opts, ch); err != nil {
				t.Fatal(err)
			}
			for _, text := range []string{messages.UI().Chapter, messages.UI().Answer, messages.ExercisePosition(1, 6), messages.IncorrectAnswer(), messages.ExpectedAnswerLabel() + " pwd", messages.SummaryTitle(false), messages.SummaryTitle(true), messages.InitialBatch(5, 6), messages.UI().Continue, messages.UI().Review, "Consigne pédagogique conservée", "Explication du corpus conservée"} {
				if !strings.Contains(out.String(), text) {
					t.Fatalf("%s missing %q\n%s", lang, text, &out)
				}
			}
			state, err := progress.Load(path)
			if err != nil || state.Version != 1 || len(state.CompletedExercises) != 7 || state.ChapterScores[ch.ID] != (progress.ChapterScore{Attempts: 8, Correct: 7}) {
				t.Fatalf("%+v %v", state, err)
			}
			allowSimulatedCapture(t)
			ch.Items = []chapter.Item{{ID: "key-b", ExerciseType: exercise.TypeKeySequence, Prompt: "Consigne Ctrl+B", Answer: exercise.Answer{Primary: "Ctrl+B"}}, {ID: "key-f", ExerciseType: exercise.TypeKeySequence, Prompt: "Consigne Ctrl+F", Answer: exercise.Answer{Primary: "Ctrl+F"}}}
			out.Reset()
			opts.In = strings.NewReader("hxsr\x02\n\x06\x1b")
			opts.ProgressPath = filepath.Join(t.TempDir(), "progress.json")
			if err := runTraining(opts, ch); err != nil {
				t.Fatal(err)
			}
			for _, text := range []string{messages.Capture().Waiting, messages.Capture().Help, messages.Capture().Received, messages.Capture().NotYet, messages.Capture().Solution, messages.Capture().Next, messages.Capture().Retry, messages.SessionInterrupted(), messages.ImmediateRetries(1, 1)} {
				if !strings.Contains(out.String(), text) {
					t.Fatalf("%s missing %q\n%s", lang, text, &out)
				}
			}
			state, err = progress.Load(opts.ProgressPath)
			if err != nil || state.ChapterScores[ch.ID] != (progress.ChapterScore{Attempts: 3, Correct: 2}) {
				t.Fatalf("capture: %+v %v", state, err)
			}
		})
	}
}

func TestSavedTUILanguageReachesDedicatedCaptureAndReturn(t *testing.T) {
	f := newCLIFixture(t, `{"version":1,"language":"en"}`)
	// Use a technical capture fixture without changing any embedded YAML.
	ch := chapter.Chapter{ID: "synthetic", Items: []chapter.Item{{ID: "key", ExerciseType: exercise.TypeKeySequence, Answer: exercise.Answer{Primary: "Ctrl+B"}}}}
	calls := 0
	previousCheck, previousRun, previousCapture := checkTUITerminal, runTUIWithOptions, canCaptureKeys
	t.Cleanup(func() {
		checkTUITerminal, runTUIWithOptions, canCaptureKeys = previousCheck, previousRun, previousCapture
	})
	checkTUITerminal = func(Options) error { return nil }
	canCaptureKeys = func(Options) bool { return true }
	runTUIWithOptions = func(opts tui.Options) (tui.Result, error) {
		calls++
		if calls == 1 {
			tools, level, _, err := opts.LoadPreferences()
			if err != nil {
				t.Fatal(err)
			}
			if err := opts.SavePreferences(tools, level, "fr"); err != nil {
				t.Fatal(err)
			}
			return tui.Result{Language: "fr", CaptureChapter: ch}, nil
		}
		if opts.Messages.Language() != "fr" {
			t.Fatal("return from capture lost saved language")
		}
		return tui.Result{}, nil
	}
	cmd := f.command()
	cmd.SetIn(strings.NewReader("\x02\x1b"))
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if calls != 2 || !strings.Contains(f.out.String(), i18n.New("fr").Capture().Waiting) {
		t.Fatalf("capture language: %s", &f.out)
	}
}

func TestCaptureRenderingRespectsColorControls(t *testing.T) {
	for _, lang := range []string{"en", "fr"} {
		for _, term := range []string{"xterm-256color", "dumb"} {
			t.Setenv("TERM", term)
			t.Setenv("NO_COLOR", "1")
			t.Cleanup(stubTerminalDetector(func(uintptr) bool { return true }))
			out := &fdBuffer{fd: 42}
			style := keySequenceStyleFor(Options{Out: out})
			got := renderKeySequenceFeedback(keySequenceFeedbackView{Messages: i18n.New(lang), Received: "\x7f", Style: style})
			if strings.Contains(got, "\x1b") || !strings.Contains(got, i18n.New(lang).Capture().Backspace) {
				t.Fatal(got)
			}
		}
	}
	// Unknown OS diagnostics keep their identity while the application envelope is translated.
	cause := errors.New("synthetic OS failure")
	if err := localizeTerminalError(i18n.New("fr"), "train", cause); !errors.Is(err, cause) {
		t.Fatal(err)
	}
}
