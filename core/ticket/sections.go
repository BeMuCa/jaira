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

// held is the two checklists the move into the last lane is refused on.
const held = sectionSet(1<<SectionDoD | 1<<SectionPlan)

// scanSections is the one walk over a body's headings. Every reader and writer
// of a checklist asks it which section a line stands in.
//
// The stack holds the headings open at a line; the top one says which
// checklists the line stands in. Two kinds of line change it: a heading, and,
// only while no section is open, any '#' line naming Plan or Definition of Done.
// A box counted too often is visible and fixable, an open box that passes the
// last lane is not.
//
// Which '#' line opens a checklist is one rule. A line that is nothing but a
// section name behind its signs, a colon allowed ("#Plan", "##Vorgehen:"), is
// meant as that section. A line saying more ("#12 see the plan", "## Plan the
// rollout") is a heading or text, as its form says; where it is glued to its
// signs or quoted, a plan name in it opens nothing below Options or After done.
// A name of Definition of Done or After done counts there with more words too:
// the move into the last lane and the logbook wait for those. A quoted line
// below After done opens only Definition of Done, and the boxes below it stay in
// After done as well, so both wait.
//
// An indented line among the notes is text of a note (see AppendNote), whatever
// it says, and opens nothing.
//
// A '#' line in a code block, a comment or the text of a list item is quoted:
// "  # install" below a criterion must not hide the next one, and
// "# clean up after done" must not carry it off to another section. Inside a
// section a quoted line ends nothing. The line jaira itself writes, isSectionLine,
// is never quoted: no block reaches over it, so a fence or comment nobody closed
// is plain text, whatever stands further down.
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
	notes := false    // the line stands below NoteHeading, up to the next "## "
	item := -1        // how far the list item being walked is indented, -1 outside one
	commentEnd := -1  // the line that closes the HTML comment being walked
	next := 0         // the next section line; a block closes above it
	lastClose := -1   // the last line above next that closes a comment
	var in sectionSet // the checklists open here
	for i, line := range lines {
		text, ok := HeadingText(line)
		section := isSectionLine(line)
		if i == next {
			clear(unclosed)
			for next = i + 1; next < len(lines) && !isSectionLine(lines[next]); next++ {
				if strings.Contains(lines[next], "-->") {
					lastClose = next
				}
			}
		}
		if i > fenceEnd {
			if end := closingFence(lines[:next], i, unclosed); end > i {
				fenceEnd = end
			}
		}
		if i > commentEnd && i < lastClose && opensComment(line) {
			commentEnd = i + 1
			for !strings.Contains(lines[commentEnd], "-->") {
				commentEnd++
			}
		}
		notesHeading := isNoteHeading(line)
		notes = notesHeading || notes && !strings.HasPrefix(line, "## ")
		if notes && (strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")) {
			out[i].in = in
			continue
		}
		trimmed := strings.TrimSpace(line)
		var named sectionSet // what any '#' line names, heading or not
		if strings.HasPrefix(trimmed, "#") {
			named = sectionsNamed(trimmed)
		}
		indent := indentOf(line)
		if trimmed != "" && indent <= item {
			item = -1
		}
		quoted := !section && (i <= fenceEnd || i <= commentEnd || item >= 0 || indent >= 4)
		if item < 0 && isListItem(trimmed) {
			item = indent
		}
		level := len(trimmed) - len(strings.TrimLeft(trimmed, "#"))
		glued := level > 0 && level < len(trimmed) && trimmed[level] != ' ' && trimmed[level] != '\t'
		name := strings.TrimRight(strings.TrimSpace(trimmed[level:]), ": \t")
		bare := level > 0 && BareSectionName(name)
		// opens: the line may open a checklist where no heading of its own would.
		opens := ok && named&gates != 0 || bare && named&(held|gates) != 0
		isHeading := ok
		switch {
		case glued && !quoted && in != 0 && !stack[len(stack)-1].title:
			// "##Progress" is no heading and ends nothing. It only opens Plan or
			// Definition of Done below Options or After done, or their boxes would be
			// missed by the move into the last lane, and After done below Options.
			isHeading = in&held == 0 && opens
		case quoted && in == 0:
			isHeading = ok && named&gates != 0
		case quoted:
			// Except below Options, for the reason given at the level-one case,
			// and a Definition of Done below After done, which the last lane
			// would miss.
			isHeading = level >= 2 && opens && (in.has(SectionOptions) || in.has(SectionAfterDone) && named.has(SectionDoD))
		case level == 1 && in != 0 && stack[len(stack)-1].level > 1:
			// Below a "## " section level one is a comment in a block nobody closed
			// far more often than a heading. Below Options one that names a checklist
			// opens it: nothing waits for an option, so an open step must not be one.
			isHeading = ok && (named.has(SectionDoD) || BareSectionName(text) || in.has(SectionOptions) && named != 0)
		}
		// Only outside every section: "#12 see the plan" takes nothing out of one.
		opensHeld := in == 0 && named&held != 0
		if isHeading || opensHeld {
			for len(stack) > 0 && stack[len(stack)-1].level >= level {
				stack = stack[:len(stack)-1]
			}
			out[i].heading = true
			if bare && (glued || quoted) {
				text = name
			}
			// own: the heading opens what it names whatever stands above it. That
			// is the notes, and a bare section name. Inside a gate section the bare
			// name needs level one or two, as jaira writes it: "### Steps" there is
			// a subheading.
			inGate := len(stack) > 0 && stack[len(stack)-1].in&gates != 0
			own := notesHeading || named != 0 && BareSectionName(text) && (level <= 2 || !inGate)
			// Any other heading below a section is a subheading of it and stays
			// there, unless it names a gate, or names Plan below Options: nothing
			// waits for an option.
			n := len(stack)
			stays := !own && n > 0 && !stack[n-1].title && named&gates == 0 &&
				(stack[n-1].in&(held|gates) != 0 || stack[n-1].in != 0 && named&held == 0)
			out[i].sub = stays
			if !stays {
				// The first heading, saying more than a section name, is a title: it holds no subheadings.
				opened := named
				if quoted {
					// Nothing leaves After done on a quoted line: the logbook
					// still waits for the boxes below it.
					opened |= in & (1 << SectionAfterDone)
				}
				stack = append(stack, open{level, opened, level == 1 && !own && first})
			}
			first = false
		}
		if n := len(stack); n > 0 {
			in = stack[n-1].in
		}
		out[i].in = in
	}
	return out
}

