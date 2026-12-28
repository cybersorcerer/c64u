// Package skills carries the agent skills of this directory inside the c64u
// binary, for "c64u skill". It is a module of its own because go:embed cannot
// reach outside a module; tools/c64u/go.mod points here with a replace.
package skills

import "embed"

// FS holds <skill>/SKILL.md, <skill>/references and <skill>/examples.
//
//go:embed */SKILL.md */references */examples
var FS embed.FS
