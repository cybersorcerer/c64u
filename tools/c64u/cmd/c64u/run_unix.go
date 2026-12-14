//go:build !windows

package main

import (
	"os/exec"
	"syscall"
)

// runInPlace turns this process into cmd, so cmd gets the terminal's Ctrl+C and
// any signal sent to this process, and its exit status is this command's.
func runInPlace(cmd *exec.Cmd) error {
	return syscall.Exec(cmd.Path, cmd.Args, cmd.Env)
}
