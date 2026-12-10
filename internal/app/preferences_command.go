package app

import (
	"fmt"
	"slices"

	"github.com/benabot/cli-drill/internal/chapter"
	"github.com/benabot/cli-drill/internal/i18n"
	"github.com/benabot/cli-drill/internal/storage"
	"github.com/spf13/cobra"
)

func newPreferencesCommand(opts *Options) *cobra.Command {
	var enable, disable, level, language string
	cmd := &cobra.Command{
		Use:           "prefs",
		Args:          cobra.NoArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			runOpts := commandOptions(cmd, *opts)
			text := runOpts.Messages.CLI()
			chapters, err := loadChapters(runOpts)
			if err != nil {
				return err
			}
			available := chapter.AvailableTools(chapters)
			path := preferencePath(runOpts)
			initial, loadErr := *runOpts.initialPreferences, runOpts.preferencesError
			out := cmd.OutOrStdout()
			changing := cmd.Flags().Changed("enable") || cmd.Flags().Changed("disable") ||
				cmd.Flags().Changed("difficulty") || cmd.Flags().Changed("language")
			if loadErr != nil {
				if changing {
					return runOpts.diagnostic(i18n.PreferencesUnavailable, "", "", loadErr)
				}
				// commandOptions already reported the invalid preference file.
			}
			for _, tool := range chapter.UnavailableTools(available, initial.EnabledTools) {
				_, _ = fmt.Fprintln(cmd.ErrOrStderr(), runOpts.Messages.RemovedModule(tool))
			}
			if !changing {
				_, _ = fmt.Fprintf(out, "%s: %s\n", text.Language, initial.effectiveLanguage())
				_, _ = fmt.Fprintf(out, "%s: %s\n", text.DefaultDifficulty, initial.DefaultDifficulty)
				_, _ = fmt.Fprintln(out, text.Modules+":")
				for _, tool := range available {
					status := text.Disabled
					if slices.Contains(initial.EnabledTools, tool) {
						status = text.Enabled
					}
					_, _ = fmt.Fprintf(out, "  %s: %s\n", tool, status)
				}
				return nil
			}

			updated := initial
			switch {
			case cmd.Flags().Changed("enable"):
				if !slices.Contains(available, enable) {
					return runOpts.diagnostic(i18n.UnknownModule, enable, "", nil)
				}
				if !slices.Contains(initial.EnabledTools, enable) {
					updated.EnabledTools = append(slices.Clone(initial.EnabledTools), enable)
				}
			case cmd.Flags().Changed("disable"):
				if !slices.Contains(available, disable) {
					return runOpts.diagnostic(i18n.UnknownModule, disable, "", nil)
				}
				updated.EnabledTools = slices.DeleteFunc(slices.Clone(initial.EnabledTools), func(tool string) bool { return tool == disable })
			case cmd.Flags().Changed("difficulty"):
				updated.DefaultDifficulty = chapter.Difficulty(level)
				if !validDefaultDifficulty(updated.DefaultDifficulty) {
					return runOpts.diagnostic(i18n.InvalidDifficulty, level, "", nil)
				}
			case cmd.Flags().Changed("language"):
				if !validLanguage(language) {
					return runOpts.diagnostic(i18n.InvalidLanguage, language, "", errInvalidLanguage)
				}
				updated.Language = language
			}
			if samePreferences(initial, updated) {
				_, _ = fmt.Fprintln(out, text.PreferencesUnchanged)
				return nil
			}
			if _, err := savePreferences(path, initial, updated, progressPath(runOpts)); err != nil {
				if !storage.WasPublished(err) {
					return runOpts.diagnostic(i18n.PreferencesSaveFailed, "", "", err)
				}
				_, _ = fmt.Fprintln(cmd.ErrOrStderr(), runOpts.Messages.StoragePath(path, err))
			}
			_, _ = fmt.Fprintln(out, text.PreferencesSaved)
			return nil
		},
	}
	cmd.Flags().StringVar(&enable, "enable", "", "")
	cmd.Flags().StringVar(&disable, "disable", "", "")
	cmd.Flags().StringVar(&level, "difficulty", "", "")
	cmd.Flags().StringVar(&language, "language", "", "")
	cmd.MarkFlagsMutuallyExclusive("enable", "disable", "difficulty", "language")
	return cmd
}
