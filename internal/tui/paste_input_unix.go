//go:build unix

package tui

import (
	"bufio"
	"errors"
	"io"
	"sync"
	"time"

	"github.com/charmbracelet/x/term"
	"golang.org/x/sys/unix"
)

func prepareInput(in io.Reader) (io.Reader, func() error, error) {
	file, ok := in.(term.File)
	if !ok || !term.IsTerminal(file.Fd()) {
		return in, nil, nil
	}
	fd := file.Fd()
	state, err := term.MakeRaw(fd)
	if err != nil {
		return nil, nil, err
	}
	reader := &guardedTerminal{stop: make(chan struct{})}
	reader.paste.src = bufio.NewReaderSize(terminalReadFunc(func(dst []byte) (int, error) {
		return reader.readTerminal(int(fd), dst)
	}), 128)
	return reader, func() error {
		close(reader.stop)
		// The adapter deliberately exposes no fd to Bubble Tea. Cancel
		// and join its outstanding Read before restoring the terminal
		// or passing the same descriptor to shortcut capture.
		reader.mu.Lock()
		defer reader.mu.Unlock()
		return term.Restore(fd, state)
	}, nil
}

type terminalReadFunc func([]byte) (int, error)

func (f terminalReadFunc) Read(dst []byte) (int, error) { return f(dst) }

type guardedTerminal struct {
	mu    sync.Mutex
	stop  chan struct{}
	paste pasteInput
}

func (r *guardedTerminal) Read(dst []byte) (int, error) {
	if len(dst) == 0 {
		return 0, nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	select {
	case <-r.stop:
		return 0, io.EOF
	default:
		return r.paste.read(dst)
	}
}

func (r *guardedTerminal) readTerminal(fd int, dst []byte) (int, error) {
	fds := [1]unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
	for {
		select {
		case <-r.stop:
			return 0, io.EOF
		default:
		}
		wait := 50 * time.Millisecond
		if deadline := r.paste.deadline; !deadline.IsZero() {
			if remaining := time.Until(deadline); remaining > 0 {
				wait = min(wait, remaining)
			} else {
				return 0, errInputDeadline
			}
		}
		ready, err := unix.Poll(fds[:], int((wait+time.Millisecond-1)/time.Millisecond))
		if errors.Is(err, unix.EINTR) || err == nil && ready == 0 {
			continue
		}
		if err != nil {
			return 0, err
		}
		select {
		case <-r.stop:
			return 0, io.EOF
		default:
		}
		n, err := unix.Read(fd, dst)
		if errors.Is(err, unix.EINTR) || errors.Is(err, unix.EAGAIN) {
			continue
		}
		if n == 0 && err == nil {
			return 0, io.EOF
		}
		return n, err
	}
}
