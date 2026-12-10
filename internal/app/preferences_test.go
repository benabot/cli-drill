package app

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/benabot/cli-drill/data"
	"github.com/benabot/cli-drill/internal/chapter"
	"github.com/benabot/cli-drill/internal/storage"
	"github.com/benabot/cli-drill/internal/xdg"
)

func TestPreferencesLoadAndExplicitSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cli-drill", "preferences.json")
	initial, err := loadPreferences(path)
	if err != nil || initial.Version != 1 || !slices.Equal(initial.EnabledTools, []string{"git"}) ||
		initial.DefaultDifficulty != chapter.DifficultyBeginner || initial.Language != "" || initial.effectiveLanguage() != "en" {
		t.Fatalf("defaults = %+v (%v)", initial, err)
	}
	if _, err := os.Stat(filepath.Dir(path)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("load created storage: %v", err)
	}

	updated := initial
	updated.EnabledTools = []string{"fd", "retired", "fzf"}
	updated.DefaultDifficulty = chapter.DifficultyAdvanced
	if _, err := savePreferences(path, initial, updated, ""); err != nil {
		t.Fatal(err)
	}
	reloaded, err := loadPreferences(path)
	if err != nil || !slices.Equal(reloaded.EnabledTools, updated.EnabledTools) || reloaded.DefaultDifficulty != updated.DefaultDifficulty {
		t.Fatalf("reloaded = %+v (%v)", reloaded, err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o077 != 0 {
		t.Fatalf("preferences are not private: %v", info.Mode())
	}
	if _, err := savePreferences(path, initial, initial, ""); err == nil {
		t.Fatal("stale editor overwrote newer preferences")
	}
}

func TestPreferencesOptionalFieldsAndInvalidFiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preferences.json")
	write := func(contents string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(`{"version":1}`)
	state, err := loadPreferences(path)
	if err != nil || state.EnabledTools == nil || len(state.EnabledTools) != 0 ||
		state.DefaultDifficulty != chapter.DifficultyBeginner || state.Language != "" || state.effectiveLanguage() != "en" {
		t.Fatalf("omitted fields = %+v (%v)", state, err)
	}
	for _, contents := range []string{
		`{`, `null`, `[]`, `{}`, `{"version":null}`, `{"version":2}`, `{"version":"1"}`,
		`{"version":1,"enabled_tools":null}`, `{"version":1,"enabled_tools":"fd"}`,
		`{"version":1,"enabled_tools":[1]}`, `{"version":1,"enabled_tools":[null]}`,
		`{"version":1,"enabled_tools":[" "]}`, `{"version":1,"default_difficulty":null}`,
		`{"version":1,"default_difficulty":2}`, `{"version":1,"default_difficulty":"expert"}`,
		`{"version":1,"language":"de"}`, `{"version":1,"language":""}`, `{"version":1,"language":null}`,
		`{"version":1,"language":1}`, `{"version":1,"language":"EN"}`,
	} {
		t.Run(contents, func(t *testing.T) {
			write(contents)
			if _, err := loadPreferences(path); err == nil {
				t.Fatal("invalid preferences loaded")
			}
			if _, err := savePreferences(path, state, state, ""); err == nil {
				t.Fatal("invalid file overwritten")
			}
			assertPreferencesBytes(t, path, []byte(contents))
		})
	}
}

func TestPreferencesCLIAndProgressIsolation(t *testing.T) {
	isolateChapterHome(t)
	path := xdg.PreferencesFile()
	override := filepath.Join(t.TempDir(), "override.json")
	run := func(args ...string) (string, error) {
		return runPreferencesCLI(t, append([]string{"--progress", override}, args...)...)
	}

	out, err := run("prefs")
	if err != nil || !strings.Contains(out, "Default difficulty: beginner") || !strings.Contains(out, "fd: disabled") {
		t.Fatalf("defaults: %q (%v)", out, err)
	}
	if out, err := run("prefs", "--disable", "fd"); err != nil || !strings.Contains(out, "Preferences unchanged.") {
		t.Fatalf("no-op mutation: %q (%v)", out, err)
	}
	for _, filename := range []string{path, override, xdg.ProgressFile()} {
		if _, err := os.Stat(filename); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("consultation created %s (%v)", filename, err)
		}
	}

	history := []byte(`{"version":1,"completed_exercises":["old/item"],"chapter_scores":{"old":{"attempts":2,"correct":1}},"last_session":null,"streak":0}`)
	for _, filename := range []string{override, xdg.ProgressFile()} {
		writeAppTestFile(t, filepath.Dir(filename), filepath.Base(filename), string(history))
	}
	writeAppTestFile(t, filepath.Dir(path), filepath.Base(path), `{"version":1,"enabled_tools":["retired-cli"]}`)
	legacy := map[string]string{
		filepath.Join(legacyConfigRoot(t), "config.toml"):          "[invalid TOML",
		filepath.Join(legacyConfigRoot(t), "chapters", "old.yaml"): "items: [",
	}
	for filename, contents := range legacy {
		writeAppTestFile(t, filepath.Dir(filename), filepath.Base(filename), contents)
	}

	for _, args := range [][]string{
		{"prefs", "--enable", "fd"},
		{"prefs", "--enable", "fzf"},
		{"prefs", "--disable", "fd"},
		{"prefs", "--difficulty", "intermediate"},
	} {
		if out, err := run(args...); err != nil || !strings.Contains(out, "Preferences saved.") {
			t.Fatalf("%v: %q (%v)", args, out, err)
		}
	}
	out, err = run("prefs")
	for _, want := range []string{"fd: disabled", "fzf: enabled", "Default difficulty: intermediate", "retired-cli"} {
		if err != nil || !strings.Contains(out, want) {
			t.Fatalf("missing %q: %q (%v)", want, out, err)
		}
	}
	saved, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(saved, []byte(`"language"`)) {
		t.Fatalf("unrelated updates saved an implicit language: %s", saved)
	}
	for _, args := range [][]string{
		{"prefs", "--enable", "retired-cli"},
		{"prefs", "--disable", "retired-cli"},
		{"prefs", "--difficulty", "expert"},
		{"prefs", "--enable", "fd", "--disable", "fzf"},
	} {
		if out, err := run(args...); err == nil || strings.Contains(out, "Preferences saved.") {
			t.Fatalf("invalid invocation %v: %q (%v)", args, out, err)
		}
		assertPreferencesBytes(t, path, saved)
	}
	if out, err := run("stats"); err != nil || !strings.Contains(out, "Completed exercises: 1") {
		t.Fatalf("historical progress unreadable: %q (%v)", out, err)
	}
	assertPreferencesBytes(t, override, history)
	assertPreferencesBytes(t, xdg.ProgressFile(), history)
	if out, err := run("reset", "--yes"); err != nil {
		t.Fatalf("reset: %q (%v)", out, err)
	}
	if _, err := os.Stat(override); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("reset did not remove override: %v", err)
	}
	assertPreferencesBytes(t, xdg.ProgressFile(), history)
	assertPreferencesBytes(t, path, saved)
	for filename, original := range legacy {
		assertPreferencesBytes(t, filename, []byte(original))
	}
}

