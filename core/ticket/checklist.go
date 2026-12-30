package ticket

import (
	"fmt"
	"slices"
	"strings"
)

// Section names one of the two checklists a ticket can carry.
type Section int

const (
	// SectionDoD is the definition of done: the criteria that decide whether
	// the work is acceptable. Only this one gates the terminal lane.
	SectionDoD Section = iota
	// SectionPlan is the method being followed to get there.
	SectionPlan
	// SectionOptions names the steps this ticket does and does not need.
	SectionOptions
	// SectionAfterDone is what is still owed once the work is accepted —
	// build an artifact, upload it, set a tag. It does not gate the move into
	// the terminal lane, where it is open by definition; it gates the logbook.
	SectionAfterDone
)

func (s Section) String() string {
	switch s {
	case SectionPlan:
		return "plan"
	case SectionOptions:
		return "options"
	case SectionAfterDone:
		return "after-done"
	}
	return "definition of done"
}

// proofPrefix marks a line as evidence for the checklist item directly above
// it. Defined once and used by both the parser and the writer, because two
// spellings of the same marker is how a format silently stops round-tripping.
// It must never look like a checkbox — "- [ ] proof: ..." — or checklistUnder
// would count it as another acceptance criterion, which is the one hard
// constraint on this format.
const proofPrefix = "proof:"

// isProofLine reports whether a trimmed line is a proof sub-line.
func isProofLine(trimmed string) bool {
	return len(trimmed) >= len(proofPrefix) && strings.EqualFold(trimmed[:len(proofPrefix)], proofPrefix)
}

// proofText returns the evidence text following the prefix.
func proofText(trimmed string) string {
	return strings.TrimSpace(trimmed[len(proofPrefix):])
}

// leadingWhitespace returns the spaces and tabs a line opens with.
func leadingWhitespace(line string) string {
	return line[:len(line)-len(strings.TrimLeft(line, " \t"))]
}

func (s Section) headings() []string {
	switch s {
	case SectionPlan:
		return planHeadings
	case SectionOptions:
		return optionHeadings
	case SectionAfterDone:
		return afterDoneHeadings
	}
	return dodHeadings
}

// SetItemState rewrites the marker of the i-th checkbox (0-based) of one section
// and returns the new body.
//
// Only the single marker character is replaced. The item's text, the surrounding
// prose, and every line ending are left exactly as they were, so a tick produces
// a one-character diff rather than a reflowed body — which is what keeps the file
// readable in a diff and cheap to merge.
//
// Marking an item as in progress clears any other in-progress item in the same
// section: the marker answers "which one is being worked on", and that question
// has one answer.
func SetItemState(body string, sec Section, i int, st State) (string, error) {
	lines := strings.Split(body, "\n")
	idx := checklistLineIndexes(lines, sec)
	if len(idx) == 0 {
		return "", fmt.Errorf("this ticket has no %s checklist", sec)
	}
	if i < 0 || i >= len(idx) {
		return "", fmt.Errorf("%s has %d item(s); there is no item %d", sec, len(idx), i+1)
	}

	if st == StateDoing {
		for n, ln := range idx {
			if n == i {
				continue
			}
			if item, ok := parseCheckbox(strings.TrimSpace(lines[ln])); ok && item.State == StateDoing {
				lines[ln] = replaceMarker(lines[ln], StateTodo)
			}
		}
	}
	lines[idx[i]] = replaceMarker(lines[idx[i]], st)
	return strings.Join(lines, "\n"), nil
}

