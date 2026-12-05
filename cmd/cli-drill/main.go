package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/benabot/cli-drill/data"
	"github.com/benabot/cli-drill/internal/app"
	"github.com/benabot/cli-drill/internal/xdg"
)

func main() {
	root := app.NewRootCommandWithPreferences(app.Options{DefaultFS: data.Chapters(), RequireBilingual: true, PreferencesPath: xdg.PreferencesFile()})
	if err := root.Execute(); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		var exitStatus interface{ ExitCode() int }
		if errors.As(err, &exitStatus) {
			os.Exit(exitStatus.ExitCode())
		}
		os.Exit(1)
	}
}