func TestPreferencesLanguageCLI(t *testing.T) {
	isolateChapterHome(t)
	t.Setenv("LANG", "fr_FR.UTF-8")
	t.Setenv("LC_ALL", "fr_FR.UTF-8")
	t.Setenv("LC_MESSAGES", "fr_FR.UTF-8")
	path, progress := xdg.PreferencesFile(), xdg.ProgressFile()

	if out, err := runPreferencesCLI(t, "prefs", "--language", "fr", "--help"); err != nil || !strings.Contains(out, "--language") {
		t.Fatalf("help: %q (%v)", out, err)
	}
	if out, err := runPreferencesCLI(t, "prefs"); err != nil || !strings.Contains(out, "Language: en\n") {
		t.Fatalf("consultation without file: %q (%v)", out, err)
	}
	for _, file := range []string{path, progress} {
		if _, err := os.Stat(file); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("help or consultation created %s (%v)", file, err)
		}
	}
	if out, err := runPreferencesCLI(t, "prefs", "--language", "en"); err != nil || !strings.Contains(out, "Preferences saved.") {
		t.Fatalf("explicit en without file: %q (%v)", out, err)
	}
	first, err := loadPreferences(path)
	if err != nil || first.Language != "en" || first.Version != 1 || !slices.Equal(first.EnabledTools, []string{"git"}) ||
		first.DefaultDifficulty != chapter.DifficultyBeginner {
		t.Fatalf("saved initial preferences: %+v (%v)", first, err)
	}
	if _, err := os.Stat(progress); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("saving language created progress: %v", err)
	}

	original := `{"version":1,"enabled_tools":["retired-cli","fd"],"default_difficulty":"advanced"}`
	history := `{"version":1,"completed_exercises":["old/item"],"chapter_scores":{"old":{"attempts":2,"correct":1}},"last_session":null,"streak":0}`
	writeAppTestFile(t, filepath.Dir(path), filepath.Base(path), original)
	writeAppTestFile(t, filepath.Dir(progress), filepath.Base(progress), history)
	override := filepath.Join(t.TempDir(), "override.json")
	writeAppTestFile(t, filepath.Dir(override), filepath.Base(override), history)
	run := func(args ...string) (string, error) {
		t.Helper()
		return runPreferencesCLI(t, append([]string{"--progress", override, "prefs"}, args...)...)
	}
	if out, err := run(); err != nil || !strings.Contains(out, "Language: en\n") {
		t.Fatalf("consultation of old v1: %q (%v)", out, err)
	}
	if out, err := run("--language", "fr", "--help"); err != nil || !strings.Contains(out, "--language") {
		t.Fatalf("help with old v1: %q (%v)", out, err)
	}
	assertPreferencesBytes(t, path, []byte(original))

	previousLanguage := "en"
	for _, language := range []string{"en", "fr", "en"} {
		if language == "fr" {
			t.Setenv("LANG", "C")
			t.Setenv("LC_ALL", "C")
			t.Setenv("LC_MESSAGES", "C")
		}
		confirmation := "Preferences saved."
		if previousLanguage == "fr" {
			confirmation = "Préférences enregistrées."
		}
		if out, err := run("--language", language); err != nil || !strings.Contains(out, confirmation) {
			t.Fatalf("save %s: %q (%v)", language, out, err)
		}
		saved, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		reloaded, err := loadPreferences(path)
		if err != nil || reloaded.Version != 1 || reloaded.Language != language ||
			!slices.Equal(reloaded.EnabledTools, []string{"retired-cli", "fd"}) || reloaded.DefaultDifficulty != chapter.DifficultyAdvanced {
			t.Fatalf("reloaded %s: %+v (%v)", language, reloaded, err)
		}
		label, enabled, difficulty := "Language", "enabled", "Default difficulty"
		if language == "fr" {
			label, enabled, difficulty = "Langue", "activé", "Difficulté par défaut"
		}
		previousLanguage = language
		if out, err := run(); err != nil || !strings.Contains(out, label+": "+language+"\n") ||
			!strings.Contains(out, "fd: "+enabled) || !strings.Contains(out, difficulty+": advanced") ||
			!strings.Contains(out, "retired-cli") {
			t.Fatalf("consultation after saving %s: %q (%v)", language, out, err)
		}
		assertPreferencesBytes(t, path, saved)
		assertPreferencesBytes(t, progress, []byte(history))
		assertPreferencesBytes(t, override, []byte(history))
	}
	if out, err := run("--difficulty", "intermediate"); err != nil || !strings.Contains(out, "Preferences saved.") {
		t.Fatalf("update difficulty after saving language: %q (%v)", out, err)
	}
	reloaded, err := loadPreferences(path)
	if err != nil || reloaded.Language != "en" || reloaded.DefaultDifficulty != chapter.DifficultyIntermediate {
		t.Fatalf("independent update lost the saved choice: %+v (%v)", reloaded, err)
	}
	assertPreferencesBytes(t, progress, []byte(history))
	assertPreferencesBytes(t, override, []byte(history))
}

