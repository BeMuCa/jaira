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
// or nothing at all. "#79 is the cause" is a line a person typed. A name glued
// to the signs counts when it begins with definition of done or after done, the
// two sections that must never get lost, or when two or more signs carry nothing
// but a section name: "##Plan" is a heading, "#plan" is not. scanSections lets
// such a glued name open a section but end none, and may still open Plan or
// Definition of Done on a line that is no heading.
func HeadingText(line string) (string, bool) {
	line = strings.TrimSpace(line)
	rest := strings.TrimLeft(line, "#")
	if rest == line || rest != "" && rest[0] != ' ' && rest[0] != '\t' && !startsWithGateName(rest) &&
		(len(line)-len(rest) < 2 || !BareSectionName(rest)) {
		return "", false
	}
	return strings.TrimSpace(rest), true
}

// BareSectionName reports whether a heading's text is only the name of a section
// jaira itself writes: with nothing under it, it says nothing.
func BareSectionName(heading string) bool {
	return isOneOf(heading, slices.Concat(planHeadings, dodHeadings, afterDoneHeadings,
		optionHeadings, []string{strings.TrimLeft(NoteHeading, "# "), "notes"}))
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
	walk := scanSections(lines)
	drawnSections := []Section{SectionPlan, SectionDoD, SectionAfterDone}
	kindOf := func(set sectionSet) (Section, bool) {
		for _, sec := range drawnSections {
			if set.has(sec) {
				return sec, true
			}
		}
		return 0, false
	}

	// A proof belongs to the item right above it, as in checklistIn.
	drawn := make([]bool, len(lines))
	for i, line := range lines {
		if _, ok := kindOf(walk[i].in); !ok || walk[i].heading {
			continue
		}
		trimmed := strings.TrimSpace(line)
		if _, ok := parseCheckbox(trimmed); ok {
			drawn[i] = true
			if i+1 < len(lines) && isProofLine(strings.TrimSpace(lines[i+1])) {
				drawn[i+1] = true
			}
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
		// A subheading that stays in its section is text of that section.
		if walk[i].heading && !walk[i].sub {
			closeSection()
			if sec, ok := kindOf(walk[i].in); ok {
				head = len(out)
				// Only a bare section name may go; a heading saying more is text.
				text, _ := HeadingText(trimmed)
				kept = !isOneOf(text, sec.headings())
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
	start, end, ok := NoteSpan(body)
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
