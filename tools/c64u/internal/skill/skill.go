// Package skill installs the agent skills that c64u carries. An agent gets a
// stub that sends it to "c64u skill show", so what it reads always matches the
// installed c64u; a full copy would go stale with every update.
package skill

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/cybersorcerer/c64.nvim/skills"
)

const (
	entry = "SKILL.md"
	// marker tells a stub from everything else. Never change it: stubs written
	// by older versions carry it.
	marker = `<!-- Installed by "c64u skill setup". Remove it with "c64u skill remove". -->`
)

// State says what lies under a skill's name in an agent's skill directory.
type State string

const (
	Missing  State = "missing"
	Current  State = "current"  // our stub, up to date
	Outdated State = "outdated" // our stub, written by another version
	Copy     State = "copy"     // the full skill, from a release archive
	Link     State = "link"     // a symlink, usually to a clone
	Foreign  State = "foreign"  // not ours
)

// Root is a directory that agents read skills from.
type Root struct {
	Agents string
	Dir    string
}

// Found is one skill in one root. State is what was there before the call;
// Written reports whether the call changed it.
type Found struct {
	State   State
	Target  string // where a link points
	Written bool
}

// Roots returns the user-level skill directories below home. Claude Code has
// one of its own and only counts when it is in use; the other is shared by
// Codex CLI, opencode and pi.
func Roots(home string) []Root {
	var roots []Root
	if info, err := os.Stat(filepath.Join(home, ".claude")); err == nil && info.IsDir() {
		roots = append(roots, Root{"Claude Code", filepath.Join(home, ".claude", "skills")})
	}
	return append(roots, Root{"Codex CLI, opencode, pi", filepath.Join(home, ".agents", "skills")})
}

// Names lists the skills in the binary.
func Names() []string {
	var names []string
	dirs, _ := fs.ReadDir(skills.FS, ".")
	for _, d := range dirs {
		names = append(names, d.Name())
	}
	return names
}

// Files lists the files of a skill, relative to its directory.
func Files(name string) []string {
	var files []string
	_ = fs.WalkDir(skills.FS, name, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			files = append(files, strings.TrimPrefix(p, name+"/"))
		}
		return nil
	})
	return files
}

// Show returns one file of a skill, SKILL.md when file is empty.
func Show(name, file string) ([]byte, error) {
	files := Files(name)
	if len(files) == 0 {
		return nil, fmt.Errorf("no skill %q; there are: %s", name, strings.Join(Names(), ", "))
	}
	if file == "" {
		file = entry
	}
	for _, f := range files {
		if f == file {
			return skills.FS.ReadFile(path.Join(name, file))
		}
	}
	return nil, fmt.Errorf("no file %q in skill %s; there are: %s", file, name, strings.Join(files, ", "))
}

// split returns the frontmatter of a SKILL.md, delimiters included, and the rest.
func split(b []byte) (head, body []byte) {
	const end = "\n---\n"
	b = bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))
	i := bytes.Index(b, []byte(end))
	if !bytes.HasPrefix(b, []byte("---\n")) || i < 0 {
		return nil, b
	}
	return b[:i+len(end)], b[i+len(end):]
}

// heading returns the first level-one heading of a SKILL.md.
func heading(b []byte) string {
	_, body := split(b)
	for _, line := range strings.Split(string(body), "\n") {
		if strings.HasPrefix(line, "# ") {
			return strings.TrimSpace(line)
		}
	}
	return ""
}

func stub(name string) []byte {
	full, _ := Show(name, "")
	head, _ := split(full)
	return fmt.Appendf(nil, `%s%s

Run `+"`c64u skill show %s`"+` and follow the guide it prints. The guide comes from the installed
c64u, so it describes the commands that version has.

The files the guide names, such as `+"`references/NAME.md`"+`, are not on disk here. Read the one you
need with `+"`c64u skill show %s references/NAME.md`"+`.

If c64u does not know `+"`skill`"+`, it is older than v1.3.0 and needs an update; until then use
`+"`c64u --help`"+`. If it is not installed at all, tell the user:
https://github.com/cybersorcerer/c64u#installation
`, head, marker, name, name)
}

// Inspect reports what is installed under name in root.
func Inspect(root, name string) (Found, error) {
	dir := filepath.Join(root, name)
	info, err := os.Lstat(dir)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return Found{State: Missing}, nil
	case err != nil:
		return Found{}, err
	case info.Mode()&fs.ModeSymlink != 0:
		target, err := os.Readlink(dir)
		return Found{State: Link, Target: target}, err
	case !info.IsDir():
		return Found{State: Foreign}, nil
	}

	have, err := os.ReadFile(filepath.Join(dir, entry))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return Found{State: Foreign}, nil
	case err != nil:
		return Found{}, err
	case bytes.Equal(have, stub(name)):
		return Found{State: Current}, nil
	case bytes.Contains(have, []byte(marker)):
		return Found{State: Outdated}, nil
	}
	full, err := Show(name, "")
	if err != nil {
		return Found{}, err
	}
	if heading(have) == heading(full) {
		return Found{State: Copy}, nil
	}
	return Found{State: Foreign}, nil
}

// Setup writes the stub. A copy or a link is only replaced on request, because
// a copy may have been edited; a foreign skill is never touched.
func Setup(root, name string, replace bool) (Found, error) {
	found, err := Inspect(root, name)
	if err != nil {
		return found, err
	}
	dir := filepath.Join(root, name)
	switch found.State {
	case Current, Foreign:
		return found, nil
	case Copy, Link:
		if !replace {
			return found, nil
		}
		if found.State == Link {
			err = os.Remove(dir) // the link itself, never what it points to
		} else {
			err = os.RemoveAll(dir)
		}
		if err != nil {
			return found, err
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return found, err
	}
	if err := os.WriteFile(filepath.Join(dir, entry), stub(name), 0o644); err != nil {
		return found, err
	}
	found.Written = true
	return found, nil
}

// Remove deletes the stub and, when nothing else is in it, its directory.
func Remove(root, name string) (Found, error) {
	found, err := Inspect(root, name)
	if err != nil || (found.State != Current && found.State != Outdated) {
		return found, err
	}
	dir := filepath.Join(root, name)
	if err := os.Remove(filepath.Join(dir, entry)); err != nil {
		return found, err
	}
	found.Written = true
	left, err := os.ReadDir(dir)
	if err == nil && len(left) == 0 {
		err = os.Remove(dir)
	}
	return found, err
}
