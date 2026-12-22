package ticket

import (
	"regexp"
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
	fenceEnd := -1             // the line that closes the code fence being walked
	unclosed := map[byte]int{} // per sign, the shortest fence nothing below closes
	first := true
	for i, line := range lines {
		text, ok := HeadingText(line)
		if i > fenceEnd {
			if end := closingFence(lines, i, unclosed); end > i {
				fenceEnd = end
			}
		}
		var named sectionSet
		if ok {
			named = sectionsNamed(text)
		}
		trimmed := strings.TrimSpace(line)
		level := len(trimmed) - len(strings.TrimLeft(trimmed, "#"))
		bare := named != 0 && BareSectionName(text)
		// A stray fence sign that pairs with a later one must not take away a
		// section the gate reads: inside a fence a gate heading still counts, and
		// so does a bare Plan name as jaira writes it, at level one or two.
		if ok && (i > fenceEnd || named&gates != 0 || bare && level <= 2 && named.has(SectionPlan)) {
			for len(stack) > 0 && stack[len(stack)-1].level >= level {
				stack = stack[:len(stack)-1]
			}
			out[i].heading = true
			// A heading that only names its section opens it, and so do the notes.
			// Inside a gate section that takes level one or two, as jaira writes
			// them: "### Steps" there is a subheading.
			inGate := len(stack) > 0 && stack[len(stack)-1].in&gates != 0
			own := noteHeadingLine.MatchString(line) || bare && (level <= 2 || !inGate)
			if n := len(stack); !own && n > 0 && stack[n-1].in != 0 && !stack[n-1].title && named&gates == 0 {
				out[i].sub = true
			} else {
				// The first heading, saying more than a section name, is a title: it holds no subheadings.
				stack = append(stack, open{level, named, level == 1 && !own && first})
			}
			first = false
		}
		if n := len(stack); n > 0 {
			out[i].in = stack[n-1].in
		}
	}
	return out
}

// closingFence is the line that closes the code fence opening at line i, or -1
// when none opens there. A fence that is never closed is plain text;
// unclosed remembers those, so that many of them do not make the walk quadratic.
func closingFence(lines []string, i int, unclosed map[byte]int) int {
	open := strings.TrimSpace(lines[i])
	open = open[len(listMarker.FindString(open)):]
	if len(open) < 3 || open[0] != '`' && open[0] != '~' {
		return -1
	}
	info := strings.TrimLeft(open, open[:1])
	n := len(open) - len(info)
	if n < 3 || open[0] == '`' && strings.Contains(info, "`") {
		return -1
	}
	if m := unclosed[open[0]]; m > 0 && n >= m {
		return -1
	}
	for j := i + 1; j < len(lines); j++ {
		t := strings.TrimSpace(lines[j])
		if len(t) >= n && strings.Trim(t, open[:1]) == "" {
			return j
		}
	}
	unclosed[open[0]] = n
	return -1
}

// listMarker is what may stand before a fence that opens in a list item.
var listMarker = regexp.MustCompile(`^(?:(?:[-*+]|\d+[.)])[ \t]+)+`)

// startsWithGateName reports whether a text begins with the name of a gate section.
func startsWithGateName(s string) bool {
	s = dashAsSpace.Replace(strings.ToLower(strings.TrimSpace(s)))
	return slices.ContainsFunc(slices.Concat(DoDHeadings(), AfterDoneHeadings()), func(n string) bool {
		return strings.HasPrefix(s, dashAsSpace.Replace(n))
	})
}
