//go:build unix

package progress

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/benabot/cli-drill/internal/storage"
	"golang.org/x/sys/unix"
)

const emptyProgressV1 = `{"version":1,"completed_exercises":[],"chapter_scores":{},"last_session":null,"streak":0}`

func TestResetRecognizesV1(t *testing.T) {
	for name, content := range map[string]string{
		"empty":               emptyProgressV1,
		"historical slash":    `{"version":1,"completed_exercises":["/archive/old"],"chapter_scores":{"/archive":{"attempts":2,"correct":1}},"last_session":null,"streak":0}`,
		"recorded":            `{"version":1,"completed_exercises":["retired/old"],"chapter_scores":{"retired":{"attempts":7,"correct":3}},"last_session":"2026-06-06T12:30:00Z","streak":4}`,
		"nullable containers": `{"version":1,"completed_exercises":null,"chapter_scores":null,"last_session":null,"streak":0}`,
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "training.backup")
			neighbor := filepath.Join(dir, "legacy.toml")
			writeFixture(t, path, []byte(content))
			writeFixture(t, neighbor, []byte("legacy"))
			for range 2 {
				if err := Reset(path); err != nil {
					t.Fatal(err)
				}
				if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("progress path remains: %v", err)
				}
			}
			assertFileBytes(t, neighbor, []byte("legacy"))
			assertNoTemporaryFiles(t, dir, "legacy.toml")
		})
	}
}

func TestResetRefusesUnrecognizedFiles(t *testing.T) {
	for name, content := range map[string]string{
		"text":                               "foreign content",
		"empty":                              "",
		"invalid UTF-8":                      `{"completed_exercises":["retired/` + "\xff" + `"]}`,
		"invalid JSON":                       "{",
		"trailing JSON":                      emptyProgressV1 + " {}",
		"null root":                          "null",
		"array":                              "[]",
		"empty object":                       "{}",
		"foreign object":                     `{"other":17}`,
		"version alone":                      `{"version":1}`,
		"generic v1 fields":                  `{"version":1,"streak":7}`,
		"foreign v1 object":                  `{"version":1,"data":[]}`,
		"foreign field with progress marker": `{"completed_exercises":[],"secret":"FOREIGN-PAYLOAD"}`,
		"duplicate field":                    `{"completed_exercises":["retired/old"],"completed_exercises":[]}`,
		"case variant":                       `{"Completed_Exercises":[]}`,
		"preferences":                        `{"version":1,"language":"fr","enabled_tools":["git"],"default_difficulty":"advanced"}`,
		"wrong type":                         `{"completed_exercises":{}}`,
		"wrong item type":                    `{"completed_exercises":[10]}`,
		"foreign item key":                   `{"completed_exercises":["task"]}`,
		"null item":                          `{"completed_exercises":[null]}`,
		"foreign score":                      `{"chapter_scores":{"account":{"balance":1}}}`,
		"null score":                         `{"chapter_scores":{"retired":null}}`,
		"null attempts":                      `{"chapter_scores":{"retired":{"attempts":null}}}`,
		"duplicate chapter":                  `{"chapter_scores":{"retired":{"attempts":7},"retired":{}}}`,
		"duplicate counter":                  `{"chapter_scores":{"retired":{"attempts":7,"attempts":2}}}`,
		"unknown version":                    `{"version":2,"completed_exercises":[]}`,
		"null version":                       `{"version":null,"completed_exercises":[]}`,
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "progress.json")
			original := []byte(content)
			writeFixture(t, path, original)
			neighbor := filepath.Join(dir, "legacy.yaml")
			writeFixture(t, neighbor, []byte("legacy"))
			if err := Reset(path); err == nil {
				t.Error("unsafe reset reported success")
			}
			assertFileBytes(t, path, original)
			assertFileBytes(t, neighbor, []byte("legacy"))
			assertNoTemporaryFiles(t, dir, "legacy.yaml", "progress.json")
		})
	}
}

