package tui

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/benabot/cli-drill/internal/chapter"
	"github.com/benabot/cli-drill/internal/i18n"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func chooseTestLanguage(t *testing.T, m model) model {
	t.Helper()
	m.preferences.list.Select(len(m.preferences.available) + 1)
	return press(t, m, tea.KeyEnter)
}

func TestLanguageDraftSaveCancelAndFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	const history = `{"version":1,"completed_exercises":["retired/item"],"chapter_scores":{"retired":{"attempts":4,"correct":1}},"streak":2}`
	if err := os.WriteFile(path, []byte(history), 0600); err != nil {
		t.Fatal(err)
	}
	tools, level, language := []string{"retired-cli", "fd"}, chapter.DifficultyAdvanced, "fr"
	writes := 0
	fail := false
	opts := preferenceTestOptions()
	opts.Messages = i18n.New(language)
	opts.ProgressPath = path
	opts.LoadPreferences = func() ([]string, chapter.Difficulty, string, error) { return slices.Clone(tools), level, language, nil }
	opts.SavePreferences = func(saved []string, d chapter.Difficulty, l string) error {
		writes++
		if fail {
			return errors.New("synthetic save failure")
		}
		tools, level, language = slices.Clone(saved), d, l
		return nil
	}
	m := newTestModel(t, opts)
	m.resize(80, 30)
	// A cancelled draft never changes the current catalogue or persistent values.
	m = openTestPreferences(t, m)
	m = chooseTestLanguage(t, m)
	assertContains(t, m.preferencesView(), "Langue: English")
	if m.messages.Language() != "fr" {
		t.Fatal("draft changed current language")
	}
	m = press(t, m, tea.KeyEsc)
	if writes != 0 || language != "fr" {
		t.Fatal("cancel saved a draft")
	}
	assertContains(t, m.View(), "Commencer")
	// A failed save retains the previous catalogue and keeps the draft editable.
	fail = true
	m = openTestPreferences(t, m)
	m = chooseTestLanguage(t, m)
	m = press(t, m, tea.KeyRunes, 's')
	if m.messages.Language() != "fr" || language != "fr" {
		t.Fatal("failed save changed language")
	}
	assertContains(t, m.preferencesView(), "Enregistrement impossible")
	assertContains(t, strings.Join(strings.Fields(m.preferencesView()), " "), "synthetic save failure")
	fail = false
	m = press(t, m, tea.KeyRunes, 's')
	if language != "en" || m.messages.Language() != "en" || m.result.Language != "en" {
		t.Fatal("save did not apply English immediately")
	}
	assertContains(t, m.preferencesView(), "Preferences saved.")
	assertContains(t, m.preferencesView(), "Language: English")
	m = press(t, m, tea.KeyEsc)
	assertContains(t, m.View(), "Start training")
	m = openTestPreferences(t, m)
	m = chooseTestLanguage(t, m)
	m = press(t, m, tea.KeyRunes, 's')
	if language != "fr" || m.messages.Language() != "fr" {
		t.Fatal("return to French required a restart")
	}
	assertContains(t, m.preferencesView(), "Préférences enregistrées.")
	m = press(t, m, tea.KeyEsc)
	assertContains(t, m.View(), "Commencer")
	if writes != 3 || level != chapter.DifficultyAdvanced || !slices.Equal(tools, []string{"retired-cli", "fd"}) {
		t.Fatalf("lost preferences: %v %s %d", tools, level, writes)
	}
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, []byte(history)) {
		t.Fatal("language change modified progress")
	}
}

func TestLanguageAbsentChoiceAndSessionFreeze(t *testing.T) {
	saved := ""
	opts := preferenceTestOptions()
	opts.LoadPreferences = func() ([]string, chapter.Difficulty, string, error) {
		return nil, chapter.DifficultyBeginner, saved, nil
	}
	opts.SavePreferences = func(_ []string, _ chapter.Difficulty, l string) error { saved = l; return nil }
	m := openTestPreferences(t, newTestModel(t, opts))
	assertContains(t, m.preferencesView(), "Language: English")
	m = press(t, m, tea.KeyEnter)
	m = press(t, m, tea.KeyRunes, 's')
	if saved != "" {
		t.Fatal("unrelated difficulty change materialized language")
	}
	m = chooseTestLanguage(t, m)
	m = chooseTestLanguage(t, m)
	if !m.preferences.dirty() {
		t.Fatal("explicit English is indistinguishable from absent choice")
	}
	m = press(t, m, tea.KeyRunes, 's')
	if saved != "en" {
		t.Fatal("explicit English not saved")
	}
	m = press(t, m, tea.KeyEsc)
	// External preference changes cannot switch an active session.
	saved = "fr"
	m = startTestTraining(t, m)
	before := m.messages
	m = press(t, m, tea.KeyRunes, 'p')
	if m.screen != screenTraining || m.messages != before || m.input.Value() != "p" {
		t.Fatal("session changed language or opened preferences")
	}
}

