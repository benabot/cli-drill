//go:build freebsd || openbsd || netbsd || dragonfly

package storage

import (
	"golang.org/x/sys/unix"
)

func publishNew(dir int, source, target string) (bool, error) {
	err := unix.Linkat(dir, source, dir, target, 0)
	return err == nil, err
}
