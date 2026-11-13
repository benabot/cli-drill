package tui

import (
	"testing"

	"github.com/benabot/cli-drill/internal/chapter"
	"github.com/benabot/cli-drill/internal/exercise"
	"github.com/benabot/cli-drill/internal/i18n"
	tea "github.com/charmbracelet/bubbletea"
)

func TestLocalizedHomeNavigation(t *testing.T) {
	for _, tc := range []struct {
		lang, start, browse, shortcuts, progress, preferences, quit string
	}{
		{"en", "Start training", "Browse chapters", "Keyboard shortcuts", "My progress", "Preferences", "Quit"},
		{"fr", "Commencer", "Parcourir les chapitres", "Raccourcis clavier", "Ma progression", "Préférences", "Quitter"},
	} {
		t.Run(tc.lang, func(t *testing.T) {
			mixed := keySequenceChapter()
			mixed.ID = "mixed"
			text := textChapter().Items[0]
			text.ID = "text"
			mixed.Items = append(mixed.Items, text)
			second := keySequenceChapter()
			second.ID = "second"
			chapters := []chapter.Chapter{textChapter(), mixed, second}
			for _, action := range []struct {
				id    homeAction
				title string
				want  screen
			}{
				{homeActionStartTraining, tc.start, screenTraining},
				{homeActionBrowse, tc.browse, screenChapters},
				{homeActionShortcuts, tc.shortcuts, screenChapters},
				{homeActionStats, tc.progress, screenStats},
				{homeActionPreferences, tc.preferences, screenPreferences},
				{homeActionQuit, tc.quit, screenHome},
			} {
				m := newTestModel(t, Options{Chapters: chapters, Messages: i18n.New(tc.lang)})
				m.home.Select(homeActionIndex(action.id))
				if got := m.home.SelectedItem().(listItem).Title(); got != action.title {
					t.Fatalf("selected title: %q, want %q", got, action.title)
				}
				next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
				m = next.(model)
				assertScreen(t, m, action.want)
				switch action.id {
				case homeActionQuit:
					assertQuitCommand(t, cmd)
				case homeActionStartTraining:
					if m.session.ID != chapters[0].ID {
						t.Fatalf("start selected %s", m.session.ID)
					}
				case homeActionBrowse, homeActionShortcuts:
					index, scope, count := 1, chapter.AllExercises, 2
					if action.id == homeActionShortcuts {
						index, scope, count = 0, chapter.KeyExercises, 1
					}
					m.chapterList.Select(index)
					m = press(t, m, tea.KeyEnter)
					assertScreen(t, m, screenChapterDetail)
					if m.detailScope != scope || m.currentChapter().ID != mixed.ID {
						t.Fatalf("wrong chapter or scope: %s / %v", m.currentChapter().ID, m.detailScope)
					}
					next, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
					capture := next.(model).result.CaptureChapter
					assertQuitCommand(t, cmd)
					if capture.ID != mixed.ID || len(capture.Items) != count {
						t.Fatalf("wrong capture selection: %#v", capture)
					}
				}
			}
		})
	}
}

func TestLocalizedFeedbackKeepsCorrectionAndNavigation(t *testing.T) {
	for _, tc := range []struct{ lang, incorrect, expected string }{
		{"en", "Incorrect answer.", "Expected answer: pwd"},
		{"fr", "Réponse incorrecte.", "Réponse attendue : pwd"},
	} {
		t.Run(tc.lang, func(t *testing.T) {
			path := recordingPath(t)
			chapters := []chapter.Chapter{recordingChapter()}
			chapters[0].Items = append([]chapter.Item(nil), chapters[0].Items[:2]...)
			m := startTestTraining(t, newModel(Options{
				Chapters: chapters, ProgressPath: path, Messages: i18n.New(tc.lang),
			}))
			m.input.SetValue("wrong")
			m = press(t, m, tea.KeyEnter)
			if m.answerState != answerIncorrect || m.footerContext() != footerTextFeedback {
				t.Fatal("wrong answer did not enter feedback")
			}
			assertContains(t, m.View(), tc.incorrect)
			assertContains(t, m.View(), tc.expected)
			assertSavedRecording(t, path, 1, 0)
			m = press(t, m, tea.KeyEnter)
			if m.answerState != answerPending || m.currentItem().ExerciseType != exercise.TypeScenario {
				t.Fatal("feedback did not advance to the next question")
			}
			m.input.SetValue("pwd")
			m = press(t, m, tea.KeyEnter)
			if m.answerState != answerCorrect {
				t.Fatal("correct answer did not enter feedback")
			}
			assertContains(t, m.View(), "Correct.")
			assertNotContains(t, m.View(), tc.expected)
			assertSavedRecording(t, path, 2, 1, "text/scenario")
			m = press(t, m, tea.KeyEnter)
			assertScreen(t, m, screenTrainingSummary)
			assertContains(t, m.View(), tc.expected)
		})
	}
}
