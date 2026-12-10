//go:build !unix

package app

import (
	"io"
	"os"
)

const rawCaptureSupported = false

func readRawKey(_ *os.File, _ io.Writer) (string, error) {
	return "", errCaptureUnavailable
}
