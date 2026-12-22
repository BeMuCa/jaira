package ticket

import (
	"slices"
	"strings"
)

// DropLeadingTitle removes the body's opening "# <title>" heading. Every new
// ticket's body starts with one (see NewBody), but the pane already
// names the ticket in its header — rendered raw it reads as a mystery section
// between the checklists and the notes.
func DropLeadingTitle(rest string) string {
	lines := strings.Split(rest, "\n")
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "# ") {
			return strings.TrimLeft(strings.Join(lines[i+1:], "\n"), "\n")
		}
		break
	}
	return rest
}

// StripChecklistSections removes what a screen draws from the three checklist
// sections itself - the items, the proof kept for each and the Plan placeholder -
// so it is not printed twice. Any other line stays under its heading, and a
// section with nothing left goes, its heading too when that is only the name.
func StripChecklistSections(body string) string {
	lines := strings.Split(body, "\n")
	kinds := [][]string{PlanHeadings(), DoDHeadings(), AfterDoneHeadings()}
	kindOf := func(trimmed string) int {
		heading := strings.ToLower(strings.TrimLeft(trimmed, "# "))
		for k, hs := range kinds {
			if HeadingIn(heading, hs) {
				return k
			}
		}
		return -1
	}

	// Mark first: a later proof line under one item replaces the earlier one,
	// as in checklistUnder, so the earlier one is prose again.
	drawn := make([]bool, len(lines))
	hasItem := make([]bool, len(kinds))
	proofAt := make([]int, len(kinds)) // 1-based line of the last item's proof
	kind := -1
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			kind = kindOf(trimmed)
			continue
		}
		if kind < 0 {
			continue
		}
		if _, ok := parseCheckbox(trimmed); ok {
			drawn[i], hasItem[kind], proofAt[kind] = true, true, 0
		} else if hasItem[kind] && isProofLine(trimmed) {
			if proofAt[kind] > 0 {
				drawn[proofAt[kind]-1] = false
			}
			drawn[i], proofAt[kind] = true, i+1
		} else if trimmed == planPlaceholder {
			drawn[i] = true
		}
	}

	var out []string
	head, kept := -1, false // where the open checklist section starts in out
	closeSection := func() {
		if head >= 0 && !kept {
			out = out[:head]
		}
		head, kept = -1, false
	}
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			closeSection()
			if k := kindOf(trimmed); k >= 0 {
				head = len(out)
				// Only a bare section name may go; a heading saying more is text.
				name := dashAsSpace.Replace(strings.TrimLeft(trimmed, "# "))
				kept = !slices.ContainsFunc(kinds[k], func(n string) bool {
					return strings.EqualFold(name, dashAsSpace.Replace(n))
				})
			}
		} else if drawn[i] {
			line = "" // keeps the lines around it apart
		} else if trimmed != "" {
			kept = true
		}
		out = append(out, line)
	}
	closeSection()
	return strings.TrimSpace(strings.Join(out, "\n"))
}

// StripNotes removes the notes from the Progress section, which a screen that
// renders them on their own (Notes) would otherwise show twice. Text before the
// first note is no note and stays; the heading goes when nothing stands there.
func StripNotes(body string) string {
	start, end, ok := noteSpan(body)
	if !ok {
		return body
	}
	cut := end
	if at := noteStart.FindStringIndex(body[start:end]); at != nil {
		cut = start + at[0]
	}
	if strings.TrimSpace(body[start:cut]) == "" {
		cut = start - len(NoteHeading)
	}
	return strings.TrimSpace(body[:cut] + body[end:])
}
