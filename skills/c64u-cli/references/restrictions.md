# Restricting What an Agent May Run

By default an agent may run every `c64u` command. `c64u` has no permission system of its own; the
restriction belongs in the harness or in the project's instruction file.

## Commands with a lasting effect

| Command | What is gone or changed |
|---|---|
| `fs rm` | the file or empty directory; there is no undo |
| `fs cp`, `fs upload`, `fs download` | a file already at the destination, replaced without asking (`fs mv` refuses instead) |
| `config save-to-flash` | the saved settings, replaced by the current ones |
| `config restore` | every setting that differs from the file, network and host name included, saved to flash |
| `config load-from-flash`, `config reset-to-default` | unsaved settings; the saved ones stay |
| `drives softiec partitions set`, `partitions clear` | the partition list read at power-on |
| `fs servers add`, `fs servers remove` | the list of remote FTP servers read at power-on |
| `machine poweroff` | the running program and the RAM; `machine poweron` needs Wake on Wi-Fi |
| `machine reset`, `machine reboot`, `runners run-*` | the running program |

Everything else either only reads or changes memory and settings until the next power-off.
`config export backup.json` before a larger change makes the settings recoverable.

## In the instruction file

Works in every harness, but it is a request, not a lock. In `AGENTS.md` or `CLAUDE.md`:

```markdown
Ask me before running `c64u fs rm`, `c64u config save-to-flash`, `c64u config restore`
or `c64u machine poweroff`.
```

## In Claude Code

Permission rules in `.claude/settings.json` (project) or `~/.claude/settings.json` (all projects)
are enforced by the harness. `ask` prompts each time, `deny` blocks:

```json
{
  "permissions": {
    "ask": [
      "Bash(*c64u* config save-to-flash*)",
      "Bash(*c64u* config restore*)",
      "Bash(*c64u* machine poweroff*)"
    ],
    "deny": [
      "Bash(*c64u* fs rm*)"
    ]
  }
}
```

The wildcards around `c64u` cover a path in front (`./build/c64u`) and global flags behind it
(`c64u --json fs rm`). `Bash(c64u fs rm *)` would miss both. `deny` wins over `ask`, and `ask`
over `allow`. See the [permission docs](https://code.claude.com/docs/en/permissions).

## In opencode

Version 2 takes an ordered list in `opencode.jsonc`. The last matching rule wins, so these go
after any general `shell` rule:

```jsonc
{
  "permissions": [
    { "action": "shell", "resource": "*c64u* fs rm*", "effect": "deny" },
    { "action": "shell", "resource": "*c64u* machine poweroff*", "effect": "ask" }
  ]
}
```

See the [permission docs](https://opencode.ai/docs/permissions/).

## What the rules do not cover

They compare the text of a shell command. A script that calls `c64u`, or a request sent straight
to the device's REST API, passes them. Against that the device's own network password helps: an
agent that does not know it gets a 403.
