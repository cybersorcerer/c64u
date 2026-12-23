package api

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// captureOutput returns what fn writes to stdout and stderr.
func captureOutput(t *testing.T, fn func()) (stdout, stderr string) {
	t.Helper()
	oldOut, oldErr := os.Stdout, os.Stderr
	defer func() { os.Stdout, os.Stderr = oldOut, oldErr }()

	outR, outW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	errR, errW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout, os.Stderr = outW, errW
	fn()
	outW.Close()
	errW.Close()

	out, err := io.ReadAll(outR)
	if err != nil {
		t.Fatal(err)
	}
	errOut, err := io.ReadAll(errR)
	if err != nil {
		t.Fatal(err)
	}
	return string(out), string(errOut)
}

// stdout carries the result, which has to stay parsable with --json --verbose.
func TestVerboseLogsToStderr(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"errors":[]}`))
	}))
	defer srv.Close()
	c := newTestClient(srv.URL)
	c.Verbose = true

	requests := map[string]struct {
		send func() (*Response, error)
		want []string
	}{
		"Get":  {func() (*Response, error) { return c.Get("/x", nil) }, []string{"→ GET ", "← 200"}},
		"Put":  {func() (*Response, error) { return c.Put("/x", nil) }, []string{"→ PUT ", "← 200"}},
		"Post": {func() (*Response, error) { return c.Post("/x", strings.NewReader("a"), nil) }, []string{"→ POST ", "← 200"}},
		"PostJSON": {func() (*Response, error) { return c.PostJSON("/x", map[string]int{"a": 1}) },
			[]string{"→ POST ", `Body: {"a":1}`, "← 200"}},
	}
	for name, r := range requests {
		t.Run(name, func(t *testing.T) {
			stdout, stderr := captureOutput(t, func() {
				if _, err := r.send(); err != nil {
					t.Error(err)
				}
			})
			if stdout != "" {
				t.Errorf("stdout = %q, want nothing", stdout)
			}
			for _, want := range r.want {
				if !strings.Contains(stderr, want) {
					t.Errorf("stderr = %q, want it to contain %q", stderr, want)
				}
			}
		})
	}
}
