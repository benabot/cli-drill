package tui

import (
	"errors"
	"unicode/utf8"

	"github.com/benabot/cli-drill/internal/i18n"
	"github.com/benabot/cli-drill/internal/terminalinput"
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
	if !m.editingChapterFilter() && (!m.editingAnswer() || m.progressPublicationUncertain()) {
		m.pasteNotice = m.messages.UI().PasteUnavailable
		if len(msg.Runes) == 1 && msg.Runes[0] == rune(pasteTimeSignal[0]) {
			m.pasteNotice = m.messages.PasteTimedOut()
		}
		return m, nil
	}
	if m.rejectText(msg.Runes, true) {
		return m, nil
	}
	var cmd tea.Cmd
	if m.editingAnswer() {
		m.input, cmd = m.input.Update(msg)
	} else {
		m.scrollOffset = 0
		m.chapterList, cmd = m.chapterList.Update(msg)
	}
	return m, cmd
}

func (m *model) rejectTypedText(msg tea.KeyMsg) bool {
	return (msg.Type == tea.KeyRunes || msg.Type == tea.KeySpace) && m.rejectText(msg.Runes, false)
}

func (m *model) rejectText(runes []rune, paste bool) bool {
	var draft string
	var maxRunes, maxBytes int
	switch {
	case m.editingAnswer():
		draft, maxRunes, maxBytes = m.input.Value(), terminalinput.AnswerRunes, terminalinput.AnswerBytes
	case m.editingChapterFilter():
		draft, maxRunes, maxBytes = m.chapterList.FilterInput.Value(), terminalinput.FilterRunes, terminalinput.FilterBytes
	default:
		return false
	}
	problem := textProblem(m.messages, runes, draft, maxRunes, maxBytes, paste)
	if problem == "" {
		return false
	}
	if m.editingAnswer() {
		m.input.Err = errors.New(problem)
	} else {
		m.pasteNotice = problem
	}
	return true
}

// Validate the whole insertion before Bubbles sanitizes or truncates it.
func textProblem(messages i18n.Catalog, runes []rune, draft string, maxRunes, maxBytes int, paste bool) string {
	tooLong := messages.InputTooLong
	if paste {
		tooLong = messages.PasteTooLong
		if len(runes) == 1 {
			switch runes[0] {
			case rune(pasteSizeSignal[0]):
				return tooLong(maxRunes, maxBytes)
			case rune(pasteTimeSignal[0]):
				return messages.PasteTimedOut()
			}
		}
	}
	if len(runes) > maxRunes || len(draft) > maxBytes || len(runes)+utf8.RuneCountInString(draft) > maxRunes {
		return tooLong(maxRunes, maxBytes)
	}
	bytes := len(draft)
	for _, r := range runes {
		switch {
		case r == '\r' || r == '\n' || r == '\u2028' || r == '\u2029':
			return messages.PasteRejected()
		case r != '\t' && (terminalinput.UnsafeRune(r) || r == utf8.RuneError || !utf8.ValidRune(r)):
			return messages.UI().PasteControls
		}
		bytes += utf8.RuneLen(r)
	}
	if bytes > maxBytes {
		return tooLong(maxRunes, maxBytes)
	}
	return ""
}
