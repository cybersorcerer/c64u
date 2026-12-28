# Skills

Two knowledge packs for AI coding agents, written to the [Agent Skills][spec] open format:

| Skill | Covers |
|---|---|
| `c64-knowledge` | Memory map and banking, VIC-II, CIA, SID, PETSCII and screen codes, 6502 opcodes and cycles, graphics pipeline, disk formats, BASIC pitfalls, Kick Assembler, REU programming, the Ultimate Command Interface |
| `c64u-cli` | Driving real hardware with the `c64u` CLI: commands, verified workflows, hardware tests, the limits of DMA and keystroke injection, and how to restrict what an agent may run |

They are plain Markdown and plain assembler source with no harness-specific syntax, so the same
files work in Claude Code, opencode, pi, Hermes, Codex CLI, Cursor and anything else that reads the
format.

[spec]: https://agentskills.io/

## Installing

For Claude Code, Codex CLI, opencode and pi, with `c64u` v1.3.0 or later:

```sh
c64u skill setup             # ~/.claude/skills (when ~/.claude exists) and ~/.agents/skills
c64u skill status            # what is installed
c64u skill remove            # takes away what setup installed, nothing else
```

`setup` writes a short `SKILL.md` per skill that sends the agent to `c64u skill show <skill> [file]`.
The content is embedded in the binary, so it always belongs to the installed `c64u`, and updating
`c64u` updates the skills. The agent needs `c64u` on its PATH and has to be allowed to run it.

### Coming from a copy or a symlink

Skills unpacked from a release archive, the way before v1.3.0, keep working but do not follow
updates. `setup` leaves them alone until you ask for more:

| Found | `setup` | `setup --replace` |
|---|---|---|
| its own pointer | brings it up to date | same |
| a full copy from a release archive | leaves it, says so | replaces it, changes to it are lost |
| a symlink | leaves it, says so | replaces the link, not what it points to |
| a different skill with the same name | leaves it, exit code 1 | same |

## Restricting what an agent may do

An agent may run every `c64u` command by default. To have it ask first, or to block single commands
such as `fs rm`, see
[c64u-cli/references/restrictions.md](c64u-cli/references/restrictions.md).

## Other ways to install

For machines without `c64u`, and for tools `setup` does not cover.

### From a release archive

