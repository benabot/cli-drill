package storage

import (
	"errors"

	"golang.org/x/sys/unix"
)

func publishNew(dir int, source, target string) (bool, error) {
	return false, unix.Renameat2(dir, source, dir, target, unix.RENAME_NOREPLACE)
}

func checkACL(fd int) error {
	for _, name := range []string{"system.posix_acl_access", "system.nfs4_acl"} {
		_, err := unix.Fgetxattr(fd, name, nil)
		switch {
		case err == nil:
			return ErrMetadata
		case errors.Is(err, unix.ENODATA), errors.Is(err, unix.ENOTSUP):
		default:
			return errors.Join(ErrMetadata, err)
		}
	}
	return nil
}
