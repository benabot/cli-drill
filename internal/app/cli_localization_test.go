package app

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/benabot/cli-drill/internal/i18n"
	"github.com/benabot/cli-drill/internal/tui"
	"github.com/spf13/cobra"
)

const cliHistory = `{"version":1,"completed_exercises":["retired/item"],"chapter_scores":{"retired":{"attempts":3,"correct":1}},"last_session":null,"streak":2}`

type cliFixture struct {
	prefs, progress  string
	out, diagnostics bytes.Buffer
}

func newCLIFixture(t *testing.T, contents string) *cliFixture {
	t.Helper()
	dir := t.TempDir()
	f := &cliFixture{prefs: filepath.Join(dir, "preferences.json"), progress: filepath.Join(dir, "progress.json")}
	if contents != "" {
		if err := os.WriteFile(f.prefs, []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(f.progress, []byte(cliHistory), 0600); err != nil {
		t.Fatal(err)
	}
	return f
}
func (f *cliFixture) command(args ...string) *cobra.Command {
	f.out.Reset()
	f.diagnostics.Reset()
	cmd := NewRootCommandWithPreferences(Options{
		PreferencesPath: f.prefs, DefaultFS: fstest.MapFS{"lesson.yaml": {Data: []byte(embeddedTestChapter("Lesson", "pwd"))}},
		In: strings.NewReader(""), Out: &f.out,
	})
	cmd.SetErr(&f.diagnostics)
	cmd.SetArgs(append([]string{"--progress", f.progress}, args...))
	return cmd
}
func (f *cliFixture) unchanged(t *testing.T, contents string) {
	t.Helper()
	if contents == "" {
		if _, err := os.Stat(f.prefs); !os.IsNotExist(err) {
			t.Fatalf("created preferences: %v", err)
		}
	} else {
		assertPreferencesBytes(t, f.prefs, []byte(contents))
	}
	assertPreferencesBytes(t, f.progress, []byte(cliHistory))
}

func TestCLIHelpLanguageBeforeExecution(t *testing.T) {
	for _, tc := range []struct{ name, contents, heading, short string }{
		{"absent", "", "Usage:", "Train from a chapter"},
		{"old-v1", `{"version":1}`, "Usage:", "Train from a chapter"},
		{"en", `{"version":1,"language":"en"}`, "Usage:", "Train from a chapter"},
		{"fr", `{"version":1,"language":"fr"}`, "Utilisation:", "S’entraîner sur un chapitre"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// A conflicting locale must never select the catalogue.
			locale := "fr_FR.UTF-8"
			if tc.name == "fr" {
				locale = "en_US.UTF-8"
			}
			for _, key := range []string{"LANG", "LC_ALL", "LC_MESSAGES"} {
				t.Setenv(key, locale)
			}
			f := newCLIFixture(t, tc.contents)
			for _, name := range []string{"", "chapters", "train", "stats", "reset", "prefs", "completion", "help"} {
				args := []string{"--help"}
				if name != "" {
					args = []string{name, "--help"}
				}
				cmd := f.command(args...)
				if err := cmd.Execute(); err != nil {
					t.Fatalf("%v: %v", args, err)
				}
				out := f.out.String()
				if !strings.Contains(out, tc.heading) || !strings.Contains(out, "--progress") || !strings.Contains(out, "--help") || strings.Contains(out, "%!") {
					t.Fatalf("%v: %s", args, out)
				}
				if name == "" && !strings.Contains(out, tc.short) {
					t.Fatalf("missing description: %s", out)
				}
				if tc.name == "fr" && (strings.Contains(out, "Available Commands") || strings.Contains(out, "Flags:") || strings.Contains(out, "help for")) {
					t.Fatalf("English help envelope: %s", out)
				}
				if f.diagnostics.Len() != 0 {
					t.Fatalf("help emitted diagnostic: %s", &f.diagnostics)
				}
				f.unchanged(t, tc.contents)
			}
			if err := f.command("help", "train").Execute(); err != nil || !strings.Contains(f.out.String(), tc.heading) {
				t.Fatalf("help train: %s %v", &f.out, err)
			}
			f.unchanged(t, tc.contents)
		})
	}
}

func TestCLIDiagnosticsInBothLanguages(t *testing.T) {
	for _, lang := range []string{"en", "fr"} {
		t.Run(lang, func(t *testing.T) {
			contents := `{"version":1,"language":"` + lang + `"}`
			f := newCLIFixture(t, contents)
			for _, tc := range []struct {
				args   []string
				kind   i18n.Diagnostic
				en, fr string
			}{
				{[]string{"mystery"}, i18n.UnknownCommand, "unknown command", "commande inconnue"},
				{[]string{"--mystery"}, i18n.UnknownFlag, "unknown flag", "option inconnue"},
				{[]string{"train", "--mystery"}, i18n.UnknownFlag, "unknown flag", "option inconnue"},
				{[]string{"train", "-z"}, i18n.UnknownFlag, "unknown flag", "option inconnue"},
				{[]string{"train", "--mode"}, i18n.MissingFlagValue, "needs an argument", "nécessite une valeur"},
				{[]string{"--progress"}, i18n.MissingFlagValue, "needs an argument", "nécessite une valeur"},
				{[]string{"train", "--all=invalid"}, i18n.InvalidFlagValue, "invalid argument", "valeur invalide"},
				{[]string{"reset", "--yes=invalid"}, i18n.InvalidFlagValue, "invalid argument", "valeur invalide"},
				{[]string{"chapters", "unexpected"}, i18n.ExtraArguments, "unexpected arguments", "arguments inattendus"},
				{[]string{"train", "one", "two"}, i18n.ExtraArguments, "unexpected arguments", "arguments inattendus"},
				{[]string{"prefs", "subcommand"}, i18n.ExtraArguments, "unexpected arguments", "arguments inattendus"},
				{[]string{"stats", "extra"}, i18n.ExtraArguments, "unexpected arguments", "arguments inattendus"},
				{[]string{"reset", "extra"}, i18n.ExtraArguments, "unexpected arguments", "arguments inattendus"},
				{[]string{"train", "--difficulty", "expert"}, i18n.InvalidDifficulty, "invalid difficulty", "difficulté invalide"},
				{[]string{"train", "--mode", "invalid"}, i18n.InvalidMode, "invalid mode", "mode invalide"},
				{[]string{"prefs", "--language", "de"}, i18n.InvalidLanguage, "language must", "language doit"},
				{[]string{"prefs", "--enable", "unknown"}, i18n.UnknownModule, "unknown module", "module inconnu"},
				{[]string{"prefs", "--language", "en", "--enable", "fd"}, i18n.IncompatiblePreferences, "mutually exclusive", "incompatibles"},
				{[]string{"prefs", "--language", "en", "--disable", "fd"}, i18n.IncompatiblePreferences, "mutually exclusive", "incompatibles"},
				{[]string{"prefs", "--language", "en", "--difficulty", "advanced"}, i18n.IncompatiblePreferences, "mutually exclusive", "incompatibles"},
				{[]string{"train", "unknown"}, i18n.ChapterNotFound, "chapter not found", "chapitre introuvable"},
				{[]string{"train", "--difficulty", "advanced"}, i18n.EmptySelection, "No eligible exercises", "aucun exercice éligible"},
				{[]string{"reset"}, i18n.ResetConfirmation, "requires --yes", "nécessite --yes"},
			} {
				t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
					err := f.command(tc.args...).Execute()
					want := tc.en
					if lang == "fr" {
						want = tc.fr
					}
					var diagnostic commandError
					if !errors.As(err, &diagnostic) || diagnostic.kind != tc.kind || !strings.Contains(err.Error(), want) || diagnostic.ExitCode() != 1 || strings.Contains(err.Error(), "%!") {
						t.Fatalf("%v: %v", tc.args, err)
					}
					f.unchanged(t, contents)
				})
			}
		})
	}
}

