//go:build !darwin && !linux

package workspace

import "os"

const supported = false
const readFlags = 0

func singleLink(os.FileInfo) bool { return false }
