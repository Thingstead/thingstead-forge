//go:build darwin || linux

package cli

import (
	"errors"
	"io"
	"os"

	"golang.org/x/sys/unix"
)

// Treat an indeterminate descriptor as interactive. Never read a reply.
func initTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	_, err := unix.IoctlGetTermios(int(f.Fd()), termiosGet)
	return !errors.Is(err, unix.ENOTTY)
}

// Resolve relative bindings without probing an ambient PWD path.
func initDirectory() (string, error) { return unix.Getwd() }