func TestBilingualCLIProgressFailure(t *testing.T) {
	for _, tc := range []struct{ lang, message, format string }{
		{"en", "Progress could not be loaded:", "file format is not recognized"},
		{"fr", "Impossible de charger la progression", "format du fichier étranger"},
	} {
		t.Run(tc.lang, func(t *testing.T) {
			f := newCLIFixture(t, `{"version":1,"language":"`+tc.lang+`"}`)
			t.Run("invalid progress", func(t *testing.T) {
				before := writeAppTestFileContent(t, f.progress, `{"version":99}`)
				err := f.command("train").Execute()
				var diagnostic storageDiagnostic
				if !errors.As(err, &diagnostic) || !strings.Contains(err.Error(), tc.message) ||
					!strings.Contains(err.Error(), tc.format) {
					t.Fatalf("unexpected diagnostic: %v", err)
				}
				assertPreferencesBytes(t, f.progress, before)
			})
			t.Run("unreadable progress", func(t *testing.T) {
				f.progress = t.TempDir()
				err := f.command("train").Execute()
				var cause *os.PathError
				if !errors.As(err, &cause) || !strings.Contains(err.Error(), tc.message) {
					t.Fatalf("unexpected diagnostic or lost filesystem cause: %v", err)
				}
			})
		})
	}
}

