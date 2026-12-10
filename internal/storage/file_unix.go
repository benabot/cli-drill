//go:build darwin || linux || freebsd || openbsd || netbsd || dragonfly

package storage

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

const directoryFlags = unix.O_RDONLY | unix.O_DIRECTORY | unix.O_CLOEXEC

// Snapshot records the physical destination and the exact contents observed
// during Read. A zero Snapshot never authorizes a mutation.
type Snapshot struct {
	path, parent, anchor, name string
	missingDirs                []string
	directory                  unix.Stat_t
	entry                      unix.Stat_t
	digest                     [sha256.Size]byte
	limit                      int64
	present                    bool
}

func (s Snapshot) Exists() bool { return s.present }

type observation struct {
	Snapshot
	dir  int
	file *os.File
	data []byte
}

func (o observation) close() error {
	var err error
	if o.file != nil {
		err = o.file.Close()
	}
	return errors.Join(err, unix.Close(o.dir))
}

// Read does not create missing directories. A dangling symlink is an error.
func Read(path string, limit int64) ([]byte, Snapshot, error) {
	return read(path, limit, false)
}

// ReadForUpdate checks the link count before opening an existing destination.
func ReadForUpdate(path string, limit int64) ([]byte, Snapshot, error) {
	return read(path, limit, true)
}

func read(path string, limit int64, requireSingleLink bool) ([]byte, Snapshot, error) {
	observed, err := observeFile(path, limit, requireSingleLink)
	if err != nil {
		return nil, Snapshot{}, err
	}
	if err := observed.close(); err != nil {
		return nil, Snapshot{}, err
	}
	return observed.data, observed.Snapshot, nil
}

func observeFile(path string, limit int64, requireSingleLink bool) (o observation, result error) {
	s, dir, err := locate(path)
	if err != nil {
		return observation{}, err
	}
	s.limit = limit
	o = observation{Snapshot: s, dir: dir}
	defer func() {
		if result != nil {
			result = errors.Join(result, o.close())
		}
	}()
	if len(s.missingDirs) != 0 {
		return o, nil
	}
	entry, err := statAt(dir, s.name)
	if errors.Is(err, os.ErrNotExist) {
		return o, nil
	}
	if err != nil {
		return o, err
	}
	if requireSingleLink && !singleRegular(entry) {
		return o, ErrTarget
	}
	o.data, o.file, err = readOpenedEntry(dir, s.name, entry, limit, readBounded)
	if err != nil {
		return o, err
	}
	if err := checkParent(s.parent, s.directory); err != nil {
		return o, err
	}
	o.present, o.entry, o.digest = true, entry, sha256.Sum256(o.data)
	return o, nil
}

// locate retains the spelling of the parent up to kernel resolution. Cleaning
// a path before resolving a symlink followed by ".." can target another file.
func locate(path string) (Snapshot, int, error) {
	parent, name := filepath.Split(path)
	if name == "" || name == "." || name == ".." {
		return Snapshot{}, -1, ErrTarget
	}
	if parent == "" {
		parent = "."
	}
	s := Snapshot{path: path, parent: parent, anchor: parent, name: name}
	for {
		dir, err := unix.Open(s.anchor, directoryFlags, 0)
		if err == nil {
			if err := unix.Fstat(dir, &s.directory); err != nil {
				return Snapshot{}, -1, errors.Join(err, unix.Close(dir))
			}
			return s, dir, nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return Snapshot{}, -1, err
		}
		trimmed := strings.TrimRight(s.anchor, "/")
		if _, err := os.Lstat(trimmed); !errors.Is(err, os.ErrNotExist) {
			if err == nil {
				err = ErrTarget
			}
			return Snapshot{}, -1, err
		}
		var component string
		s.anchor, component = filepath.Split(trimmed)
		if component == ".." {
			return Snapshot{}, -1, ErrTarget
		}
		if component != "." {
			s.missingDirs = append(s.missingDirs, component)
		}
		if s.anchor == "" {
			s.anchor = "."
		}
	}
}

func statAt(dir int, name string) (unix.Stat_t, error) {
	var st unix.Stat_t
	err := unix.Fstatat(dir, name, &st, unix.AT_SYMLINK_NOFOLLOW)
	return st, err
}

func sameInode(a, b unix.Stat_t) bool { return a.Dev == b.Dev && a.Ino == b.Ino }

func sameEntry(a, b unix.Stat_t) bool {
	return sameInode(a, b) && a.Mode == b.Mode && a.Nlink == b.Nlink &&
		a.Uid == b.Uid && a.Gid == b.Gid && a.Size == b.Size && a.Mtim == b.Mtim && a.Ctim == b.Ctim
}

func regular(st unix.Stat_t) bool       { return st.Mode&unix.S_IFMT == unix.S_IFREG }
func singleRegular(st unix.Stat_t) bool { return regular(st) && st.Nlink == 1 }

func openEntry(dir int, name string, entry unix.Stat_t, flags int) (int, error) {
	if !regular(entry) {
		return -1, ErrTarget
	}
	fd, err := unix.Openat(dir, name, flags|unix.O_NOFOLLOW|unix.O_NONBLOCK|unix.O_NOCTTY|unix.O_CLOEXEC, 0)
	if errors.Is(err, unix.ENOENT) || errors.Is(err, unix.ELOOP) {
		return -1, ErrChanged
	}
	if err != nil {
		return -1, err
	}
	if err := checkDescriptor(fd, entry); err != nil {
		return -1, errors.Join(err, unix.Close(fd))
	}
	return fd, nil
}

