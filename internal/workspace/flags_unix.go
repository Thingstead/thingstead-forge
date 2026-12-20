//go:build darwin || linux

package workspace

import "syscall"

const supported = true
const readFlags = syscall.O_RDONLY | syscall.O_NONBLOCK | syscall.O_NOCTTY
