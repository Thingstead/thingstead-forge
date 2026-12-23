package workspace

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// Darwin <sys/fcntl.h> O_NOFOLLOW_ANY rejects links at any depth.
const onboardingFlags = readFlags | unix.O_DIRECTORY | unix.O_NOFOLLOW_ANY

func onboardingChild(parent *os.File, name string) (*os.File, error) {
	if parent == nil {
		return os.OpenFile("/", onboardingFlags, 0)
	}
	return onboardingLookup(parent, name, unix.Openat)
}

// Resolve a single component relative to the pinned parent even when its
// name changes temporarily. A persistent change invalidates missing probes too.
func onboardingLookup(parent *os.File, name string, openat func(int, string, int, uint32) (int, error)) (*os.File, error) {
	if !onboardingParentCurrent(parent) {
		return nil, errUnsafe
	}
	conn, err := parent.SyscallConn()
	if err != nil {
		return nil, errUnsafe
	}
	var fd int
	var openErr error
	if err := conn.Control(func(dir uintptr) {
		fd, openErr = openat(int(dir), name, onboardingFlags|unix.O_CLOEXEC, 0)
	}); err != nil {
		return nil, errUnsafe
	}
	if !onboardingParentCurrent(parent) {
		if openErr == nil {
			unix.Close(fd)
		}
		return nil, errUnsafe
	}
	if openErr != nil {
		return nil, openErr
	}
	return os.NewFile(uintptr(fd), filepath.Join(parent.Name(), name)), nil
}

func onboardingParentCurrent(parent *os.File) bool {
	current, err := os.OpenFile(parent.Name(), onboardingFlags, 0)
	if err != nil {
		return false
	}
	defer current.Close()
	info, err := current.Stat()
	if err != nil {
		return false
	}
	pinned, err := parent.Stat()
	return err == nil && os.SameFile(info, pinned)
}
