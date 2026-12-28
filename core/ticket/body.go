package ticket

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// BodyOption is one entry in a new ticket's Options checklist.
type BodyOption struct {
	Name   string
	Ticked bool
}

// planPlaceholder is the line a new ticket carries under Plan. The views leave
// it out; it stays in the file after steps are added.
const planPlaceholder = "<Steps, in order — filled in by the pre-process step, or by you.>"

// NewBody is the starting shape of a ticket's markdown, shared by the CLI and
// the TUI so a ticket created either way looks the same.
//
// options is resolved by the caller (core/ticket must not import core/lane,
// which itself imports core/ticket) from the installed lanes'
// requires-option fields, with a per-user default board deciding which ones
// start ticked. Passing nil options reproduces today's two-option shape with
// nothing ticked — the regression baseline this function must not silently
// drift from.
func NewBody(title string, dod []string, options []BodyOption) string {
	var b strings.Builder
	b.WriteString("# " + title + "\n\n")
	b.WriteString("## Definition of Done\n\n")
	// Several criteria are several boxes. One box per criterion is the whole
	// point: the terminal lane's gate counts boxes, so criteria folded into one
	// line are criteria the gate cannot check separately, and a ticket created
	// with six of them used to arrive carrying one.
	wrote := false
	for _, item := range dod {
		if strings.TrimSpace(item) == "" {
			continue
		}
		b.WriteString("- [ ] " + strings.TrimSpace(item) + "\n")
		wrote = true
	}
	if !wrote {
		b.WriteString("- [ ] <A checkable statement, readable by someone who was not here>\n")
	}
	// Options turn steps on and off for this one ticket. Unticked by default:
	// most tickets need neither a brainstorm nor a separate planning pass, and
	// a step every ticket must traverse stops being a decision and becomes
	// ceremony. They are listed anyway, because an option nobody knows exists
	// is one nobody ticks. A per-user default board can pre-tick one, which is
	// what turns "always brainstorm" into a setting rather than a habit.
	b.WriteString("\n## Options\n\n")
	for _, o := range options {
		mark := " "
		if o.Ticked {
			mark = "x"
		}
		b.WriteString("- [" + mark + "] " + o.Name + "\n")
	}

	// The Plan is how the work will be done, as opposed to the criteria for
	// accepting it. It is seeded empty rather than omitted: a heading that is
	// already there gets filled in, and one that has to be remembered does not.
	// The heading is seeded but deliberately holds no checkbox. A placeholder
	// item would count as a plan, which would make the pre-process lane's
	// promise to produce one satisfied by every ticket the moment it is created.
	b.WriteString("\n## Plan\n\n")
	b.WriteString(planPlaceholder + "\n")
	// "Progress", not "Notes": this is where 'jaira note' appends its
	// timestamped entries, and seeding the same heading the writer targets is
	// what keeps them landing here instead of in a second section at the end
	// of the file. A human wanting free-form notes can add their own heading.
	b.WriteString("\n## Progress\n\n")
	return b.String()
}

// NoteHeading is the body section progress notes live under.
//
// Notes go in the ticket body rather than a sidecar file on purpose: a separate
// memory file would be one more thing to lose, would not travel with the ticket
// through git, and could drift out of sync with it.
const NoteHeading = "## Progress"

// AppendNote adds one timestamped note under the Progress heading, creating the
// heading if the body has none.
//
// It lives here rather than in the command that types notes because it now has
// two callers — a person writing one, and a take-over recording that it
// happened — and two copies of "where does a note go" would eventually disagree
// about the answer.
func AppendNote(d *Doc, text string, now time.Time, who string) error {
	text = strings.TrimSpace(toLF(text))
	if text == "" {
		return errors.New("ticket: a note with no text records nothing")
	}
	// A "## " at the start of a line would end the Progress section, and the head of
	// a pasted note would start one of its own, by whoever it names. Indented, both
	// are text of this note.
	text = noteBreak.ReplaceAllString(text, "  $0")
	entry := fmt.Sprintf("- **%s · %s** — %s", now.UTC().Format("2006-01-02 15:04"), who, text)
	body := d.Body()
	if _, end, ok := noteSpan(body); ok {
		// Append under the existing heading, after anything already there, and
		// before whatever section follows it.
		body = strings.TrimRight(body[:end], "\n") + "\n" + entry + "\n" + body[end:]
	} else {
		body = strings.TrimRight(body, "\n") + "\n\n" + NoteHeading + "\n\n" + entry + "\n"
	}
	d.SetBody(body)
	return nil
}

