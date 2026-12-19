package ticket

import "strings"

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

// StripChecklistSections removes the sections rendered above, so the remaining
// body can be shown without printing the same checklists twice in two formats.
func StripChecklistSections(body string) string {
	var out []string
	skipping := false
	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			heading := strings.ToLower(strings.TrimLeft(trimmed, "# "))
			skipping = false
			for _, hs := range [][]string{PlanHeadings(), DoDHeadings(), AfterDoneHeadings()} {
				if HeadingIn(heading, hs) {
					skipping = true
					break
				}
			}
			if skipping {
				continue
			}
		}
		if !skipping {
			out = append(out, line)
		}
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

// StripNotes removes the Progress section, which a screen that renders the
// notes on their own (Notes) would otherwise show twice.
func StripNotes(body string) string {
	idx := strings.Index(body, NoteHeading)
	if idx < 0 {
		return body
	}
	rest := body[idx+len(NoteHeading):]
	if next := strings.Index(rest, "\n## "); next >= 0 {
		return strings.TrimSpace(body[:idx] + rest[next:])
	}
	return strings.TrimSpace(body[:idx])
}
