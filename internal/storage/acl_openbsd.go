package storage

import "golang.org/x/sys/unix"

func checkACL(fd int) error {
	var fs unix.Statfs_t
	err := unix.Fstatfs(fd, &fs)
	return modeOnlyFilesystem(fs.F_fstypename[:], err, "ffs", "tmpfs")
}
