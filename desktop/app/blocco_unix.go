//go:build !windows

package app

import (
	"os"
	"syscall"
)

func bloccaFile(f *os.File) error { return syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) }
