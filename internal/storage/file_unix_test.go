//go:build darwin || linux

package storage

import (
	"bytes"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func fixture(t *testing.T, path, data string) os.FileInfo {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info
}

func assertFile(t *testing.T, path, data string, identity os.FileInfo) {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil || (identity != nil && !os.SameFile(identity, info)) {
		t.Fatalf("unexpected identity for %s: %v", path, err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != data {
		t.Fatalf("unexpected bytes for %s: %v", path, err)
	}
}

func observe(t *testing.T, path string) Snapshot {
	t.Helper()
	_, snapshot, err := Read(path, 64)
	if err != nil {
		t.Fatal(err)
	}
	return snapshot
}

func assertTempCount(t *testing.T, dir string, count int) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, ".cli-drill-*.tmp"))
	if err != nil || len(files) != count {
		t.Fatalf("temporary files: %v (%v)", files, err)
	}
}

func noBlock(t *testing.T, fn func() error) error {
	t.Helper()
	result := make(chan error, 1)
	go func() { result <- fn() }()
	select {
	case err := <-result:
		return err
	case <-time.After(2 * time.Second):
		t.Fatal("storage operation blocked")
		return nil
	}
}

func TestReadLimitsAndFileTypes(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "training.backup")
	fixture(t, path, "abcd")
	if data, s, err := Read(path, 4); err != nil || !s.Exists() || string(data) != "abcd" {
		t.Fatalf("at limit: %q, %v", data, err)
	}
	if _, _, err := Read(path, 3); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("over limit: %v", err)
	}
	pending := filepath.Join(dir, "new")
	if _, err := observe(t, pending).Replace([]byte(strings.Repeat("x", 65)), 0o700, ""); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("oversized output: %v", err)
	}
	if _, err := os.Lstat(pending); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("oversized save created a file: %v", err)
	}

	fifo := filepath.Join(dir, "fifo")
	if err := unix.Mkfifo(fifo, 0o600); err != nil {
		t.Fatal(err)
	}
	socket := filepath.Join(dir, "socket")
	listener, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	link := filepath.Join(dir, "dangling")
	if err := os.Symlink("missing", link); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{dir, fifo, socket, link, "/dev/null"} {
		if err := noBlock(t, func() error { _, _, err := Read(path, 64); return err }); !errors.Is(err, ErrTarget) {
			t.Fatalf("unexpected error reading %s: %v", path, err)
		}
	}
	if os.Geteuid() != 0 {
		if err := os.Chmod(path, 0); err != nil {
			t.Fatal(err)
		}
		if _, _, err := Read(path, 64); !errors.Is(err, os.ErrPermission) {
			t.Fatalf("unreadable target: %v", err)
		}
	}
}

func readObservedForTest(dir int, name string, entry unix.Stat_t, limit int64, read func(io.Reader, int64) ([]byte, error)) ([]byte, error) {
	data, file, err := readOpenedEntry(dir, name, entry, limit, read)
	if err != nil {
		return nil, err
	}
	return data, file.Close()
}

func TestReadRejectsSubstitutionAndChanges(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "training")
	fixture(t, path, "first")
	s, fd, err := locate(path)
	if err != nil {
		t.Fatal(err)
	}
	defer unix.Close(fd)
	entry, err := statAt(fd, s.name)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path, path+".old"); err != nil {
		t.Fatal(err)
	}
	if err := unix.Mkfifo(path, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := noBlock(t, func() error { _, err := readObservedForTest(fd, s.name, entry, 64, readBounded); return err }); !errors.Is(err, ErrChanged) {
		t.Fatalf("substituted file opened: %v", err)
	}

	then := filepath.Join(dir, "stable")
	fixture(t, then, "first")
	entry, err = statAt(fd, "stable")
	if err != nil {
		t.Fatal(err)
	}
	read := func(reader io.Reader, limit int64) ([]byte, error) {
		var first [1]byte
		if _, err := io.ReadFull(reader, first[:]); err != nil {
			return nil, err
		}
		fixture(t, then, "changed")
		return readBounded(io.MultiReader(bytes.NewReader(first[:]), reader), limit)
	}
	if _, err := readObservedForTest(fd, "stable", entry, 64, read); !errors.Is(err, ErrChanged) {
		t.Fatalf("changed file was accepted during read: %v", err)
	}
}

