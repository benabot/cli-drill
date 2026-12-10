package storage

import "golang.org/x/sys/unix"

func checkACL(fd int) error {
	var fs unix.Statfs_t
	err := unix.Fstatfs(fd, &fs)
	return modeOnlyFilesystem(fs.Fstypename[:], err, "ufs", "tmpfs", "hammer", "hammer2")
}
