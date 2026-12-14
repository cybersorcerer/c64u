// Package videoexec starts c64u-video, the program that holds the video window.
//
// The window is built on Ebitengine, whose package init loads AppKit, Metal and
// GameController - and on macOS every process that does so registers with the
// WindowServer. c64u is started thousands of times by scripts that poll the
// device, and that many registrations took the WindowServer down, and the
// user's session with it. So c64u does not link Ebitengine; it starts
// c64u-video when a window is wanted, and this package knows how.
package videoexec

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"

	"github.com/cybersorcerer/c64.nvim/tools/c64u/internal/api"
)

// Name is the video program's file name.
var Name = func() string {
	if runtime.GOOS == "windows" {
		return "c64u-video.exe"
	}
	return "c64u-video"
}()

// PasswordEnv carries the device password to c64u-video. An argument would be
// visible in the process list.
const PasswordEnv = "C64U_PASSWORD"

// Command returns c64u-video, ready to run against the device client talks to,
// receiving the stream on localIP.
func Command(client *api.Client, localIP string, noColor bool) (*exec.Cmd, error) {
	self, err := os.Executable()
	if err != nil {
		self = os.Args[0]
	}
	return command(self, exec.LookPath, client, localIP, noColor)
}

func command(self string, lookPath func(string) (string, error), client *api.Client,
	localIP string, noColor bool) (*exec.Cmd, error) {
	path, err := find(self, lookPath)
	if err != nil {
		return nil, err
	}
	args := []string{"--url", client.BaseURL, "--ip", localIP}
	if client.Verbose {
		args = append(args, "--verbose")
	}
	if noColor {
		args = append(args, "--no-color")
	}
	cmd := exec.Command(path, args...)
	cmd.Env = append(os.Environ(), PasswordEnv+"="+client.Password)
	return cmd, nil
}

// find looks for c64u-video beside c64u first, so a build runs its own video
// program and not an installed one of another version, and on PATH after that.
func find(self string, lookPath func(string) (string, error)) (string, error) {
	dir := filepath.Dir(self)
	if real, err := filepath.EvalSymlinks(self); err == nil {
		dir = filepath.Dir(real)
	}
	beside := filepath.Join(dir, Name)
	if info, err := os.Stat(beside); err == nil && !info.IsDir() {
		return beside, nil
	}
	if path, err := lookPath(Name); err == nil {
		return path, nil
	}
	return "", fmt.Errorf("%s is not in %s or on PATH; it is built and installed with c64u",
		Name, strconv.Quote(dir))
}
