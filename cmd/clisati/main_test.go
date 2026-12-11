package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime/debug"
	"testing"

	"github.com/benabot/clisati/internal/app"
)

func TestVersionText(t *testing.T) {
	const sha = "0123456789abcdef0123456789abcdef01234567"
	info := &debug.BuildInfo{Settings: []debug.BuildSetting{{Key: "vcs.revision", Value: sha}}}
	for _, version := range []string{"dev", "0.0.0-snapshot." + sha, "0.0.0-snapshot." + sha + "-dirty", "v1.0.0-rc.1", "v1.0.0"} {
		if got, want := versionText(version, info), version+" (SHA "+sha+")"; got != want {
			t.Errorf("versionText(%q) = %q, want %q", version, got, want)
		}
	}
	if got := versionText("dev", nil); got != "dev (SHA unknown)" {
		t.Errorf("versionText without VCS metadata = %q", got)
	}
}

func TestRootVersionAndLocalizedHelp(t *testing.T) {
	base := t.TempDir()
	t.Setenv("HOME", base)
	t.Setenv("XDG_DATA_HOME", base)
	var out, diagnostics bytes.Buffer
	run := func(args ...string) string {
		t.Helper()
		out.Reset()
		diagnostics.Reset()
		root := app.NewRootCommandForArgs(app.Options{Version: "dev (SHA unknown)", Out: &out}, args)
		root.SetErr(&diagnostics)
		if err := root.Execute(); err != nil || diagnostics.Len() != 0 {
			t.Fatalf("%v: %v, stderr: %s", args, err, &diagnostics)
		}
		return out.String()
	}
	directory := filepath.Join(base, "clisati")
	if err := os.Mkdir(directory, 0700); err != nil {
		t.Fatal(err)
	}
	preferences := filepath.Join(directory, "preferences.json")
	original := []byte("{\"version\":1,\"language\":\"fr\"}")
	if err := os.WriteFile(preferences, original, 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"--version"}, {"-v"}, {"--version=true"}, {"--progress", "/unused", "--version"}} {
		if got := run(args...); got != "clisati version dev (SHA unknown)\n" {
			t.Fatalf("%v: unexpected output %q", args, got)
		}
	}
	if got := run("--version", "--help"); !bytes.Contains([]byte(got), []byte("afficher la version et le SHA de compilation")) {
		t.Fatalf("French help is missing the version flag: %q", got)
	}
	contents, err := os.ReadFile(preferences)
	if err != nil || !bytes.Equal(contents, original) {
		t.Fatalf("preferences changed: %q, %v", contents, err)
	}
	if _, err := os.Stat(filepath.Join(directory, "progress.json")); !os.IsNotExist(err) {
		t.Fatalf("unexpected progress file: %v", err)
	}
}
