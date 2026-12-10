package tui

import (
	"errors"
	"strings"
	"testing"

	"github.com/benabot/cli-drill/internal/chapter"
	"github.com/benabot/cli-drill/internal/i18n"
	tea "github.com/charmbracelet/bubbletea"
)

func TestOrdinaryInputUsesFieldLimits(t *testing.T) {
	m := newModel(Options{Messages: i18n.New("en"), Chapters: []chapter.Chapter{{ID: "test", Title: "Test"}}})
	m.home.Select(1)
	opened, _ := m.handleEnter()
	m = opened.(model)
	m.chapterList, _ = m.chapterList.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("/")})
	m.chapterList.FilterInput.SetValue(strings.Repeat("é", 127))
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("é")})
	m = next.(model)
	if got := m.chapterList.FilterInput.Value(); got != strings.Repeat("é", 128) {
		t.Fatalf("filter rejected its exact limit: %d bytes", len(got))
	}
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeySpace, Runes: []rune(" ")})
	m = next.(model)
	if got := m.chapterList.FilterInput.Value(); got != strings.Repeat("é", 128) || m.pasteNotice == "" {
		t.Fatalf("filter accepted a space beyond its limit: %d bytes, notice %q", len(got), m.pasteNotice)
	}
}

func TestTUIDiagnosticEscapesDynamicCause(t *testing.T) {
	for _, lang := range []string{"en", "fr"} {
		m := newModel(Options{Messages: i18n.New(lang)})
		m.preferencesError = errors.New("café\x1b[2J\u009b31m\u202e\n")
		view := m.View()
		if strings.ContainsAny(view, "\u009b\u202e") || strings.Contains(view, "\x1b[2J") ||
			!strings.Contains(view, `café\x1b`) {
			t.Errorf("%s: unsafe view %q", lang, view)
		}
	}
}
