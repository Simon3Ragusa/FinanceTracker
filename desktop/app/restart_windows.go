package app

import "os/exec"

// restartHere opens the new copy (the browser version inherits the same black window).
func restartHere(_ string, cmd *exec.Cmd) error { return cmd.Start() }
