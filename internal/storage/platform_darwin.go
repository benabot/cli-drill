package storage

import (
	"encoding/binary"
	"errors"
	"unsafe"

	"golang.org/x/sys/unix"
)

func publishNew(dir int, source, target string) (bool, error) {
	return false, unix.RenameatxNp(dir, source, dir, target, unix.RENAME_EXCL)
}

func checkACL(fd int) error {
	// ATTR_CMN_RETURNED_ATTRS places the returned attribute_set_t first
	// after the length. When extended security is present it is followed
	// by an attrreference_t to a kauth_filesec. Even a large ACL is refused.
	attributes := unix.Attrlist{
		Bitmapcount: unix.ATTR_BIT_MAP_COUNT,
		Commonattr:  unix.ATTR_CMN_RETURNED_ATTRS | unix.ATTR_CMN_EXTENDED_SECURITY,
	}
	var data [64]byte
	_, _, errno := unix.Syscall6(unix.SYS_FGETATTRLIST, uintptr(fd),
		uintptr(unsafe.Pointer(&attributes)), uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)), 0, 0)
	if errno != 0 {
		return errors.Join(ErrMetadata, errno)
	}
	size := int(binary.NativeEndian.Uint32(data[:4]))
	if size < 24 || size > len(data) {
		return ErrMetadata
	}
	if binary.NativeEndian.Uint32(data[4:8])&unix.ATTR_CMN_EXTENDED_SECURITY != 0 {
		return ErrMetadata
	}
	return nil
}
