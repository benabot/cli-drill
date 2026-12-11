package tui

import (
	"errors"
	"io"
	"os"
	"strings"

	"github.com/benabot/clisati/internal/chapter"
	"github.com/benabot/clisati/internal/exercise"
	"github.com/benabot/clisati/internal/i18n"
	"github.com/benabot/clisati/internal/progress"
	"github.com/benabot/clisati/internal/storage"
	"github.com/benabot/clisati/internal/terminalinput"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/term"
)

type screen int

const (
	screenHome screen = iota
	screenChapters
	screenChapterDetail
	screenTraining
	screenTrainingSummary
	screenStats
	screenPreferences
)

type homeAction uint8

const (
	homeActionStartTraining homeAction = iota + 1
	homeActionBrowse
	homeActionShortcuts
	homeActionStats
	homeActionPreferences
	homeActionQuit
)

type answerState uint8

const (
	answerPending answerState = iota
	answerCorrect
	answerIncorrect
)

type footerContext int

const (
	footerNavigation footerContext = iota
	footerReadOnly
	footerFilterInput
	footerFilteredList
	footerChapterDetail
	footerKeySequenceDetail
	footerTextInput
	footerChoiceInput
	footerTextFeedback
	footerTrainingSummary
	footerPreferences
	footerHome
)

func homeItems(messages i18n.Catalog) []list.Item {
	text := messages.Home()
	item := func(action homeAction, text i18n.ActionText) listItem {
		return listItem{action: action, title: text.Title, description: text.Description}
	}
	return []list.Item{
		item(homeActionStartTraining, text.StartTraining),
		item(homeActionBrowse, text.Browse),
		item(homeActionShortcuts, text.Shortcuts),
		item(homeActionStats, text.Progress),
		item(homeActionPreferences, text.Preferences),
		item(homeActionQuit, text.Quit),
	}
}

type Options struct {
	In              io.Reader
	Out             io.Writer
	Chapters        []chapter.Chapter
	Messages        i18n.Catalog
	ProgressPath    string
	PreferencesPath string
	// LoadPreferences returns the stored language; an empty string preserves an absent choice.
	LoadPreferences    func() ([]string, chapter.Difficulty, string, error)
	SavePreferences    func([]string, chapter.Difficulty, string) error
	CaptureUnavailable bool
}

type Result struct {
	CaptureChapter chapter.Chapter
	AllExercises   bool
	Language       string
}

type listItem struct {
	action            homeAction
	title             string
	description       string
	searchDescription string
	index             int
}

func (i listItem) Title() string       { return i.title }
func (i listItem) Description() string { return i.description }
func (i listItem) FilterValue() string {
	text := i.title + " " + i.description
	if i.searchDescription != "" {
		text += "\n" + i.searchDescription
	}
	return text
}

type tuiStyleSet struct {
	ScreenTitle lipgloss.Style
	Subtitle    lipgloss.Style
	Muted       lipgloss.Style
	Info        lipgloss.Style
	Success     lipgloss.Style
	Warning     lipgloss.Style
	Footer      lipgloss.Style
	Separator   lipgloss.Style
}

func newTUIStyles() tuiStyleSet {
	return tuiStyleSet{
		ScreenTitle: lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86")),
		Subtitle:    lipgloss.NewStyle().Foreground(lipgloss.Color("252")),
		Muted:       lipgloss.NewStyle().Foreground(lipgloss.Color("244")),
		Info:        lipgloss.NewStyle().Foreground(lipgloss.Color("111")),
		Success:     lipgloss.NewStyle().Bold(true).Foreground(lipgloss.AdaptiveColor{Light: "28", Dark: "78"}),
		Warning:     lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("214")),
		Footer:      lipgloss.NewStyle().Foreground(lipgloss.Color("246")),
		Separator:   lipgloss.NewStyle().Foreground(lipgloss.Color("240")),
	}
}

