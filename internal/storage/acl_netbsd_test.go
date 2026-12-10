package storage

import (
	"errors"
	"syscall"
	"testing"
)

func TestNetBSDACLRequiresKnownDisabledCapabilities(t *testing.T) {
	for _, tc := range []struct {
		name, filesystem string
		posix, nfs4      int
		queryErr         error
		want             error
	}{
		{name: "both disabled", filesystem: "ffs"},
		{name: "POSIX active", filesystem: "ffs", posix: 1, want: ErrMetadata},
		{name: "NFSv4 active", filesystem: "ffs", nfs4: 1, want: ErrMetadata},
		{name: "indeterminate", filesystem: "ffs", nfs4: -1, want: ErrMetadata},
		{name: "system error", filesystem: "ffs", queryErr: syscall.EIO, want: ErrMetadata},
		{name: "unsupported query", filesystem: "ffs", queryErr: syscall.EINVAL, want: ErrMetadata},
		{name: "unqualified filesystem", filesystem: "tmpfs", want: ErrMetadata},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := checkNetBSDACL(42, tc.filesystem, func(fd, name int) (int, error) {
				if tc.filesystem != "ffs" || fd != 42 {
					t.Fatal("queried an unqualified filesystem or the wrong descriptor")
				}
				switch name {
				case 14:
					return tc.posix, tc.queryErr
				case 17:
					return tc.nfs4, tc.queryErr
				default:
					t.Fatalf("unexpected NetBSD selector %d", name)
					return 0, nil
				}
			})
			if !errors.Is(err, tc.want) || tc.queryErr != nil && !errors.Is(err, tc.queryErr) {
				t.Fatalf("decision = %v, want %v (system error %v)", err, tc.want, tc.queryErr)
			}
		})
	}
}
