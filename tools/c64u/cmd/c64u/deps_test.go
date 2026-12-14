package main

import (
	"os/exec"
	"strings"
	"testing"
)

// Ebitengine's package init loads AppKit, Metal and GameController, and every
// process that does so registers with the macOS WindowServer. c64u is started
// thousands of times by scripts that poll the device; that was enough to take
// the WindowServer down, and the user's session with it. The video window
// therefore lives in c64u-video, and c64u must not link Ebitengine at all.
func TestCLIDoesNotLinkEbitengine(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", ".").CombinedOutput()
	if err != nil {
		t.Fatalf("go list -deps: %v\n%s", err, out)
	}
	for _, dep := range strings.Fields(string(out)) {
		if strings.HasPrefix(dep, "github.com/hajimehoshi/ebiten") {
			t.Fatalf("c64u links %s; the video window belongs in c64u-video", dep)
		}
	}
}
