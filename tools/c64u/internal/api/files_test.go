package api

import (
	"slices"
	"testing"
)

// Paths on the device use slashes whatever the local system does. On Windows
// path/filepath would answer with backslashes, so this guards the choice of
// package there.
func TestRemoteParents(t *testing.T) {
	tests := map[string][]string{
		"/USB0/games/new/a.prg": {"/USB0", "/USB0/games", "/USB0/games/new"},
		"/USB0//games/a.prg":    {"/USB0", "/USB0/games"},
		"USB0/a.prg":            {"/USB0"},
		"/USB0/games/":          {"/USB0", "/USB0/games"},
		"/a.prg":                nil,
		"a.prg":                 nil,
	}
	for remotePath, want := range tests {
		if got := remoteParents(remotePath); !slices.Equal(got, want) {
			t.Errorf("remoteParents(%q) = %q, want %q", remotePath, got, want)
		}
	}
}
