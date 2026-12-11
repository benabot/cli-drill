package app

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/benabot/clisati/internal/chapter"
	"github.com/benabot/clisati/internal/exercise"
	"github.com/benabot/clisati/internal/i18n"
	"github.com/benabot/clisati/internal/progress"
	"github.com/benabot/clisati/internal/storage"
	"github.com/benabot/clisati/internal/tui"
	"github.com/benabot/clisati/internal/xdg"
	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"
)

type Options struct {
	ProgressPath       string
	In                 io.Reader
	Out                io.Writer
	DefaultFS          fs.FS
	RequireBilingual   bool
	AllExercises       bool
	Messages           i18n.Catalog
	PreferencesPath    string
	Version            string
	initialPreferences *preferences
	preferencesError   error
	dataDirectory      xdg.DataDirectory
	dataDirectoryError error
}

var (
	isTerminalFD           = term.IsTerminal
	terminalSize           = term.GetSize
	checkTUITerminal       = tuiTerminalError
	readRawKeyFromTerminal = readRawKey
	runTUIWithOptions      = tui.RunWithOptions
	canCaptureKeys         = terminalCanCaptureKeys
	errCaptureUnavailable  = errors.New("Keyboard capture requires a terminal for input and output. Choose a text chapter to continue.")
)

// NewRootCommand does not read preferences while constructing the command tree.
// The executable uses NewRootCommandWithPreferences for localized early diagnostics.
func NewRootCommand(defaultFS fs.FS) *cobra.Command {
	return newRootCommand(Options{DefaultFS: defaultFS})
}

func newRootCommand(opts Options) *cobra.Command {
	root := &cobra.Command{
		Use:     "clisati",
		Version: opts.Version,
		RunE: func(cmd *cobra.Command, args []string) error {
			runOpts := commandOptions(cmd, opts)
			if err := checkTUITerminal(runOpts); err != nil {
				cmd.SilenceUsage, cmd.SilenceErrors = true, true
				return err
			}
			if err := checkProgressOverride(runOpts); err != nil {
				return err
			}
			chapters, err := loadChapters(runOpts)
			if err != nil {
				return err
			}
			for {
				ui := tuiOptions(chapter.InLanguage(chapters, runOpts.Messages.Language()), runOpts)
				ui.In, ui.Out = runOpts.In, runOpts.Out
				ui.Messages = runOpts.Messages
				ui.CaptureUnavailable = !canCaptureKeys(runOpts)
				result, err := runTUIWithOptions(ui)
				if err != nil {
					cmd.SilenceUsage, cmd.SilenceErrors = true, true
					return runOpts.diagnostic(i18n.StartTUI, "", "", err)
				}
				if result.CaptureChapter.ID == "" {
					return nil
				}
				if validLanguage(result.Language) {
					runOpts.Messages = i18n.New(result.Language)
				}
				runOpts.AllExercises = result.AllExercises
				if err := runTraining(runOpts, result.CaptureChapter); err != nil {
					return localizeTerminalError(runOpts.Messages, "train", err)
				}
			}
		},
	}
	root.SetIn(opts.In)
	root.SetOut(opts.Out)
	root.PersistentFlags().StringVar(&opts.ProgressPath, "progress", "", "")

	root.AddCommand(newChaptersCommand(&opts))
	root.AddCommand(newTrainCommand(&opts))
	root.AddCommand(newStatsCommand(&opts))
	root.AddCommand(newResetCommand(&opts))
	root.AddCommand(newPreferencesCommand(&opts))

	configureCLI(root, &opts)
	return root
}

func newChaptersCommand(opts *Options) *cobra.Command {
	return &cobra.Command{
		Use: "chapters",
		RunE: func(cmd *cobra.Command, args []string) error {
			runOpts := commandOptions(cmd, *opts)
			chapters, err := loadChapters(runOpts)
			if err != nil {
				return err
			}
			return writeChapters(runOpts.Out, chapters, runOpts.Messages)
		},
	}
}

