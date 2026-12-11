package main

import (
	"errors"
	"fmt"
	"os"
	"runtime/debug"

	"github.com/benabot/clisati/data"
	"github.com/benabot/clisati/internal/app"
)

// buildVersion is set by GoReleaser. Ordinary builds stay identifiable as dev.
var buildVersion = "dev"

func versionText(version string, info *debug.BuildInfo) string {
	revision := "unknown"
	if info != nil {
		for _, setting := range info.Settings {
			if setting.Key == "vcs.revision" && setting.Value != "" {
				revision = setting.Value
				break
			}
		}
	}
	return version + " (SHA " + revision + ")"
}

func main() {
	info, _ := debug.ReadBuildInfo()
	root := app.NewRootCommandForArgs(app.Options{
		DefaultFS: data.Chapters(), RequireBilingual: true, Version: versionText(buildVersion, info),
	}, os.Args[1:])
	if err := root.Execute(); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		var exitStatus interface{ ExitCode() int }
		if errors.As(err, &exitStatus) {
			os.Exit(exitStatus.ExitCode())
		}
		os.Exit(1)
	}
}