type model struct {
	screen             screen
	messages           i18n.Catalog
	brand              homeBrand
	home               list.Model
	chapterList        list.Model
	browserScope       chapter.ExerciseScope
	preferences        preferencesScreen
	input              textinput.Model
	chapters           []chapter.Chapter
	progress           progress.Progress
	progressPath       string
	preferencesPath    string
	progressError      error
	progressSaveError  bool
	chapterIndex       int
	itemIndex          int
	choiceIndex        int
	answerState        answerState
	summary            chapter.BatchResult
	firstSummary       chapter.BatchResult
	reviewing          bool
	showHelp           bool
	result             Result
	filter             chapter.SessionFilter
	preferencesError   error
	detailDifficulty   chapter.Difficulty
	detailMode         chapter.SessionMode
	detailAll          bool
	detailScope        chapter.ExerciseScope
	browserNotice      string
	pasteNotice        string
	captureUnavailable bool
	session            chapter.Chapter
	visit              chapter.Visit
	width, height      int
	scrollOffset       int
}

func RunWithOptions(opts Options) (_ Result, resultErr error) {
	// Keep resize reflow and old TUI frames out of the shell's normal buffer.
	options := []tea.ProgramOption{tea.WithAltScreen()}
	initial := newModel(opts)
	input := opts.In
	if input == nil {
		input = os.Stdin
	}
	input, restore, err := prepareInput(input)
	if err != nil {
		return Result{}, err
	}
	if restore != nil {
		defer func() { resultErr = errors.Join(resultErr, restore()) }()
	}
	if opts.In != nil || restore != nil {
		options = append(options, tea.WithInput(input))
	}
	if opts.Out != nil {
		options = append(options, tea.WithOutput(opts.Out))
		if terminal, ok := opts.Out.(interface{ Fd() uintptr }); ok {
			if width, height, err := term.GetSize(terminal.Fd()); err == nil && width > 0 && height > 0 {
				initial.resize(width, height)
			}
		}
	}
	finalModel, err := tea.NewProgram(initial, options...).Run()
	if errors.Is(err, errPasteEOF) {
		return Result{}, errors.New(opts.Messages.Diagnostic(i18n.TerminalPasteIncomplete, "", ""))
	}
	if err != nil {
		return Result{}, err
	}
	if final, ok := finalModel.(model); ok {
		return final.result, nil
	}
	return Result{}, nil
}