func TestCLIInvalidPreferencesUseEnglishWithoutPartialLanguage(t *testing.T) {
	for _, contents := range []string{`{"version":1,"language":"fr","extra":true}`, `{"version":1,"language":null}`, `{"version":7,"language":"fr"}`, `{`} {
		f := newCLIFixture(t, contents)
		for _, args := range [][]string{{"--help"}, {"prefs"}, {"train", "--help"}, {"--unknown"}, {"stats", "extra"}} {
			_ = f.command(args...).Execute()
			if !strings.Contains(f.diagnostics.String(), "Preferences unavailable") || strings.Contains(f.out.String(), "Utilisation:") || strings.Contains(f.diagnostics.String(), "Erreur:") {
				t.Fatalf("%v: %s %s", args, &f.out, &f.diagnostics)
			}
			f.unchanged(t, contents)
		}
		if err := f.command("prefs", "--language", "en").Execute(); err == nil {
			t.Fatal("overwrote invalid preferences")
		}
		f.unchanged(t, contents)
	}
	// A directory cannot be consumed as a preference file (including under root).
	f := newCLIFixture(t, "")
	if err := os.Mkdir(f.prefs, 0700); err != nil {
		t.Fatal(err)
	}
	if err := f.command("--help").Execute(); err != nil || !strings.Contains(f.diagnostics.String(), "Preferences unavailable") {
		t.Fatalf("unreadable file: %v %s", err, &f.diagnostics)
	}
	if info, err := os.Stat(f.prefs); err != nil || !info.IsDir() {
		t.Fatalf("modified invalid path: %v", err)
	}
}

func TestCLICompletionPreservesTechnicalNames(t *testing.T) {
	for _, lang := range []string{"en", "fr"} {
		f := newCLIFixture(t, `{"version":1,"language":"`+lang+`"}`)
		for _, args := range [][]string{{"__complete", "tr"}, {"__complete", "help", "tr"}, {"__complete", "train", "--dif"}} {
			if err := f.command(args...).Execute(); err != nil {
				t.Fatal(err)
			}
			want := "train"
			if args[len(args)-1] == "--dif" {
				want = "--difficulty"
			}
			if !strings.Contains(f.out.String(), want) || !strings.Contains(f.out.String(), ":4") {
				t.Fatalf("%v: %s", args, &f.out)
			}
		}
		for _, shell := range []string{"bash", "zsh", "fish", "powershell"} {
			if err := f.command("completion", shell).Execute(); err != nil || !strings.Contains(f.out.String(), "cli-drill") {
				t.Fatalf("%s: %v %s", shell, err, &f.out)
			}
		}
		// Preserve Cobra's successful exit on an unknown help topic.
		if err := f.command("help", "unknown").Execute(); err != nil {
			t.Fatal(err)
		}
		f.unchanged(t, `{"version":1,"language":"`+lang+`"}`)
	}
}

func TestCLITerminalDiagnosticsAndContext(t *testing.T) {
	for _, lang := range []string{"en", "fr"} {
		t.Run(lang, func(t *testing.T) {
			contents := `{"version":1,"language":"` + lang + `"}`
			f := newCLIFixture(t, contents)
			for _, tc := range []struct {
				term string
				tty  bool
				kind i18n.Diagnostic
			}{{"xterm", false, i18n.NoTTY}, {"dumb", true, i18n.DumbTerminal}} {
				t.Setenv("TERM", tc.term)
				restore := stubTerminalDetector(func(uintptr) bool { return tc.tty })
				cmd := f.command()
				cmd.SetIn(&fdBuffer{})
				cmd.SetOut(&fdBuffer{})
				err := cmd.Execute()
				restore()
				var diagnostic commandError
				if !errors.As(err, &diagnostic) || diagnostic.kind != tc.kind || err.Error() != i18n.New(lang).Diagnostic(tc.kind, "", "") {
					t.Fatalf("terminal %s: %v", tc.term, err)
				}
			}
			previousCheck, previousRun := checkTUITerminal, runTUIWithOptions
			t.Cleanup(func() { checkTUITerminal, runTUIWithOptions = previousCheck, previousRun })
			checkTUITerminal = func(Options) error { return nil }
			failure := errors.New("synthetic terminal failure")
			runTUIWithOptions = func(opts tui.Options) (tui.Result, error) {
				if opts.Messages != i18n.New(lang) {
					t.Fatal("TUI lost language preference")
				}
				return tui.Result{}, failure
			}
			err := f.command().Execute()
			if !errors.Is(err, failure) || !strings.Contains(err.Error(), i18n.New(lang).Diagnostic(i18n.StartTUI, "", "")) {
				t.Fatalf("TUI launch: %v", err)
			}
			f.unchanged(t, contents)
		})
	}
}

