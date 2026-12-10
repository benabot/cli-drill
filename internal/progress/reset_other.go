//go:build !unix

package progress

// Reset fails closed on platforms without the Unix descriptor-relative checks.
func Reset(_ string) error {
	return ErrResetUnavailable
}