func newModel(opts Options) model {
	styles := newTUIStyles()
	homeRenderer := lipgloss.DefaultRenderer()
	if opts.Out != nil && opts.Out != os.Stdout {
		homeRenderer = lipgloss.NewRenderer(opts.Out)
	}
	// Resolve the background before Bubble Tea starts reading terminal input.
	lightBackground := homeRenderer.ColorProfile().Name() != "Ascii" && !homeRenderer.HasDarkBackground()
	delegate := list.NewDefaultDelegate()
	delegate.SetSpacing(0)
	delegate.Styles.NormalTitle = delegate.Styles.NormalTitle.Foreground(lipgloss.Color("252"))
	delegate.Styles.NormalDesc = delegate.Styles.NormalDesc.Foreground(lipgloss.Color("244"))
	delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.
		Foreground(lipgloss.Color("213")).
		BorderForeground(lipgloss.Color("177"))
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.
		Foreground(lipgloss.Color("177")).
		BorderForeground(lipgloss.Color("177"))

	homeDelegate := delegate
	homeTitle := styles.ScreenTitle
	if lightBackground {
		selectedBorder := lipgloss.Color("91")
		homeTitle = homeTitle.Renderer(homeRenderer).Foreground(lipgloss.Color("23"))
		homeDelegate.Styles.NormalTitle = delegate.Styles.NormalTitle.Renderer(homeRenderer).Foreground(lipgloss.Color("235"))
		homeDelegate.Styles.NormalDesc = delegate.Styles.NormalDesc.Renderer(homeRenderer).Foreground(lipgloss.Color("240"))
		homeDelegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.Renderer(homeRenderer).
			Foreground(lipgloss.Color("90")).BorderForeground(selectedBorder)
		homeDelegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.Renderer(homeRenderer).
			Foreground(lipgloss.Color("91")).BorderForeground(selectedBorder)
	}
	home := list.New(homeItems(opts.Messages), homeDelegate, 80, 24)
	home.FilterInput.KeyMap.Paste.SetEnabled(false)
	home.Title = opts.Messages.UI().Actions
	home.SetShowStatusBar(false)
	home.SetFilteringEnabled(false)
	home.SetShowHelp(false)
	home.Styles.Title = homeTitle

	chapterDelegate := delegate
	chapterDelegate.SetHeight(2)
	accent := lipgloss.AdaptiveColor{Light: "90", Dark: "213"}
	secondary := lipgloss.AdaptiveColor{Light: "240", Dark: "249"}
	chapterDelegate.Styles.NormalTitle = chapterDelegate.Styles.NormalTitle.
		Foreground(lipgloss.AdaptiveColor{Light: "235", Dark: "252"})
	chapterDelegate.Styles.NormalDesc = chapterDelegate.Styles.NormalDesc.Foreground(secondary)
	chapterDelegate.Styles.SelectedTitle = chapterDelegate.Styles.SelectedTitle.
		Bold(true).Foreground(accent).BorderForeground(accent)
	chapterDelegate.Styles.SelectedDesc = chapterDelegate.Styles.SelectedDesc.
		Foreground(secondary).BorderForeground(accent)
	chapterList := list.New(nil, chapterDelegate, 80, 20)
	chapterList.FilterInput.KeyMap.Paste.SetEnabled(false)
	chapterList.FilterInput.CharLimit = terminalinput.FilterRunes
	chapterList.SetShowTitle(false)
	chapterList.FilterInput.Prompt = opts.Messages.UI().FilterPrompt
	chapterList.SetShowStatusBar(false)
	chapterList.SetShowHelp(false)

	input := textinput.New()
	input.KeyMap.Paste.SetEnabled(false)
	input.CharLimit = terminalinput.AnswerRunes
	input.Focus()

	localProgress, progressErr := loadProgress(opts.ProgressPath)
	preferences := newPreferencesScreen(opts, delegate)
	return model{
		screen:             screenHome,
		result:             Result{Language: opts.Messages.Language()},
		messages:           opts.Messages,
		brand:              newHomeBrand(homeRenderer, lightBackground),
		home:               home,
		chapterList:        chapterList,
		preferences:        preferences,
		input:              input,
		chapters:           opts.Chapters,
		progress:           localProgress,
		progressPath:       opts.ProgressPath,
		preferencesPath:    opts.PreferencesPath,
		progressError:      progressErr,
		filter:             chapter.SessionFilter{AvailableTools: preferences.available, Difficulty: chapter.DifficultyBeginner},
		captureUnavailable: opts.CaptureUnavailable,
	}
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.Paste {
			return m.updateTerminalPaste(msg)
		}
		m.pasteNotice = ""
		if m.rejectTypedText(msg) {
			return m, nil
		}
		if msg.Type == tea.KeyCtrlV && !msg.Alt {
			if m.editingAnswer() || m.editingChapterFilter() {
				m.pasteNotice = m.messages.UI().PasteWithTerminal
			}
			return m, nil
		}
		switch msg.Type {
		case tea.KeyPgUp:
			if m.scroll(-1) {
				return m, nil
			}
		case tea.KeyPgDown:
			if m.scroll(1) {
				return m, nil
			}
		}
		if m.screen == screenPreferences {
			return m.updatePreferences(msg)
		}
		if m.screen == screenChapters && msg.String() != "ctrl+c" {
			if m.editingChapterFilter() {
				m.scrollOffset = 0
				var cmd tea.Cmd
				m.chapterList, cmd = m.chapterList.Update(msg)
				return m, cmd
			}
			if m.chapterList.FilterState() == list.FilterApplied && msg.String() == "esc" {
				m.scrollOffset = 0
				m.chapterList.ResetFilter()
				return m, nil
			}
		}
		if m.screen == screenTrainingSummary {
			switch msg.String() {
			case "ctrl+c", "q":
				return m, tea.Quit
			case "g":
				m.goHome()
				return m, nil
			case "esc":
				m.back()
				return m, nil
			case "c":
				m.nextBatch()
				return m, nil
			case "r":
				m.reviewErrors()
				return m, nil
			case "enter":
				return m.handleEnter()
			}
			return m, nil
		}
		if m.screen == screenTraining {
			switch msg.String() {
			case "ctrl+c":
				return m, tea.Quit
			case "esc":
				m.back()
				return m, nil
			case "enter":
				return m.handleEnter()
			}
			if m.answerState == answerPending {
				if m.isMultipleChoice() {
					switch msg.String() {
					case "up", "k":
						m.choiceIndex = max(0, m.choiceIndex-1)
						m.focusChoice()
					case "down", "j":
						m.choiceIndex = max(0, min(len(m.currentItem().Choices)-1, m.choiceIndex+1))
						m.focusChoice()
					}
					return m, nil
				}
				var cmd tea.Cmd
				m.input, cmd = m.input.Update(msg)
				return m, cmd
			}
			return m, nil
		}
		if m.screen == screenHome && msg.String() == "p" {
			m.openPreferences()
			return m, nil
		}
		if m.screen == screenChapterDetail && m.changeSessionChoice(msg.String()) {
			m.scrollOffset = 0
			return m, nil
		}
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "h":
			m.showHelp = !m.showHelp
			m.scrollOffset = 0
			if m.showHelp {
				m.scrollOffset = m.page().lastOffset()
			}
			return m, nil
		case "g":
			m.goHome()
			return m, nil
		case "esc", "backspace":
			m.back()
			return m, nil
		case "enter":
			return m.handleEnter()
		}
	case tea.WindowSizeMsg:
		m.resize(msg.Width, msg.Height)
	}

	var cmd tea.Cmd
	switch m.screen {
	case screenHome:
		if _, ok := msg.(tea.KeyMsg); ok {
			m.scrollOffset = 0
		}
		m.home, cmd = m.home.Update(msg)
	case screenChapters:
		if _, ok := msg.(tea.KeyMsg); ok {
			m.scrollOffset = 0
		}
		m.chapterList, cmd = m.chapterList.Update(msg)
	case screenTraining:
		m.input, cmd = m.input.Update(msg)
	}
	return m, cmd
}

