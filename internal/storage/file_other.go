//go:build !darwin && !linux && !freebsd && !openbsd && !netbsd && !dragonfly

package storage

type Snapshot struct{}

func (Snapshot) Exists() bool                                     { return false }
func Read(string, int64) ([]byte, Snapshot, error)                { return nil, Snapshot{}, ErrUnavailable }
func (Snapshot) Replace([]byte, uint32, string) (Snapshot, error) { return Snapshot{}, ErrUnavailable }
func ReadForUpdate(string, int64) ([]byte, Snapshot, error) {
	return nil, Snapshot{}, ErrUnavailable
}
func Remove(string, int64, string, func([]byte) error) error { return ErrUnavailable }
func CheckDistinct(string, string) error                     { return ErrUnavailable }