func TestInterfaceSurfacesInBothLanguages(t *testing.T) {
	for _, lang := range []string{"en", "fr"} {
		t.Run(lang, func(t *testing.T) {
			opts := preferenceTestOptions()
			opts.Messages = i18n.New(lang)
			m := newTestModel(t, opts)
			m.openChapters(false)
			assertContains(t, m.View(), m.messages.ChaptersTitle())
			if m.chapterList.FilterInput.Prompt != m.messages.UI().FilterPrompt {
				t.Fatal("unlocalized filter")
			}
			m.openDetail(0, chapter.AllExercises)
			assertContains(t, m.View(), m.messages.UI().Session)
			m = m.answerOrAdvance() // No active session: stays safe and returns home.
			m = startTestTraining(t, m)
			assertContains(t, m.View(), m.messages.ExercisePosition(1, 1))
			// A deliberately changed visible title cannot select a different action.
			m.input.SetValue("wrong")
			m = press(t, m, tea.KeyEnter)
			if m.answerState != answerIncorrect {
				t.Fatal("wrong answer lost typed state")
			}
			assertContains(t, m.View(), m.messages.IncorrectAnswer())
			m = press(t, m, tea.KeyEnter)
			assertScreen(t, m, screenTrainingSummary)
			assertContains(t, m.View(), m.messages.SummaryTitle(false))
			assertContains(t, m.View(), m.messages.UI().Review)
			m = press(t, m, tea.KeyRunes, 'r')
			assertScreen(t, m, screenTraining)
			m = press(t, m, tea.KeyEsc)
			m = press(t, m, tea.KeyRunes, 'g')
			m.home.Select(homeActionIndex(homeActionStats))
			m = press(t, m, tea.KeyEnter)
			assertContains(t, m.View(), m.messages.UI().CurrentProgress)
			assertContains(t, m.helpView(), m.messages.UI().Help)
			// Empty-state rendering uses our localized message, keeping Bubbles' model.
			m.chapters = nil
			m.openChapters(false)
			assertContains(t, m.chapterBrowserView(), m.messages.UI().NoChapters)
		})
	}
}

func TestLocalizedInterfacesFitSmallWindows(t *testing.T) {
	for _, lang := range []string{"en", "fr"} {
		opts := preferenceTestOptions()
		opts.Messages = i18n.New(lang)
		opts.Chapters[0].Description = strings.Repeat("Long description avec accents éèà. ", 10)
		for _, size := range [][2]int{{80, 24}, {40, 12}, {16, 6}, {8, 3}} {
			m := newTestModel(t, opts)
			m.resize(size[0], size[1])
			for _, screen := range []screen{screenHome, screenChapters, screenChapterDetail, screenStats, screenPreferences, screenTraining, screenTrainingSummary} {
				switch screen {
				case screenChapters:
					m.openChapters(false)
				case screenChapterDetail:
					m.openDetail(0, chapter.AllExercises)
				case screenPreferences:
					m.openPreferences()
				case screenTraining:
					m.goHome()
					m = startTestTraining(t, m)
				default:
					m.screen = screen
				}
				m.resize(size[0], size[1])
				for _, view := range []string{m.View(), func() string { m.scroll(1); return m.View() }()} {
					w, h := lipgloss.Size(view)
					if w > size[0] || h > size[1] {
						t.Fatalf("%s screen %d: %dx%d exceeds %v\n%s", lang, screen, w, h, size, view)
					}
				}
			}
		}
	}
}

func TestLocalizedFilterEmptyAndLongFeedback(t *testing.T) {
	for _, lang := range []string{"en", "fr"} {
		messages := i18n.New(lang)
		m := newTestModel(t, Options{Messages: messages})
		m.openChapters(false)
		m.chapterList.SetFilterText("no-such-chapter-798")
		assertContains(t, m.chapterBrowserView(), messages.UI().NoMatches)
		m.chapterList.SetFilterState(list.Filtering)
		assertContains(t, m.chapterBrowserView(), strings.TrimSpace(messages.UI().FilterPrompt))
		m = press(t, m, tea.KeyEsc)
		assertScreen(t, m, screenChapters)
		if len(m.chapterList.VisibleItems()) != 1 {
			t.Fatal("empty-state rendering broke filter cancellation")
		}
		m.goHome()
		m = startTestTraining(t, m)
		m.session.Items[0].Explanation = strings.Repeat("Explication du corpus.\n", 18) + "Fin du contenu pédagogique."
		m.input.SetValue("wrong")
		m = press(t, m, tea.KeyEnter)
		before, err := os.ReadFile(m.progressPath)
		if err != nil {
			t.Fatal(err)
		}
		m = resizeTest(t, m, 40, 12)
		pages := allTestPages(t, m, 40, 12)
		assertContains(t, pages, messages.IncorrectAnswer())
		assertContains(t, pages, "Fin du contenu pédagogique.")
		after, err := os.ReadFile(m.progressPath)
		if err != nil || !bytes.Equal(before, after) {
			t.Fatal("reading long feedback modified progress")
		}
	}
}

func TestPasteDiagnosticsUseSessionLanguage(t *testing.T) {
	for _, lang := range []string{"en", "fr"} {
		m := startTestTraining(t, newTestModel(t, Options{Messages: i18n.New(lang)}))
		for _, tc := range []struct {
			msg    tea.KeyMsg
			en, fr string
		}{
			{tea.KeyMsg{Type: tea.KeyCtrlV}, "Paste with your terminal shortcut.", "Colle avec le raccourci de ton terminal."},
			{terminalPaste("p\nwd"), "single line", "une seule ligne"},
			{terminalPaste("p\x00wd"), "control characters", "caractères de contrôle"},
			{terminalPaste(strings.Repeat("x", 1025)), "1024 characters and 2048 bytes", "1024 caractères et 2048 octets"},
		} {
			updated, _ := m.Update(tc.msg)
			m = updated.(model)
			want := tc.en
			if lang == "fr" {
				want = tc.fr
			}
			assertContains(t, m.View(), want)
		}
		m.goHome()
		updated, _ := m.Update(terminalPaste("p"))
		assertContains(t, updated.(model).View(), m.messages.UI().PasteUnavailable)
	}
}
