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
	"github.com/benabot/cli-drill/internal/i18n"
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

func TestBilingualNaturalAnswersKeepV1Identity(t *testing.T) {
	source, err := chapter.LoadBilingualFS(data.Chapters(), "*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		chapterID, itemID string
		en, fr            string
	}{
		{"12-fichiers-permissions", "missing-directory-search", "execute permission", "traversée"},
		{"14-recherche-texte-unix", "grep-exit-status", "0, 1, greater than one", "0, 1, supérieur à 1"},
		{"14-recherche-texte-unix", "find-link-type-with-follow", "only with -L", "avec -L"},
	} {
		t.Run(tc.itemID, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "progress.json")
			writeAppTestFileContent(t, path, cliHistory)
			for _, lang := range []string{"en", "fr"} {
				ch, ok := findChapter(chapter.InLanguage(source, lang), tc.chapterID)
				if !ok {
					t.Fatalf("chapter %s missing in %s", tc.chapterID, lang)
				}
				i := slices.IndexFunc(ch.Items, func(item chapter.Item) bool { return item.ID == tc.itemID })
				if i < 0 {
					t.Fatalf("exercise %s missing in %s", tc.itemID, lang)
				}
				item := ch.Items[i]
				ch.Items = []chapter.Item{item}
				answer, wrong := tc.en, tc.fr
				if lang == "fr" {
					answer, wrong = tc.fr, tc.en
				}
				messages := i18n.New(lang)
				var output bytes.Buffer
				for _, input := range []string{wrong + "\nq\n", answer + "\n"} {
					opts := Options{In: strings.NewReader(input), Out: &output, ProgressPath: path, Messages: messages}
					if err := runTraining(opts, ch); err != nil {
						t.Fatal(err)
					}
				}
				got := output.String()
				for _, text := range []string{item.Prompt, item.Explanation, messages.IncorrectAnswer(), messages.ExpectedAnswerLabel() + " " + item.Answer.Primary, "\n" + messages.CorrectAnswer() + "\n"} {
					if !strings.Contains(got, text) {
						t.Fatalf("%s: text %q missing:\n%s", lang, text, got)
					}
				}
			}
			state, err := progress.Load(path)
			if err != nil || state.Version != 1 ||
				state.ChapterScores[tc.chapterID] != (progress.ChapterScore{Attempts: 4, Correct: 2}) ||
				state.ChapterScores["retired"] != (progress.ChapterScore{Attempts: 3, Correct: 1}) ||
				!slices.Equal(state.CompletedExercises, []string{"retired/item", tc.chapterID + "/" + tc.itemID}) {
				t.Fatalf("progress diverged across languages: %+v (%v)", state, err)
			}
		})
	}
}