func TestPreferencesLanguageCLIRejectsInvalidChanges(t *testing.T) {
	isolateChapterHome(t)
	path := xdg.PreferencesFile()
	original := []byte(`{"version":1,"language":"fr"}`)
	writeAppTestFile(t, filepath.Dir(path), filepath.Base(path), string(original))
	for _, tc := range []struct {
		args       []string
		diagnostic string
	}{
		{[]string{"--language", ""}, "language doit valoir en ou fr"},
		{[]string{"--language", "de"}, "language doit valoir en ou fr"},
		{[]string{"--language", "en", "--enable", "fd"}, "incompatibles"},
		{[]string{"--language", "en", "--disable", "fd"}, "incompatibles"},
		{[]string{"--language", "en", "--difficulty", "advanced"}, "incompatibles"},
	} {
		out, err := runPreferencesCLI(t, append([]string{"prefs"}, tc.args...)...)
		if err == nil || !strings.Contains(err.Error(), tc.diagnostic) || strings.Contains(out, "Preferences saved.") {
			t.Fatalf("%v: %q (%v)", tc.args, out, err)
		}
		assertPreferencesBytes(t, path, original)
	}
	for _, contents := range []string{`{`, `{"version":2}`, `{"version":1,"language":null}`} {
		writeAppTestFile(t, filepath.Dir(path), filepath.Base(path), contents)
		out, err := runPreferencesCLI(t, "prefs")
		if err != nil || !strings.Contains(out, "Preferences unavailable") || !strings.Contains(out, "Language: en\n") {
			t.Fatalf("invalid stored preferences: %q (%v)", out, err)
		}
		out, err = runPreferencesCLI(t, "prefs", "--language", "fr")
		if err == nil || strings.Contains(out, "Preferences saved.") {
			t.Fatalf("overwriting invalid preferences: %q (%v)", out, err)
		}
		assertPreferencesBytes(t, path, []byte(contents))
	}
}

