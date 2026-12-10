//go:build unix

package progress

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

// Reset validates an existing progress file before unlinking it. Absence is
// idempotent and does not create the parent directory.
func Reset(path string) error {
	// Split preserves the kernel's interpretation of a symlink followed by "..".
	parent, name := filepath.Split(path)
	if name == "" || name == "." || name == ".." {
		return ErrResetTarget
	}
	if parent == "" {
		parent = "."
	}
	dirFD, err := unix.Open(parent, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	if errors.Is(err, unix.ENOENT) {
		return checkAbsentResetParent(parent)
	}
	if err != nil {
		return fmt.Errorf("open progress directory %q: %w", parent, err)
	}
	defer unix.Close(dirFD)
	if err := resetProgressAt(dirFD, name); err != nil {
		return fmt.Errorf("reset progress %q: %w", path, err)
	}
	return nil
}

func checkAbsentResetParent(parent string) error {
	// Find the first existing ancestor, including dangling links. Do not
	// mistake a path through a broken link for a missing directory tree.
	for parent != "" {
		path := strings.TrimRight(parent, "/")
		if path == "" {
			return nil
		}
		info, err := os.Lstat(path)
		switch {
		case err == nil:
			if info.Mode()&os.ModeSymlink != 0 {
				resolved, err := os.Stat(path)
				if err != nil || !resolved.IsDir() {
					return ErrResetTarget
				}
			} else if !info.IsDir() {
				return ErrResetTarget
			}
			return nil
		case !errors.Is(err, os.ErrNotExist):
			return err
		}
		parent, _ = filepath.Split(path)
	}
	return nil
}

func resetProgressAt(dirFD int, name string) error {
	var inspected unix.Stat_t
	err := unix.Fstatat(dirFD, name, &inspected, unix.AT_SYMLINK_NOFOLLOW)
	if errors.Is(err, unix.ENOENT) {
		return nil
	}
	if err != nil {
		return err
	}
	if inspected.Mode&unix.S_IFMT != unix.S_IFREG || inspected.Nlink != 1 {
		return ErrResetTarget
	}

	// Nonblocking open prevents a substituted FIFO from blocking before fstat.
	fd, err := unix.Openat(dirFD, name, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if errors.Is(err, unix.ENOENT) || errors.Is(err, unix.ELOOP) {
		return ErrResetChanged
	}
	if err != nil {
		return err
	}
	file := os.NewFile(uintptr(fd), name)
	defer file.Close()
	var opened unix.Stat_t
	if err := unix.Fstat(fd, &opened); err != nil {
		return err
	}
	if !sameResetEntry(inspected, opened) {
		return ErrResetChanged
	}

	data, err := io.ReadAll(file)
	if err != nil {
		return err
	}
	if err := recognizeResetProgress(data); err != nil {
		return err
	}
	return unlinkResetEntry(dirFD, name, opened)
}

func unlinkResetEntry(dirFD int, name string, validated unix.Stat_t) error {
	var current unix.Stat_t
	err := unix.Fstatat(dirFD, name, &current, unix.AT_SYMLINK_NOFOLLOW)
	if errors.Is(err, unix.ENOENT) {
		return ErrResetChanged
	}
	if err != nil {
		return err
	}
	if !sameResetEntry(validated, current) {
		return ErrResetChanged
	}
	// POSIX has no inode-conditional unlink. The final check narrows that
	// window, and unlinkat without AT_REMOVEDIR cannot remove a directory.
	return unix.Unlinkat(dirFD, name, 0)
}

func sameResetEntry(a, b unix.Stat_t) bool {
	return a.Dev == b.Dev && a.Ino == b.Ino && a.Mode == b.Mode &&
		a.Nlink == b.Nlink && a.Size == b.Size && a.Mtim == b.Mtim && a.Ctim == b.Ctim
}