func (m model) viewBody() string {
	if m.screen == screenPreferences {
		return m.preferencesView()
	}
	var view string
	switch m.screen {
	case screenHome:
		view = m.homeView()
	case screenChapters:
		view = m.chaptersView()
	case screenChapterDetail:
		view = m.chapterDetailView()
	case screenStats:
		view = m.statsView()
	case screenTraining:
		view = m.trainingView()
	case screenTrainingSummary:
		view = m.trainingSummaryView()
	}
	if m.progressError != nil {
		view += "\n\n" + newTUIStyles().Warning.Render(m.progressDiagnostic())
	}
	if m.preferencesError != nil {
		view += "\n\n" + newTUIStyles().Warning.Render(m.messages.Diagnostic(i18n.PreferencesUnavailable, "", "")+" "+m.messages.StorageCause(m.preferencesError))
	}
	if m.showHelp {
		view += "\n\n" + m.helpView()
	}
	return view
}

func (m model) handleEnter() (tea.Model, tea.Cmd) {
	switch m.screen {
	case screenHome:
		selected, ok := m.home.SelectedItem().(listItem)
		if !ok {
			return m, nil
		}
		switch selected.action {
		case homeActionStartTraining:
			m.openChapters(false)
			i := m.filter.FirstTextChapter(m.chapters)
			if i < 0 {
				m.browserNotice = m.messages.NoTextExercises(string(m.filter.Difficulty))
				return m, nil
			}
			m.chapterList.Select(i)
			m.openDetail(i, chapter.TextExercises)
			return m.launchSession()
		case homeActionBrowse:
			m.openChapters(false)
			return m, nil
		case homeActionShortcuts:
			m.openChapters(true)
			if items := m.chapterList.Items(); len(items) == 1 {
				m.openDetail(items[0].(listItem).index, chapter.KeyExercises)
				return m.launchSession()
			}
			return m, nil
		case homeActionStats:
			m.refreshSessionFilter()
			m.screen = screenStats
			m.scrollOffset = 0
			return m, nil
		case homeActionPreferences:
			m.openPreferences()
			return m, nil
		case homeActionQuit:
			return m, tea.Quit
		}
	case screenChapters:
		selected, ok := m.chapterList.SelectedItem().(listItem)
		if !ok {
			return m, nil
		}
		m.openDetail(selected.index, m.browserScope)
		return m, nil
	case screenChapterDetail:
		m.refreshSessionFilter()
		return m.launchSession()
	case screenTraining:
		return m.answerOrAdvance(), nil
	case screenTrainingSummary:
		if m.visit.HasNext() {
			m.nextBatch()
		} else {
			m.reviewErrors()
		}
	}
	return m, nil
}

