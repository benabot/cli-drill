package tui

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/benabot/cli-drill/internal/chapter"
	"github.com/benabot/cli-drill/internal/i18n"
	"github.com/benabot/cli-drill/internal/progress"
	tea "github.com/charmbracelet/bubbletea"
)

func TestBilingualTUIReviewVisit(t *testing.T) {
	fixture, err := os.Open("../../testdata/p34-review.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer fixture.Close()
	source, err := chapter.Load(fixture)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ lang, review, correct, incorrect string }{
		{"en", "Mode: Review (random order)", "Correct.", "Incorrect answer."},
		{"fr", "Mode : Réviser (ordre aléatoire)", "Correct.", "Réponse incorrecte."},
	} {
		t.Run(tc.lang, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "progress.json")
			initial := progress.Default()
			initial.MarkCompleted("retired", "item", true)
			initial.MarkCompleted(source.ID, "base-1", true)
			if _, err := progress.Save(path, func(saved *progress.Progress) error { *saved = initial; return nil }); err != nil {
				t.Fatal(err)
			}
			opts := Options{
				Chapters: chapter.InLanguage([]chapter.Chapter{source}, tc.lang), ProgressPath: path, Messages: i18n.New(tc.lang),
				LoadPreferences: func() ([]string, chapter.Difficulty, string, error) {
					return []string{"git"}, chapter.DifficultyAdvanced, tc.lang, nil
				},
			}
			for _, full := range []bool{false, true} {
				m := newTestModel(t, opts)
				m.home.Select(homeActionIndex(homeActionBrowse))
				m = press(t, m, tea.KeyEnter)
				m = press(t, m, tea.KeyEnter)
				assertScreen(t, m, screenChapterDetail)
				m = press(t, m, tea.KeyRunes, 'd')
				m = press(t, m, tea.KeyRunes, 'm')
				assertContains(t, m.chapterDetailView(), tc.review)
				if full {
					m = press(t, m, tea.KeyRunes, 'a')
				}
				m = press(t, m, tea.KeyEnter)
				seen := map[string]bool{}
				batches := []int{6, 1}
				if full {
					batches = []int{7}
				}
				for i, size := range batches {
					misses := 0
					for j := range size {
						assertScreen(t, m, screenTraining)
						item := m.currentItem()
						if item == nil || seen[item.ID] || item.ID == "disabled" || item.ID == "advanced" {
							t.Fatalf("unexpected or repeated exercise: %+v", item)
						}
						seen[item.ID] = true
						view := m.trainingView()
						assertContains(t, view, item.Prompt)
						assertContains(t, view, opts.Messages.ExercisePosition(j+1, size))
						wrong := !full && (item.ID == "quiz" || item.ID == "natural")
						switch item.ID {
						case "quiz":
							if !strings.Contains(view, "> "+item.Choices[0]+"\n  "+item.Choices[1]) {
								t.Fatalf("choices absent or reordered:\n%s", view)
							}
							if full {
								m = press(t, m, tea.KeyDown)
							}
						case "natural":
							answer := item.Answer.Accepted[0]
							if wrong {
								answer = "unknown permission"
							}
							m = press(t, m, tea.KeyRunes, []rune(answer)...)
						default:
							m = press(t, m, tea.KeyRunes, []rune("drill-token")...)
						}
						m = press(t, m, tea.KeyEnter)
						feedback := m.trainingView()
						assertContains(t, feedback, item.Explanation)
						if wrong {
							misses++
							assertContains(t, feedback, tc.incorrect)
							assertContains(t, feedback, opts.Messages.ExpectedAnswerLabel()+" "+item.Answer.Primary)
						} else {
							assertContains(t, feedback, tc.correct)
						}
						m = press(t, m, tea.KeyEnter)
					}
					assertScreen(t, m, screenTrainingSummary)
					assertContains(t, m.trainingSummaryView(), opts.Messages.SummaryCounts(size-misses, size, misses, len(m.progress.CompletedExercises)))
					if i+1 < len(batches) {
						assertContains(t, m.footer(), opts.Messages.UI().Continue)
						m = press(t, m, tea.KeyRunes, 'c')
					} else {
						assertNotContains(t, m.footer(), opts.Messages.UI().Continue)
					}
				}
				if len(seen) != 7 || !seen["base-1"] {
					t.Fatalf("review omitted an eligible exercise: %v", seen)
				}
				_, quit := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
				assertQuitCommand(t, quit)
				attempts, correct, acquired := 8, 6, 6
				if full {
					attempts, correct, acquired = 15, 13, 8
				}
				state, err := progress.Load(path)
				if err != nil || state.Version != 1 || state.ChapterScores[source.ID] != (progress.ChapterScore{Attempts: attempts, Correct: correct}) ||
					state.ChapterScores["retired"] != (progress.ChapterScore{Attempts: 1, Correct: 1}) || len(state.CompletedExercises) != acquired ||
					!slices.Contains(state.CompletedExercises, "retired/item") || !slices.Contains(state.CompletedExercises, source.ID+"/base-1") {
					t.Fatalf("unexpected review progress: %+v (%v)", state, err)
				}
			}
		})
	}
}