func newTrainCommand(opts *Options) *cobra.Command {
	var level, mode string
	var all bool
	cmd := &cobra.Command{
		Use:  "train [chapter-id]",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			runOpts := commandOptions(cmd, *opts)
			if err := checkProgressOverride(runOpts); err != nil {
				return err
			}
			chapters, err := loadChapters(runOpts)
			if err != nil {
				return err
			}
			difficulty := chapter.Difficulty(level)
			if cmd.Flags().Changed("difficulty") && !validDefaultDifficulty(difficulty) {
				return runOpts.diagnostic(i18n.InvalidDifficulty, level, "", nil)
			}
			sessionMode := chapter.SessionMode(mode)
			if cmd.Flags().Changed("mode") && sessionMode != chapter.ModeLearn && sessionMode != chapter.ModeReview {
				return runOpts.diagnostic(i18n.InvalidMode, mode, "", nil)
			}
			prefs := *runOpts.initialPreferences
			runOpts.Messages = i18n.New(prefs.effectiveLanguage())
			filter := cliSessionFilter(chapters, prefs)
			if difficulty != "" {
				filter.Difficulty = difficulty
			}

			var selected chapter.Chapter
			scope := chapter.AllExercises
			if len(args) == 1 {
				var ok bool
				selected, ok = findChapter(chapters, args[0])
				if !ok {
					return runOpts.diagnostic(i18n.ChapterNotFound, args[0], "", nil)
				}
			} else {
				index := filter.FirstTextChapter(chapters)
				if index < 0 {
					return runOpts.diagnostic(i18n.EmptySelection, string(filter.Difficulty), "train", nil)
				}
				selected = chapters[index]
				scope = chapter.TextExercises
			}
			if len(filter.EligibleItems(selected, scope)) == 0 {
				cmd.SilenceUsage, cmd.SilenceErrors = true, true
				reason := runOpts.diagnostic(i18n.EmptySelection, string(filter.Difficulty), selected.ID, nil)
				if groups := filter.MissingModuleGroups(selected, scope); len(groups) > 0 {
					example, _, _ := strings.Cut(groups[0], " + ")
					return fmt.Errorf("%w %s", reason, runOpts.Messages.MissingModules(groups, example))
				}
				return reason
			}
			state, err := runOpts.loadProgress()
			if err != nil {
				return err
			}
			prepared := filter.PrepareVisit(selected, scope, sessionMode, all, state.CompletedExercises)
			if len(prepared.Items) == 0 {
				_, _ = fmt.Fprintln(runOpts.Out, runOpts.Messages.AllAcquired(selected.Title))
				return nil
			}
			runOpts.AllExercises = all
			return runTrainingFrom(runOpts, prepared, state)
		},
	}
	cmd.Flags().StringVar(&level, "difficulty", "", "")
	cmd.Flags().StringVar(&mode, "mode", "", "")
	cmd.Flags().BoolVar(&all, "all", false, "")
	return cmd
}

func preferencePath(opts Options) string {
	if opts.PreferencesPath != "" {
		return opts.PreferencesPath
	}
	if opts.dataDirectory.Path != "" {
		return filepath.Join(opts.dataDirectory.Path, "preferences.json")
	}
	return ""
}

func (opts Options) loadPreferences() (preferences, error) {
	if opts.PreferencesPath == "" && opts.dataDirectoryError != nil {
		return defaultPreferences(), opts.dataDirectoryError
	}
	return loadPreferences(preferencePath(opts))
}

func (opts *Options) loadInitialPreferences() {
	opts.dataDirectory, opts.dataDirectoryError = xdg.ResolveDataDirectory()
	state, err := opts.loadPreferences()
	opts.initialPreferences, opts.preferencesError = &state, err
	opts.Messages = i18n.New(state.effectiveLanguage())
}

func warnPreferences(cmd *cobra.Command, messages i18n.Catalog, err error) {
	_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "%s %s\n", messages.Diagnostic(i18n.PreferencesUnavailable, "", ""), messages.StorageCause(err))
}

func cliSessionFilter(chapters []chapter.Chapter, prefs preferences) chapter.SessionFilter {
	return chapter.SessionFilter{
		AvailableTools: chapter.AvailableTools(chapters),
		EnabledTools:   prefs.EnabledTools,
		Difficulty:     prefs.DefaultDifficulty,
	}
}