func (m *model) openChapters(shortcutsOnly bool) {
	m.refreshSessionFilter()
	m.browserNotice = ""
	scope := chapter.AllExercises
	if shortcutsOnly {
		scope = chapter.KeyExercises
	}
	items := make([]list.Item, 0, len(m.chapters))
	for i, current := range m.chapters {
		count := len(m.filter.EligibleItems(current, scope))
		if shortcutsOnly && count == 0 {
			continue
		}
		items = append(items, listItem{
			title:             current.Title,
			description:       m.messages.EligibleExercises(count, len(current.Items), current.ID),
			searchDescription: current.Description,
			index:             i,
		})
	}
	m.chapterList.ResetFilter()
	m.chapterList.SetItems(items)
	m.chapterList.Select(0)
	m.browserScope = scope
	if shortcutsOnly && len(items) == 0 {
		m.browserNotice = m.messages.NoEligibleShortcuts(string(m.filter.Difficulty))
	}
	m.screen = screenChapters
	m.answerState = answerPending
	m.showHelp = false
	m.scrollOffset = 0
}

func (m *model) back() {
	m.scrollOffset, m.showHelp = 0, false
	switch m.screen {
	case screenHome:
		return
	case screenChapterDetail:
		m.clearSession()
		m.screen = screenChapters
	case screenTraining, screenTrainingSummary:
		m.clearSession()
		m.refreshSessionFilter()
		m.screen = screenChapterDetail
	default:
		m.screen = screenHome
	}
}

func (m *model) goHome() {
	m.clearSession()
	m.screen = screenHome
	m.scrollOffset, m.showHelp = 0, false
}

func (m model) answerOrAdvance() model {
	current := m.currentItem()
	if current == nil {
		m.screen = screenHome
		return m
	}
	if m.answerState != answerPending {
		m.itemIndex++
		m.scrollOffset = 0
		m.choiceIndex = 0
		m.answerState = answerPending
		m.input.SetValue("")
		if m.currentItem() == nil {
			m.screen = screenTrainingSummary
		}
		return m
	}

	answered := m.input.Value()
	if m.isMultipleChoice() {
		if m.choiceIndex < 0 || m.choiceIndex >= len(current.Choices) {
			return m
		}
		answered = current.Choices[m.choiceIndex]
	} else if m.input.Err != nil || strings.Trim(answered, " \r\n") == "" {
		return m
	}
	var correct bool
	if m.isMultipleChoice() {
		correct = current.MatchChoice(m.choiceIndex)
	} else {
		correct = current.MatchAnswer(answered)
	}
	if m.progressPublicationUncertain() {
		return m
	}
	recorded, err := progress.RecordAnswer(m.progressPath, m.session.ID, current.ID, correct, m.preferencesPath)
	if err != nil && !storage.WasPublished(err) {
		m.progressError, m.progressSaveError = err, true
		m.scrollOffset = m.page().lastOffset()
		return m
	}
	m.progress = recorded
	m.progressError = err
	m.scrollOffset = 0
	m.summary.Record(*current, answered, correct)
	if correct {
		m.answerState = answerCorrect
	} else {
		m.answerState = answerIncorrect
	}
	return m
}

func (m model) progressPublicationUncertain() bool {
	return errors.Is(m.progressError, storage.ErrUncertain)
}

func (m model) currentItem() *chapter.Item {
	if m.itemIndex < 0 || m.itemIndex >= len(m.session.Items) {
		return nil
	}
	return &m.session.Items[m.itemIndex]
}