// noteSpan finds the Progress section of a body: the text after the heading
// is body[start:end], and end is where the next "## " section begins (or the
// end of the body). ok is false when there is no Progress heading. The heading
// is a whole line, trailing blanks aside: "### Progress so far" and
// "## Progress notes" are other sections. start is just past the heading
// text, so StripNotes can cut back from it by len(NoteHeading).
func noteSpan(body string) (start, end int, ok bool) {
	loc := noteHeadingLine.FindStringIndex(body)
	if loc == nil {
		return 0, 0, false
	}
	start = loc[0] + len(NoteHeading)
	end = len(body)
	if next := strings.Index(body[start:], "\n## "); next >= 0 {
		end = start + next
	}
	return start, end, true
}

var noteHeadingLine = regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(NoteHeading) + `[ \t\r]*$`)

// noteBreak is what ends a note where it starts a line (see Notes).
var noteBreak = regexp.MustCompile(`(?m)^## |` + noteStart.String())

// Note is one progress note as AppendNote wrote it.
type Note struct {
	At     time.Time
	Author string
	// Text is everything after the heading, continuation lines included,
	// verbatim: it is markdown a person wrote.
	Text string
	// Raw is the whole entry, heading included, as it stands in the body.
	Raw string
}

// noteStart is where one note starts: its dated, bold heading. Every line up
// to the next one belongs to it, whatever it starts with — a continuation
// line reading "#79 ..." or "- a list" is still the same note.
var noteStart = regexp.MustCompile(`(?m)^- \*\*\d{4}-\d\d-\d\d \d\d:\d\d `)

// ReadsAsStructure reports whether the parser would take a line of a note for
// structure of the ticket: a section heading, a checklist item (any bracketed
// mark) or another note's heading. It is built on the parser's own steps — the
// section walk trims the line, asks HeadingText, and can also open Plan or
// Definition of Done on any '#' line naming one. So a line indented four spaces
// counts, "#plan" too, and "#79 is the cause" stays a plain line.
func ReadsAsStructure(line string) bool {
	line = strings.TrimSpace(line)
	if _, ok := parseCheckbox(line); ok || noteStart.MatchString(line) {
		return true
	}
	_, heading := HeadingText(line)
	return heading || strings.HasPrefix(line, "#") && sectionsNamed(line)&held != 0
}

// noteHead is the heading AppendNote writes: "- **<date> <time> · <who>** — ".
var noteHead = regexp.MustCompile(`^- \*\*(\d{4}-\d\d-\d\d \d\d:\d\d) · (.*?)\*\* — `)

// Notes reads the progress notes back out of a body, oldest first, the order
// AppendNote adds them in. Text before the first note is not a note, and the
// section ends at the next heading. A dated entry written by hand in another
// shape still counts as a note; it just has no author, and its Text is Raw.
func Notes(body string) []Note {
	start, end, ok := noteSpan(body)
	if !ok {
		return nil
	}
	section := body[start:end]
	starts := noteStart.FindAllStringIndex(section, -1)
	out := make([]Note, 0, len(starts))
	for i, at := range starts {
		end := len(section)
		if i+1 < len(starts) {
			end = starts[i+1][0]
		}
		n := Note{Raw: strings.TrimSpace(section[at[0]:end])}
		n.Text = n.Raw
		if m := noteHead.FindStringSubmatchIndex(n.Raw); m != nil {
			n.At, _ = time.Parse("2006-01-02 15:04", n.Raw[m[2]:m[3]])
			n.Author = n.Raw[m[4]:m[5]]
			n.Text = strings.TrimSpace(n.Raw[m[1]:])
		}
		out = append(out, n)
	}
	return out
}
