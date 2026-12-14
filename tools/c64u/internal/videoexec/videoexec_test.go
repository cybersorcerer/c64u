package videoexec

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/cybersorcerer/c64.nvim/tools/c64u/internal/api"
)

func touch(t *testing.T, path string) {
	t.Helper()
	if err := os.WriteFile(path, nil, 0o755); err != nil {
		t.Fatal(err)
	}
}

// tempDir is a fresh directory by its real path: on macOS the temporary
// directory sits behind a symlink, which find resolves.
func tempDir(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func noPath(string) (string, error) { return "", errors.New("not on PATH") }

func TestFindPrefersTheBinaryBesideC64u(t *testing.T) {
	dir := tempDir(t)
	touch(t, filepath.Join(dir, "c64u"))
	touch(t, filepath.Join(dir, Name))
	onPath := func(string) (string, error) { return "/elsewhere/" + Name, nil }

	got, err := find(filepath.Join(dir, "c64u"), onPath)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(dir, Name); got != want {
		t.Errorf("find = %q, want %q", got, want)
	}
}

func TestFindFallsBackToPath(t *testing.T) {
	dir := tempDir(t)
	touch(t, filepath.Join(dir, "c64u"))
	onPath := func(name string) (string, error) { return "/elsewhere/" + name, nil }

	got, err := find(filepath.Join(dir, "c64u"), onPath)
	if err != nil {
		t.Fatal(err)
	}
	if want := "/elsewhere/" + Name; got != want {
		t.Errorf("find = %q, want %q", got, want)
	}
}

func TestFindSaysWhereItLooked(t *testing.T) {
	dir := tempDir(t)
	touch(t, filepath.Join(dir, "c64u"))

	_, err := find(filepath.Join(dir, "c64u"), noPath)
	if err == nil {
		t.Fatal("find succeeded without a c64u-video anywhere")
	}
	if !strings.Contains(err.Error(), dir) || !strings.Contains(err.Error(), "PATH") {
		t.Errorf("error %q does not say where it looked", err)
	}
}

func TestCommandPassesTheDeviceAndKeepsThePasswordOffTheCommandLine(t *testing.T) {
	dir := tempDir(t)
	touch(t, filepath.Join(dir, "c64u"))
	touch(t, filepath.Join(dir, Name))
	client := api.NewClient("192.168.1.64", 8080, true)
	client.Password = "secret"

	cmd, err := command(filepath.Join(dir, "c64u"), noPath, client, "192.168.1.10", true)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{filepath.Join(dir, Name),
		"--url", "http://192.168.1.64:8080", "--ip", "192.168.1.10", "--verbose", "--no-color"}
	if !slices.Equal(cmd.Args, want) {
		t.Errorf("args = %q, want %q", cmd.Args, want)
	}
	if !slices.Contains(cmd.Env, PasswordEnv+"=secret") {
		t.Errorf("%s not in the child's environment", PasswordEnv)
	}
	for _, a := range cmd.Args {
		if strings.Contains(a, "secret") {
			t.Errorf("password on the command line: %q", cmd.Args)
		}
	}
}