func (m model) isMultipleChoice() bool {
	current := m.currentItem()
	return current != nil && current.ExerciseType == exercise.TypeMultipleChoice
}

func (m model) currentChapter() *chapter.Chapter {
	if m.chapterIndex < 0 || m.chapterIndex >= len(m.chapters) {
		return nil
	}
	return &m.chapters[m.chapterIndex]
}

func (m model) homeView() string {
	if header := m.homeHeader(); header != "" {
		return header + "\n" + m.home.View()
	}
	return m.home.View()
}

func (m model) chaptersView() string {
	view := m.chaptersHeader() + "\n" + m.chapterBrowserView()
	if m.browserNotice != "" {
		view += "\n" + newTUIStyles().Warning.Render(m.browserNotice)
	}
	return view
}

func (m model) chaptersHeader() string {
	styles := newTUIStyles()
	title := m.messages.ChaptersTitle()
	if m.browserScope == chapter.KeyExercises {
		title = m.messages.Home().Shortcuts.Title
	}
	return strings.Join([]string{
		styles.ScreenTitle.Render(title),
		styles.Subtitle.Render(m.messages.CLI().DefaultDifficulty + ": " + string(m.filter.Difficulty)),
	}, "\n")
}

func (m model) separator() string {
	return newTUIStyles().Separator.Render(strings.Repeat("─", min(40, m.contentWidth())))
}

func (m model) chapterDetailView() string {
	styles := newTUIStyles()
	current := m.currentChapter()
	if current == nil {
		return m.messages.UI().NoChapter
	}
	score := m.progress.ChapterScores[current.ID]
	filter := m.detailFilter()
	eligible := filter.EligibleItems(*current, m.detailScope)
	acquired := chapter.AcquiredCount(current.ID, eligible, m.progress.CompletedExercises)
	heading := styles.Info.Bold(true)
	order := m.messages.SessionMode(m.detailMode == chapter.ModeReview, current.Guided())
	planned := filter.VisitItems(*current, m.detailScope, m.detailMode, m.detailAll, m.progress.CompletedExercises)
	format := m.messages.SessionFormat(m.detailAll, len(planned), chapter.BatchSize)
	lines := []string{
		styles.ScreenTitle.Render(current.Title),
		heading.Render(m.messages.UI().Session),
		m.messages.DifficultyLine(string(filter.Difficulty), true),
		order,
		format,
		m.messages.EligibleCount(len(eligible)),
	}
	prepared := *current
	prepared.Items = planned
	switch {
	case len(eligible) == 0:
		lines = append(lines, styles.Warning.Render(m.messages.UI().NoEligible))
		if groups := filter.MissingModuleGroups(*current, m.detailScope); len(groups) > 0 {
			lines = append(lines,
				m.messages.ModulesToEnable(groups),
				m.messages.UI().ModulesHelp)
		}
	case len(planned) == 0:
		lines = append(lines, styles.Info.Render(m.messages.UI().AllAcquired))
	case prepared.HasKeyExercises():
		lines = append(lines, styles.Info.Render(m.messages.UI().CaptureMode))
		if m.captureUnavailable {
			lines = append(lines, styles.Warning.Render(m.messages.CaptureUnavailable()))
		}
	}
	lines = append(lines,
		styles.Muted.Render(sessionLevelCounts(*current, m.detailScope, filter, m.messages)),
		"",
		heading.Render(m.messages.UI().Progress),
		m.messages.Acquired(acquired, len(eligible)),
		m.messages.HistoricalScore(score.Correct, score.Attempts),
		"",
		heading.Render(m.messages.ChapterTotal(len(current.Items))),
		styles.Subtitle.Render(current.Description),
	)
	return strings.Join(lines, "\n")
}

