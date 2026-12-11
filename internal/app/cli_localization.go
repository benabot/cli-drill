package app

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/benabot/clisati/internal/i18n"
	"github.com/benabot/clisati/internal/progress"
	"github.com/benabot/clisati/internal/storage"
	"github.com/benabot/clisati/internal/terminalinput"
	"github.com/spf13/cobra"
)

// commandError keeps diagnostic identity and underlying causes out of translated text.
type commandError struct {
	kind           i18n.Diagnostic
	value, context string
	cause          error
	hideCause      bool
	messages       i18n.Catalog
}

func (e commandError) Error() string {
	message := e.messages.Diagnostic(e.kind, e.value, e.context)
	if e.cause != nil && !e.hideCause {
		switch e.kind {
		case i18n.PreferencesUnavailable, i18n.PreferencesSaveFailed, i18n.ResetIOFailed:
			return message + ": " + e.messages.StorageCause(e.cause)
		}
		return message + ": " + i18n.TerminalValue(e.cause.Error())
	}
	return message
}
func (e commandError) Unwrap() error { return e.cause }
func (e commandError) ExitCode() int {
	var status interface{ ExitCode() int }
	if errors.As(e.cause, &status) {
		return status.ExitCode()
	}
	return 1
}
func (opts Options) diagnostic(kind i18n.Diagnostic, value, context string, cause error) error {
	return commandError{kind: kind, value: value, context: context, cause: cause, messages: opts.Messages, hideCause: errors.Is(cause, errInvalidLanguage)}
}

// NewRootCommandWithPreferences reads the explicit or default preferences.
// Use this entry point before Cobra parses arguments or renders help.
func NewRootCommandWithPreferences(defaults Options) *cobra.Command {
	defaults.loadInitialPreferences()
	return newRootCommand(defaults)
}

// NewRootCommandForArgs lets Cobra recognize a root version request before
// reading preferences for localized help, errors, or command execution.
func NewRootCommandForArgs(defaults Options, args []string) *cobra.Command {
	root := newRootCommand(defaults)
	target, flags, err := root.Find(args)
	if err == nil && target == root && root.Version != "" && root.ParseFlags(flags) == nil {
		version, _ := root.Flags().GetBool("version")
		help, _ := root.Flags().GetBool("help")
		if version && !help {
			root.SetArgs(args)
			return root
		}
	}
	root = NewRootCommandWithPreferences(defaults)
	root.SetArgs(args)
	return root
}

