package i18n

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestInterfaceCatalogueCompleteAndParameterized(t *testing.T) {
	for _, lang := range []string{"en", "fr"} {
		c := New(lang)
		for _, group := range []any{c.UI(), c.Preferences(), c.Navigation(), c.Capture()} {
			value := reflect.ValueOf(group)
			for i := range value.NumField() {
				if strings.TrimSpace(value.Field(i).String()) == "" {
					t.Fatalf("%s empty %s", lang, value.Type().Field(i).Name)
				}
			}
		}
		for _, text := range []string{c.LanguageChoice("fr"), c.DifficultyLine("advanced", true), c.SessionMode(false, true), c.SessionMode(true, false), c.SessionFormat(true, 7, 6), c.SessionFormat(false, 7, 6), c.SessionFormat(false, 0, 6), c.Acquired(1, 2), c.Acquired(0, 1), c.EligibleCount(2), c.HistoricalScore(2, 7), c.ChapterTotal(3), c.ModulesToEnable([]string{"fd + fzf", "rg"}), c.NoTextExercises("advanced"), c.ExercisePosition(2, 7), c.SummaryTitle(true), c.SummaryTitle(false), c.SummaryCounts(3, 7, 4, 12), c.InitialBatch(3, 7), c.ImmediateRetries(2, 3), c.MoreToReview(4), c.HistoryTotals(12, 3), c.ProgressProblem(false, errors.New("OS")), c.ProgressProblem(true, errors.New("OS")), c.PasteRejected(), c.SessionInterrupted(), c.EmptyChapter("id-7"), c.CapturePosition(2, 7)} {
			if text == "" || strings.Contains(text, "%!") {
				t.Fatalf("%s: %s", lang, text)
			}
		}
		for _, tc := range []struct {
			text string
			want []string
		}{
			{c.SummaryCounts(3, 7, 4, 12), []string{"3/7", "4", "12"}},
			{c.ExercisePosition(2, 7), []string{"2/7"}},
			{c.ModulesToEnable([]string{"fd + fzf", "rg"}), []string{"fd + fzf", "rg"}},
			{c.ProgressProblem(false, errors.New("cause-token")), []string{"cause-token"}},
			{c.ProgressProblem(true, errors.New("cause-token")), []string{"cause-token"}},
		} {
			for _, fragment := range tc.want {
				if !strings.Contains(tc.text, fragment) {
					t.Errorf("%s: lost parameter or technical fragment %q in %q", lang, fragment, tc.text)
				}
			}
		}
	}
	if (Catalog{}).Language() != "en" || New("").UI() != New("en").UI() {
		t.Fatal("default must be English")
	}
}