func findChapter(chapters []chapter.Chapter, id string) (chapter.Chapter, bool) {
	for _, candidate := range chapters {
		if candidate.ID == id {
			return candidate, true
		}
	}
	return chapter.Chapter{}, false
}

func newStatsCommand(opts *Options) *cobra.Command {
	return &cobra.Command{
		Use: "stats",
		RunE: func(cmd *cobra.Command, args []string) error {
			runOpts := commandOptions(cmd, *opts)
			if err := checkProgressOverride(runOpts); err != nil {
				return err
			}
			state, err := runOpts.loadProgress()
			if err != nil {
				return err
			}
			chapters, err := loadChapters(runOpts)
			if err != nil {
				return err
			}
			filter := cliSessionFilter(chapters, *runOpts.initialPreferences)
			acquired, total := filter.ActiveCounts(chapters, state.CompletedExercises)
			_, _ = fmt.Fprint(runOpts.Out, runOpts.Messages.Statistics(string(filter.Difficulty), acquired, total, len(state.CompletedExercises), state.ChaptersWithAttempts(), state.Streak))
			return nil
		},
	}
}

func newResetCommand(opts *Options) *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use: "reset",
		RunE: func(cmd *cobra.Command, args []string) error {
			runOpts := commandOptions(cmd, *opts)
			if !yes {
				return runOpts.diagnostic(i18n.ResetConfirmation, "", "", nil)
			}
			path := progressPath(runOpts)
			if path == "" {
				return runOpts.diagnostic(i18n.ResetIOFailed, "", "", runOpts.dataDirectoryError)
			}
			if err := progress.Reset(path, preferencePath(runOpts)); err != nil {
				return localizeResetError(runOpts.Messages, err)
			}
			_, _ = fmt.Fprintln(runOpts.Out, runOpts.Messages.CLI().ProgressReset)
			return nil
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "")
	return cmd
}

type keySequenceAction int

const (
	keySequenceNext keySequenceAction = iota
	keySequenceRetry
	keySequenceQuit
)

type keySequenceResult struct {
	Action      keySequenceAction
	Answered    bool
	Correct     bool
	AnsweredKey string
}

func runKeySequenceExercise(opts Options, reader *bufio.Reader, selected chapter.Chapter, item chapter.Item, index, total int, state *progress.Progress) (keySequenceResult, error) {
	showHelp := false
	for {
		writeKeySequenceScreen(opts, renderKeySequenceQuestion(keySequenceQuestionView{
			Title:    selected.Title,
			Index:    index + 1,
			Total:    total,
			Prompt:   item.Prompt,
			ShowHelp: showHelp,
			Style:    keySequenceStyleFor(opts),
			Messages: opts.Messages,
		}))
		input, aborted, err := readTrainingInput(opts, reader, item.ExerciseType)
		if err != nil {
			return keySequenceResult{Action: keySequenceQuit}, err
		}
		if aborted {
			_, _ = fmt.Fprintln(opts.Out, opts.Messages.SessionInterrupted())
			return keySequenceResult{Action: keySequenceQuit}, nil
		}
		if input == "h" {
			showHelp = !showHelp
			continue
		}
		if input == "" || input == "Enter" {
			continue
		}

		correct := item.MatchAnswer(input)
		if !correct && (input == "←" || input == "→") {
			continue
		}
		recorded, err := opts.recordAnswer(selected.ID, item.ID, correct)
		if err != nil {
			return keySequenceResult{Action: keySequenceQuit}, err
		}
		*state = recorded
		explanation := ""
		if correct {
			explanation = item.Explanation
		}
		feedback := keySequenceFeedbackView{
			Received:    input,
			Correct:     correct,
			Explanation: explanation,
			Style:       keySequenceStyleFor(opts),
			Messages:    opts.Messages,
		}
		writeKeySequenceScreen(opts, renderKeySequenceFeedback(feedback))

		action, err := readKeySequenceFeedbackAction(opts, reader, item, feedback)
		return keySequenceResult{Action: action, Answered: true, Correct: correct, AnsweredKey: displayedKeyLabel(input, opts.Messages)}, err
	}
}

