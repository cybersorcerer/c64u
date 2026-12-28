package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/cybersorcerer/c64.nvim/tools/c64u/internal/skill"
	"github.com/spf13/cobra"
)

var skillReplace bool

var skillCmd = &cobra.Command{
	Use:   "skill",
	Short: "Set up AI coding agents to use c64u",
	Long: `Set up AI coding agents such as Claude Code, Codex CLI, opencode and pi to use c64u.

c64u carries two skills: c64u-cli on driving the device with this tool, and
c64-knowledge on the C64 itself. "setup" gives each agent a short pointer to
them; the content comes from "c64u skill show", so it always matches the
installed c64u and an update of c64u updates the skills.

An agent may run every c64u command. How to restrict that is explained in
"c64u skill show c64u-cli references/restrictions.md".

None of these commands needs a device.`,
	Annotations: map[string]string{noDeviceAnnotation: ""},
}

var skillSetupCmd = &cobra.Command{
	Use:   "setup",
	Args:  cobra.NoArgs,
	Short: "Install the skills for your user account",
	Long: `Install the skills for your user account:

  ~/.claude/skills   Claude Code, when ~/.claude exists
  ~/.agents/skills   Codex CLI, opencode, pi

Safe to run again. A full copy of a skill, from a release archive, and a symlink
to a clone are left alone; --replace puts the pointer in their place. That
deletes the copy, including any changes made to it, but never what a symlink
points to. A different skill that happens to have the same name is never
touched.

Examples:
  c64u skill setup
  c64u skill setup --replace`,
	Run: func(cmd *cobra.Command, args []string) {
		rows := eachSkill(func(root, name string) (skill.Found, error) {
			return skill.Setup(root, name, skillReplace)
		})
		printSkills("Skills set up", rows, func(f skill.Found) string {
			switch {
			case f.Written && f.State == skill.Missing:
				return "installed"
			case f.Written && f.State == skill.Outdated:
				return "updated"
			case f.Written:
				return "replaced the " + describeSkill(f)
			case f.State == skill.Current:
				return "already installed"
			}
			return "left alone: " + describeSkill(f)
		})

		var kept, foreign bool
		for _, r := range rows {
			kept = kept || !r.Written && (r.State == skill.Copy || r.State == skill.Link)
			foreign = foreign || r.State == skill.Foreign
		}
		_, missing := exec.LookPath("c64u")
		if !jsonOut && (missing != nil || kept) {
			fmt.Println()
		}
		if missing != nil && !jsonOut { // a warning would be a second JSON document
			formatter.Warning("c64u is not on PATH, so an agent cannot read the skills yet")
		}
		if kept {
			formatter.Info("To replace copies and symlinks: c64u skill setup --replace")
		}
		if foreign {
			os.Exit(1)
		}
	},
}

var skillStatusCmd = &cobra.Command{
	Use:   "status",
	Args:  cobra.NoArgs,
	Short: "Show which skills are installed",
	Long:  `Show which skills are installed for your user account. Changes nothing.`,
	Run: func(cmd *cobra.Command, args []string) {
		printSkills("Installed skills", eachSkill(skill.Inspect), describeSkill)
	},
}

var skillRemoveCmd = &cobra.Command{
	Use:   "remove",
	Args:  cobra.NoArgs,
	Short: "Remove what setup installed",
	Long: `Remove what "c64u skill setup" installed. Copies from a release archive, symlinks
and other skills stay.`,
	Run: func(cmd *cobra.Command, args []string) {
		printSkills("Skills removed", eachSkill(skill.Remove), func(f skill.Found) string {
			switch {
			case f.Written:
				return "removed"
			case f.State == skill.Missing:
				return "not installed"
			}
			return "left alone: " + describeSkill(f)
		})
	},
}

var skillShowCmd = &cobra.Command{
	Use:   "show <skill> [file]",
	Args:  cobra.RangeArgs(1, 2),
	Short: "Print a skill, or one of its files",
	Long: `Print the entry page of a skill, or one of the files it names. This is what an
agent reads.

Skills: ` + strings.Join(skill.Names(), ", ") + `

Examples:
  c64u skill show c64u-cli
  c64u skill show c64u-cli references/limits.md
  c64u skill show c64-knowledge examples/raster-irq.asm > raster-irq.asm`,
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		switch len(args) {
		case 0:
			return skill.Names(), cobra.ShellCompDirectiveNoFileComp
		case 1:
			return skill.Files(args[0]), cobra.ShellCompDirectiveNoFileComp
		}
		return nil, cobra.ShellCompDirectiveNoFileComp
	},
	Run: func(cmd *cobra.Command, args []string) {
		file := "SKILL.md"
		if len(args) == 2 {
			file = args[1]
		}
		content, err := skill.Show(args[0], file)
		if err != nil {
			formatter.Error("Cannot show the skill", []string{err.Error()})
			return
		}
		if jsonOut {
			formatter.PrintData(map[string]interface{}{
				"skill": args[0], "file": file, "content": string(content),
			})
			return
		}
		fmt.Print(string(content))
	},
}

type skillRow struct {
	skill.Found
	Root skill.Root
	Name string
}

// eachSkill runs do for every skill in every root and stops at the first error.
func eachSkill(do func(root, name string) (skill.Found, error)) []skillRow {
	home, err := os.UserHomeDir()
	if err != nil {
		formatter.Error("Cannot find the home directory", []string{err.Error()})
	}
	var rows []skillRow
	for _, root := range skill.Roots(home) {
		for _, name := range skill.Names() {
			found, err := do(root.Dir, name)
			if err != nil {
				formatter.Error("Cannot access the skill "+name, []string{err.Error()})
			}
			rows = append(rows, skillRow{found, root, name})
		}
	}
	return rows
}

func describeSkill(f skill.Found) string {
	switch f.State {
	case skill.Missing:
		return "not installed"
	case skill.Current:
		return "installed"
	case skill.Outdated:
		return "installed by another version, run c64u skill setup"
	case skill.Copy:
		return "full copy (does not follow updates of c64u)"
	case skill.Link:
		return "symlink to " + f.Target
	}
	return "a different skill with this name"
}

func printSkills(title string, rows []skillRow, describe func(skill.Found) string) {
	if jsonOut {
		list := make([]map[string]interface{}, 0, len(rows))
		for _, r := range rows {
			entry := map[string]interface{}{
				"skill":   r.Name,
				"path":    filepath.Join(r.Root.Dir, r.Name),
				"agents":  r.Root.Agents,
				"state":   string(r.State),
				"changed": r.Written,
			}
			if r.Target != "" {
				entry["target"] = r.Target
			}
			list = append(list, entry)
		}
		formatter.PrintData(list)
		return
	}
	fmt.Println(title)
	last := ""
	for _, r := range rows {
		if r.Root.Dir != last {
			fmt.Printf("\n%s (%s)\n", r.Root.Dir, r.Root.Agents)
			last = r.Root.Dir
		}
		fmt.Printf("  %-14s %s\n", r.Name, describe(r.Found))
	}
}

func init() {
	skillSetupCmd.Flags().BoolVar(&skillReplace, "replace", false,
		"replace full copies and symlinks as well")
	skillCmd.AddCommand(skillSetupCmd, skillStatusCmd, skillRemoveCmd, skillShowCmd)
	rootCmd.AddCommand(skillCmd)
}
