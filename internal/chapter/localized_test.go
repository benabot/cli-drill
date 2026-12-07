package chapter_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/benabot/cli-drill/data"
	"github.com/benabot/cli-drill/internal/chapter"
	"github.com/benabot/cli-drill/internal/exercise"
)

const bilingualFixture = `
id: sample
text:
  en: {title: Sample, description: English description}
  fr: {title: Exemple, description: Description française}
items:
  - id: meaning
    type: concept
    exercise_type: multiple-choice
    choices: [right, wrong]
    answer: {choice_id: right}
    text:
      en: {prompt: Select the meaning, explanation: The meaning is correct, choices: {right: Meaning, wrong: Style}}
      fr: {prompt: Choisir le sens, explanation: Le sens est correct, choices: {right: Sens, wrong: Style}}
`

func TestLoadBilingualChapter(t *testing.T) {
	ch, err := chapter.Load(strings.NewReader(bilingualFixture))
	if err != nil {
		t.Fatal(err)
	}
	if ch.Title != "Exemple" || len(ch.Items) != 1 || !ch.Items[0].MatchAnswer("Sens") || ch.Items[0].MatchAnswer("Meaning") {
		t.Fatalf("unexpected French view: %+v", ch)
	}
}

func TestBilingualChoiceIdentityAndCompleteness(t *testing.T) {
	ch, err := chapter.Load(strings.NewReader(bilingualFixture))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ lang, correct, other string }{
		{"en", "Meaning", "Sens"}, {"fr", "Sens", "Meaning"},
	} {
		view := chapter.InLanguage([]chapter.Chapter{ch}, tc.lang)[0]
		item := view.Items[0]
		ids := item.ChoiceIDs()
		if len(ids) != 2 || ids[0] != "right" || ids[1] != "wrong" ||
			!item.MatchChoice(0) || item.MatchChoice(1) ||
			!item.MatchAnswer(tc.correct) || item.MatchAnswer(tc.other) {
			t.Fatalf("%s: wrong choice identity or language: %+v", tc.lang, item)
		}
	}
	for _, tc := range []struct{ name, old, replacement string }{
		{"missing English title", "title: Sample, ", ""},
		{"missing French explanation", "explanation: Le sens est correct, ", ""},
		{"missing choice", "right: Meaning, ", ""},
		{"unknown choice", "right: Meaning", "alien: Meaning"},
		{"ambiguous label", "wrong: Style", "wrong: Meaning"},
		{"unknown correct ID", "choice_id: right", "choice_id: alien"},
		{"duplicate choice ID", "choices: [right, wrong]", "choices: [right, right]"},
		{"typo in translated field", "prompt: Select", "promtp: Select"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := strings.Replace(bilingualFixture, tc.old, tc.replacement, 1)
			if _, err := chapter.Load(strings.NewReader(input)); err == nil {
				t.Fatal("invalid bilingual chapter accepted")
			}
		})
	}
}

