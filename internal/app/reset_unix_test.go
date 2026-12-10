//go:build unix

package app

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/benabot/cli-drill/internal/xdg"
)

func TestResetCLIRefusesForeignDataInBothLanguages(t *testing.T) {
	for _, language := range []string{"en", "fr"} {
		t.Run(language, func(t *testing.T) {
			prefs := `{"version":1,"language":"` + language + `","enabled_tools":["git"],"default_difficulty":"advanced"}`
			f := newCLIFixture(t, prefs)
			foreign := filepath.Join(filepath.Dir(f.prefs), "foreign.json")
			payload := `{"version":1,"token":"FOREIGN-PAYLOAD"}`
			if err := os.WriteFile(foreign, []byte(payload), 0o600); err != nil {
				t.Fatal(err)
			}
			err := f.command("reset", "--yes", "--progress", foreign).Execute()
			var status interface{ ExitCode() int }
			want := "not recognized as CLI-Drill v1 progress"
			if language == "fr" {
				want = "n’est pas reconnu comme une progression CLI-Drill v1"
			}
			if !errors.As(err, &status) || status.ExitCode() != 1 || !strings.Contains(err.Error(), want) {
				t.Errorf("expected localized refusal and code 1: %v", err)
			}
			if strings.Contains(f.out.String()+f.diagnostics.String(), "FOREIGN-PAYLOAD") ||
				(err != nil && strings.Contains(err.Error(), "FOREIGN-PAYLOAD")) {
				t.Error("diagnostic disclosed file contents")
			}
			assertNoResetSuccess(t, f)
			assertPreferencesBytes(t, foreign, []byte(payload))
			f.unchanged(t, prefs)
		})
	}
}

func TestResetCLIDefaultAndExplicitProgress(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	prefs := `{"version":1,"language":"fr","enabled_tools":["git"],"default_difficulty":"advanced"}`
	f := newCLIFixture(t, prefs)
	defaultPath := xdg.ProgressFile()
	if err := os.MkdirAll(filepath.Dir(defaultPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(defaultPath, []byte(cliHistory), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"reset"}, {"reset", "--yes"}, {"reset", "--yes", "--progress", f.progress}, {"reset", "--yes"}} {
		cmd := f.command()
		cmd.SetArgs(args)
		err := cmd.Execute()
		if len(args) == 1 {
			if err == nil || !strings.Contains(err.Error(), "nécessite --yes") {
				t.Fatalf("expected confirmation diagnostic: %v", err)
			}
			assertNoResetSuccess(t, f)
			assertPreferencesBytes(t, defaultPath, []byte(cliHistory))
			f.unchanged(t, prefs)
			continue
		}
		if err != nil || !strings.Contains(f.out.String(), "Progression réinitialisée.") {
			t.Fatalf("expected localized success for %v: %q (%v)", args, f.out.String(), err)
		}
		if _, err := os.Lstat(defaultPath); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("default path not reset: %v", err)
		}
		assertPreferencesBytes(t, f.prefs, []byte(prefs))
	}
	if _, err := os.Lstat(f.progress); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("explicit progress not reset: %v", err)
	}
}

func TestResetCLIProtectsPreferencesAliases(t *testing.T) {
	prefs := `{"version":1,"language":"fr","enabled_tools":["git"],"default_difficulty":"advanced"}`
	f := newCLIFixture(t, prefs)
	dir := filepath.Dir(f.prefs)
	subdir := filepath.Join(dir, "subdir")
	if err := os.Mkdir(subdir, 0o700); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(dir, "parent-alias")
	link := filepath.Join(dir, "pref-link")
	hard := filepath.Join(dir, "pref-hard")
	for path, target := range map[string]string{alias: dir, link: f.prefs} {
		if err := os.Symlink(target, path); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Link(f.prefs, hard); err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{f.prefs, dir + "/./preferences.json", subdir + "/../preferences.json", alias + "/preferences.json", link, hard} {
		err := f.command("reset", "--yes", "--progress", target).Execute()
		var status interface{ ExitCode() int }
		if !errors.As(err, &status) || status.ExitCode() != 1 || !strings.Contains(err.Error(), "ne peut pas viser le fichier de préférences") {
			t.Errorf("expected preference collision for %s: %v", target, err)
		}
		assertNoResetSuccess(t, f)
		f.unchanged(t, prefs)
		assertPreferencesBytes(t, hard, []byte(prefs))
		for path, want := range map[string]string{alias: dir, link: f.prefs} {
			if got, err := os.Readlink(path); err != nil || got != want {
				t.Fatalf("expected intact symlink at %s: %q (%v)", path, got, err)
			}
		}
	}
}

func assertNoResetSuccess(t *testing.T, f *cliFixture) {
	t.Helper()
	output := f.out.String() + f.diagnostics.String()
	if strings.Contains(output, "Progress reset.") || strings.Contains(output, "Progression réinitialisée.") {
		t.Errorf("refusal reported success: %q", output)
	}
}
