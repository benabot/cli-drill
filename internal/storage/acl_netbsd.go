package storage

import (
	"errors"

	"golang.org/x/sys/unix"
)

func checkACL(fd int) error {
	var fs unix.Statvfs_t
	if err := unix.Fstatvfs(fd, &fs); err != nil {
		return errors.Join(ErrMetadata, err)
	}
	return checkNetBSDACL(fd, unix.ByteSliceToString(fs.Fstypename[:]), unix.Fpathconf)
}

func checkNetBSDACL(fd int, filesystem string, pathconf func(int, int) (int, error)) error {
	// NetBSD FFS reports the active POSIX.1e and NFSv4 ACL mount flags
	// through fpathconf. Other filesystem types are unqualified.
	if filesystem != "ffs" {
		return ErrMetadata
	}
	// NetBSD sys/sys/unistd.h. These selectors differ from FreeBSD's.
	const pcACLExtended = 14
	const pcACLNFS4 = 17
	for _, name := range []int{pcACLExtended, pcACLNFS4} {
		supported, err := pathconf(fd, name)
		if err != nil || supported != 0 {
			return errors.Join(ErrMetadata, err)
		}
	}
	return nil
}
