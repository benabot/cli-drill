package xdg

import (
	"path/filepath"
	"testing"
)

func TestDataFilesUseSeparateLocations(t *testing.T) {
	home := t.TempDir()
	data := t.TempDir()
	for _, tc := range []struct {
		name, home, data, wantDir string
	}{
		{"default", home, "", filepath.Join(home, ".local", "share", "cli-drill")},
		{"absolute XDG overrides HOME", home, data, filepath.Join(data, "cli-drill")},
		{"absolute XDG without HOME", "", data, filepath.Join(data, "cli-drill")},
		{"relative XDG is ignored", home, "relative/data", filepath.Join(home, ".local", "share", "cli-drill")},
		{"unavailable home", "", "", ""},
		{"relative HOME", "relative/home", "", ""},
		{"relative XDG without HOME", "", "relative/data", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("HOME", tc.home)
			t.Setenv("USERPROFILE", tc.home)
			t.Setenv("XDG_DATA_HOME", tc.data)
			var wantProgress, wantPreferences string
			if tc.wantDir != "" {
				wantProgress = filepath.Join(tc.wantDir, "progress.json")
				wantPreferences = filepath.Join(tc.wantDir, "preferences.json")
			}
			if got := ProgressFile(); got != wantProgress {
				t.Errorf("ProgressFile() = %q, want %q", got, wantProgress)
			}
			if got := PreferencesFile(); got != wantPreferences {
				t.Errorf("PreferencesFile() = %q, want %q", got, wantPreferences)
			}
		})
	}
}