func configureCLI(root *cobra.Command, opts *Options) {
	text := opts.Messages.CLI()
	root.InitDefaultVersionFlag()
	if flag := root.Flags().Lookup("version"); flag != nil {
		flag.Usage = text.VersionFlag
	}
	specs := map[string]i18n.CommandText{
		root.Name(): text.Root, "chapters": text.Chapters, "train": text.Train,
		"stats": text.Stats, "reset": text.Reset, "prefs": text.Prefs,
	}
	root.SetErrPrefix(opts.Messages.ErrorPrefix())
	root.Args = func(cmd *cobra.Command, args []string) error {
		if len(args) > 0 {
			if opts.preferencesError != nil {
				warnPreferences(cmd, opts.Messages, opts.preferencesError)
			}
			return opts.diagnostic(i18n.UnknownCommand, args[0], cmd.CommandPath(), nil)
		}
		return nil
	}
	root.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error {
		if opts.preferencesError != nil {
			warnPreferences(cmd, opts.Messages, opts.preferencesError)
		}
		return localizeFlagError(*opts, err)
	})
	// Cobra's hidden completion command sends parse errors directly to
	// stderr. Keep control characters out of that path before it parses.
	root.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		if cmd.Name() == cobra.ShellCompRequestCmd {
			for _, arg := range args {
				if !utf8.ValidString(arg) || strings.ContainsFunc(arg, terminalinput.UnsafeRune) {
					return opts.diagnostic(i18n.InvalidCompletionInput, "", "", nil)
				}
			}
		}
		return nil
	}
	// Cobra's help/flag validation runs before PersistentPreRunE.
	root.SetUsageFunc(func(cmd *cobra.Command) error {
		t := opts.Messages.CLI()
		out := cmd.OutOrStderr()
		fmt.Fprintf(out, "%s:\n  %s\n", t.Usage, cmd.UseLine())
		if cmd.HasAvailableSubCommands() {
			fmt.Fprintf(out, "  %s [command]\n", cmd.CommandPath())
			fmt.Fprintf(out, "\n%s:\n", t.Commands)
			for _, child := range cmd.Commands() {
				if child.IsAvailableCommand() || child.Name() == "help" {
					fmt.Fprintf(out, "  %-12s %s\n", child.Name(), child.Short)
				}
			}
		}
		if flags := cmd.LocalFlags(); flags.HasAvailableFlags() {
			fmt.Fprintf(out, "\n%s:\n%s", t.Flags, flags.FlagUsages())
		}
		if flags := cmd.InheritedFlags(); flags.HasAvailableFlags() {
			fmt.Fprintf(out, "\n%s:\n%s", t.GlobalFlags, flags.FlagUsages())
		}
		if cmd.HasAvailableSubCommands() {
			fmt.Fprintln(out, "\n"+opts.Messages.HelpFor(cmd.CommandPath()))
		}
		return nil
	})
	root.SetHelpFunc(func(cmd *cobra.Command, _ []string) {
		if opts.preferencesError != nil {
			warnPreferences(cmd, opts.Messages, opts.preferencesError)
		}
		description := cmd.Long
		if description == "" {
			description = cmd.Short
		}
		if description != "" {
			fmt.Fprintln(cmd.OutOrStdout(), description+"\n")
		}
		fmt.Fprint(cmd.OutOrStdout(), cmd.UsageString())
	})
	// Keep Cobra's help-command completion, replacing only its visible text and runner.
	root.InitDefaultHelpCmd()
	help, _, _ := root.Find([]string{"help"})
	help.Short, help.Long = text.Help.Short, text.Help.Long
	help.Run = nil
	help.RunE = func(cmd *cobra.Command, args []string) error {
		target, rest, err := root.Find(args)
		if err != nil || len(rest) > 0 {
			// Cobra's help command reports unknown topics without a failing exit status.
			if opts.preferencesError != nil {
				warnPreferences(cmd, opts.Messages, opts.preferencesError)
			}
			fmt.Fprintln(cmd.OutOrStderr(), opts.Messages.Diagnostic(i18n.UnknownCommand, strings.Join(args, " "), root.Name()))
			return root.Usage()
		}
		return target.Help()
	}
	root.InitDefaultCompletionCmd()
	var walk func(*cobra.Command)
	walk = func(cmd *cobra.Command) {
		if spec, ok := specs[cmd.Name()]; ok {
			cmd.Short, cmd.Long = spec.Short, spec.Long
		}
		cmd.InitDefaultHelpFlag()
		cmd.Flags().Lookup("help").Usage = text.HelpFlag
		if flag := cmd.Flags().Lookup("no-descriptions"); flag != nil {
			flag.Usage = opts.Messages.NoDescriptions()
		}
		if cmd != root && cmd.Name() != "help" {
			max := 0
			if cmd.Name() == "train" {
				max = 1
			}
			cmd.Args = func(cmd *cobra.Command, args []string) error {
				if len(args) > max {
					if opts.preferencesError != nil {
						warnPreferences(cmd, opts.Messages, opts.preferencesError)
					}
					return opts.diagnostic(i18n.ExtraArguments, strings.Join(args[max:], " "), cmd.CommandPath(), nil)
				}
				if cmd.Name() == "prefs" {
					var changed []string
					for _, name := range []string{"enable", "disable", "difficulty", "language"} {
						if cmd.Flags().Changed(name) {
							changed = append(changed, "--"+name)
						}
					}
					if len(changed) > 1 {
						if opts.preferencesError != nil {
							warnPreferences(cmd, opts.Messages, opts.preferencesError)
						}
						return opts.diagnostic(i18n.IncompatiblePreferences, strings.Join(changed, ", "), "", nil)
					}
				}
				return nil
			}
		}
		if run := cmd.RunE; run != nil {
			cmd.RunE = func(cmd *cobra.Command, args []string) error {
				err := run(cmd, args)
				if err == nil {
					return nil
				}
				var localized commandError
				if errors.As(err, &localized) {
					return err
				}
				if errors.Is(err, errCaptureUnavailable) {
					return commandError{kind: i18n.CaptureNotAvailable, cause: err, hideCause: true, messages: opts.Messages}
				}
				return localizeTerminalError(opts.Messages, cmd.Name(), err)
			}
		}
		for _, child := range cmd.Commands() {
			walk(child)
		}
	}
	walk(root)
	if completion, _, err := root.Find([]string{"completion"}); err == nil && completion != root {
		completion.Short, completion.Long = text.Completion.Short, text.Completion.Long
		for _, child := range completion.Commands() {
			child.Short = opts.Messages.CompletionFor(child.Name())
			child.Long = child.Short
		}
	}
	flags := map[string]string{"progress": text.ProgressFlag, "difficulty": text.DifficultyFlag, "mode": text.ModeFlag, "all": text.AllFlag, "yes": text.YesFlag, "enable": text.EnableFlag, "disable": text.DisableFlag, "language": text.LanguageFlag}
	var describe func(*cobra.Command)
	describe = func(cmd *cobra.Command) {
		for name, usage := range flags {
			if flag := cmd.Flags().Lookup(name); flag != nil {
				flag.Usage = usage
			}
			if flag := cmd.PersistentFlags().Lookup(name); flag != nil {
				flag.Usage = usage
			}
		}
		if cmd.Name() == "prefs" {
			cmd.Flags().Lookup("difficulty").Usage = text.DefaultDifficultyFlag
		}
		for _, child := range cmd.Commands() {
			describe(child)
		}
	}
	describe(root)
}

