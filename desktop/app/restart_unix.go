//go:build !windows

package app

import (
	"os"
	"os/exec"
	"syscall"
)

// restartHere: the browser version replaces itself in the same process (it stays in the same Terminal
// window); the app with the window opens the new copy.
func restartHere(exe string, cmd *exec.Cmd) error {
	if Mode == "browser" {
		return syscall.Exec(exe, append([]string{exe}, cmd.Args[1:]...), os.Environ())
	}
	return cmd.Start()
}