No clone, no toolchain. Pick the directory your tool reads from
[the table below](#where-each-tool-looks):

```sh
curl -L -o skills.tar.gz \
  https://github.com/cybersorcerer/c64u/releases/latest/download/c64u-skills.tar.gz
mkdir -p ~/.agents/skills
tar xzf skills.tar.gz -C ~/.agents/skills
```

`c64u-skills.zip` holds the same. The archives have the skill directories at their root, so
extraction lands exactly one level deep: `~/.agents/skills/c64-knowledge/SKILL.md`. Every release
carries both, listed in `checksums.txt` next to the binaries.

### ChatGPT

Skills are uploaded as a zip through Settings rather than placed in a directory, and the upload is
scanned before the skill becomes usable. Custom skill uploads are limited to the paid plans. A
bundle of several skills is ambiguous there, so every release also carries one zip per skill:
`c64-knowledge.zip` and `c64u-cli.zip`. The second is only useful where the agent can run `c64u`.

### Hermes

Hermes reads `~/.hermes/skills/`. Unpack the archive there, or add a clone to
`~/.hermes/config.yaml`:

```yaml
skills:
  external_dirs:
    - /path/to/c64u/skills
```

### A tool not listed here

The format is the portable part; discovery is not. Find the directory your tool scans and place a
copy or a symlink of both skill directories in it. If it has no skill mechanism at all, point its
project instruction file at the two `SKILL.md` files and let the agent open the reference files
itself - that is what `AGENTS.md` in the repository root does.

## Where each tool looks

| Harness | Project-level | User-level |
|---|---|---|
| Claude Code | `.claude/skills/<name>/SKILL.md` | `~/.claude/skills/<name>/SKILL.md` |
| [Codex CLI][codex] | `.agents/skills/` in the cwd, its parent, and the repo root | `$HOME/.agents/skills/` |
| [opencode][oc] | `.opencode/skills/`, `.claude/skills/`, `.agents/skills/` | `~/.config/opencode/skills/`, `~/.claude/skills/`, `~/.agents/skills/` |
| [pi][pi] | `.pi/skills/`, `.agents/skills/` (cwd and ancestors up to the repo root) | `~/.pi/agent/skills/`, `~/.agents/skills/` |
| [Hermes][hermes] | via `skills.external_dirs` in `config.yaml` | `~/.hermes/skills/` |
| [ChatGPT][gpt] | no directory - upload a zip in Settings | same |

[codex]: https://developers.openai.com/codex/skills
[oc]: https://opencode.ai/docs/skills/
[pi]: https://pi.dev/docs/latest/skills
[hermes]: https://hermes-agent.nousresearch.com/docs/developer-guide/creating-skills
[gpt]: https://help.openai.com/en/articles/20001066-skills-in-chatgpt

Codex exposes discovered skills through `/skills`, and they can be invoked explicitly with a
`$` prefix - useful for checking that discovery actually worked.

## Working on the skills

### Using a checkout

Link the checkout instead of installing, so the agent reads what you edit. No harness-specific
directories are tracked in the repository - `.claude/` and `.agents/` are ignored - so do it once
per checkout, from its root:

```sh
# Codex CLI, opencode, pi - the vendor-neutral path
mkdir -p .agents/skills
ln -s ../../skills/c64-knowledge .agents/skills/c64-knowledge
ln -s ../../skills/c64u-cli      .agents/skills/c64u-cli

# Claude Code
mkdir -p .claude/skills
ln -s ../../skills/c64-knowledge .claude/skills/c64-knowledge
ln -s ../../skills/c64u-cli      .claude/skills/c64u-cli
```

**In Claude Code a skill in `~/.claude/skills` wins over one with the same name in the project.** An
installed pointer therefore hides your changes; put symlinks to the checkout in `~/.claude/skills`
too. `c64u skill setup` leaves them alone unless you pass `--replace`:

```sh
mkdir -p ~/.claude/skills
ln -s "$PWD/skills/c64-knowledge" ~/.claude/skills/c64-knowledge
ln -s "$PWD/skills/c64u-cli"      ~/.claude/skills/c64u-cli
```

Symlinks work on macOS and Linux. On Windows creating them needs developer mode; otherwise copy the
directories.

pi also takes a path directly, which is the quickest way to try a skill:

```sh
pi --skill /path/to/c64u/skills/c64-knowledge
```

`c64u skill show` prints what was embedded when the binary was built, so run
`make -C tools/c64u build` to see a change there.

### Layout

```
skills/
  README.md                    this file
  Makefile                     make check / make dist / make clean
  embed.go, go.mod             embeds the skills into the c64u binary
  c64-knowledge/
    SKILL.md                   entry point: frontmatter + routing table
    references/*.md            one self-contained quickref per topic
    examples/*.asm             runnable source, built rather than read
    Makefile                   make check - assembles every example
  c64u-cli/                    same layout, without examples
    check.sh                   make check - compares the reference with the CLI
```

`SKILL.md` starts with YAML frontmatter:

```yaml
---
name: c64-knowledge
description: <what it covers and when to reach for it>
---
```

**The `name` must match the directory name exactly.** Lowercase letters, digits and hyphens
only, 64 characters maximum, no leading or trailing hyphen. A mismatch makes most harnesses skip
the skill silently. Unknown frontmatter fields are ignored, so tool-specific extras are harmless
but also pointless here.

`c64u skill setup` copies the frontmatter into the pointer it installs, and recognizes a full copy
by the first heading of its `SKILL.md`. Changing a heading makes older copies look like a different
skill.

### Why the content is split across files

Each layer loads only when the one above decided it was relevant:

| Layer | Size | When it enters context |
|---|---|---|
| `description` | ~100-150 tokens | always - it is what the agent matches against |
| `SKILL.md` body | ~1.3k tokens | once the skill is judged relevant |
| one `references/*.md` | ~1-4.5k tokens, mostly under 2.5k | when that specific topic comes up |
| `examples/*.asm` | - | only when code is needed, and preferably assembled, not read |

Reading all of `c64-knowledge` costs roughly 26k tokens. The intended path costs about 3k. A
harness that simply concatenates everything still works, it just gives up the saving.

### Verifying and packaging

```sh
make -C skills check                   # verify every skill
make -C skills dist                    # build the release archives
make -C skills/c64-knowledge check-hw  # run the examples on a real device
```

`check` runs each skill's own Makefile: `c64-knowledge` assembles every example, `c64u-cli`
compares its command reference with the CLI, commands and flags, in both directions, and the
version named in `SKILL.md` with `RELEASE` in `tools/c64u/Makefile`. `dist` runs `check` first,
so a broken skill fails the packaging rather than shipping.

`check-hw` goes further and proves the reference values themselves. Assembling shows an example
is valid 6502; only running it on hardware and reading back what it changed shows that the
addresses and bit patterns in the reference files are right. It is skipped, not failed, when no
device answers.

Documentation that states a register value or a byte encoding should be verified against real
behaviour before being written down. The `c64-knowledge` references were checked against a
physical C64 Ultimate: a wrong constant in a reference file is worse than no reference file,
because it gets trusted.

`c64-knowledge/references/opcodes.md` is generated from the disassembler's opcode table in
`tools/c64u`, so the documentation cannot drift from the code that decodes those bytes:

```sh
make -C skills/c64-knowledge opcodes
```