func TestReplacementChecksObservedIdentity(t *testing.T) {
	for _, change := range []string{"appearance", "same bytes new file", "rewrite", "mode", "disappearance", "second link", "parent redirect", "temporary redirect", "temporary rewrite", "temporary rewrite after close", "temporary permissions"} {
		t.Run(change, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "training")
			neighbor := filepath.Join(dir, "neighbor")
			neighborID := fixture(t, neighbor, "neighbor")
			victim := path
			var identity os.FileInfo
			if change != "appearance" {
				identity = fixture(t, path, "initial")
			}
			if change == "parent redirect" {
				alias := filepath.Join(dir, "alias")
				if err := os.Symlink(dir, alias); err != nil {
					t.Fatal(err)
				}
				path = filepath.Join(alias, "training")
			}
			snapshot := observe(t, path)
			want := "initial"
			afterSync := func(file *os.File) error {
				switch change {
				case "appearance":
					want, identity = "new", fixture(t, path, "new")
				case "same bytes new file", "disappearance":
					if err := os.Rename(path, path+".old"); err != nil {
						return err
					}
					if change == "disappearance" {
						victim += ".old"
					} else {
						identity = fixture(t, path, want)
					}
				case "rewrite":
					want = "edited"
					fixture(t, path, want)
				case "mode":
					if err := os.Chmod(path, 0o640); err != nil {
						return err
					}
				case "second link":
					if err := os.Link(path, path+".alias"); err != nil {
						return err
					}
				case "parent redirect":
					alias := filepath.Dir(path)
					other := t.TempDir()
					fixture(t, filepath.Join(other, "training"), "foreign")
					if err := os.Remove(alias); err != nil {
						return err
					}
					if err := os.Symlink(other, alias); err != nil {
						return err
					}
				case "temporary redirect":
					tmp := filepath.Join(dir, file.Name())
					if err := os.Rename(tmp, tmp+".old"); err != nil {
						return err
					}
					fixture(t, tmp, "leave this entry alone")
				case "temporary permissions":
					if err := file.Chmod(0o644); err != nil {
						return err
					}
				case "temporary rewrite":
					fixture(t, filepath.Join(dir, file.Name()), "foreign staged bytes")
				}
				return file.Sync()
			}
			// Rewrite the staged contents after its final descriptor inspection.
			close := (*os.File).Close
			if change == "temporary rewrite after close" {
				close = func(file *os.File) error {
					err := file.Close()
					fixture(t, filepath.Join(dir, file.Name()), "foreign staged bytes")
					return err
				}
				afterSync = (*os.File).Sync
			}
			if _, err := snapshot.replace([]byte("updated"), 0o700, "", afterSync, close); !errors.Is(err, ErrChanged) {
				t.Fatalf("expected a rejected change: %v", err)
			}
			assertFile(t, victim, want, identity)
			assertFile(t, neighbor, "neighbor", neighborID)
			switch change {
			case "temporary redirect":
				assertTempCount(t, dir, 1)
				files, err := filepath.Glob(filepath.Join(dir, ".cli-drill-*.tmp"))
				if err != nil {
					t.Fatal(err)
				}
				assertFile(t, files[0], "leave this entry alone", nil)
			case "parent redirect":
				assertFile(t, path, "foreign", nil)
				assertTempCount(t, dir, 0)
			default:
				assertTempCount(t, dir, 0)
			}
		})
	}
}

