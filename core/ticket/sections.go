package ticket

import (
	"slices"
	"strings"
)

// sectionLine is what the walk over a body knows about one of its lines.
type sectionLine struct {
	heading bool       // the line is a heading
	sub     bool       // a subheading that stays in the section it stands in
	in      sectionSet // the checklists the line stands in
}

type sectionSet uint8

func (s sectionSet) has(sec Section) bool { return s&(1<<sec) != 0 }

// sectionsNamed is the checklists a heading's text names.
func sectionsNamed(heading string) (set sectionSet) {
	heading = strings.ToLower(heading)
	for _, sec := range []Section{SectionDoD, SectionPlan, SectionOptions, SectionAfterDone} {
		if HeadingIn(heading, sec.headings()) {
			set |= 1 << sec
		}
	}
	return set
}

// gates is the two checklists something waits for: the last lane and the logbook.
const gates = sectionSet(1<<SectionDoD | 1<<SectionAfterDone)

// scanSections is the one walk over a body's headings. Every reader and writer
// of a checklist asks it which section a line stands in.
func scanSections(lines []string) []sectionLine {
	type open struct {
		level int
		in    sectionSet
		title bool
	}
	var stack []open
	out := make([]sectionLine, len(lines))
	fenceEnd := -1 // the line that closes the code fence being walked
	for i, line := range lines {
		text, ok := HeadingText(line)
		if i > fenceEnd {
			if end := closingFence(lines, i); end > i {
				fenceEnd = end
			}
		}
		if ok && i > fenceEnd {
			trimmed := strings.TrimSpace(line)
			level := len(trimmed) - len(strings.TrimLeft(trimmed, "#"))
			for len(stack) > 0 && stack[len(stack)-1].level >= level {
				stack = stack[:len(stack)-1]
			}
			out[i].heading = true
			// A heading that only names its section, and the notes, always
			// open one of their own.
			own := BareSectionName(text) || noteHeadingLine.MatchString(line)
			named := sectionsNamed(text)
			if n := len(stack); !own && n > 0 && stack[n-1].in != 0 && !stack[n-1].title && named&gates == 0 {
				out[i].sub = true
			} else {
				// A title saying more than a section name holds no subheadings.
				stack = append(stack, open{level, named, level == 1 && !own})
			}
		}
		if n := len(stack); n > 0 {
			out[i].in = stack[n-1].in
		}
	}
	return out
}

// closingFence is the line that closes the code fence opening at line i, or -1
// when none opens there. A fence that is never closed is plain text. So is one
// with a definition-of-done or after-done heading inside: a stray fence sign
// that pairs with a later one must not take such a section away.
func closingFence(lines []string, i int) int {
	open := strings.TrimSpace(lines[i])
	if len(open) < 3 || open[0] != '`' && open[0] != '~' {
		return -1
	}
	info := strings.TrimLeft(open, open[:1])
	n := len(open) - len(info)
	if n < 3 || open[0] == '`' && strings.Contains(info, "`") {
		return -1
	}
	for j := i + 1; j < len(lines); j++ {
		t := strings.TrimSpace(lines[j])
		if len(t) >= n && strings.Trim(t, open[:1]) == "" {
			return j
		}
		if text, ok := HeadingText(t); ok && sectionsNamed(text)&gates != 0 {
			return -1
		}
	}
	return -1
}

// gateNames is the heading texts that name a gate section and nothing else.
func gateNames() []string { return slices.Concat(DoDHeadings(), AfterDoneHeadings()) }