// indentOf is how many columns a line is indented; a tab goes to the next
// multiple of four, as markdown has it.
func indentOf(line string) (n int) {
	for _, c := range line {
		switch c {
		case ' ':
			n++
		case '\t':
			n += 4 - n%4
		default:
			return n
		}
	}
	return n
}

// isNoteHeading reports whether a line is the heading of the notes.
func isNoteHeading(line string) bool {
	return strings.HasPrefix(line, "## ") && noteHeadingLine.MatchString(line)
}

// isSectionLine reports whether a line is a section heading as jaira writes it:
// two signs at the start of the line, a space and nothing but the name.
func isSectionLine(line string) bool {
	text, ok := strings.CutPrefix(line, "## ")
	return ok && BareSectionName(strings.TrimSpace(text))
}

// opensComment reports whether an HTML comment starts a line and stays open. One
// named in the middle of a text opens nothing, as in markdown.
func opensComment(line string) bool {
	line = strings.TrimSpace(line)
	return strings.HasPrefix(line, "<!--") && !strings.Contains(line, "-->")
}

// closingFence is the line that closes the code fence opening at line i, or -1
// when none opens there. A fence that is never closed is plain text;
// unclosed remembers those, so that many of them do not make the walk quadratic.
func closingFence(lines []string, i int, unclosed map[byte]int) int {
	open := strings.TrimSpace(lines[i])
	if !strings.Contains(open, "```") && !strings.Contains(open, "~~~") {
		return -1 // most lines; the pattern below is slow
	}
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

// isListItem reports whether a trimmed line opens a list item.
func isListItem(s string) bool {
	if s == "" {
		return false
	}
	if s[0] == '-' || s[0] == '*' || s[0] == '+' {
		return len(s) == 1 || s[1] == ' ' || s[1] == '\t'
	}
	return s[0] >= '0' && s[0] <= '9' && listMarker.MatchString(s+" ")
}

// startsWithGateName reports whether a text begins with the name of a gate section.
func startsWithGateName(s string) bool {
	s = dashAsSpace.Replace(strings.ToLower(strings.TrimSpace(s)))
	return slices.ContainsFunc(slices.Concat(dodHeadings, afterDoneHeadings), func(n string) bool {
		return strings.HasPrefix(s, dashAsSpace.Replace(n))
	})
}
