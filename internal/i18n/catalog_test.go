package i18n

import (
	"reflect"
	"strings"
	"testing"
)

func TestCatalogLanguageAndParameters(t *testing.T) {
	for _, tc := range []struct {
		language, eligible, notice, incorrect string
	}{
		{"en", "Eligible exercises: 0/12 · chapter-7", "at advanced difficulty", "Incorrect answer."},
		{"fr", "Exercices éligibles : 0/12 · chapter-7", "au niveau advanced", "Réponse incorrecte."},
	} {
		t.Run(tc.language, func(t *testing.T) {
			c := New(tc.language)
			if got := c.EligibleExercises(0, 12, "chapter-7"); got != tc.eligible {
				t.Fatalf("eligible exercises: %q", got)
			}
			if got := c.NoEligibleShortcuts("advanced"); !strings.Contains(got, tc.notice) || strings.Contains(got, "%!") {
				t.Fatalf("shortcut notice: %q", got)
			}
			if got := c.IncorrectAnswer(); got != tc.incorrect {
				t.Fatalf("incorrect answer: %q", got)
			}
			for _, msg := range []string{c.ChaptersTitle(), c.CorrectAnswer(), c.ExpectedAnswerLabel(), c.CaptureUnavailable()} {
				if strings.TrimSpace(msg) == "" {
					t.Fatal("empty message")
				}
			}
			home := reflect.ValueOf(c.Home())
			for i := range home.NumField() {
				action := home.Field(i).Interface().(ActionText)
				if strings.TrimSpace(action.Title) == "" || strings.TrimSpace(action.Description) == "" {
					t.Errorf("empty home text at position %d", i)
				}
			}
		})
	}
	if zero := (Catalog{}); zero.Home() != New("en").Home() || New("").Home() != zero.Home() {
		t.Fatal("default catalog is not English")
	}
}