func TestCLIReadOnlyOutputsAndExplicitChanges(t *testing.T) {
	for _, lang := range []string{"en", "fr"} {
		contents := `{"version":1,"language":"` + lang + `","enabled_tools":["retired-cli"],"default_difficulty":"advanced"}`
		f := newCLIFixture(t, contents)
		for _, tc := range []struct {
			args   []string
			en, fr string
		}{
			{[]string{"prefs"}, "Language: en", "Langue: fr"},
			{[]string{"stats"}, "Historical totals", "Totaux historiques"},
			{[]string{"chapters"}, "1 exercise", "1 exercice"},
		} {
			if err := f.command(tc.args...).Execute(); err != nil {
				t.Fatal(err)
			}
			want := tc.en
			if lang == "fr" {
				want = tc.fr
			}
			if !strings.Contains(f.out.String(), want) || strings.Contains(f.out.String(), "\x1b") {
				t.Fatalf("%s %v: %s", lang, tc.args, &f.out)
			}
			f.unchanged(t, contents)
		}
		// Explicit operations still work. Saving the same choice remains a no-op.
		if err := f.command("prefs", "--language", lang).Execute(); err != nil || !strings.Contains(f.out.String(), i18n.New(lang).CLI().PreferencesUnchanged) {
			t.Fatalf("%v: %s", err, &f.out)
		}
		f.unchanged(t, contents)
		other := "fr"
		if lang == "fr" {
			other = "en"
		}
		if err := f.command("prefs", "--language", other).Execute(); err != nil || !strings.Contains(f.out.String(), i18n.New(lang).CLI().PreferencesSaved) {
			t.Fatalf("%v: %s", err, &f.out)
		}
		updated, err := loadPreferences(f.prefs)
		if err != nil || updated.Language != other || updated.DefaultDifficulty != "advanced" || len(updated.EnabledTools) != 1 || updated.EnabledTools[0] != "retired-cli" {
			t.Fatalf("lost preferences: %+v %v", updated, err)
		}
		assertPreferencesBytes(t, f.progress, []byte(cliHistory))
		if err := f.command("reset", "--yes").Execute(); err != nil || !strings.Contains(f.out.String(), i18n.New(other).CLI().ProgressReset) {
			t.Fatalf("%v: %s", err, &f.out)
		}
	}
	f := newCLIFixture(t, "")
	if err := os.Remove(f.progress); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"--help"}, {"stats"}, {"prefs"}, {"chapters"}, {"train", "--difficulty", "invalid"}} {
		_ = f.command(args...).Execute()
		for _, path := range []string{f.progress, f.prefs} {
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Fatalf("read-only command %v created %s", args, path)
			}
		}
	}
}

type syntheticCaptureSignal struct{}

func (syntheticCaptureSignal) Error() string      { return "untranslated signal" }
func (syntheticCaptureSignal) SignalName() string { return "synthetic SIGTERM" }
func (syntheticCaptureSignal) ExitCode() int      { return 143 }

func TestCLITerminalErrorsRetainCausesAndExitCodes(t *testing.T) {
	cause := errors.New("synthetic OS cause")
	for _, lang := range []string{"en", "fr"} {
		for _, kind := range []i18n.Diagnostic{i18n.RawCaptureFailed, i18n.RestoreTerminalFailed} {
			err := localizeTerminalError(i18n.New(lang), "train", terminalOperationError{kind: kind, cause: cause})
			if !errors.Is(err, cause) || !strings.Contains(err.Error(), i18n.New(lang).Diagnostic(kind, "", "")) {
				t.Fatal(err)
			}
		}
		err := localizeTerminalError(i18n.New(lang), "train", errors.Join(syntheticCaptureSignal{}, terminalOperationError{kind: i18n.RestoreTerminalFailed, cause: cause}))
		var code interface{ ExitCode() int }
		if !errors.As(err, &code) || code.ExitCode() != 143 || !errors.Is(err, cause) || !strings.Contains(err.Error(), "synthetic SIGTERM") || strings.Contains(err.Error(), "untranslated signal") {
			t.Fatal(err)
		}
	}
}

func TestCLITrainingDoesNotExecuteSubmittedCommands(t *testing.T) {
	for _, lang := range []string{"en", "fr"} {
		f := newCLIFixture(t, `{"version":1,"language":"`+lang+`"}`)
		marker := filepath.Join(filepath.Dir(f.progress), "must-not-exist")
		answer := "touch " + marker
		cmd := NewRootCommandWithPreferences(Options{
			PreferencesPath: f.prefs,
			DefaultFS:       fstest.MapFS{"lesson.yaml": {Data: []byte(embeddedTestChapter("Synthetic", answer))}},
			In:              strings.NewReader(answer + "\n"), Out: &f.out,
		})
		cmd.SetErr(&f.diagnostics)
		cmd.SetArgs([]string{"--progress", f.progress, "train"})
		if err := cmd.Execute(); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(f.out.String(), "Correct.") {
			t.Fatal("technical answer was not accepted literally")
		}
		if _, err := os.Stat(marker); !os.IsNotExist(err) {
			t.Fatal("a submitted command was executed")
		}
		assertPreferencesBytes(t, f.prefs, []byte(`{"version":1,"language":"`+lang+`"}`))
	}
}
