package tui

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/benabot/cli-drill/internal/chapter"
	"github.com/benabot/cli-drill/internal/i18n"
	"github.com/benabot/cli-drill/internal/storage"
	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

func terminalPaste(text string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Paste: true, Runes: []rune(text)}
}

func TestTerminalPasteAnswer(t *testing.T) {
	tests := []struct {
		name, draft, paste, want string
		reject, uncertain        bool
	}{
		{name: "shell syntax and accents", draft: "printf ", paste: "'été'\t| sort && echo \"fini\"", want: "printf 'été' | sort && echo \"fini\""},
		{name: "empty", draft: "pwd", want: "pwd"},
		{name: "line separator", paste: "p\u2028wd", reject: true},
		{name: "line feed", paste: "pwd\nls", reject: true},
		{name: "carriage return", paste: "pwd\rls", reject: true},
		{name: "control", paste: "p\x1bwd", reject: true},
		{name: "bidi control", paste: "p\u202Ewd", reject: true},
		{name: "rune limit", paste: strings.Repeat("x", 1024), want: strings.Repeat("x", 1024)},
		{name: "above rune limit", paste: strings.Repeat("x", 1025), reject: true},
		{name: "above byte limit", paste: strings.Repeat("💡", 513), reject: true},
		{name: "existing draft counts toward limit", draft: "pwd", paste: strings.Repeat("x", 1022), reject: true},
		{name: "uncertain publication", draft: "pwd", paste: "ls", reject: true, uncertain: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := recordingPath(t)
			ch := recordingChapter()
			ch.Items = ch.Items[3:]
			m := startTestTraining(t, newModel(Options{Chapters: []chapter.Chapter{ch}, ProgressPath: path}))
			m.input.SetValue(tc.draft)
			if tc.uncertain {
				m.progressError, m.progressSaveError = storage.ErrUncertain, true
			}
			updated, _ := m.Update(terminalPaste(tc.paste))
			got := updated.(model)
			want := tc.want
			if tc.reject {
				want = tc.draft
			}
			if got.input.Value() != want || got.summary.Total != 0 || got.answerState != answerPending {
				t.Fatalf("paste changed draft or exercise unexpectedly (draft length %d, want %d)", len(got.input.Value()), len(want))
			}
			if tc.reject {
				got = press(t, got, tea.KeyEnter)
			}
			if data, err := os.ReadFile(path); err != nil || string(data) != recordingHistory {
				t.Fatal("paste changed progress")
			}
			if tc.uncertain && !errors.Is(got.progressError, storage.ErrUncertain) {
				t.Fatal("paste cleared an uncertain publication")
			}
		})
	}
}

func TestTerminalPasteChapterFilter(t *testing.T) {
	for _, lang := range []string{"en", "fr"} {
		t.Run(lang, func(t *testing.T) {
			m := newTestModel(t, Options{Messages: i18n.New(lang)})
			m.openChapters(false)
			m = press(t, m, tea.KeyRunes, '/')
			m.chapterList.FilterInput.Cursor.SetMode(cursor.CursorStatic)
			query := m.chapterList.Items()[0].(listItem).title
			updated, cmd := m.Update(terminalPaste(query))
			m = updated.(model)
			if cmd == nil {
				t.Fatal("filter was not recomputed after native paste")
			}
			updated, _ = m.Update(cmd())
			m = updated.(model)
			if m.chapterList.FilterInput.Value() != query || m.chapterList.FilterState() != list.Filtering ||
				len(m.chapterList.VisibleItems()) == 0 || m.chapterList.VisibleItems()[0].(listItem).title != query {
				t.Fatal("filter did not receive the pasted text and apply its results")
			}
			for _, invalid := range []string{"\r\n", "\x00", strings.Repeat("x", 129), strings.Repeat("💡", 65), strings.Repeat("x", 128)} {
				updated, cmd = m.Update(terminalPaste(invalid))
				m = updated.(model)
				if cmd != nil || m.chapterList.FilterInput.Value() != query || m.chapterList.FilterState() != list.Filtering {
					t.Fatal("rejected filter paste changed the query or ran a command")
				}
			}
		})
	}
}

func TestTerminalPasteOutsideTextDoesNotAct(t *testing.T) {
	for _, current := range []screen{screenHome, screenChapters, screenChapterDetail, screenTraining, screenTrainingSummary, screenStats, screenPreferences} {
		m := newTestModel(t, Options{})
		m.screen = current
		if current == screenTraining {
			m.session = recordingChapter()
			m.itemIndex = 2 // The synthetic multiple-choice exercise.
		}
		for _, message := range []tea.KeyMsg{terminalPaste("j"), terminalPaste("q"), terminalPaste("/"), {Type: tea.KeyEnter, Paste: true}} {
			updated, cmd := m.Update(message)
			got := updated.(model)
			if cmd != nil || got.screen != current || got.choiceIndex != 0 || got.itemIndex != m.itemIndex ||
				got.summary.Total != 0 || got.result.CaptureChapter.ID != "" {
				t.Fatalf("paste acted as a shortcut on screen %d", current)
			}
		}
	}
}

func TestClipboardBindingsStayDisabled(t *testing.T) {
	m := newTestModel(t, Options{})
	for _, step := range []struct {
		name string
		run  func(*model)
	}{
		{"initial model", func(*model) {}},
		{"language change in preferences", func(m *model) {
			m.openPreferences()
			m.applyLanguage("fr")
		}},
		{"navigation", func(m *model) {
			m.openChapters(false)
			m.openDetail(0, chapter.TextExercises)
		}},
		{"new exercise", func(m *model) { m.resetTextTraining() }},
		{"fresh model after capture", func(m *model) { *m = newTestModel(t, Options{Messages: m.messages}) }},
	} {
		t.Run(step.name, func(t *testing.T) {
			step.run(&m)
			for _, enabled := range []bool{
				m.input.KeyMap.Paste.Enabled(),
				m.chapterList.FilterInput.KeyMap.Paste.Enabled(),
				m.home.FilterInput.KeyMap.Paste.Enabled(),
				m.preferences.list.FilterInput.KeyMap.Paste.Enabled(),
			} {
				if enabled {
					t.Fatal("external paste binding is enabled")
				}
			}
		})
	}
}