func (m model) trainingView() string {
	styles := newTUIStyles()
	current := m.currentItem()
	if current == nil {
		return m.messages.UI().NoExercise
	}
	lines := []string{
		styles.ScreenTitle.Render(m.session.Title),
		styles.Muted.Render(m.messages.ExercisePosition(m.itemIndex+1, len(m.session.Items))),
	}
	if m.height == 0 || m.height >= 20 {
		lines = append(lines, m.separator())
	}
	switch m.answerState {
	case answerIncorrect:
		lines = append(lines, styles.Warning.Render(m.messages.IncorrectAnswer()))
	case answerCorrect:
		lines = append(lines, styles.Success.Render(m.messages.CorrectAnswer()))
	case answerPending:
		if !m.isMultipleChoice() && m.input.Err != nil {
			lines = append(lines, styles.Warning.Render(m.input.Err.Error()))
		}
	}
	lines = append(lines, styles.Muted.Render(m.messages.UI().Question), current.Prompt)
	if m.answerState == answerPending {
		if m.isMultipleChoice() {
			lines = append(lines, "", styles.Muted.Render(m.messages.UI().Choices))
			for i, choice := range current.Choices {
				if i == m.choiceIndex {
					lines = append(lines, styles.Info.Render("> "+choice))
				} else {
					lines = append(lines, "  "+choice)
				}
			}
		}
		return strings.Join(lines, "\n")
	}
	answer := m.input.Value()
	if m.isMultipleChoice() {
		answer = current.Choices[m.choiceIndex]
	}
	lines = append(lines, "", styles.Muted.Render(m.messages.UI().Answer), m.answerLine("> ", answer))
	if m.answerState == answerIncorrect {
		lines = append(lines, m.answerLine(m.messages.ExpectedAnswerLabel()+" ", current.Answer.Primary))
	}
	if current.Explanation != "" {
		lines = append(lines, styles.Muted.Render(m.messages.UI().Explanation), current.Explanation)
	}
	return strings.Join(lines, "\n")
}

func (m model) trainingSummaryView() string {
	styles := newTUIStyles()
	title := m.messages.UI().Training
	if current := m.currentChapter(); current != nil {
		title = current.Title
	}
	heading := m.messages.SummaryTitle(m.reviewing)
	lines := []string{
		styles.ScreenTitle.Render(heading),
		styles.Subtitle.Render(title),
		m.separator(),
		"",
		m.messages.SummaryCounts(m.summary.Correct, m.summary.Total, len(m.summary.Missed), len(m.progress.CompletedExercises)),
	}
	if m.reviewing {
		lines = append(lines, m.messages.InitialBatch(m.firstSummary.Correct, m.firstSummary.Total))
	}
	if len(m.summary.Missed) == 0 {
		return strings.Join(lines, "\n")
	}

	lines = append(lines, "", styles.Warning.Render(m.messages.UI().ToReview))
	for i, missed := range m.summary.Missed {
		if i == 3 {
			lines = append(lines, m.messages.MoreToReview(len(m.summary.Missed)-i))
			break
		}
		lines = append(lines,
			missed.Item.Prompt,
			styles.Muted.Render(m.answerLine(m.messages.ExpectedAnswerLabel()+" ", missed.Item.Answer.Primary)),
			styles.Muted.Render(m.answerLine(m.messages.UI().YourAnswer, valueOrFallback(missed.Answered, m.messages.UI().EmptyAnswer))),
		)
	}
	return strings.Join(lines, "\n")
}

func (m model) statsView() string {
	styles := newTUIStyles()
	acquired, total := m.filter.ActiveCounts(m.chapters, m.progress.CompletedExercises)
	heading := styles.Info.Bold(true)
	lines := []string{
		styles.ScreenTitle.Render(m.messages.UI().Progress),
		"",
		heading.Render(m.messages.UI().CurrentProgress),
		m.messages.DifficultyLine(string(m.filter.Difficulty), false),
		m.messages.Acquired(acquired, total),
	}
	if total > 0 {
		const barWidth = 12
		filled := acquired * barWidth / total
		if acquired > 0 {
			filled = max(1, filled)
		}
		lines = append(lines, styles.Muted.Render("["+strings.Repeat("#", filled)+strings.Repeat("-", barWidth-filled)+"]"))
	}
	lines = append(lines,
		styles.Muted.Render(m.messages.UI().BasedOnFilters),
		"",
		heading.Render(m.messages.UI().GlobalHistory),
		m.messages.HistoryTotals(len(m.progress.CompletedExercises), m.progress.ChaptersWithAttempts()),
		styles.Muted.Render(m.messages.UI().HistoryRetained),
	)
	return strings.Join(lines, "\n")
}

