package storage

import (
	"errors"

	"golang.org/x/sys/unix"
)

func checkACL(fd int) error {
	// FreeBSD sys/unistd.h. Without a verified way to distinguish trivial
	// ACLs, only filesystems reporting mode-based access permit replacement.
	const pcACLExtended = 59
	const pcACLNFS4 = 64
	for _, name := range []int{pcACLExtended, pcACLNFS4} {
		supported, err := unix.Fpathconf(fd, name)
		if err != nil || supported != 0 {
			return errors.Join(ErrMetadata, err)
		}
	}
	return nil
}
