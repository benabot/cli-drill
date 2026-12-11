package xdg

import (
	"errors"
	"os"
	"path/filepath"
)

// ErrDataHome indicates that neither XDG_DATA_HOME nor HOME supplies an absolute base.
var ErrDataHome = errors.New("set XDG_DATA_HOME or HOME to an absolute path")
var ErrDataDirectory = errors.New("expected a data directory")
var ErrBrokenDataLink = errors.New("data directory symlink target does not exist")
var ErrSharedDataDirectory = errors.New("clisati and cli-drill refer to the same data directory")

// DataDirectory holds the selected directory and, on coexistence, the unused
// historical directory. Both default files must use Path for the invocation.
type DataDirectory struct {
	Path       string
	LegacyPath string
}

// ResolveDataDirectory inspects only the two application entries. It creates
// nothing and leaves validation of files and their parents to storage.
func ResolveDataDirectory() (DataDirectory, error) {
	dir := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(dir) {
		home, err := os.UserHomeDir()
		if err != nil || !filepath.IsAbs(home) {
			return DataDirectory{}, ErrDataHome
		}
		dir = filepath.Join(home, ".local", "share")
	}
	current := filepath.Join(dir, "clisati")
	legacy := filepath.Join(dir, "cli-drill")
	currentInfo, err := directoryInfo(current)
	if err != nil {
		return DataDirectory{}, err
	}
	legacyInfo, err := directoryInfo(legacy)
	if err != nil {
		return DataDirectory{}, err
	}
	if legacyInfo != nil && currentInfo == nil {
		return DataDirectory{Path: legacy}, nil
	}
	if legacyInfo != nil {
		// Keep the two histories isolated, including for reset.
		if os.SameFile(currentInfo, legacyInfo) {
			return DataDirectory{}, &os.PathError{Op: "resolve", Path: current, Err: ErrSharedDataDirectory}
		}
		return DataDirectory{Path: current, LegacyPath: legacy}, nil
	}
	return DataDirectory{Path: current}, nil
}

func directoryInfo(path string) (os.FileInfo, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		info, err = os.Stat(path)
		if errors.Is(err, os.ErrNotExist) {
			err = &os.PathError{Op: "stat", Path: path, Err: ErrBrokenDataLink}
		}
		if err != nil {
			return nil, err
		}
	}
	if !info.IsDir() {
		return nil, &os.PathError{Op: "stat", Path: path, Err: ErrDataDirectory}
	}
	// Accessing the directory through /. also requires search permission on
	// Unix and cannot open a non-directory if the entry changes after stat.
	access := path + string(filepath.Separator) + "."
	file, err := os.Open(access)
	if err != nil {
		if target, ok := err.(*os.PathError); ok {
			return nil, &os.PathError{Op: target.Op, Path: path, Err: target.Err}
		}
		return nil, err
	}
	return info, file.Close()
}
