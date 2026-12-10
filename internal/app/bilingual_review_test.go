package app

import (
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/benabot/cli-drill/internal/chapter"
	"github.com/benabot/cli-drill/internal/i18n"
	"github.com/benabot/cli-drill/internal/progress"
)

func TestBilingualCLIReviewVisit(t *testing.T) {
	fixture, err := os.ReadFile("../../testdata/p34-review.yaml")
	if err != nil {
		t.Fatal(err)
	}
	source, err := chapter.Load(strings.NewReader(string(fixture)))
	if err != nil {
		t.Fatal(err)
	}
	for _, lang := range []string{"en", "fr"} {
		t.Run(lang, func(t *testing.T) {
			contents := fmt.Sprintf(`{"version":1,"language":%q,"enabled_tools":["git"],"default_difficulty":"advanced"}`, lang)
			f := newCLIFixture(t, contents)
			initial, err := progress.Load(f.progress)
			if err != nil {
				t.Fatal(err)
			}
			initial.MarkCompleted(source.ID, "base-1", true)
			if _, err := progress.Save(f.progress, func(saved *progress.Progress) error { *saved = initial; return nil }); err != nil {
				t.Fatal(err)
			}
			messages := i18n.New(lang)
			ch := chapter.InLanguage([]chapter.Chapter{source}, lang)[0]
			for _, full := range []bool{false, true} {
				f.out.Reset()
				cmd := NewRootCommandWithPreferences(Options{
					DefaultFS: fstest.MapFS{"review.yaml": {Data: fixture}}, RequireBilingual: true,
					PreferencesPath: f.prefs, Out: &f.out,
				})
				args := []string{"--progress", f.progress, "train", ch.ID, "--mode", "review", "--difficulty", "beginner"}
				if full {
					args = append(args, "--all")
				}
				cmd.SetArgs(args)
				seen, batch := map[string]bool{}, map[string]bool{}
				continued, offset, batchMisses := false, 0, 0
				cmd.SetIn(recordingReader(func(p []byte) (int, error) {
					frame := f.out.String()[offset:]
					offset = f.out.Len()
					if !full && !continued && strings.Contains(frame, messages.UI().Continue) {
						acquired := 1 + len(batch) - batchMisses // Include the retired key.
						if !batch["base-1"] {
							acquired++ // The acquired exercise has yet to appear.
						}
						if len(batch) != 6 || !strings.Contains(frame, messages.SummaryCounts(6-batchMisses, 6, batchMisses, acquired)) {
							t.Fatalf("unexpected first batch:\n%s", frame)
						}
						continued, batchMisses = true, 0
						clear(batch)
						return copy(p, "c\n"), nil
					}
					for _, item := range ch.Items {
						if !strings.Contains(frame, "\n"+item.Prompt+"\n") || !strings.HasSuffix(frame, "> ") {
							continue
						}
						if item.ID == "advanced" || item.ID == "disabled" || seen[item.ID] {
							t.Fatalf("unexpected or repeated exercise: %s", item.ID)
						}
						seen[item.ID], batch[item.ID] = true, true
						total := 6
						if full {
							total = 7
						} else if continued {
							total = 1
						}
						if !strings.Contains(frame, messages.ExercisePosition(len(batch), total)) {
							t.Fatalf("unexpected position:\n%s", frame)
						}
						answer := item.Answer.Primary
						switch item.ID {
						case "quiz":
							if !strings.Contains(frame, "  - "+item.Choices[0]+"\n  - "+item.Choices[1]+"\n") {
								t.Fatalf("choices absent or reordered:\n%s", frame)
							}
							if !full {
								answer = item.Choices[0]
							}
						case "natural":
							answer = item.Answer.Accepted[0]
							if !full {
								answer = "unknown permission"
							}
						}
						if !full && (item.ID == "quiz" || item.ID == "natural") {
							batchMisses++
						}
						return copy(p, answer+"\n"), nil
					}
					return 0, io.EOF
				}))
				if err := cmd.Execute(); err != nil {
					t.Fatal(err)
				}
				output := f.out.String()
				wrong, attempts, scoreCorrect, acquired := 2, 8, 6, 6
				if full {
					wrong, attempts, scoreCorrect, acquired = 0, 15, 13, 8
				}
				if len(seen) != 7 || !seen["base-1"] || continued == full ||
					strings.Count(output, messages.IncorrectAnswer()) != wrong ||
					strings.Count(output, "\n"+messages.CorrectAnswer()+"\n") != 7-wrong ||
					!strings.Contains(output, messages.SummaryTitle(false)) ||
					!strings.Contains(output, messages.SummaryCounts(len(batch)-batchMisses, len(batch), batchMisses, acquired)) {
					t.Fatalf("unexpected review result:\n%s", output)
				}
				for _, item := range ch.Items {
					if seen[item.ID] && !strings.Contains(output, item.Explanation) {
						t.Errorf("missing localized explanation for %s", item.ID)
					}
					if !full && (item.ID == "quiz" || item.ID == "natural") && !strings.Contains(output, messages.ExpectedAnswerLabel()+" "+item.Answer.Primary) {
						t.Errorf("missing localized expected answer for %s", item.ID)
					}
				}
				checkCLIReviewProgress(t, f.progress, ch.ID, attempts, scoreCorrect, acquired)
				assertPreferencesBytes(t, f.prefs, []byte(contents))
			}
		})
	}
}

func checkCLIReviewProgress(t *testing.T, path, id string, attempts, correct, acquired int) {
	t.Helper()
	state, err := progress.Load(path)
	if err != nil || state.Version != 1 || state.ChapterScores[id] != (progress.ChapterScore{Attempts: attempts, Correct: correct}) ||
		state.ChapterScores["retired"] != (progress.ChapterScore{Attempts: 3, Correct: 1}) || len(state.CompletedExercises) != acquired ||
		!slices.Contains(state.CompletedExercises, "retired/item") || !slices.Contains(state.CompletedExercises, id+"/base-1") {
		t.Fatalf("unexpected review progress: %+v (%v)", state, err)
	}
}
