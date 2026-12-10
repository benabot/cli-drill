//go:build !unix

package tui

import "io"

func prepareInput(in io.Reader) (io.Reader, func() error, error) {
	return in, nil, nil
}
