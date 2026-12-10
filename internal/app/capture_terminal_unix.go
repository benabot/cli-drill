//go:build unix

package app

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/benabot/cli-drill/internal/i18n"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/term"
	"golang.org/x/sys/unix"
)

const rawCaptureSupported = true

func readRawKey(file *os.File, out io.Writer) (_ string, result error) {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT, syscall.SIGTSTP)
	defer func() {
		signal.Stop(signals)
		select {
		case sig := <-signals:
			// A signal can arrive after the read, while raw mode is restored.
			result = errors.Join(result, captureSignalError{sig})
		default:
		}
	}()

	if writerIsTerminal(out) && os.Getenv("TERM") != "dumb" {
		defer func() {
			if _, err := io.WriteString(out, ansi.ResetBracketedPasteMode); err != nil {
				result = errors.Join(result, terminalOperationError{kind: i18n.RestoreTerminalFailed, cause: err})
			}
		}()
		if _, err := io.WriteString(out, ansi.SetBracketedPasteMode); err != nil {
			return "", terminalOperationError{kind: i18n.RawCaptureFailed, cause: err}
		}
	}

	fd := file.Fd()
	state, err := term.MakeRaw(fd)
	if err != nil {
		return "", terminalOperationError{kind: i18n.RawCaptureFailed, cause: err}
	}
	defer func() {
		if err := term.Restore(fd, state); err != nil {
			result = errors.Join(result, terminalOperationError{kind: i18n.RestoreTerminalFailed, cause: err})
		}
	}()

	fds := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
	return readCaptureKey(func(wait time.Duration) (byte, error) {
		deadline := time.Now().Add(wait)
		for {
			select {
			case sig := <-signals:
				return 0, captureSignalError{sig}
			default:
			}
			// Bound signal latency without a background reader that could
			// consume input after switching back to canonical mode.
			const signalInterval = 50 * time.Millisecond
			pollFor := signalInterval
			if wait > 0 {
				remaining := time.Until(deadline)
				if remaining <= 0 {
					return 0, errCaptureTimeout
				}
				pollFor = min(pollFor, remaining)
			}
			ready, err := unix.Poll(fds, int((pollFor+time.Millisecond-1)/time.Millisecond))
			if errors.Is(err, unix.EINTR) {
				continue
			}
			if err != nil {
				return 0, err
			}
			if ready == 0 {
				continue
			}
			select {
			case sig := <-signals:
				return 0, captureSignalError{sig}
			default:
			}
			var b [1]byte
			_, err = io.ReadFull(file, b[:])
			return b[0], err
		}
	})
}

type captureSignalError struct{ signal os.Signal }

func (e captureSignalError) Error() string {
	return fmt.Sprintf("capture clavier interrompue (%s)", e.signal)
}

func (e captureSignalError) ExitCode() int {
	// Unix shells expose a signal termination as 128 plus its number.
	return 128 + int(e.signal.(syscall.Signal))
}

func (e captureSignalError) SignalName() string { return e.signal.String() }

// Canonical input stays blocking during normal typing. Once a marked
// paste is visible, poll the real file before waiting for its next line.
func waitForPasteLine(in io.Reader, deadline time.Time) error {
	file, ok := in.(*os.File)
	if !ok {
		return nil
	}
	fds := [1]unix.PollFd{{Fd: int32(file.Fd()), Events: unix.POLLIN}}
	for {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return errCaptureTimeout
		}
		ready, err := unix.Poll(fds[:], int((remaining+time.Millisecond-1)/time.Millisecond))
		if errors.Is(err, unix.EINTR) || err == nil && ready == 0 {
			continue
		}
		return err
	}
}