func (m model) helpView() string {
	return newTUIStyles().ScreenTitle.Render(m.messages.UI().Help) + "\n" + m.messages.UI().HelpBody
}

func (m model) footer() string {
	if m.screen == screenPreferences {
		return m.preferences.footerText()
	}
	text := footerText(m.footerContext(), m.messages)
	if m.screen == screenChapterDetail {
		text += " · " + m.messages.UI().DetailFooter
	}
	if m.screen == screenTrainingSummary {
		if len(m.summary.Missed) > 0 {
			text = m.messages.UI().Review + " · " + text
		}
		if m.visit.HasNext() {
			text = m.messages.UI().Continue + " · " + text
		}
	}
	return text
}

func (m model) footerContext() footerContext {
	if m.screen == screenChapters {
		switch m.chapterList.FilterState() {
		case list.Filtering:
			return footerFilterInput
		case list.FilterApplied:
			return footerFilteredList
		}
	}
	switch m.screen {
	case screenHome:
		return footerHome
	case screenChapters:
		return footerNavigation
	case screenStats:
		return footerReadOnly
	case screenPreferences:
		return footerPreferences
	case screenChapterDetail:
		if current := m.currentChapter(); current != nil {
			selected := *current
			selected.Items = m.detailFilter().VisitItems(selected, m.detailScope, m.detailMode, m.detailAll, m.progress.CompletedExercises)
			if len(selected.Items) == 0 || (selected.HasKeyExercises() && m.captureUnavailable) {
				return footerReadOnly
			}
			if selected.HasKeyExercises() {
				return footerKeySequenceDetail
			}
		}
		return footerChapterDetail
	case screenTraining:
		if m.answerState != answerPending {
			return footerTextFeedback
		}
		if m.isMultipleChoice() {
			return footerChoiceInput
		}
		return footerTextInput
	case screenTrainingSummary:
		return footerTrainingSummary
	default:
		return footerNavigation
	}
}

func footerText(context footerContext, messages i18n.Catalog) string {
	text := messages.Navigation()
	switch context {
	case footerHome:
		return text.Home
	case footerPreferences:
		return text.Preferences
	case footerReadOnly:
		return text.ReadOnly
	case footerFilterInput:
		return text.FilterInput
	case footerFilteredList:
		return text.FilteredList
	case footerChapterDetail:
		return text.ChapterDetail
	case footerKeySequenceDetail:
		return text.CaptureDetail
	case footerTextInput:
		return text.TextInput
	case footerChoiceInput:
		return text.ChoiceInput
	case footerTextFeedback:
		return text.Feedback
	case footerTrainingSummary:
		return text.Summary
	default:
		return text.Navigation
	}
}

func (m model) progressDiagnostic() string {
	if storage.WasPublished(m.progressError) {
		return m.messages.StorageCause(m.progressError)
	}
	return m.messages.ProgressProblem(m.progressSaveError, m.progressError)
}

func loadProgress(path string) (progress.Progress, error) {
	if path == "" {
		return progress.Default(), nil
	}
	localProgress, err := progress.Load(path)
	if err != nil {
		return progress.Default(), err
	}
	return localProgress, nil
}

func valueOrFallback(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

// Bubbles v0.21.0 hardcodes its empty-state sentence. Keep its filtering and
// navigation, rendering only the empty state and editable prompt ourselves.
func (m model) chapterBrowserView() string {
	if len(m.chapterList.VisibleItems()) > 0 {
		return m.chapterList.View()
	}
	empty := m.messages.UI().NoMatches
	if len(m.chapterList.Items()) == 0 {
		empty = m.messages.UI().NoChapters
	}
	if m.chapterList.FilterState() == list.Filtering {
		return m.chapterList.FilterInput.View() + "\n\n" + empty
	}
	return empty
}
