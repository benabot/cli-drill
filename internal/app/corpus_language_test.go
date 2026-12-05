package app

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/benabot/cli-drill/data"
	"github.com/benabot/cli-drill/internal/chapter"
	"github.com/benabot/cli-drill/internal/progress"
)

func TestCorpusLanguageChangeKeepsAcquiredExercise(t *testing.T) {
	dir := t.TempDir()
	prefs, history := filepath.Join(dir, "preferences.json"), filepath.Join(dir, "progress.json")
	writeAppTestFileContent(t, prefs, `{"version":1,"language":"en","enabled_tools":["git","retired"],"default_difficulty":"intermediate"}`)
	var out bytes.Buffer
	run := func(input string, args ...string) string {
		t.Helper()
		out.Reset()
		cmd := NewRootCommandWithPreferences(Options{
			DefaultFS: data.Chapters(), RequireBilingual: true, PreferencesPath: prefs,
			In: strings.NewReader(input), Out: &out,
		})
		cmd.SetArgs(append([]string{"--progress", history}, args...))
		if err := cmd.Execute(); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	args := []string{"train", "00-premiers-pas", "--difficulty", "beginner"}
	if en := run("pwd", args...); !strings.Contains(en, "Print the current working directory") ||
		!strings.Contains(en, "pwd prints the current working directory") {
		t.Fatalf("English exercise or explanation missing: %s", en)
	}
	state, err := progress.Load(history)
	if err != nil || state.Version != 1 || !slices.Equal(state.CompletedExercises, []string{"00-premiers-pas/pwd"}) {
		t.Fatalf("unexpected progress: %+v (%v)", state, err)
	}
	saved, err := os.ReadFile(history)
	if err != nil {
		t.Fatal(err)
	}
	run("", "prefs", "--language", "fr")
	p, err := loadPreferences(prefs)
	if err != nil || p.Language != "fr" || p.DefaultDifficulty != chapter.DifficultyIntermediate ||
		!slices.Equal(p.EnabledTools, []string{"git", "retired"}) {
		t.Fatalf("preferences lost after changing language: %+v (%v)", p, err)
	}
	fr := run("", args...)
	if !strings.Contains(fr, "Premiers pas Unix") || !strings.Contains(fr, "Liste les noms visibles") ||
		strings.Contains(fr, "Affiche le chemin du répertoire courant") {
		t.Fatalf("French Learn view did not skip the exercise acquired in English: %s", fr)
	}
	assertPreferencesBytes(t, history, saved)
}