func TestPreferencesLanguageConflict(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preferences.json")
	writeAppTestFile(t, filepath.Dir(path), filepath.Base(path), `{"version":1,"enabled_tools":[]}`)
	initial, err := loadPreferences(path)
	if err != nil {
		t.Fatal(err)
	}
	explicit := []byte(`{"version":1,"enabled_tools":[],"language":"en"}`)
	writeAppTestFile(t, filepath.Dir(path), filepath.Base(path), string(explicit))
	updated := initial
	updated.Language = "fr"
	if _, err := savePreferences(path, initial, updated, ""); err == nil || !strings.Contains(err.Error(), "changed on disk") {
		t.Fatalf("stale edit over an explicit en choice: %v", err)
	}
	assertPreferencesBytes(t, path, explicit)
}

func TestPreferencesLanguageCLIPermissions(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode os.FileMode
	}{
		{"unreadable", 0o000},
		{"read only", 0o400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			isolateChapterHome(t)
			path := xdg.PreferencesFile()
			original := []byte(`{"version":1,"language":"en"}`)
			writeAppTestFile(t, filepath.Dir(path), filepath.Base(path), string(original))
			if err := os.Chmod(path, tc.mode); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := os.Chmod(path, 0o600); err != nil {
					t.Error(err)
				}
			})
			file, err := os.OpenFile(path, os.O_WRONLY, 0)
			if err == nil {
				_ = file.Close()
				t.Skip("test process can write despite file mode")
			}
			if !errors.Is(err, os.ErrPermission) {
				t.Fatal(err)
			}
			out, err := runPreferencesCLI(t, "prefs", "--language", "fr")
			if !errors.Is(err, os.ErrPermission) || strings.Contains(out, "Preferences saved.") {
				t.Fatalf("save over %s file: %q (%v)", tc.name, out, err)
			}
			if err := os.Chmod(path, 0o600); err != nil {
				t.Fatal(err)
			}
			assertPreferencesBytes(t, path, original)
		})
	}
}

func TestProgressOverrideRejectsPreferencesAndAliases(t *testing.T) {
	isolateChapterHome(t)
	path := xdg.PreferencesFile()
	parent := filepath.Dir(path)
	if err := os.MkdirAll(parent, 0o700); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(parent, alias); err != nil {
		t.Fatal(err)
	}
	viaAlias := filepath.Join(alias, filepath.Base(path))
	// Reject the reserved target even before it exists, so train cannot create
	// progress at the preferences location.
	if _, err := runPreferencesCLI(t, "--progress", viaAlias, "train"); err == nil {
		t.Fatal("train accepted the reserved file through an aliased directory")
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("reserved file unexpectedly exists: %v", err)
	}
	original := []byte(`{"version":1,"enabled_tools":["fd"]}`)
	writeAppTestFile(t, parent, filepath.Base(path), string(original))
	symlink := filepath.Join(t.TempDir(), "alternate.json")
	if err := os.Symlink(path, symlink); err != nil {
		t.Fatal(err)
	}
	for _, override := range []string{path, viaAlias, symlink} {
		for _, action := range [][]string{{"reset", "--yes"}, {"train"}} {
			out, err := runPreferencesCLI(t, append([]string{"--progress", override}, action...)...)
			if err == nil || !strings.Contains(out, "preferences") {
				t.Fatalf("--progress points at preferences: %q (%v)", out, err)
			}
			assertPreferencesBytes(t, path, original)
		}
	}
}

func TestPreferencesCLIReportsUnusableStorage(t *testing.T) {
	isolateChapterHome(t)
	path := xdg.PreferencesFile()
	contents := `{"version":2}`
	writeAppTestFile(t, filepath.Dir(path), filepath.Base(path), contents)
	out, err := runPreferencesCLI(t, "prefs")
	if err != nil || !strings.Contains(out, "defaults") || !strings.Contains(out, "file format is not recognized") || !strings.Contains(out, "beginner") {
		t.Fatalf("invalid file diagnostic: %q (%v)", out, err)
	}
	out, err = runPreferencesCLI(t, "prefs", "--enable", "fd")
	if err == nil || strings.Contains(out, "Preferences saved.") {
		t.Fatalf("write against invalid file: %q (%v)", out, err)
	}
	assertPreferencesBytes(t, path, []byte(contents))

	// A broken parent symlink must be refused without treating it as missing.
	blocked := filepath.Join(t.TempDir(), "missing")
	if err := os.Symlink(blocked, filepath.Join(filepath.Dir(blocked), "cli-drill")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_DATA_HOME", filepath.Dir(blocked))
	out, err = runPreferencesCLI(t, "prefs", "--enable", "fd")
	if err == nil || !strings.Contains(err.Error(), "expected a regular file") || strings.Contains(out, "Preferences saved.") {
		t.Fatalf("failed write: %q (%v)", out, err)
	}
	if _, err := os.Stat(blocked); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("failed write created storage: %v", err)
	}
}

