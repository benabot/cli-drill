package tui

import (
	"fmt"
	"slices"
	"strings"

	"github.com/benabot/cli-drill/internal/chapter"
	"github.com/benabot/cli-drill/internal/i18n"
	"github.com/benabot/cli-drill/internal/storage"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type preferencesScreen struct {
	list                    list.Model
	load                    func() ([]string, chapter.Difficulty, string, error)
	save                    func([]string, chapter.Difficulty, string) error
	available               []string
	enabled                 []string
	savedTools              []string
	difficulty              chapter.Difficulty
	savedLevel              chapter.Difficulty
	loadError               error
	saveError               error
	saved                   bool
	language, savedLanguage string
	messages                i18n.Catalog
	width, height           int
}

func newPreferencesScreen(opts Options, delegate list.DefaultDelegate) preferencesScreen {
	delegate.ShowDescription = false
	menu := list.New(nil, delegate, 76, 16)
	menu.FilterInput.KeyMap.Paste.SetEnabled(false)
	menu.Title = opts.Messages.Home().Preferences.Title
	menu.Styles.Title = newTUIStyles().ScreenTitle
	menu.SetShowStatusBar(false)
	menu.SetFilteringEnabled(false)
	menu.SetShowHelp(false)
	return preferencesScreen{
		list: menu, load: opts.LoadPreferences, save: opts.SavePreferences,
		available: chapter.AvailableTools(opts.Chapters), width: 76, height: 24,
		messages: opts.Messages,
	}
}

func (p *preferencesScreen) open() {
	p.enabled, p.difficulty, p.language = nil, chapter.DifficultyBeginner, p.messages.Language()
	p.loadError, p.saveError, p.saved = nil, nil, false
	if p.load != nil {
		p.enabled, p.difficulty, p.language, p.loadError = p.load()
	}
	p.savedTools, p.savedLevel, p.savedLanguage = slices.Clone(p.enabled), p.difficulty, p.language
	p.refreshItems()
	p.resize(p.width, p.height)
	p.list.ResetSelected()
}

func (p *preferencesScreen) refreshItems() {
	text := p.messages.CLI()
	items := []list.Item{listItem{title: text.DefaultDifficulty + ": " + string(p.difficulty)}}
	for _, tool := range p.available {
		status := text.Disabled
		if slices.Contains(p.enabled, tool) {
			status = text.Enabled
		}
		items = append(items, listItem{title: tool + ": " + status})
	}
	items = append(items, listItem{title: p.messages.LanguageChoice(p.language)})
	for _, tool := range chapter.UnavailableTools(p.available, p.enabled) {
		items = append(items, listItem{title: fmt.Sprintf("%q: %s", tool, p.messages.Preferences().Removed)})
	}
	p.list.SetItems(items)
}

func (p preferencesScreen) editable() bool {
	return p.loadError == nil && p.save != nil
}

func (p preferencesScreen) dirty() bool {
	if p.language != p.savedLanguage || p.difficulty != p.savedLevel || len(p.enabled) != len(p.savedTools) {
		return true
	}
	for _, tool := range p.enabled {
		if !slices.Contains(p.savedTools, tool) {
			return true
		}
	}
	return false
}

func (p *preferencesScreen) changeSelected() {
	if !p.editable() {
		return
	}
	index := p.list.Index()
	switch {
	case index == 0:
		p.difficulty = nextDifficulty(p.difficulty)
	case index == len(p.available)+1:
		if p.language == "fr" {
			p.language = "en"
		} else {
			p.language = "fr"
		}
	case index > 0 && index <= len(p.available):
		tool := p.available[index-1]
		if i := slices.Index(p.enabled, tool); i >= 0 {
			p.enabled = slices.Delete(slices.Clone(p.enabled), i, i+1)
		} else {
			p.enabled = append(slices.Clone(p.enabled), tool)
		}
	default:
		return // A removed module is displayed for information only.
	}
	p.saveError, p.saved = nil, false
	p.refreshItems()
	p.resize(p.width, p.height)
}

func (p *preferencesScreen) saveDraft() bool {
	if !p.editable() || !p.dirty() {
		return false
	}
	p.saveError = p.save(p.enabled, p.difficulty, p.language)
	p.saved = p.saveError == nil || storage.WasPublished(p.saveError)
	if p.saved {
		p.savedTools, p.savedLevel, p.savedLanguage = slices.Clone(p.enabled), p.difficulty, p.language
	}
	p.resize(p.width, p.height)
	return p.saved
}

func (p preferencesScreen) notes() string {
	styles := newTUIStyles()
	text := p.messages.Preferences()
	status := text.NoChanges
	switch {
	case p.loadError != nil:
		status = styles.Warning.Render(text.LoadFailed + " " + p.messages.StorageCause(p.loadError))
	case storage.WasPublished(p.saveError):
		status = styles.Warning.Render(p.messages.StorageCause(p.saveError))
	case p.saveError != nil:
		status = styles.Warning.Render(text.SaveFailed + p.messages.StorageCause(p.saveError))
	case p.saved:
		status = styles.Info.Render(p.messages.CLI().PreferencesSaved)
	case p.dirty():
		status = styles.Info.Render(text.Unsaved)
	}
	return p.wrap(text.Details + "\n" + status)
}

func (p preferencesScreen) footerText() string {
	if !p.editable() {
		return p.messages.Preferences().ReadOnlyFooter
	}
	return footerText(footerPreferences, p.messages)
}

func (p preferencesScreen) wrap(text string) string {
	return lipgloss.NewStyle().Width(p.width).Render(text)
}

func (p *preferencesScreen) resize(width, height int) {
	p.width, p.height = width, height
	footerHeight := lipgloss.Height(p.wrap(p.footerText()))
	// Leave room for status, both separators and outer padding.
	p.list.SetSize(width, max(3, height-lipgloss.Height(p.notes())-footerHeight-6))
}

func (m *model) openPreferences() {
	m.preferences.open()
	m.screen = screenPreferences
	m.scrollOffset, m.showHelp = 0, false
}

func (m model) updatePreferences(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, tea.Quit
	case "esc", "backspace", "g":
		m.goHome()
	case "enter":
		m.scrollOffset = 0
		m.preferences.changeSelected()
	case "s":
		if m.preferences.saveDraft() {
			m.applyLanguage(m.preferences.language)
		}
		if m.preferences.saveError != nil {
			m.scrollOffset = m.page().lastOffset()
		}
	default:
		m.scrollOffset = 0
		var cmd tea.Cmd
		m.preferences.list, cmd = m.preferences.list.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m model) preferencesView() string {
	return strings.Join([]string{
		m.preferences.list.View(),
		m.preferences.notes(),
	}, "\n")
}

// applyLanguage is only called from the preferences screen after a successful save.
func (m *model) applyLanguage(language string) {
	m.messages = i18n.New(language)
	m.result.Language = m.messages.Language()
	m.chapters = chapter.InLanguage(m.chapters, m.result.Language)
	index := m.home.Index()
	m.home.SetItems(homeItems(m.messages))
	m.home.Select(index)
	m.home.Title = m.messages.UI().Actions
	m.chapterList.FilterInput.Prompt = m.messages.UI().FilterPrompt
	m.preferences.messages = m.messages
	m.preferences.list.Title = m.messages.Home().Preferences.Title
	m.preferences.refreshItems()
	m.resize(m.width, m.height)
}