func TestResetRefusesNonRegularTargets(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"empty-dir", "nonempty-dir"} {
		if err := os.Mkdir(filepath.Join(dir, name), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	neighbor := filepath.Join(dir, "nonempty-dir", "legacy.yaml")
	writeFixture(t, neighbor, []byte("legacy"))
	fifo := filepath.Join(dir, "pipe")
	if err := unix.Mkfifo(fifo, 0o600); err != nil {
		t.Fatal(err)
	}
	for name, mode := range map[string]os.FileMode{"empty-dir": os.ModeDir, "nonempty-dir": os.ModeDir, "pipe": os.ModeNamedPipe} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(dir, name)
			if err := Reset(path); err == nil {
				t.Error("unsafe reset reported success")
			}
			info, err := os.Lstat(path)
			if err != nil || info.Mode().Type() != mode {
				t.Fatalf("original target missing or replaced: %v (%v)", info, err)
			}
		})
	}
	assertFileBytes(t, neighbor, []byte("legacy"))
	assertNoTemporaryFiles(t, dir, "empty-dir", "nonempty-dir", "pipe")
}

func TestResetRefusesTerminalLinks(t *testing.T) {
	for _, kind := range []string{"progress symlink", "foreign symlink", "dangling symlink", "progress hard link", "foreign hard link"} {
		t.Run(kind, func(t *testing.T) {
			dir := t.TempDir()
			target := filepath.Join(dir, "original")
			path := filepath.Join(dir, "progress.json")
			link := os.Symlink
			if kind == "progress hard link" || kind == "foreign hard link" {
				link = os.Link
			}
			original := []byte("foreign")
			if kind == "progress symlink" || kind == "progress hard link" {
				original = []byte(emptyProgressV1)
			}
			if kind != "dangling symlink" {
				writeFixture(t, target, original)
			}
			if err := link(target, path); err != nil {
				t.Fatal(err)
			}
			before, err := os.Lstat(path)
			if err != nil {
				t.Fatal(err)
			}
			if err := Reset(path); err == nil {
				t.Error("unsafe reset reported success")
			}
			after, err := os.Lstat(path)
			if err != nil || !os.SameFile(before, after) {
				t.Fatalf("link missing or replaced: %v", err)
			}
			if before.Mode()&os.ModeSymlink != 0 {
				if dest, err := os.Readlink(path); err != nil || dest != target {
					t.Fatalf("symbolic link changed: %q (%v)", dest, err)
				}
			}
			if kind == "dangling symlink" {
				if _, err := os.Lstat(target); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("created target: %v", err)
				}
				assertNoTemporaryFiles(t, dir, "progress.json")
			} else {
				assertFileBytes(t, target, original)
				assertFileBytes(t, path, original)
				assertNoTemporaryFiles(t, dir, "original", "progress.json")
			}
		})
	}
}

func TestResetAbsentAndInvalidPaths(t *testing.T) {
	dir := t.TempDir()
	foreign := filepath.Join(dir, "foreign")
	writeFixture(t, foreign, []byte("foreign"))
	broken := filepath.Join(dir, "dangling")
	if err := os.Symlink("missing", broken); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{filepath.Join(dir, "missing"), filepath.Join(dir, "missing", "progress.json")} {
		if err := Reset(path); err != nil {
			t.Fatalf("absent path: %v", err)
		}
	}
	for _, path := range []string{"", dir + "/.", dir + "/..", dir + "/", foreign + "/progress.json", broken + "/progress.json"} {
		if err := Reset(path); err == nil {
			t.Errorf("invalid path accepted: %q", path)
		}
	}
	assertFileBytes(t, foreign, []byte("foreign"))
	if link, err := os.Readlink(broken); err != nil || link != "missing" {
		t.Fatalf("original symlink changed: %q (%v)", link, err)
	}
	assertNoTemporaryFiles(t, dir, "dangling", "foreign")
}