// SetItemProof attaches evidence to the i-th checkbox (0-based) of one section,
// replacing any proof line already there, and returns the new body.
//
// The proof rides directly beneath its item rather than living in its own
// section: that is what lets it survive SetItemState and AddItem acting on
// other items, since neither touches a line it does not address by index. The
// item's own line is left byte-identical, the same way SetItemState leaves it
// — the point of a one-character or one-line diff applies here too.
func SetItemProof(body string, sec Section, i int, proof string) (string, error) {
	// Whitespace runs are collapsed to single spaces so a multi-line value
	// cannot break the one-line sub-line model — a newline in the text would
	// otherwise let it re-parse as a checkbox or a heading of its own.
	proof = strings.Join(strings.Fields(proof), " ")
	if proof == "" {
		return "", fmt.Errorf("an empty proof says nothing; give it text")
	}
	lines := strings.Split(body, "\n")
	idx := checklistLineIndexes(lines, sec)
	if len(idx) == 0 {
		return "", fmt.Errorf("this ticket has no %s checklist", sec)
	}
	if i < 0 || i >= len(idx) {
		return "", fmt.Errorf("%s has %d item(s); there is no item %d", sec, len(idx), i+1)
	}

	// Derived from the item's own indentation plus two spaces, so a nested
	// checklist keeps its shape.
	indent := leadingWhitespace(lines[idx[i]]) + "  "
	proofLine := indent + proofPrefix + " " + proof

	next := idx[i] + 1
	if next < len(lines) && isProofLine(strings.TrimSpace(lines[next])) {
		lines[next] = proofLine
		return strings.Join(lines, "\n"), nil
	}
	out := append([]string{}, lines[:next]...)
	out = append(out, proofLine)
	out = append(out, lines[next:]...)
	return strings.Join(out, "\n"), nil
}

// ItemProof is the evidence under the i-th checkbox of one section, and the
// body without it. Both are untouched and "" where there is none.
func ItemProof(body string, sec Section, i int) (without, proof string) {
	lines := strings.Split(body, "\n")
	idx := checklistLineIndexes(lines, sec)
	if i < 0 || i >= len(idx) {
		return body, ""
	}
	next := idx[i] + 1
	if next >= len(lines) || !isProofLine(strings.TrimSpace(lines[next])) {
		return body, ""
	}
	proof = proofText(strings.TrimSpace(lines[next]))
	return strings.Join(slices.Delete(lines, next, next+1), "\n"), proof
}

// SetItemText rewrites the words of the i-th checkbox (0-based) of one section,
// leaving its marker and its proof line exactly as they were.
//
// Without this there was no way to reword a criterion at all: the only route was
// to tick the stale one with the proof "obsolete, replaced by item 6" and append
// a new one, which leaves ticked items that were never met. Rewording is the
// honest form of that edit; SetItemState with StateSuperseded is the other.
func SetItemText(body string, sec Section, i int, text string) (string, error) {
	// Collapsed for the same reason SetItemProof collapses its value: a newline
	// in the text would re-parse as a line of its own, and a line beginning with
	// a bullet would come back as another criterion.
	text = strings.Join(strings.Fields(text), " ")
	if text == "" {
		return "", fmt.Errorf("an empty checklist item says nothing; give it text")
	}
	lines := strings.Split(body, "\n")
	idx := checklistLineIndexes(lines, sec)
	if len(idx) == 0 {
		return "", fmt.Errorf("this ticket has no %s checklist", sec)
	}
	if i < 0 || i >= len(idx) {
		return "", fmt.Errorf("%s has %d item(s); there is no item %d", sec, len(idx), i+1)
	}
	lines[idx[i]] = replaceText(lines[idx[i]], text)
	return strings.Join(lines, "\n"), nil
}

// replaceText swaps what follows the checkbox, keeping the indentation, the
// bullet, the marker and any trailing carriage return — the same surgical
// contract replaceMarker keeps in the other direction.
func replaceText(line, text string) string {
	open := strings.Index(line, "[")
	if open < 0 || open+3 >= len(line) || line[open+2] != ']' || line[open+3] != ' ' {
		return line
	}
	if strings.HasSuffix(line, "\r") {
		text += "\r"
	}
	return line[:open+4] + text
}

// checklistLineIndexes returns the line numbers of the checkboxes belonging to a
// section, in order. Indexes are per-section, so a definition-of-done index can
// never address a checkbox that lives under some other heading.
func checklistLineIndexes(lines []string, sec Section) []int {
	return itemLines(lines, scanSections(lines), sec)
}

// itemLines is checklistLineIndexes for a body already walked.
func itemLines(lines []string, walk []sectionLine, sec Section) []int {
	var out []int
	for n, line := range lines {
		if walk[n].heading || !walk[n].in.has(sec) {
			continue
		}
		if _, ok := parseCheckbox(strings.TrimSpace(line)); ok {
			out = append(out, n)
		}
	}
	return out
}

// replaceMarker swaps the character between the brackets, leaving the rest of the
// line — indentation, bullet style, text, and any trailing carriage return —
// exactly as it was.
func replaceMarker(line string, st State) string {
	open := strings.Index(line, "[")
	if open < 0 || open+2 >= len(line) || line[open+2] != ']' {
		return line
	}
	return line[:open+1] + st.Marker() + line[open+2:]
}

