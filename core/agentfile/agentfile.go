// Package agentfile knows which part of an agent instruction file is jaira's
// own. It stands apart from core/board, which writes that part, because
// core/gitrepo asks about it too and core/board's tests import gitrepo.
package agentfile

import "strings"

// The markers that bound the block jaira manages in an agent instruction file.
const (
	MarkerStart = "<!-- jaira:start -->"
	MarkerEnd   = "<!-- jaira:end -->"

	// MarkerLocal opens a project's own area inside the otherwise
	// wholesale-regenerated block. Before this existed, a project's own rules
	// had nowhere to live but outside the managed block, where the next
	// regeneration could not touch them — but they ended up contradicting the
	// note instead, since the two were never written with each other in mind.
	// Everything from this marker to the end marker is now preserved verbatim
	// across regeneration, so project rules belong there instead of fighting
	// the block from outside it.
	MarkerLocal = "<!-- jaira:local -->"
)

// Names are the instruction files coding agents read.
//
// There is no single convention. AGENTS.md is the closest thing to a cross-tool
// standard and is what Codex and several others read; CLAUDE.md is Claude Code's.
// Both are written, because a board nobody's agent knows about is a board that
// does not get used, and the cost of an extra markdown section is nothing.
var Names = []string{"AGENTS.md", "CLAUDE.md"}

// Bounds are where the managed block of s starts and where its end marker
// stands, ok false when s has none.
func Bounds(s string) (start, end int, ok bool) {
	start = strings.Index(s, MarkerStart)
	end = strings.Index(s, MarkerEnd)
	return start, end, start >= 0 && end > start
}

// SameOutsideBlock reports whether a and b both carry the managed block and
// differ at most in what jaira rewrites there. The project's own area counts
// as outside: a person wrote it.
func SameOutsideBlock(a, b string) bool {
	beforeA, localA, afterA, okA := outside(a)
	beforeB, localB, afterB, okB := outside(b)
	return okA && okB && beforeA == beforeB && localA == localB && afterA == afterB
}

// Local is the project's own area of s from its marker to the end marker, ""
// when the block has none. The line breaks before the end marker are jaira's,
// not the area's.
func Local(s string) string {
	start, end, ok := Bounds(s)
	if !ok {
		return ""
	}
	i := strings.Index(s[start:end], MarkerLocal)
	if i < 0 {
		return ""
	}
	return strings.TrimRight(s[start+i:end], "\r\n")
}

// outside is what a regeneration of the block keeps of s.
func outside(s string) (before, local, after string, ok bool) {
	start, end, ok := Bounds(s)
	if !ok {
		return "", "", "", false
	}
	return s[:start], Local(s), s[end+len(MarkerEnd):], true
}
