//go:build !unix

package app

import (
	"io"
	"os"
	"time"
)

const rawCaptureSupported = false

func readRawKey(_ *os.File, _ io.Writer) (string, error) {
	return "", errCaptureUnavailable
}

func waitForPasteLine(_ io.Reader, _ time.Time) error { return nil }
