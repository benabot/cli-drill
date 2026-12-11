package xdg

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestDataDirectoryUsesAbsoluteBase(t *testing.T) {
	home := t.TempDir()
	data := t.TempDir()
	for _, tc := range []struct {
		name, home, data, wantDir string
	}{
		{"default", home, "", filepath.Join(home, ".local", "share", "clisati")},
		{"absolute XDG overrides HOME", home, data, filepath.Join(data, "clisati")},
		{"absolute XDG without HOME", "", data, filepath.Join(data, "clisati")},
		{"relative XDG is ignored", home, "relative/data", filepath.Join(home, ".local", "share", "clisati")},
		{"unavailable home", "", "", ""},
		{"relative HOME", "relative/home", "", ""},
		{"relative XDG without HOME", "", "relative/data", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("HOME", tc.home)
			t.Setenv("USERPROFILE", tc.home)
			t.Setenv("XDG_DATA_HOME", tc.data)
			got, err := ResolveDataDirectory()
			if tc.wantDir == "" {
				if !errors.Is(err, ErrDataHome) || got != (DataDirectory{}) {
					t.Errorf("ResolveDataDirectory() = %+v (%v), want an invalid base error", got, err)
				}
			} else if err != nil || got != (DataDirectory{Path: tc.wantDir}) {
				t.Errorf("ResolveDataDirectory() = %+v (%v), want %q", got, err, tc.wantDir)
			}
		})
	}
}