// AddItem appends a checklist item to a section, creating the section if the
// ticket has no such heading.
//
// This exists because there was no way to write a plan at all: frontmatter is
// set with SetScalar and the body was only editable by hand, so the lane whose
// entire output is a Plan checklist had no means to produce one. Appending to
// the end of the file is not the same thing — a checkbox only counts inside its
// heading, and the end of the file is usually some other section.
func AddItem(body string, sec Section, text string) (string, error) {
	text = strings.TrimSpace(toLF(text))
	if text == "" {
		return "", fmt.Errorf("an empty checklist item says nothing; give it text")
	}
	// Its further lines are indented, or a later paragraph would be no part of
	// it and the next item would land in front.
	text = indentMore(text)
	lines := strings.Split(body, "\n")
	idx := checklistLineIndexes(lines, sec)

	// After the last existing item, so order is the order they were added.
	if len(idx) > 0 {
		// Below all of it: a new item between the last one and its second line,
		// or its proof, would take that line for its own.
		at := itemEnd(lines, idx[len(idx)-1])
		out := append([]string{}, lines[:at]...)
		out = append(out, "- [ ] "+text)
		out = append(out, lines[at:]...)
		return strings.Join(out, "\n"), nil
	}

	// No items yet: find the heading and put it just inside.
	if at := sectionHeadingLine(lines, sec); at >= 0 {
		insert := at + 1
		// Skip a blank line and any prose sitting under the heading, so the item
		// lands below the section's own description rather than above it.
		for insert < len(lines) {
			t := strings.TrimSpace(lines[insert])
			if t != "" && !strings.HasPrefix(t, "<") {
				break
			}
			insert = hintEnd(lines, insert)
		}
		out := append([]string{}, lines[:insert]...)
		out = append(out, "- [ ] "+text, "")
		out = append(out, lines[insert:]...)
		return strings.Join(out, "\n"), nil
	}

	// No such section at all: add one at the end.
	heading := "## Definition of Done"
	switch sec {
	case SectionPlan:
		heading = "## Plan"
	case SectionOptions:
		heading = "## Options"
	case SectionAfterDone:
		heading = "## After done"
	}
	trimmed := strings.TrimRight(body, "\n")
	return trimmed + "\n\n" + heading + "\n\n- [ ] " + text + "\n", nil
}

// indentMore indents the further lines of a text that becomes one list item, so
// that each of them stays part of it.
func indentMore(text string) string {
	more := strings.Split(text, "\n")
	for i, line := range more {
		if i > 0 && strings.TrimSpace(line) != "" && line[0] != ' ' && line[0] != '\t' {
			more[i] = "  " + line
		}
	}
	return strings.Join(more, "\n")
}

// itemEnd is the line behind the checklist item that starts at line n. As
// markdown has it, what follows without a blank line belongs to the item, and
// so does what is indented behind one; a heading or another list item does not.
func itemEnd(lines []string, n int) int {
	walk := scanSections(lines)
	end := n + 1
	for i := n + 1; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		_, box := parseCheckbox(line)
		indented := lines[i][0] == ' ' || lines[i][0] == '\t'
		bullet := strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "* ") || strings.HasPrefix(line, "+ ")
		// An indented heading that keeps the item's section is part of the item.
		leaves := walk[i].heading && (!indented || walk[i].in&walk[n].in != walk[n].in)
		if box || leaves || !indented && (bullet || i > end) {
			break
		}
		end = i + 1
	}
	return end
}

// hintEnd is the line behind the <...> or <!-- --> that starts at line n; the
// next line when nothing closes it before the section ends.
func hintEnd(lines []string, n int) int {
	t := strings.TrimSpace(lines[n])
	mark := ">"
	if strings.HasPrefix(t, "<!--") {
		mark = "-->"
	} else if t == "" {
		return n + 1
	}
	walk := scanSections(lines)
	for i := n; i < len(lines) && (i == n || !walk[i].heading); i++ {
		if strings.HasSuffix(strings.TrimSpace(lines[i]), mark) {
			return i + 1
		}
	}
	return n + 1
}

func sectionHeadingLine(lines []string, sec Section) int {
	for n, line := range scanSections(lines) {
		if line.heading && line.in.has(sec) {
			return n
		}
	}
	return -1
}
