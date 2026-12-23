package workspace

import (
	"os"
	"path/filepath"
	"syscall"
)

func onboardingChild(parent *os.File, name string) (*os.File, error) {
	const flags = readFlags | syscall.O_DIRECTORY | syscall.O_NOFOLLOW
	if parent == nil {
		return os.OpenFile("/", flags, 0)
	}
	fd, err := syscall.Openat(int(parent.Fd()), name, flags|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(fd), filepath.Join(parent.Name(), name)), nil
}