// pflag v1.0.6 exposes these parse failures as strings, not typed errors.
// Adapt only its fixed diagnostic envelopes. Keep unknown failures as technical causes.
func localizeFlagError(opts Options, err error) error {
	message := err.Error()
	for _, spec := range []struct {
		pattern string
		kind    i18n.Diagnostic
	}{
		{`^unknown flag: (.+)$`, i18n.UnknownFlag},
		{`^unknown shorthand flag: '([^']+)' in .+$`, i18n.UnknownFlag},
		{`^flag needs an argument: (.+)$`, i18n.MissingFlagValue},
		{`^invalid argument "([^"]*)" for "([^"]+)" flag: .+$`, i18n.InvalidFlagValue},
	} {
		match := regexp.MustCompile(spec.pattern).FindStringSubmatch(message)
		if match != nil {
			context := ""
			if len(match) > 2 {
				context = match[2]
			}
			return opts.diagnostic(spec.kind, match[1], context, nil)
		}
	}
	return opts.diagnostic(i18n.OperationFailed, "CLI", "", err)
}

// terminal diagnostics retain wrapped causes and signal exit codes.
func localizeResetError(messages i18n.Catalog, err error) error {
	kind := i18n.ResetIOFailed
	switch {
	case errors.Is(err, storage.ErrCollision):
		kind = i18n.ProgressCollision
	case errors.Is(err, storage.ErrTooLarge):
		return storageDiagnostic{message: messages.StorageCause(err), cause: err}
	case errors.Is(err, progress.ErrResetTarget):
		kind = i18n.ResetInvalidTarget
	case errors.Is(err, progress.ErrResetFormat):
		kind = i18n.ResetInvalidFormat
	case errors.Is(err, progress.ErrResetChanged):
		kind = i18n.ResetTargetChanged
	case errors.Is(err, progress.ErrResetUnavailable):
		kind = i18n.ResetUnavailable
	case errors.Is(err, os.ErrPermission):
		kind = i18n.ResetPermissionDenied
	}
	return commandError{kind: kind, cause: err, hideCause: kind != i18n.ResetIOFailed, messages: messages}
}

func localizeTerminalError(messages i18n.Catalog, operation string, err error) error {
	if _, ok := err.(storageDiagnostic); ok {
		return err
	}
	if errors.Is(err, errCaptureUnavailable) {
		return commandError{kind: i18n.CaptureNotAvailable, cause: err, hideCause: true, messages: messages}
	}
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		var translated []error
		for _, cause := range joined.Unwrap() {
			translated = append(translated, localizeTerminalError(messages, operation, cause))
		}
		return errors.Join(translated...)
	}
	var terminal terminalOperationError
	if errors.As(err, &terminal) {
		return commandError{kind: terminal.kind, cause: terminal.cause, hideCause: terminal.kind == i18n.CapturePasteIncomplete || terminal.kind == i18n.CaptureSequenceIncomplete || terminal.kind == i18n.TerminalPasteIncomplete, messages: messages}
	}
	var signal interface{ SignalName() string }
	if errors.As(err, &signal) {
		return commandError{kind: i18n.CaptureInterrupted, value: signal.SignalName(), cause: err, hideCause: true, messages: messages}
	}
	return commandError{kind: i18n.OperationFailed, value: operation, cause: err, messages: messages}
}

type terminalOperationError struct {
	kind  i18n.Diagnostic
	cause error
}

func (e terminalOperationError) Error() string {
	return (i18n.Catalog{}).Diagnostic(e.kind, "", "") + ": " + i18n.TerminalValue(e.cause.Error())
}
func (e terminalOperationError) Unwrap() error { return e.cause }
