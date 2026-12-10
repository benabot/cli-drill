package xdg

import (
	"errors"
	"os"
	"path/filepath"
)

// ErrDataHome indicates that neither XDG_DATA_HOME nor HOME supplies an absolute base.
var ErrDataHome = errors.New("set XDG_DATA_HOME or HOME to an absolute path")

// ProgressFile returns the default progress path, or an empty string if no base is available.
func ProgressFile() string {
	return dataFile("progress.json")
}

// PreferencesFile returns the default preferences path, or an empty string if no base is available.
func PreferencesFile() string {
	return dataFile("preferences.json")
}

func dataFile(name string) string {
	dir := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(dir) {
		home, err := os.UserHomeDir()
		if err != nil || !filepath.IsAbs(home) {
			return ""
		}
		dir = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(dir, "cli-drill", name)
}
