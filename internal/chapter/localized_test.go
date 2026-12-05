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
	if len(en) != 13 {
		t.Fatalf("got %d embedded chapters", len(en))
	}
	var total, quizzes, captures int
	for i, english := range en {
		french := fr[i]
		if english.ID != french.ID || len(english.Items) != len(french.Items) {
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
				continue
			}
			quizzes++
			if ids := item.ChoiceIDs(); len(ids) != len(item.Choices) || !slices.Equal(ids, other.ChoiceIDs()) {
				t.Fatalf("choice identities differ: %s/%s", english.ID, item.ID)
			}
			for k, label := range item.Choices {
				if item.MatchChoice(k) != other.MatchChoice(k) || item.MatchAnswer(label) != item.MatchChoice(k) {
					t.Fatalf("correct choice differs: %s/%s", english.ID, item.ID)
				}
			}
		}
	}
	if total != 446 || quizzes != 99 || captures != 18 {
		t.Fatalf("got %d exercises, %d quizzes, %d captures", total, quizzes, captures)
	}
}

func TestCorpusNaturalAnswersUseTheSelectedLanguage(t *testing.T) {
	source, err := chapter.LoadBilingualFS(data.Chapters(), "*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ lang, correct, other string }{
		{"en", "Execute permission", "traversée"}, {"fr", "Exécution", "Execute permission"},
	} {
		for _, ch := range chapter.InLanguage(source, tc.lang) {
			for _, item := range ch.Items {
				if ch.ID == "12-fichiers-permissions" && item.ID == "missing-directory-search" {
					if !item.MatchAnswer(tc.correct) || item.MatchAnswer(tc.other) || !item.MatchAnswer("x") {
						t.Fatalf("%s: wrong natural or shared answer set: %+v", tc.lang, item.Answer)
					}
				}
			}
		}
	}
}
