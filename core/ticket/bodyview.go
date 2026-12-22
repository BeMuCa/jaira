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

// HeadingText is the text of a markdown heading: '#' signs followed by a space,
// or nothing at all. "#79 is the cause" is a line a person typed.
func HeadingText(line string) (string, bool) {
	line = strings.TrimSpace(line)
	rest := strings.TrimLeft(line, "#")
	if rest == line || rest != "" && rest[0] != ' ' && rest[0] != '\t' {
		return "", false
	}
	return strings.TrimSpace(rest), true
}

// BareSectionName reports whether a heading's text is only the name of a section
// jaira itself writes: with nothing under it, it says nothing.
func BareSectionName(heading string) bool {
	return isOneOf(heading, slices.Concat(PlanHeadings(), DoDHeadings(), AfterDoneHeadings(),
		OptionHeadings(), []string{strings.TrimLeft(NoteHeading, "# "), "notes"}))
}

// isOneOf matches a heading whole, in any case, a dash or underscore as a space.
func isOneOf(heading string, names []string) bool {
	heading = dashAsSpace.Replace(heading)
	return slices.ContainsFunc(names, func(n string) bool {
		return strings.EqualFold(heading, dashAsSpace.Replace(n))
	})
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
		k := -1
		if strings.HasPrefix(trimmed, "#") {
			k = kindOf(trimmed)
		}
		// A "#79 ..." line naming no section is text of the section it stands in.
		if _, heading := HeadingText(trimmed); heading || k >= 0 {
			closeSection()
			if k >= 0 {
				head = len(out)
				// Only a bare section name may go; a heading saying more is text.
				kept = !isOneOf(strings.TrimLeft(trimmed, "# "), kinds[k])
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