type keySequenceQuestionView struct {
	Title    string
	Index    int
	Total    int
	Prompt   string
	ShowHelp bool
	Style    keySequenceStyle
	Messages i18n.Catalog
}

type keySequenceFeedbackView struct {
	Received    string
	Correct     bool
	Explanation string
	Style       keySequenceStyle
	Messages    i18n.Catalog
}

type keySequenceSolutionView struct {
	Expected    string
	Explanation string
	Style       keySequenceStyle
	Messages    i18n.Catalog
}

func renderKeySequenceQuestion(view keySequenceQuestionView) string {
	style := view.Style
	text := view.Messages.Capture()
	footer := style.commandBar(text.HelpAction, text.Quit)
	lines := []string{
		style.title(view.Title),
		style.progress(view.Messages.CapturePosition(view.Index, view.Total)),
		"",
		style.prompt(view.Prompt),
		"",
		style.muted(text.Waiting),
	}
	if view.ShowHelp {
		lines = append(lines, "", style.help(text.Help))
		footer = style.commandBar(text.HideHelpAction, text.Quit)
	}
	lines = append(lines, "", footer)
	return strings.Join(lines, "\n") + "\n"
}

func renderKeySequenceFeedback(view keySequenceFeedbackView) string {
	style := view.Style
	text := view.Messages.Capture()
	var builder strings.Builder
	_, _ = fmt.Fprintf(&builder, "\n%s %s\n", style.muted(text.Received), displayedKeyLabel(view.Received, view.Messages))
	if view.Correct {
		_, _ = fmt.Fprintln(&builder, style.success(view.Messages.CorrectAnswer()))
		if view.Explanation != "" {
			_, _ = fmt.Fprintln(&builder, view.Explanation)
		}
		_, _ = fmt.Fprintf(&builder, "\n%s\n", style.commandBar(text.Next, text.Quit))
		return builder.String()
	}
	_, _ = fmt.Fprintln(&builder, style.error(text.NotYet))
	_, _ = fmt.Fprintf(&builder, "\n%s\n", style.commandBar(text.Next, text.Retry, text.SolutionAction, text.Quit))
	return builder.String()
}

type keySequenceStyle struct {
	Color bool
}

func keySequenceStyleFor(opts Options) keySequenceStyle {
	return keySequenceStyle{Color: terminalStylesAllowed(opts.Out)}
}

func terminalStylesAllowed(out io.Writer) bool {
	return writerIsTerminal(out) && os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb"
}

func (s keySequenceStyle) commandBar(commands ...string) string {
	return s.separator() + "\n" + s.footer(strings.Join(commands, " · "))
}

func (s keySequenceStyle) separator() string {
	return s.muted("────────────────────────────────────────")
}

func (s keySequenceStyle) title(value string) string    { return s.paint("1;36", value) }
func (s keySequenceStyle) progress(value string) string { return s.paint("2", value) }
func (s keySequenceStyle) prompt(value string) string   { return s.paint("1", value) }
func (s keySequenceStyle) success(value string) string  { return s.paint("1;32", value) }
func (s keySequenceStyle) error(value string) string    { return s.paint("1;31", value) }
func (s keySequenceStyle) solution(value string) string { return s.paint("1;33", value) }
func (s keySequenceStyle) help(value string) string     { return s.paint("36", value) }
func (s keySequenceStyle) footer(value string) string   { return s.paint("2", value) }
func (s keySequenceStyle) muted(value string) string    { return s.paint("2", value) }

func (s keySequenceStyle) paint(code, value string) string {
	if !s.Color || value == "" {
		return value
	}
	return "\x1b[" + code + "m" + value + "\x1b[0m"
}

func writeKeySequenceScreen(opts Options, content string) {
	if writerIsTerminal(opts.Out) && os.Getenv("TERM") != "dumb" {
		_, _ = fmt.Fprint(opts.Out, "\x1b[2J\x1b[H")
	}
	_, _ = fmt.Fprint(opts.Out, content)
}

