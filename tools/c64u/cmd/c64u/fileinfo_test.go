package main

import (
	"strings"
	"testing"

	"github.com/cybersorcerer/c64.nvim/tools/c64u/internal/output"
)

// The firmware answers with one object, not a list, also for a wildcard.
func TestPrintFileInfo(t *testing.T) {
	saved := formatter
	t.Cleanup(func() { formatter = saved })
	formatter = output.NewFormatter(false)
	formatter.SetNoColor(true)

	out := stdout(t, func() {
		printFileInfo("/Flash/roms/*.bin", map[string]interface{}{
			"files": map[string]interface{}{
				"extension": "BIN", "filename": "snds1541.bin",
				"path": "/Flash/roms/*.bin", "size": float64(49152),
			},
		})
	})
	for _, want := range []string{"/Flash/roms/*.bin", "snds1541.bin", "49152 bytes", "BIN"} {
		if !strings.Contains(out, want) {
			t.Errorf("%q missing in:\n%s", want, out)
		}
	}

	if out := stdout(t, func() { printFileInfo("/x", nil) }); !strings.Contains(out, "No file information available") {
		t.Errorf("without data: %q", out)
	}
}
