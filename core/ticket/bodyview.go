package ticket

import (
	"slices"
	"strings"
)

// HeadingText is the text of a markdown heading: '#' signs followed by a space,
// or nothing at all. "#79 is the cause" is a line a person typed. A name glued
// to the signs counts when it begins with definition of done or after done, the
// two sections that must never get lost, or when two or more signs carry nothing
// but a section name: "##Plan" is a heading, "#plan" is not. scanSections may
// still open Plan or Definition of Done on a line that is no heading.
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

// StripChecklistSections removes the three checklist sections a screen draws
// itself, headings included, so that nothing is printed twice.
func StripChecklistSections(body string) string {
	lines := strings.Split(body, "\n")
	var out []string
	for i, line := range scanSections(lines) {
		if line.in.has(SectionPlan) || line.in.has(SectionDoD) || line.in.has(SectionAfterDone) {
			continue
		}
		out = append(out, lines[i])
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}
