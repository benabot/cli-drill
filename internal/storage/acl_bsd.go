//go:build openbsd || dragonfly

package storage

import (
	"errors"
	"slices"

	"golang.org/x/sys/unix"
)

// Limit the mode-only policy to filesystem types qualified for this OS.
func modeOnlyFilesystem(name []byte, err error, allowed ...string) error {
	if err != nil {
		return errors.Join(ErrMetadata, err)
	}
	if !slices.Contains(allowed, unix.ByteSliceToString(name)) {
		return ErrMetadata
	}
	return nil
}