func readKeySequenceFeedbackAction(opts Options, reader *bufio.Reader, item chapter.Item, feedback keySequenceFeedbackView) (keySequenceAction, error) {
	for {
		input, err := readKeySequence(opts, reader)
		if err != nil {
			return keySequenceNext, err
		}
		switch input {
		case "", "←", "→":
			continue
		case "Enter":
			return keySequenceNext, nil
		case "r", "R":
			if feedback.Correct {
				writeKeySequenceScreen(opts, renderKeySequenceFeedback(feedback))
				continue
			}
			return keySequenceRetry, nil
		case "s", "S":
			if feedback.Correct {
				writeKeySequenceScreen(opts, renderKeySequenceFeedback(feedback))
				continue
			}
			writeKeySequenceScreen(opts, renderKeySequenceSolution(keySequenceSolutionView{
				Expected:    item.Answer.Primary,
				Explanation: item.Explanation,
				Style:       feedback.Style,
				Messages:    opts.Messages,
			}))
		case "Esc", "Ctrl+C":
			_, _ = fmt.Fprintln(opts.Out, "\n"+opts.Messages.SessionInterrupted())
			return keySequenceQuit, nil
		default:
			writeKeySequenceScreen(opts, renderKeySequenceFeedback(feedback))
		}
	}
}

func renderKeySequenceSolution(view keySequenceSolutionView) string {
	style := view.Style
	text := view.Messages.Capture()
	var builder strings.Builder
	_, _ = fmt.Fprintf(&builder, "\n%s %s\n", style.solution(text.Solution), view.Expected)
	if view.Explanation != "" {
		_, _ = fmt.Fprintln(&builder, view.Explanation)
	}
	_, _ = fmt.Fprintf(&builder, "\n%s\n", style.commandBar(text.Next, text.Retry, text.Quit))
	return builder.String()
}

func readTrainingInput(opts Options, reader *bufio.Reader, exerciseType exercise.Type) (string, bool, error) {
	if exerciseType != exercise.TypeKeySequence {
		return readTextInput(opts, reader)
	}

	input, err := readKeySequence(opts, reader)
	if err != nil {
		return "", false, err
	}
	if input == "Esc" || input == "Ctrl+C" {
		return input, true, nil
	}
	return input, false, nil
}

func readKeySequence(opts Options, reader *bufio.Reader) (string, error) {
	if file, ok := opts.In.(*os.File); ok && isTerminalFD(file.Fd()) {
		return readRawKeyFromTerminal(file, opts.Out)
	}

	return readCaptureKey(func(time.Duration) (byte, error) {
		return reader.ReadByte()
	})
}

type fdProvider interface {
	Fd() uintptr
}

func writerIsTerminal(w io.Writer) bool {
	fd, ok := writerFD(w)
	return ok && isTerminalFD(fd)
}

func tuiTerminalError(opts Options) error {
	input, ok := opts.In.(fdProvider)
	if !ok || !isTerminalFD(input.Fd()) || !writerIsTerminal(opts.Out) {
		return opts.diagnostic(i18n.NoTTY, "", "", nil)
	}
	if os.Getenv("TERM") == "dumb" {
		return opts.diagnostic(i18n.DumbTerminal, "", "", nil)
	}
	return nil
}

func terminalCanCaptureKeys(opts Options) bool {
	input, ok := opts.In.(*os.File)
	return rawCaptureSupported && ok && isTerminalFD(input.Fd()) && writerIsTerminal(opts.Out)
}

func writerFD(w io.Writer) (uintptr, bool) {
	provider, ok := w.(fdProvider)
	if !ok {
		return 0, false
	}
	return provider.Fd(), true
}

func loadChapters(opts Options) ([]chapter.Chapter, error) {
	load := chapter.LoadFS
	if opts.RequireBilingual {
		load = chapter.LoadBilingualFS
	}
	chapters, err := load(opts.DefaultFS, "*.yaml")
	if err != nil {
		return nil, err
	}
	return chapter.InLanguage(chapters, opts.Messages.Language()), nil
}

