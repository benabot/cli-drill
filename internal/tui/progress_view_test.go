package tui

import (
	"strings"
	"testing"

	"github.com/benabot/cli-drill/data"
	"github.com/benabot/cli-drill/internal/chapter"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func TestProgressViewWithNoHistory(t *testing.T) {
	m := newTestModel(t, Options{})
	m.home.Select(homeActionIndex(homeActionStats))
	m = press(t, m, tea.KeyEnter)
	view := m.View()
	for _, label := range []string{
		"Current progress", "Difficulty: Beginner",
		"Acquired: 0 of 1 eligible exercise", "[------------]",
		"Based on difficulty and enabled modules",
		"Overall history", "Total acquired exercises: 0", "Chapters practised: 0",
		"Acquired exercises remain in history after disabling a module.",
		"esc back",
	} {
		assertContains(t, view, label)
	}
	m = press(t, m, tea.KeyEsc)
	assertScreen(t, m, screenHome)
}

func TestProgressAndChapterViewsFitAfterResize(t *testing.T) {
	chapters, err := chapter.LoadFS(data.Chapters(), "*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	m := newTestModel(t, Options{Chapters: chapters})
	for _, width := range []int{80, 64, 80} {
		updated, _ := m.Update(tea.WindowSizeMsg{Width: width, Height: 24})
		m = updated.(model)
		m.home.Select(homeActionIndex(homeActionStats))
		m = press(t, m, tea.KeyEnter)
		views := map[string]string{"progress": m.View()}
		m = press(t, m, tea.KeyEsc)
		for i, ch := range chapters {
			m.openDetail(i, chapter.AllExercises)
			view := m.View()
			assertContains(t, strings.Join(strings.Fields(view), " "), ch.Description)
			for _, heading := range []string{"Chapter", "My session", "My progress"} {
				assertContains(t, view, heading)
			}
			if !ch.Guided() {
				assertContains(t, view, "Mode: Learn (random order)")
				m = press(t, m, tea.KeyRunes, 'm')
				if m.detailMode != chapter.ModeReview {
					t.Fatal("m did not offer review on an independent chapter")
				}
			}
			views[ch.ID] = view
		}
		for name, view := range views {
			if w, h := lipgloss.Size(view); w > width || h > 24 {
				t.Fatalf("%s exceeds %dx24: %dx%d\n%s", name, width, w, h, view)
			}
		}
		m = press(t, m, tea.KeyRunes, 'g')
		assertScreen(t, m, screenHome)
	}
}
