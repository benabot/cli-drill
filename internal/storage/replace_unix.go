//go:build darwin || linux || freebsd || openbsd || netbsd || dragonfly

package storage

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"

	"golang.org/x/sys/unix"
)

// Replace publishes only bytes whose size a subsequent Read can accept.
func (s Snapshot) Replace(data []byte, directoryMode uint32, protected string) (Snapshot, error) {
	return s.replace(data, directoryMode, protected, (*os.File).Sync, (*os.File).Close)
}

func (s Snapshot) replace(data []byte, directoryMode uint32, protected string, syncFile, closeFile func(*os.File) error) (saved Snapshot, result error) {
	if s.limit <= 0 {
		return Snapshot{}, ErrTarget
	}
	if s.present && !singleRegular(s.entry) {
		return Snapshot{}, ErrTarget
	}
	if int64(len(data)) > s.limit {
		return Snapshot{}, ErrTooLarge
	}
	if err := CheckDistinct(s.path, protected); err != nil {
		return Snapshot{}, err
	}
	dir, parent, err := s.openParent(directoryMode)
	if err != nil {
		return Snapshot{}, err
	}
	defer unix.Close(dir)
	early, err := s.verify(dir)
	if err != nil {
		return Snapshot{}, err
	}
	if early != nil {
		if err := early.Close(); err != nil {
			return Snapshot{}, err
		}
	}
	if s.present {
		target, err := openEntry(dir, s.name, s.entry, unix.O_WRONLY)
		if err != nil {
			return Snapshot{}, err
		}
		metadataErr := checkACL(target)
		if err := errors.Join(metadataErr, unix.Close(target)); err != nil {
			return Snapshot{}, err
		}
	}

	file, temporary, initial, err := createTemporary(dir)
	if err != nil {
		return Snapshot{}, err
	}
	defer func() {
		if err := file.Close(); err != nil && !errors.Is(err, os.ErrClosed) {
			result = errors.Join(result, fmt.Errorf("close temporary file: %w", err))
		}
		if temporary != "" {
			result = errors.Join(result, removeTemporary(dir, temporary, initial))
		}
	}()
	tempFD := int(file.Fd())
	if !singleRegular(initial) || initial.Mode&0o077 != 0 || (!s.present && initial.Mode&0o600 != 0o600) {
		return Snapshot{}, ErrMetadata
	}
	if err := checkACL(tempFD); err != nil {
		return Snapshot{}, err
	}
	if _, err := file.Write(data); err != nil {
		return Snapshot{}, fmt.Errorf("write temporary file: %w", err)
	}
	expectedMode := initial.Mode
	if s.present {
		if s.entry.Uid != initial.Uid || s.entry.Gid != initial.Gid || s.entry.Mode&0o7000 != 0 {
			return Snapshot{}, ErrMetadata
		}
		expectedMode = s.entry.Mode
		if err := file.Chmod(os.FileMode(expectedMode & 0o777)); err != nil {
			return Snapshot{}, fmt.Errorf("set temporary file permissions: %w", err)
		}
	}
	if err := syncFile(file); err != nil {
		return Snapshot{}, fmt.Errorf("sync temporary file: %w", err)
	}
	var written unix.Stat_t
	if err := unix.Fstat(tempFD, &written); err != nil {
		return Snapshot{}, err
	}
	if !sameInode(initial, written) || !singleRegular(written) || written.Size != int64(len(data)) ||
		written.Uid != initial.Uid || written.Gid != initial.Gid || written.Mode != expectedMode {
		return Snapshot{}, ErrChanged
	}
	staged, err := readBounded(io.NewSectionReader(file, 0, s.limit+1), s.limit)
	if err != nil {
		return Snapshot{}, err
	}
	if !bytes.Equal(staged, data) {
		return Snapshot{}, ErrChanged
	}
	if err := checkACL(tempFD); err != nil {
		return Snapshot{}, err
	}
	if err := checkDescriptor(tempFD, written); err != nil {
		return Snapshot{}, err
	}
	if err := closeFile(file); err != nil {
		return Snapshot{}, fmt.Errorf("close temporary file: %w", err)
	}
	if err := CheckDistinct(s.path, protected); err != nil {
		return Snapshot{}, err
	}
	observed, err := s.verify(dir)
	if err != nil {
		return Snapshot{}, err
	}
	if observed != nil {
		defer observed.Close()
	}
	if err := checkParent(s.parent, parent); err != nil {
		return Snapshot{}, err
	}
	current, err := statAt(dir, temporary)
	if errors.Is(err, os.ErrNotExist) || (err == nil && (!singleRegular(written) || !sameEntry(written, current))) {
		return Snapshot{}, ErrChanged
	}
	if err != nil {
		return Snapshot{}, err
	}
	linked := false
	if s.present {
		err = unix.Renameat(dir, temporary, dir, s.name)
		if errors.Is(err, os.ErrNotExist) {
			return Snapshot{}, ErrChanged
		}
	} else {
		linked, err = publishNew(dir, temporary, s.name)
		if errors.Is(err, os.ErrExist) {
			return Snapshot{}, ErrChanged
		}
	}
	if err != nil {
		return Snapshot{}, fmt.Errorf("publish storage file: %w", err)
	}
	var cleanupErr error
	if linked {
		cleanupErr = removeTemporary(dir, temporary, initial)
	}
	temporary = ""
	saved = Snapshot{
		path: s.path, parent: s.parent, anchor: s.parent, name: s.name,
		directory: parent, limit: s.limit, present: true, digest: sha256.Sum256(data),
	}
	saved.entry, err = statAt(dir, s.name)
	if err != nil || !sameInode(written, saved.entry) || !regular(saved.entry) ||
		(cleanupErr == nil && saved.entry.Nlink != 1) || written.Mtim != saved.entry.Mtim || written.Size != saved.entry.Size ||
		written.Mode != saved.entry.Mode || written.Uid != saved.entry.Uid || written.Gid != saved.entry.Gid {
		// The system call succeeded, but the committed contents are uncertain.
		return Snapshot{}, errors.Join(ErrUncertain, err, cleanupErr)
	}
	if cleanupErr != nil {
		return Snapshot{}, &PublishedError{cause: cleanupErr}
	}
	return saved, nil
}

func createTemporary(dir int) (*os.File, string, unix.Stat_t, error) {
	for {
		var random [16]byte
		if _, err := rand.Read(random[:]); err != nil {
			return nil, "", unix.Stat_t{}, err
		}
		name := ".cli-drill-" + hex.EncodeToString(random[:]) + ".tmp"
		fd, err := unix.Openat(dir, name, unix.O_RDWR|unix.O_CREAT|unix.O_EXCL|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0o600)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return nil, "", unix.Stat_t{}, err
		}
		var initial unix.Stat_t
		if err := unix.Fstat(fd, &initial); err != nil {
			// Identity is unknown, so cleanup must not unlink by name.
			return nil, "", unix.Stat_t{}, errors.Join(err, unix.Close(fd))
		}
		return os.NewFile(uintptr(fd), name), name, initial, nil
	}
}

func removeTemporary(dir int, name string, initial unix.Stat_t) error {
	current, err := statAt(dir, name)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("inspect temporary file for cleanup: %w", err)
	}
	if !sameInode(initial, current) {
		return fmt.Errorf("remove temporary file: %w", ErrChanged)
	}
	if err := unix.Unlinkat(dir, name, 0); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove temporary file: %w", err)
	}
	return nil
}
