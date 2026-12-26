//go:build !darwin && !linux

package cli

import (
	"io"
	"os"
)

func initDirectory() (string, error) { return os.Getwd() }

// Unsupported platforms refuse workspace binding.
func initTerminal(io.Writer) bool { return false }