func checkDescriptor(fd int, entry unix.Stat_t) error {
	var opened unix.Stat_t
	if err := unix.Fstat(fd, &opened); err != nil {
		return err
	}
	if !sameEntry(entry, opened) {
		return ErrChanged
	}
	return nil
}

func readOpenedEntry(dir int, name string, entry unix.Stat_t, limit int64, read func(io.Reader, int64) ([]byte, error)) ([]byte, *os.File, error) {
	if !regular(entry) {
		return nil, nil, ErrTarget
	}
	if entry.Size > limit {
		return nil, nil, ErrTooLarge
	}
	fd, err := openEntry(dir, name, entry, unix.O_RDONLY)
	if err != nil {
		return nil, nil, err
	}
	file := os.NewFile(uintptr(fd), name)
	data, err := read(file, limit)
	if err != nil {
		return nil, nil, errors.Join(err, file.Close())
	}
	if err := checkDescriptor(fd, entry); err != nil {
		return nil, nil, errors.Join(err, file.Close())
	}
	current, err := statAt(dir, name)
	if errors.Is(err, os.ErrNotExist) || (err == nil && !sameEntry(entry, current)) {
		err = ErrChanged
	}
	if err != nil {
		return nil, nil, errors.Join(err, file.Close())
	}
	return data, file, nil
}

// CheckDistinct also compares the physical parents of absent destinations.
func CheckDistinct(path, protected string) error {
	if protected == "" {
		return nil
	}
	if path == protected {
		return ErrCollision
	}
	a, err := os.Stat(path)
	b, protectedErr := os.Stat(protected)
	if err == nil && protectedErr == nil && os.SameFile(a, b) {
		return ErrCollision
	}
	target, fd, err := locate(path)
	if err != nil {
		return err
	}
	defer unix.Close(fd)
	other, otherFD, err := locate(protected)
	if err != nil {
		// An unrelated unreadable preferences store must not prevent training.
		return nil
	}
	defer unix.Close(otherFD)
	if !sameInode(target.directory, other.directory) || len(target.missingDirs) != len(other.missingDirs) ||
		!strings.EqualFold(target.name, other.name) {
		return nil
	}
	for i, component := range target.missingDirs {
		if !strings.EqualFold(component, other.missingDirs[i]) {
			return nil
		}
	}
	return ErrCollision
}

func checkParent(path string, expected unix.Stat_t) error {
	var current unix.Stat_t
	err := unix.Stat(path, &current)
	if errors.Is(err, os.ErrNotExist) || errors.Is(err, unix.ENOTDIR) || errors.Is(err, unix.ELOOP) {
		return ErrChanged
	}
	if err != nil {
		return err
	}
	if !sameInode(expected, current) {
		return ErrChanged
	}
	return nil
}

func (s Snapshot) openParent(mode uint32) (int, unix.Stat_t, error) {
	dir, err := unix.Open(s.anchor, directoryFlags, 0)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) || errors.Is(err, unix.ENOTDIR) || errors.Is(err, unix.ELOOP) {
			err = ErrChanged
		}
		return -1, unix.Stat_t{}, err
	}
	var current unix.Stat_t
	if err := unix.Fstat(dir, &current); err != nil {
		return -1, current, errors.Join(err, unix.Close(dir))
	}
	if !sameInode(s.directory, current) {
		return -1, current, errors.Join(ErrChanged, unix.Close(dir))
	}
	for i := len(s.missingDirs) - 1; i >= 0; i-- {
		component := s.missingDirs[i]
		if err := unix.Mkdirat(dir, component, mode); err != nil {
			if errors.Is(err, os.ErrExist) {
				err = ErrChanged
			}
			return -1, current, errors.Join(err, unix.Close(dir))
		}
		next, err := unix.Openat(dir, component, directoryFlags|unix.O_NOFOLLOW, 0)
		closeErr := unix.Close(dir)
		if err != nil {
			return -1, current, errors.Join(err, closeErr)
		}
		if closeErr != nil {
			return -1, current, errors.Join(closeErr, unix.Close(next))
		}
		dir = next
	}
	if err := unix.Fstat(dir, &current); err != nil {
		return -1, current, errors.Join(err, unix.Close(dir))
	}
	if err := checkParent(s.parent, current); err != nil {
		return -1, current, errors.Join(err, unix.Close(dir))
	}
	return dir, current, nil
}

func (s Snapshot) verify(dir int) (*os.File, error) {
	current, err := statAt(dir, s.name)
	if !s.present && errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if !s.present || err != nil || !sameEntry(s.entry, current) {
		return nil, ErrChanged
	}
	data, file, err := readOpenedEntry(dir, s.name, current, s.limit, readBounded)
	if err != nil {
		return nil, err
	}
	if sha256.Sum256(data) != s.digest {
		return nil, errors.Join(ErrChanged, file.Close())
	}
	return file, nil
}

// Remove keeps the observed entry and its directory open from format
// authorization through the final validation and descriptor-relative unlink.
func Remove(path string, limit int64, protected string, authorize func([]byte) error) error {
	if err := CheckDistinct(path, protected); err != nil {
		return err
	}
	o, err := observeFile(path, limit, true)
	if err != nil {
		return err
	}
	defer o.close()
	if !o.Exists() {
		return nil
	}
	if err := authorize(o.data); err != nil {
		return err
	}
	if err := CheckDistinct(path, protected); err != nil {
		return err
	}
	file, err := o.verify(o.dir)
	if err != nil {
		return err
	}
	defer file.Close()
	if err := checkParent(o.parent, o.directory); err != nil {
		return err
	}
	if err := unix.Unlinkat(o.dir, o.name, 0); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ErrChanged
		}
		return fmt.Errorf("unlink storage file: %w", err)
	}
	return nil
}