func runPreferencesCLI(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	cmd := NewRootCommandWithPreferences(Options{DefaultFS: data.Chapters(), PreferencesPath: xdg.PreferencesFile()})
	cmd.SetIn(strings.NewReader(""))
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

func assertPreferencesBytes(t *testing.T, path string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("%s changed: %q (%v)", path, got, err)
	}
}

func TestPreferencesRejectEquivalentReplacement(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preferences.json")
	original := `{"version":1,"enabled_tools":["retired"],"default_difficulty":"advanced","language":"fr"}`
	writeAppTestFileContent(t, path, original)
	state, err := loadPreferences(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path, path+".old"); err != nil {
		t.Fatal(err)
	}
	writeAppTestFileContent(t, path, original)
	identity, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	updated := state
	updated.DefaultDifficulty = chapter.DifficultyBeginner
	if _, err := savePreferences(path, state, updated, ""); !errors.Is(err, storage.ErrChanged) {
		t.Fatalf("same-value replacement not detected: %v", err)
	}
	after, err := os.Lstat(path)
	if err != nil || !os.SameFile(identity, after) {
		t.Fatalf("preferences identity changed: %v", err)
	}
	assertPreferencesBytes(t, path, []byte(original))
	assertPreferencesBytes(t, path+".old", []byte(original))
}

func TestPreferencesFormatRefusalsInCLI(t *testing.T) {
	for name, payload := range map[string]string{
		"generic":         `{"version":1}`,
		"duplicate":       `{"version":1,"language":"en","language":"fr"}`,
		"foreign":         `{"version":1,"language":"en","notes":"FOREIGN-PAYLOAD"}`,
		"invalid Unicode": `{"version":1,"language":"en","enabled_tools":["\ud800"]}`,
	} {
		t.Run(name, func(t *testing.T) {
			f := newCLIFixture(t, payload)
			err := f.command("prefs", "--difficulty", "advanced").Execute()
			var status interface{ ExitCode() int }
			if !errors.Is(err, storage.ErrFormat) || !errors.As(err, &status) || status.ExitCode() != 1 ||
				strings.Contains(f.out.String(), "Preferences saved.") || strings.Contains(err.Error(), "FOREIGN-PAYLOAD") {
				t.Fatalf("unexpected result: %v\n%s", err, f.out.String())
			}
			f.unchanged(t, payload)
		})
	}
}

func TestPreferencesStorageLimitAndMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preferences.json")
	body := `{"version":1,"enabled_tools":[],"default_difficulty":"advanced","language":"fr"}`
	exact := body + strings.Repeat(" ", maxPreferencesBytes-len(body))
	writeAppTestFileContent(t, path, exact)
	original, err := loadPreferences(path)
	if err != nil || original.Language != "fr" {
		t.Fatalf("preferences at limit: %v", err)
	}
	updated := original
	updated.EnabledTools = []string{strings.Repeat("x", maxPreferencesBytes)}
	if _, err := savePreferences(path, original, updated, ""); !errors.Is(err, storage.ErrTooLarge) {
		t.Fatalf("oversized preferences output: %v", err)
	}
	assertPreferencesBytes(t, path, []byte(exact))

	writeAppTestFileContent(t, path, exact+" ")
	if _, err := loadPreferences(path); !errors.Is(err, storage.ErrTooLarge) {
		t.Fatalf("oversized preferences read: %v", err)
	}
	assertPreferencesBytes(t, path, []byte(exact+" "))

	writeAppTestFileContent(t, path, body)
	if err := os.Chmod(path, 0o640); err != nil {
		t.Fatal(err)
	}
	original, err = loadPreferences(path)
	if err != nil {
		t.Fatal(err)
	}
	updated = original
	updated.Language = "en"
	if _, err := savePreferences(path, original, updated, ""); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o640 {
		t.Fatalf("preferences mode: %v (%v)", info, err)
	}
}
