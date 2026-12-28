package skill

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const name = "c64u-cli"

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func setup(t *testing.T, root string, replace bool, before, after State) {
	t.Helper()
	got, err := Setup(root, name, replace)
	if err != nil {
		t.Fatal(err)
	}
	if got.State != before {
		t.Errorf("Setup found %q, want %q", got.State, before)
	}
	now, err := Inspect(root, name)
	if err != nil {
		t.Fatal(err)
	}
	if now.State != after {
		t.Errorf("after Setup: %q, want %q", now.State, after)
	}
	if want := before != after; got.Written != want {
		t.Errorf("Written = %v, want %v", got.Written, want)
	}
}

func TestNames(t *testing.T) {
	if got := strings.Join(Names(), " "); got != "c64-knowledge c64u-cli" {
		t.Errorf("Names() = %q", got)
	}
}

func TestShow(t *testing.T) {
	for file, want := range map[string]string{
		"":                     "# c64u CLI",
		"SKILL.md":             "# c64u CLI",
		"references/limits.md": "# Limits and Surprising Behaviour",
	} {
		b, err := Show(name, file)
		if err != nil || !strings.Contains(string(b), want) {
			t.Errorf("Show(%q) = %d bytes, %v; want %q in it", file, len(b), err, want)
		}
	}
	if _, err := Show("nope", ""); err == nil || !strings.Contains(err.Error(), "c64-knowledge, c64u-cli") {
		t.Errorf("unknown skill: %v, want the known ones listed", err)
	}
	for _, file := range []string{"references/nope.md", "../c64-knowledge/SKILL.md", "references"} {
		if _, err := Show(name, file); err == nil || !strings.Contains(err.Error(), "references/limits.md") {
			t.Errorf("Show(%q): %v, want the files listed", file, err)
		}
	}
}

// Every file a SKILL.md or reference sends the agent to has to be in the binary.
func TestNamedFilesAreEmbedded(t *testing.T) {
	for _, n := range Names() {
		for _, f := range Files(n) {
			b, err := Show(n, f)
			if err != nil {
				t.Fatal(err)
			}
			for _, word := range strings.FieldsFunc(string(b), func(r rune) bool { return strings.ContainsRune("` \n()|,", r) }) {
				if (strings.HasPrefix(word, "references/") || strings.HasPrefix(word, "examples/")) && filepath.Ext(word) != "" && !strings.Contains(word, "*") {
					if _, err := Show(n, word); err != nil {
						t.Errorf("%s/%s names %s: not embedded", n, f, word)
					}
				}
			}
		}
	}
}

func TestStub(t *testing.T) {
	for _, n := range Names() {
		s := string(stub(n))
		full, _ := Show(n, "")
		head := string(full[:strings.Index(string(full), "\n---\n")+5])
		if !strings.HasPrefix(s, head) {
			t.Errorf("%s: the stub does not start with the skill's frontmatter", n)
		}
		if !strings.Contains(s, "c64u skill show "+n) {
			t.Errorf("%s: the stub does not name the command", n)
		}
	}
}

func TestSetupFresh(t *testing.T) {
	root := filepath.Join(t.TempDir(), "new", "skills")
	setup(t, root, false, Missing, Current)
	setup(t, root, false, Current, Current)
}

func TestSetupRewritesOldStub(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, name, "SKILL.md"), "---\nname: c64u-cli\n---\n"+marker+"\nold\n")
	setup(t, root, false, Outdated, Current)
}

func TestSetupKeepsCopyUnlessReplaced(t *testing.T) {
	root := t.TempDir()
	full, _ := Show(name, "")
	write(t, filepath.Join(root, name, "SKILL.md"), string(full))
	write(t, filepath.Join(root, name, "references", "limits.md"), "x")

	setup(t, root, false, Copy, Copy)
	setup(t, root, true, Copy, Current)
	if _, err := os.Stat(filepath.Join(root, name, "references")); !os.IsNotExist(err) {
		t.Errorf("the old references are still there: %v", err)
	}
}

func TestSetupNeverTouchesALinkTarget(t *testing.T) {
	root, clone := t.TempDir(), t.TempDir()
	full, _ := Show(name, "")
	write(t, filepath.Join(clone, "SKILL.md"), string(full))
	if err := os.Symlink(clone, filepath.Join(root, name)); err != nil {
		t.Skip(err)
	}

	setup(t, root, false, Link, Link)
	setup(t, root, true, Link, Current)
	if read(t, filepath.Join(clone, "SKILL.md")) != string(full) {
		t.Error("the link's target was changed")
	}
}

func TestSetupLeavesForeignSkill(t *testing.T) {
	for _, content := range []string{"---\nname: c64u-cli\n---\n# Something else\n", ""} {
		root := t.TempDir()
		file := filepath.Join(root, name, "SKILL.md")
		write(t, file, content)
		setup(t, root, true, Foreign, Foreign)
		if read(t, file) != content {
			t.Error("a foreign skill was changed")
		}
	}
}

func TestRemoveTakesOnlyStubs(t *testing.T) {
	root := t.TempDir()
	setup(t, root, false, Missing, Current)
	if got, err := Remove(root, name); err != nil || !got.Written {
		t.Fatalf("Remove = %+v, %v", got, err)
	}
	if _, err := os.Lstat(filepath.Join(root, name)); !os.IsNotExist(err) {
		t.Errorf("still there: %v", err)
	}

	full, _ := Show(name, "")
	write(t, filepath.Join(root, name, "SKILL.md"), string(full))
	if got, err := Remove(root, name); err != nil || got.Written || got.State != Copy {
		t.Errorf("Remove on a copy = %+v, %v", got, err)
	}
}

// A file the user put beside the stub is not ours to delete.
func TestRemoveKeepsOtherFiles(t *testing.T) {
	root := t.TempDir()
	setup(t, root, false, Missing, Current)
	note := filepath.Join(root, name, "note.txt")
	write(t, note, "mine")
	if _, err := Remove(root, name); err != nil {
		t.Fatal(err)
	}
	if read(t, note) != "mine" {
		t.Error("note.txt is gone")
	}
}

func TestRoots(t *testing.T) {
	home := t.TempDir()
	agents := filepath.Join(home, ".agents", "skills")
	if got := Roots(home); len(got) != 1 || got[0].Dir != agents {
		t.Errorf("without ~/.claude: %+v", got)
	}
	if err := os.Mkdir(filepath.Join(home, ".claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := Roots(home); len(got) != 2 || got[0].Dir != filepath.Join(home, ".claude", "skills") {
		t.Errorf("with ~/.claude: %+v", got)
	}
}