func TestResetPathThroughParentAlias(t *testing.T) {
	dir := t.TempDir()
	parent := filepath.Join(dir, "real")
	if err := os.MkdirAll(filepath.Join(parent, "child"), 0o700); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(dir, "alias")
	if err := os.Symlink("real/child", alias); err != nil {
		t.Fatal(err)
	}
	foreign := filepath.Join(dir, "data")
	writeFixture(t, foreign, []byte("foreign"))
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(cwd); err != nil {
			t.Error(err)
		}
	})
	for _, path := range []string{"./real/./data", "real/child/../data", "alias/../data"} {
		target := filepath.Join(parent, "data")
		writeFixture(t, target, []byte(emptyProgressV1))
		if err := Reset(path); err != nil {
			t.Fatalf("%q: %v", path, err)
		}
		if _, err := os.Lstat(target); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("actual progress path remains: %v", err)
		}
		assertFileBytes(t, foreign, []byte("foreign"))
	}
	if link, err := os.Readlink(alias); err != nil || link != "real/child" {
		t.Fatalf("original symlink changed: %q (%v)", link, err)
	}
}

func TestResetPermissionErrorsPreserveFiles(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root bypasses Unix permission checks")
	}
	for _, denied := range []string{"read", "unlink"} {
		t.Run(denied, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "progress.json")
			original := []byte(emptyProgressV1)
			writeFixture(t, path, original)
			neighbor := filepath.Join(dir, "legacy.toml")
			writeFixture(t, neighbor, []byte("legacy"))
			blocked, mode := path, os.FileMode(0)
			if denied == "unlink" {
				blocked, mode = dir, 0o500
			}
			t.Cleanup(func() { _ = os.Chmod(blocked, 0o700) })
			if err := os.Chmod(blocked, mode); err != nil {
				t.Fatal(err)
			}
			if err := Reset(path); !errors.Is(err, os.ErrPermission) {
				t.Fatalf("expected permission error for %s: %v", denied, err)
			}
			if err := os.Chmod(blocked, 0o700); err != nil {
				t.Fatal(err)
			}
			assertFileBytes(t, path, original)
			assertFileBytes(t, neighbor, []byte("legacy"))
			assertNoTemporaryFiles(t, dir, "legacy.toml", "progress.json")
		})
	}
}

func TestResetFinalCheckRefusesChangedEntry(t *testing.T) {
	for _, change := range []string{"replaced", "rewritten", "removed", "hard link added"} {
		t.Run(change, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "progress.json")
			original := []byte(emptyProgressV1)
			writeFixture(t, path, original)
			foreign := []byte("replacement data")
			backup := filepath.Join(dir, "original")
			err := storage.Remove(path, maxProgressBytes, "", func(data []byte) error {
				if err := recognizeResetProgress(data); err != nil {
					return err
				}
				switch change {
				case "replaced", "removed":
					if err := os.Rename(path, backup); err != nil {
						t.Fatal(err)
					}
					if change == "replaced" {
						writeFixture(t, path, foreign)
					}
				case "rewritten":
					writeFixture(t, path, foreign)
				case "hard link added":
					if err := os.Link(path, backup); err != nil {
						t.Fatal(err)
					}
				}
				return nil
			})
			if !errors.Is(err, ErrResetChanged) {
				t.Fatalf("entry change was not refused: %v", err)
			}
			switch change {
			case "replaced":
				assertFileBytes(t, path, foreign)
				assertFileBytes(t, backup, original)
			case "removed":
				assertFileBytes(t, backup, original)
				assertNoTemporaryFiles(t, dir, "original")
			case "rewritten":
				assertFileBytes(t, path, foreign)
			case "hard link added":
				assertFileBytes(t, path, original)
				assertFileBytes(t, backup, original)
			}
		})
	}
}

func TestMutationRecognitionRequiresSerializedProgressShape(t *testing.T) {
	for _, content := range []string{
		`{"version":1,"completed_exercises":[]}`,
		`{"version":1,"completed_exercises":null,"chapter_scores":null,"last_session":null}`,
		`{"version":1,"completed_exercises":[],"chapter_scores":{"old":{"correct":0}},"last_session":null,"streak":0}`,
	} {
		if _, err := decodeProgress([]byte(content)); err != nil {
			t.Fatalf("compatibility decoder rejected a partial v1 fixture: %v", err)
		}
		if err := recognizeResetProgress([]byte(content)); !errors.Is(err, ErrResetFormat) {
			t.Error("mutation recognizer accepted a partial v1 fixture")
		}
	}
}
