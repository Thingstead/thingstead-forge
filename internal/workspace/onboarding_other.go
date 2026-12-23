//go:build !darwin && !linux

package workspace

import "os"

func onboardingChild(*os.File, string) (*os.File, error) { return nil, errUnsafe }