func TestEmbeddedCorpusHasBothLanguageProjections(t *testing.T) {
	source, err := chapter.LoadBilingualFS(data.Chapters(), "*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	en, fr := chapter.InLanguage(source, "en"), chapter.InLanguage(source, "fr")
	if len(en) != 13 || len(fr) != len(en) {
		t.Fatalf("got %d EN and %d FR embedded chapters", len(en), len(fr))
	}
	var total, quizzes, captures, labels, commonLabels int
	var localized []string
	for i, english := range en {
		french := fr[i]
		if english.ID != french.ID || english.Family != french.Family || english.LearningOrder != french.LearningOrder ||
			len(english.Items) != len(french.Items) {
			t.Fatalf("chapter identity differs: %s vs %s", english.ID, french.ID)
		}
		for j, item := range english.Items {
			other := french.Items[j]
			total++
			if item.ID != other.ID || item.Type != other.Type || item.ExerciseType != other.ExerciseType ||
				item.Difficulty != other.Difficulty || !slices.Equal(item.Tools, other.Tools) {
				t.Fatalf("exercise identity or metadata differs: %s/%s", english.ID, item.ID)
			}
			if item.Prompt == other.Prompt || item.Explanation == other.Explanation {
				t.Fatalf("untranslated exercise text: %s/%s", english.ID, item.ID)
			}
			if item.ExerciseType == exercise.TypeKeySequence {
				captures++
			}
			if len(item.Choices) == 0 {
				if item.Answer.Primary != other.Answer.Primary {
					localized = append(localized, english.ID+"/"+item.ID)
				} else if !slices.Equal(item.Answer.Accepted, other.Answer.Accepted) {
					t.Fatalf("shared answer variants differ: %s/%s", english.ID, item.ID)
				}
				continue
			}
			quizzes++
			labels += len(item.Choices)
			if ids := item.ChoiceIDs(); len(ids) != len(item.Choices) || !slices.Equal(ids, other.ChoiceIDs()) {
				t.Fatalf("choice identities differ: %s/%s", english.ID, item.ID)
			}
			for k, label := range item.Choices {
				if label == other.Choices[k] {
					commonLabels++
				}
				if item.MatchChoice(k) != other.MatchChoice(k) ||
					item.MatchAnswer(label) != item.MatchChoice(k) ||
					other.MatchAnswer(other.Choices[k]) != other.MatchChoice(k) {
					t.Fatalf("correct choice differs: %s/%s", english.ID, item.ID)
				}
			}
		}
	}
	if total != 446 || quizzes != 99 || captures != 18 {
		t.Fatalf("got %d exercises, %d quizzes, %d captures", total, quizzes, captures)
	}
	if labels != 303 || commonLabels != 57 {
		t.Fatalf("got %d choice labels per language, including %d shared", labels, commonLabels)
	}
	if want := []string{"12-fichiers-permissions/missing-directory-search", "14-recherche-texte-unix/grep-exit-status", "14-recherche-texte-unix/find-link-type-with-follow"}; !slices.Equal(localized, want) {
		t.Fatalf("localized natural-answer identities: got %v, want %v", localized, want)
	}
}

func TestCorpusNaturalAnswersUseTheSelectedLanguage(t *testing.T) {
	source, err := chapter.LoadBilingualFS(data.Chapters(), "*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id      string
		en, fr  string
		invalid string
		shared  []string
	}{
		// The unaccented French spelling also happens to be an admitted English word.
		{"12-fichiers-permissions/missing-directory-search", "Execute permission", "Exécution", "read permission", []string{"x", "execution"}},
		{"14-recherche-texte-unix/grep-exit-status", "0, 1, greater than 1", "0, 1, supérieur à 1", "0, 1, 1", []string{"0 1 >1", "0, 1, >1"}},
		{"14-recherche-texte-unix/find-link-type-with-follow", "Only with -L.", "Seulement avec -L.", "Only with -l.", nil},
	} {
		t.Run(tc.id, func(t *testing.T) {
			find := func(lang string) chapter.Item {
				t.Helper()
				for _, ch := range chapter.InLanguage(source, lang) {
					for _, item := range ch.Items {
						if ch.ID+"/"+item.ID == tc.id {
							return item
						}
					}
				}
				t.Fatalf("exercise missing in %s", lang)
				return chapter.Item{}
			}
			en, fr := find("en"), find("fr")
			for _, pair := range []struct {
				active, other chapter.Item
				primary       string
			}{{en, fr, tc.en}, {fr, en, tc.fr}} {
				if pair.active.Answer.Primary != pair.primary || !pair.active.MatchAnswer(pair.primary) ||
					pair.active.MatchAnswer(pair.other.Answer.Primary) || pair.active.MatchAnswer(tc.invalid) {
					t.Fatalf("wrong natural answer set: %+v", pair.active.Answer)
				}
				for _, value := range append(slices.Clone(pair.active.Answer.Accepted), tc.shared...) {
					if !pair.active.MatchAnswer(value) {
						t.Errorf("%q rejected in %q", value, pair.primary)
					}
				}
				for _, value := range pair.other.Answer.Accepted {
					if !slices.Contains(tc.shared, value) && pair.active.MatchAnswer(value) {
						t.Errorf("foreign variant %q admitted in %q", value, pair.primary)
					}
				}
			}
		})
	}
}

func TestEditorialCorpusCorrections(t *testing.T) {
	source, err := chapter.LoadBilingualFS(data.Chapters(), "*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, lang := range []string{"en", "fr"} {
		t.Run(lang, func(t *testing.T) {
			items := make(map[string]chapter.Item)
			for _, ch := range chapter.InLanguage(source, lang) {
				for _, item := range ch.Items {
					items[ch.ID+"/"+item.ID] = item
				}
			}
			type answerCase struct{ id, correct, wrong string }
			answers := []answerCase{
				{"05-outils-quotidiens/atuin-search-date-window", "atuin search --after 2025-03-01 -b 2025-03-03 docker", "atuin search -a 2025-03-01 -b 2025-03-03 docker"},
				{"05-outils-quotidiens/atuin-cwd-period-failure", "atuin search -c /atelier/api --after 2025-03-01 -e 2 deploy", "atuin search -c /atelier/api -a 2025-03-01 -e 2 deploy"},
				{"08-micro/nano-start-forward-search", "Ctrl+W", "Ctrl+B"},
				{"09-markdown-glow/markdown-add-section-heading", "## Installation ##", "### Installation ##"},
			}
			if lang == "en" {
				answers = append(answers,
					answerCase{"12-fichiers-permissions/missing-directory-search", "execute permission", "traversée"},
					answerCase{"14-recherche-texte-unix/find-link-type-with-follow", "only with -L", "only with -l"},
				)
			} else {
				answers = append(answers,
					answerCase{"12-fichiers-permissions/missing-directory-search", "execution", "execute permission"},
					answerCase{"14-recherche-texte-unix/find-link-type-with-follow", "avec -L", "avec -l"},
				)
			}
			for _, tc := range answers {
				item := items[tc.id]
				if !item.MatchAnswer(tc.correct) {
					t.Errorf("%s: rejected %q", tc.id, tc.correct)
				}
				if item.MatchAnswer(tc.wrong) {
					t.Errorf("%s: accepted %q", tc.id, tc.wrong)
				}
			}
			for _, tc := range []struct {
				id      string
				correct int
			}{
				{"05-outils-quotidiens/lazygit-staged-vs-unstaged", 2},
				{"08-micro/nano-move-line-by-cut-paste", 0},
				{"09-markdown-glow/markdown-missing-fence-swallows-heading", 0},
				{"10-workflows-dotfiles/git-status-two-columns", 1},
				{"11-flux-shell/pipefail-head-sigpipe", 0},
			} {
				item := items[tc.id]
				if ids := item.ChoiceIDs(); !slices.Equal(ids, []string{"choice-1", "choice-2", "choice-3"}) {
					t.Errorf("%s: changed choice order or identities: %v", tc.id, ids)
					continue
				}
				for i, label := range item.Choices {
					want := i == tc.correct
					if item.MatchChoice(i) != want || item.MatchAnswer(label) != want {
						t.Errorf("%s: unexpected result for choice %d (%q)", tc.id, i+1, label)
					}
				}
			}
		})
	}
}
