//go:build windows

package main

import (
	"errors"
	"os"
	"os/exec"
)

// runInPlace runs cmd on this console and exits with its status: Windows cannot
// replace a process, but Ctrl+C reaches every process on the console anyway.
func runInPlace(cmd *exec.Cmd) error {
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	err := cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		os.Exit(exit.ExitCode())
	}
	return err
}