func commandOptions(cmd *cobra.Command, opts Options) Options {
	opts.In = cmd.InOrStdin()
	opts.Out = cmd.OutOrStdout()
	if opts.initialPreferences == nil {
		opts.loadInitialPreferences()
	}
	if opts.preferencesError != nil {
		warnPreferences(cmd, opts.Messages, opts.preferencesError)
	}
	if opts.dataDirectory.LegacyPath != "" && cmd.Name() != "chapters" {
		_, _ = fmt.Fprintln(cmd.ErrOrStderr(), opts.Messages.DataDirectoriesCoexist(opts.dataDirectory.Path, opts.dataDirectory.LegacyPath))
	}
	return opts
}

func progressPath(opts Options) string {
	if opts.ProgressPath != "" {
		return opts.ProgressPath
	}
	if opts.dataDirectory.Path != "" {
		return filepath.Join(opts.dataDirectory.Path, "progress.json")
	}
	return ""
}

func checkProgressOverride(opts Options) error {
	path := progressPath(opts)
	if path == "" {
		return opts.progressError(false, opts.dataDirectoryError)
	}
	if err := storage.CheckDistinct(path, preferencePath(opts)); err != nil {
		if errors.Is(err, storage.ErrCollision) {
			return opts.diagnostic(i18n.ProgressCollision, "", "", nil)
		}
		return opts.progressError(false, err)
	}
	return nil
}

func (opts Options) loadProgress() (progress.Progress, error) {
	state, err := progress.Load(progressPath(opts))
	if err != nil {
		return state, opts.progressError(false, err)
	}
	return state, nil
}

func (opts Options) recordAnswer(chapterID, itemID string, correct bool) (progress.Progress, error) {
	state, err := progress.RecordAnswer(progressPath(opts), chapterID, itemID, correct, preferencePath(opts))
	if storage.WasPublished(err) {
		_, _ = fmt.Fprintln(opts.Out, opts.Messages.StoragePath(progressPath(opts), err))
		return state, nil
	}
	if err != nil {
		return state, opts.progressError(true, err)
	}
	return state, nil
}

func (opts Options) progressError(saving bool, err error) error {
	if _, ok := err.(*os.PathError); !ok {
		if path := progressPath(opts); path != "" {
			err = &os.PathError{Op: "progress", Path: path, Err: err}
		}
	}
	return storageDiagnostic{message: opts.Messages.ProgressProblem(saving, err), cause: err}
}

type storageDiagnostic struct {
	message string
	cause   error
}

func (err storageDiagnostic) Error() string { return err.message }
func (err storageDiagnostic) Unwrap() error { return err.cause }

func tuiOptions(chapters []chapter.Chapter, opts Options) tui.Options {
	var loaded preferences
	var loadErr error
	progressPath, preferencesPath := progressPath(opts), preferencePath(opts)
	return tui.Options{
		Chapters:        chapters,
		ProgressPath:    progressPath,
		PreferencesPath: preferencesPath,
		LoadPreferences: func() ([]string, chapter.Difficulty, string, error) {
			loaded, loadErr = opts.loadPreferences()
			return loaded.EnabledTools, loaded.DefaultDifficulty, loaded.Language, loadErr
		},
		SavePreferences: func(tools []string, level chapter.Difficulty, language string) error {
			if loadErr != nil {
				return loadErr
			}
			updated := loaded
			updated.EnabledTools, updated.DefaultDifficulty, updated.Language = tools, level, language
			saved, err := savePreferences(preferencesPath, loaded, updated, progressPath)
			if err == nil || storage.WasPublished(err) {
				loaded = saved
			}
			if errors.Is(err, storage.ErrUncertain) {
				loadErr = err
			}
			return err
		},
	}
}

// Only the annotation of DEL is localized. Capture and answer matching use the original bytes.
func displayedKeyLabel(key string, messages i18n.Catalog) string {
	if key == "\x7f" {
		return messages.Capture().Backspace
	}
	return i18n.TerminalValue(capturedKeyLabel(key))
}