func TestReplacementLifecycle(t *testing.T) {
	for _, stage := range []string{"sync", "close", "cleanup", "publish", "success"} {
		t.Run(stage, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "progress")
			old := fixture(t, path, "old")
			snapshot := observe(t, path)
			injected := errors.New("injected failure")
			sync := func(file *os.File) error {
				assertFile(t, path, "old", old)
				assertFile(t, filepath.Join(dir, file.Name()), "new", nil)
				if stage == "cleanup" || stage == "sync" {
					if stage == "cleanup" {
						if os.Geteuid() == 0 {
							t.Skip("root bypasses Unix permission checks")
						}
						if err := os.Chmod(dir, 0o500); err != nil {
							t.Fatal(err)
						}
						t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
					}
					return injected
				}
				return file.Sync()
			}
			close := func(file *os.File) error {
				assertFile(t, path, "old", old)
				err := file.Close()
				if stage == "close" {
					return errors.Join(err, injected)
				}
				if stage == "publish" {
					if os.Geteuid() == 0 {
						t.Skip("root bypasses Unix permission checks")
					}
					if chmodErr := os.Chmod(dir, 0o500); chmodErr != nil {
						t.Fatal(chmodErr)
					}
					t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
				}
				return err
			}
			saved, err := snapshot.replace([]byte("new"), 0o700, "", sync, close)
			if stage == "success" {
				if err != nil || !saved.Exists() {
					t.Fatalf("replacement failed: %v", err)
				}
				assertFile(t, path, "new", nil)
				assertTempCount(t, dir, 0)
				return
			}
			if stage != "publish" && !errors.Is(err, injected) {
				t.Fatalf("lost failure: %v", err)
			}
			if stage == "cleanup" || stage == "publish" {
				if !errors.Is(err, os.ErrPermission) || !strings.Contains(err.Error(), "remove temporary file") {
					t.Fatalf("lost cleanup failure: %v", err)
				}
			} else {
				assertTempCount(t, dir, 0)
			}
			assertFile(t, path, "old", old)
		})
	}
}

func TestPublishNewDoesNotReplaceExistingEntry(t *testing.T) {
	dir := t.TempDir()
	source, target := filepath.Join(dir, "source"), filepath.Join(dir, "target")
	fixture(t, source, "prepared")
	identity := fixture(t, target, "existing")
	_, fd, err := locate(target)
	if err != nil {
		t.Fatal(err)
	}
	defer unix.Close(fd)
	if _, err := publishNew(fd, "source", "target"); !errors.Is(err, os.ErrExist) {
		t.Fatalf("unexpected publication result: %v", err)
	}
	assertFile(t, target, "existing", identity)
	assertFile(t, source, "prepared", nil)
}

func TestFirstWriteWithRestrictiveUmask(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "progress")
	snapshot := observe(t, path)
	previous := unix.Umask(0o777)
	defer unix.Umask(previous)
	if _, err := snapshot.Replace([]byte("new"), 0o700, ""); !errors.Is(err, ErrMetadata) {
		t.Fatalf("private but unreadable output was not refused: %v", err)
	}
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("refused creation left a destination: %v", err)
	}
	assertTempCount(t, dir, 0)
}

func TestRawPathsAndAbsentCollisions(t *testing.T) {
	root := t.TempDir()
	real := filepath.Join(root, "real")
	if err := os.MkdirAll(filepath.Join(real, "child"), 0o700); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(root, "alias")
	if err := os.Symlink("real/child", alias); err != nil {
		t.Fatal(err)
	}
	progress := alias + "/../fresh/./training.backup"
	protected := filepath.Join(real, "fresh", "training.backup")
	if err := CheckDistinct(progress, protected); !errors.Is(err, ErrCollision) {
		t.Fatalf("reserved absent entry via kernel resolution: %v", err)
	}
	if _, err := observe(t, progress).Replace([]byte("data"), 0o700, ""); err != nil {
		t.Fatal(err)
	}
	assertFile(t, protected, "data", nil)
	if _, err := os.Lstat(filepath.Join(root, "fresh")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected lexical path was created: %v", err)
	}
}
