package tui

import (
	"errors"
	"unicode"
	"unicode/utf8"

	"github.com/benabot/cli-drill/internal/i18n"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

func (m model) editingAnswer() bool {
	return m.screen == screenTraining && m.answerState == answerPending && m.currentItem() != nil && !m.isMultipleChoice()
}

func (m model) editingChapterFilter() bool {
	return m.screen == screenChapters && m.chapterList.FilterState() == list.Filtering
}

func (m model) updateTerminalPaste(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.Type != tea.KeyRunes || len(msg.Runes) == 0 {
		return m, nil
	}
	m.pasteNotice = ""
	var cmd tea.Cmd
	switch {
	case m.editingAnswer() && !m.progressPublicationUncertain():
		if notice := pasteProblem(m.messages, msg.Runes, m.input.Value(), 1024, 2048); notice != "" {
			m.input.Err = errors.New(notice)
			return m, nil
		}
		m.input, cmd = m.input.Update(msg)
	case m.editingChapterFilter():
		if notice := pasteProblem(m.messages, msg.Runes, m.chapterList.FilterInput.Value(), 128, 256); notice != "" {
			m.pasteNotice = notice
			return m, nil
		}
		m.scrollOffset = 0
		m.chapterList, cmd = m.chapterList.Update(msg)
	default:
		m.pasteNotice = m.messages.UI().PasteUnavailable
	}
	return m, cmd
}

// Check the entire insertion before Bubbles sanitizes it. Bubbles converts
// each tab to one space in both single-line fields.
func pasteProblem(messages i18n.Catalog, runes []rune, draft string, maxRunes, maxBytes int) string {
	if len(runes) > maxRunes || len(draft) > maxBytes || len(runes)+utf8.RuneCountInString(draft) > maxRunes {
		return messages.PasteTooLong(maxRunes, maxBytes)
	}
	bytes := len(draft)
	for _, r := range runes {
		switch {
		case r == '\r' || r == '\n' || r == '\u2028' || r == '\u2029':
			return messages.PasteRejected()
		case r != '\t' && (unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) || r == utf8.RuneError || !utf8.ValidRune(r)):
			return messages.UI().PasteControls
		}
		bytes += utf8.RuneLen(r)
	}
	if bytes > maxBytes {
		return messages.PasteTooLong(maxRunes, maxBytes)
	}
	return ""
}
