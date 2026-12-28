// Package epic holds the features a board is built out of: a description for a
// person and the tickets that make it up, kept on a ref of its own,
// refs/jaira/epics/<name>, and nowhere else.
//
// An epic is not a ticket. It has no definition of done, runs through no lane
// and is worked by no agent — it is a description plus a list. Nor is it a
// milestone: a milestone is a round of work, an epic a feature that rounds may
// build. What is unfinished stays in the milestone or the epic that holds it.
//
// The member list is in the epic, never on the tickets. Sorting a ticket into
// an epic therefore writes the epic's ref alone, and never the ref of a ticket
// an agent may be working at that very moment — so the two cannot conflict.
//
// There is no working file. The ref is read directly, and an edit that has not
// reached the remote yet is read back out of the outbox, which is the only copy
// of it. Both are behind the Refs interface, so nothing in here talks to git.
//
// The file the ref carries is read and written the way a milestone file is:
// frontmatter for the facts, one "- <ticket id>" line per member below it, and
// every other line kept verbatim across a write, so a person may edit it by
// hand and read it in a diff.
//
// A finished epic is closed, never deleted: "status: closed" in its
// frontmatter, the way a filed milestone says "status: filed". The ref stays,
// so every clone reads the closing on its next fetch and 'jaira epic reopen'
// has something to take back. A closed epic takes no new tickets unless asked
// with force, and drops out of the default listings.
package epic

import (
	"cmp"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/link"
	"github.com/BeMuCa/jaira/core/milestone"
	"github.com/BeMuCa/jaira/core/tag"
	"github.com/BeMuCa/jaira/core/ticket"
)

// lockName keys the store lock every epic write is made under. One name for
// all of them: creating an epic has to check that the name is free, and two
// creations of one name at once must not both find it so.
const lockName = "epics"

// ErrNoRefs means the board has nowhere to keep an epic: no repository or no
// remote. Epics live on refs only, so there is no local fallback to offer.
var ErrNoRefs = errors.New("epics live on git refs, and this board has no repository with a remote")

// ErrNotFound means no epic of that name exists.
var ErrNotFound = errors.New("no such epic")

// ErrExists means an epic of that name exists already.
var ErrExists = errors.New("epic exists already")

// ErrClosed means a ticket was to be put into a closed epic without force.
// Nothing was written.
var ErrClosed = errors.New("epic is closed")

// ErrUnfinished means an epic was to be closed while tickets counted towards
// it are not finished, without force. Nothing was written.
var ErrUnfinished = errors.New("epic has unfinished tickets")

// closedStatus is the frontmatter value that marks an epic closed. Any other
// value, or none, is an open epic.
const closedStatus = "closed"

// Refs is where epics are kept. *refsync.Syncer implements it; a test can
// hand in a map.
type Refs interface {
	// EpicNames lists every epic, unsent ones included.
	EpicNames() ([]string, error)
	// EpicContent reads one epic: an unsent write if there is one, else the
	// local ref. A missing epic wraps ErrNotFound.
	EpicContent(name string) ([]byte, error)
	// RecordEpic queues an epic's whole content for its ref.
	RecordEpic(name string, content []byte) error
}

// NormalizeName turns a written epic name into the form it is stored under:
// lowercase kebab, the tag rules. The name is a ref path segment and the name
// of the file inside the ref, so it has to be safe in both.
func NormalizeName(raw string) (string, bool, error) {
	name, changed, err := tag.Normalize(raw)
	if err != nil {
		return "", false, fmt.Errorf("epic name %q: %w", raw, err)
	}
	return name, changed, nil
}

// Epic is one epic as it was read: every line kept verbatim beside the facts
// parsed out of them.
type Epic struct {
	Name        string
	Title       string
	Description string
	CreatedAt   time.Time
	// Closed is "status: closed" in the frontmatter.
	Closed bool

	lines    []string
	members  []string
	external []External
}

// Label is how a message names the epic: its title, which a person reads,
// with the name beside it, which a person types into a command — "Web 0.2"
// (web-0-2). An epic whose title is its name is named once.
func (e *Epic) Label() string {
	if e.Title == "" || e.Title == e.Name {
		return fmt.Sprintf("%q", e.Name)
	}
	return fmt.Sprintf("%q (%s)", e.Title, e.Name)
}

// LabelOf is Label for an epic known by name only, as an error path has it.
// An epic that cannot be read is named by its name.
func LabelOf(r Refs, name string) string {
	if e, err := Load(r, name); err == nil {
		return e.Label()
	}
	return fmt.Sprintf("%q", name)
}

// Members lists the ticket ids this epic holds, in file order.
func (e *Epic) Members() []string { return append([]string(nil), e.members...) }

// Has reports whether a ticket id is a member.
func (e *Epic) Has(id string) bool { return slices.Contains(e.members, id) }

// Add appends one member line. A ticket already in the epic is left where it
// is: re-adding must not reorder a list somebody arranged by hand.
func (e *Epic) Add(id string) bool {
	if e.Has(id) {
		return false
	}
	e.lines = append(e.lines, "- "+id)
	e.members = append(e.members, id)
	return true
}

// Remove drops a member's line, keeping everything around it.
func (e *Epic) Remove(id string) bool {
	if !e.Has(id) {
		return false
	}
	e.lines = slices.DeleteFunc(slices.Clone(e.lines), func(line string) bool {
		got, ok := milestone.ParseMember(line)
		return ok && got == id
	})
	e.members = slices.DeleteFunc(slices.Clone(e.members), func(got string) bool { return got == id })
	return true
}

// New builds an epic that has never been written.
func New(name, title, description string, now time.Time) *Epic {
	if title == "" {
		title = name
	}
	e := &Epic{Name: name, Title: title, Description: description, CreatedAt: now}
	e.lines = []string{
		"---",
		"title: " + oneLine(title),
		"description: " + oneLine(description),
		"created-at: " + now.UTC().Format(time.RFC3339),
		"---",
		"",
		"# " + oneLine(title),
		"",
		"<!-- One ticket id per line. Tickets that follow on from one of these",
		"     (follows: or parent:) count towards the epic without a line. -->",
		"",
	}
	return e
}

// oneLine keeps a frontmatter value on its line: a newline in it would end the
// value and start a line nothing parses.
func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// FromBytes reads an epic out of what its ref carries. The name comes from the
// ref, never from the content: a name inside the file would be a second truth
// that an edit could make disagree with the ref it lies on.
func FromBytes(name string, content []byte) *Epic {
	e := &Epic{Name: name}
	if s := strings.TrimSuffix(string(content), "\n"); s != "" {
		e.lines = strings.Split(s, "\n")
	}
	end, hasFront := e.frontEnd()
	inExternal := false
	for i, line := range e.lines {
		if hasFront && i <= end {
			if i == 0 || i == end {
				continue
			}
			if inExternal && isItem(line) {
				if x, ok := parseItem(strings.TrimPrefix(strings.TrimSpace(line), "-")); ok && !e.HasExternal(x.Key) {
					e.external = append(e.external, x)
				}
				continue
			}
			inExternal = false
			key, value, ok := strings.Cut(strings.TrimSpace(line), ":")
			if !ok {
				continue
			}
			value = strings.TrimSpace(value)
			switch strings.TrimSpace(key) {
			case "title":
				e.Title = value
			case "description":
				e.Description = value
			case "created-at":
				if t, err := time.Parse(time.RFC3339, value); err == nil {
					e.CreatedAt = t
				}
			case "status":
				e.Closed = value == closedStatus
			case externalField:
				// A key written on the line itself, the way a person might
				// type one by hand, is read as the list's first item.
				inExternal = true
				if x, ok := parseItem(value); ok && value != "[]" {
					e.external = append(e.external, x)
				}
			}
			continue
		}
		if id, ok := milestone.ParseMember(line); ok && !e.Has(id) {
			e.members = append(e.members, id)
		}
	}
	if e.Title == "" {
		e.Title = name
	}
	return e
}

// frontEnd reports where the frontmatter closes; it is one only when the file
// opens with the fence.
func (e *Epic) frontEnd() (int, bool) {
	if len(e.lines) == 0 || strings.TrimSpace(e.lines[0]) != "---" {
		return 0, false
	}
	for i := 1; i < len(e.lines); i++ {
		if strings.TrimSpace(e.lines[i]) == "---" {
			return i, true
		}
	}
	return 0, false
}

// setField writes or replaces one frontmatter line and touches nothing else.
func (e *Epic) setField(key, value string) {
	value = oneLine(value)
	end, hasFront := e.frontEnd()
	if !hasFront {
		e.lines = append([]string{"---", key + ": " + value, "---", ""}, e.lines...)
		return
	}
	e.lines = slices.Clone(e.lines)
	for i := 1; i < end; i++ {
		k, _, ok := strings.Cut(strings.TrimSpace(e.lines[i]), ":")
		if ok && strings.TrimSpace(k) == key {
			e.lines[i] = key + ": " + value
			return
		}
	}
	e.lines = slices.Insert(e.lines, end, key+": "+value)
}

// dropField removes one frontmatter line and touches nothing else.
func (e *Epic) dropField(key string) {
	end, hasFront := e.frontEnd()
	if !hasFront {
		return
	}
	for i := 1; i < end; i++ {
		k, _, ok := strings.Cut(strings.TrimSpace(e.lines[i]), ":")
		if ok && strings.TrimSpace(k) == key {
			e.lines = slices.Delete(slices.Clone(e.lines), i, i+1)
			return
		}
	}
}

// setClosed writes the closed state into the frontmatter. Reopening takes the
// status line out rather than writing "open": no line is what an epic that was
// never closed has, so a reopened one reads the same in a diff.
func (e *Epic) setClosed(closed bool) {
	e.Closed = closed
	if closed {
		e.setField("status", closedStatus)
	} else {
		e.dropField("status")
	}
}

// bodyStart is the first line below the frontmatter: where the text a person
// reads begins.
func (e *Epic) bodyStart() int {
	if end, ok := e.frontEnd(); ok {
		return end + 1
	}
	return 0
}

// Body is the markdown below the frontmatter, every member line taken out and
// the blank lines around it trimmed: the text a person wrote about the
// feature. The member lines are the list, and the list is edited with Add and
// Remove, not as text.
func (e *Epic) Body() string {
	var text []string
	for _, line := range e.lines[e.bodyStart():] {
		if _, ok := milestone.ParseMember(line); !ok {
			text = append(text, line)
		}
	}
	return trimBlank(text)
}

// SetBody replaces the text below the frontmatter. The member lines are kept
// verbatim and in their order, after the new text: whatever the text says, the
// list is what it was.
func (e *Epic) SetBody(text string) {
	start := e.bodyStart()
	lines := slices.Clone(e.lines[:start])
	if start > 0 {
		lines = append(lines, "")
	}
	if text = cleanBody(text); text != "" {
		for _, line := range strings.Split(text, "\n") {
			lines = append(lines, asText(line))
		}
		lines = append(lines, "")
	}
	for _, line := range e.lines[start:] {
		if _, ok := milestone.ParseMember(line); ok {
			lines = append(lines, line)
		}
	}
	e.lines = lines
}

// asText keeps a line of text from being read as a member: "- <ticket id>"
// below the frontmatter is the list, so a list item in the text that starts
// with a full ticket id would put that ticket in the epic and vanish from the
// text. "* " is the same list item in markdown and no member line.
func asText(line string) string {
	if _, ok := milestone.ParseMember(line); ok {
		indent := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
		return indent + "* " + strings.TrimPrefix(strings.TrimLeft(line, " \t"), "- ")
	}
	return line
}

// titleLine finds the heading the text opens with when it is the title: New
// writes one. It is the one place that decides it, for retitle and for
// Merge, so a rename and a merge cannot disagree about which line it is.
func (e *Epic) titleLine() (int, bool) {
	for i := e.bodyStart(); i < len(e.lines); i++ {
		line := strings.TrimSpace(e.lines[i])
		if line == "" {
			continue
		}
		heading, ok := strings.CutPrefix(line, "# ")
		return i, ok && oneLine(heading) == oneLine(e.Title)
	}
	return 0, false
}

// retitle renames that heading along with the title: a heading left on the
// old name would contradict the title above it. A heading a person changed is
// theirs and stays. Call it before the title changes.
func (e *Epic) retitle(title string) {
	if i, ok := e.titleLine(); ok {
		e.lines = slices.Clone(e.lines)
		e.lines[i] = "# " + oneLine(title)
	}
}

// comment is an HTML comment, over as many lines as it runs.
var comment = regexp.MustCompile(`(?s)<!--.*?-->`)

// gap is the run of blank lines a dropped comment leaves.
var gap = regexp.MustCompile(`\n{3,}`)

// Text is the body as a person reads it beside the title: the heading that
// only repeats the title and the comments meant for whoever edits the file
// left out. Body is what an editor gets, so that a round trip keeps them.
func (e *Epic) Text() string {
	c := *e
	if i, ok := e.titleLine(); ok {
		c.lines = slices.Delete(slices.Clone(e.lines), i, i+1)
	}
	return cleanBody(gap.ReplaceAllString(comment.ReplaceAllString(c.Body(), ""), "\n\n"))
}

// cleanBody is a text as Body would read it back: a form's line endings made
// plain and the blank lines around it dropped.
func cleanBody(text string) string {
	return trimBlank(strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n"))
}

func trimBlank(lines []string) string {
	for len(lines) > 0 && strings.TrimSpace(lines[0]) == "" {
		lines = lines[1:]
	}
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	return strings.Join(lines, "\n")
}

// Bytes renders the epic as the file its ref carries.
func (e *Epic) Bytes() []byte {
	var b strings.Builder
	for _, l := range e.lines {
		b.WriteString(l)
		b.WriteByte('\n')
	}
	return []byte(b.String())
}

// Merge rebases an edit that lost the race for the ref. base is what the edit
// started from, ours the edit, theirs what the remote holds now. The result is
// theirs with our member additions and removals applied, and our title,
// description and text where we changed them — so two people sorting tickets
// into one epic at once both get their tickets in, and nobody's hand edit is
// lost.
//
// Where both sides changed the same field to different values, ours is kept
// and theirs goes below the text in a marked block, for a person to merge by
// hand: a person's text has no right answer a machine can pick, and dropping
// either side would lose what somebody wrote without anybody knowing.
func Merge(name string, base, ours, theirs []byte) []byte {
	b, o := FromBytes(name, base), FromBytes(name, ours)
	out := FromBytes(name, theirs)
	t := out.Fields()
	for _, id := range o.members {
		if !b.Has(id) {
			out.Add(id)
		}
	}
	for _, id := range b.members {
		if !o.Has(id) {
			out.Remove(id)
		}
	}
	var clashes []string
	pick := func(field, base, ours, theirs string) string {
		if ours == base {
			return theirs
		}
		if theirs != base && theirs != ours {
			clashes = append(clashes, clash(field, strings.Replace(theirs, titleMark, "# "+t.Title, 1)))
		}
		return ours
	}
	title := pick("title", b.Title, o.Title, t.Title)
	description := pick("description", b.Description, o.Description, t.Description)
	text := pick("text", b.plain(), o.plain(), out.plain())
	if rest, ok := strings.CutPrefix(text, titleMark); ok {
		text = "# " + title + rest
	}
	if len(clashes) > 0 {
		text = strings.Join(append([]string{text}, clashes...), "\n\n")
	}
	if title != t.Title {
		out.Title = title
		out.setField("title", title)
	}
	if description != t.Description {
		out.Description = description
		out.setField("description", description)
	}
	if text != t.Body {
		out.SetBody(text)
	}
	// Closing is one bit, so there is nothing to put beside it for a person:
	// the side that changed it wins, and when both did they agree or ours
	// was the later word.
	if o.Closed != b.Closed && o.Closed != out.Closed {
		out.setClosed(o.Closed)
	}
	// The keys merge like the members: what we added or relinked goes onto
	// theirs, what we took out comes off it.
	keys := false
	for _, x := range o.external {
		if !slices.Contains(b.external, x) {
			keys = out.putExternal(x) || keys
		}
	}
	for _, x := range b.external {
		if !o.HasExternal(x.Key) {
			keys = out.dropExternal(x.Key) || keys
		}
	}
	if keys {
		out.writeExternal()
	}
	return out.Bytes()
}

// titleMark stands in for a heading that is the epic's own title while two
// texts are compared, so that a retitle, which renames that heading, is no
// edit of the text: a new title on one clone and a new paragraph on the other
// do not clash over a line only one of them meant to touch.
const titleMark = "# \x00"

// plain is the text with a heading that is the title made neutral.
func (e *Epic) plain() string {
	i, ok := e.titleLine()
	if !ok {
		return e.Body()
	}
	c := *e
	c.lines = slices.Clone(e.lines)
	c.lines[i] = titleMark
	return c.Body()
}

// clash marks what the other side wrote into a field both sides changed. The
// comment lines find it in a diff; the bold line says it on the page, which
// shows no comment.
func clash(field, theirs string) string {
	if theirs == "" {
		theirs = "(empty)"
	}
	return "<!-- jaira: changed at the same time -->\n" +
		"**Changed at the same time on another clone. Their " + field + " was:**\n\n" +
		theirs + "\n\n" +
		"<!-- jaira: end of the other clone's " + field + ". Merge it into the epic by hand, then delete this block. -->"
}

// ErrChanged means the epic was changed since the editor read it, in a field
// the editor meant to change. Nothing was written.
var ErrChanged = errors.New("epic changed since it was read")

// ErrNoTitle means an edit would leave the epic without a title; the name is
// not one, it is where the epic is kept.
var ErrNoTitle = errors.New("an epic's title cannot be empty")

// Fields are what a person writes about an epic: the title, the one-line
// description and the text below them.
type Fields struct {
	Title, Description, Body string
}

// Fields reads the three back.
func (e *Epic) Fields() Fields {
	return Fields{Title: e.Title, Description: e.Description, Body: e.Body()}
}

// Patch is an edit of an epic: a nil field is left as it is.
type Patch struct {
	Title, Description, Body *string
	// AddExternal puts keys on the epic, a key it carries already getting
	// the new URL; DropExternal takes keys off, in any case. Both are
	// changes rather than a new list, so two people adding a key each at
	// once both get theirs, and neither needs Base.
	AddExternal  []External
	DropExternal []string
	// Base is what the editor read before it changed anything; nil writes
	// onto whatever is there. With it, a field the patch changes that is no
	// longer what Base says refuses the whole write with ErrChanged, so an
	// editor that sat open while somebody else saved cannot overwrite them.
	Base *Fields
}

// Set rewrites an epic's title, description and text, in one write of its ref
// and leaving its members as they are. It returns the epic as it stands
// afterwards and whether anything was written.
func Set(s *ticket.Store, r Refs, name string, p Patch) (*Epic, bool, error) {
	var written bool
	e, err := edit(s, r, name, func(e *Epic) (bool, error) {
		now := e.Fields()
		if b := p.Base; b != nil {
			if p.Title != nil && now.Title != b.Title ||
				p.Description != nil && now.Description != b.Description ||
				p.Body != nil && now.Body != b.Body {
				return false, fmt.Errorf("%w: %s", ErrChanged, name)
			}
		}
		if p.Title != nil && oneLine(*p.Title) == "" {
			return false, ErrNoTitle
		}
		// The text goes first and the title after it, so a heading that
		// still carries the old title is renamed whether the text came
		// along or not. A form sends the text back as it read it; that is
		// no new text and leaves the member lines where they are.
		if p.Body != nil && cleanBody(*p.Body) != now.Body {
			e.SetBody(*p.Body)
		}
		if p.Title != nil {
			if title := oneLine(*p.Title); title != e.Title {
				e.retitle(title)
				e.Title = title
				e.setField("title", title)
			}
		}
		if p.Description != nil {
			if d := oneLine(*p.Description); d != e.Description {
				e.Description = d
				e.setField("description", d)
			}
		}
		keys := false
		for _, key := range p.DropExternal {
			keys = e.dropExternal(key) || keys
		}
		for _, x := range p.AddExternal {
			keys = e.putExternal(x) || keys
		}
		if keys {
			e.writeExternal()
		}
		written = keys || e.Fields() != now
		return written, nil
	})
	return e, written, err
}

// Load reads one epic.
func Load(r Refs, name string) (*Epic, error) {
	if r == nil {
		return nil, ErrNoRefs
	}
	content, err := r.EpicContent(name)
	if err != nil {
		return nil, err
	}
	return FromBytes(name, content), nil
}

// LoadAll reads every epic, sorted by name. An epic whose ref cannot be read is
// skipped rather than failing the listing.
func LoadAll(r Refs) ([]*Epic, error) {
	if r == nil {
		return nil, ErrNoRefs
	}
	names, err := r.EpicNames()
	if err != nil {
		return nil, err
	}
	var out []*Epic
	for _, name := range names {
		if e, err := Load(r, name); err == nil {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// Create writes a new epic with its first members and external keys. The name
// must be normalized already, and ids must be full ticket ids.
func Create(s *ticket.Store, r Refs, name, title, description string, ids []string, external ...External) (*Epic, error) {
	if r == nil {
		return nil, ErrNoRefs
	}
	unlock, err := s.Lock(lockName)
	if err != nil {
		return nil, err
	}
	defer unlock()
	if _, err := r.EpicContent(name); err == nil {
		return nil, fmt.Errorf("%w: %s", ErrExists, name)
	} else if !errors.Is(err, ErrNotFound) {
		return nil, err
	}
	e := New(name, title, description, time.Now())
	for _, id := range ids {
		e.Add(id)
	}
	for _, x := range external {
		e.putExternal(x)
	}
	e.writeExternal()
	if err := r.RecordEpic(name, e.Bytes()); err != nil {
		return nil, err
	}
	return e, nil
}

// Assign puts tickets into an epic (add) or takes them out, in one write of the
// epic's ref and of nothing else. It returns the epic as written and the ids
// that actually changed; nothing is written when none did. ids must be full
// ticket ids.
//
// A closed epic refuses a new member with ErrClosed unless force is set, and
// stays closed when it is: putting a straggler into a finished feature is a
// correction, not a reopening. Taking a ticket out is never refused.
func Assign(s *ticket.Store, r Refs, name string, ids []string, add, force bool) (*Epic, []string, error) {
	var changed []string
	e, err := edit(s, r, name, func(e *Epic) (bool, error) {
		if add && e.Closed && !force {
			if slices.ContainsFunc(ids, func(id string) bool { return !e.Has(id) }) {
				return false, fmt.Errorf("%w: %s", ErrClosed, name)
			}
		}
		for _, id := range ids {
			var ok bool
			if add {
				ok = e.Add(id)
			} else {
				ok = e.Remove(id)
			}
			if ok {
				changed = append(changed, id)
			}
		}
		return len(changed) > 0, nil
	})
	if err != nil {
		return nil, nil, err
	}
	return e, changed, nil
}

// Close marks an epic closed, in one write of its ref. An epic that still
// counts an unfinished ticket — a member or a follow-up, as Count says — is
// refused with ErrUnfinished unless force is set. It returns the epic and
// whether anything was written; closing a closed epic writes nothing.
func Close(s *ticket.Store, r Refs, name string, ix *link.Index, force bool) (*Epic, bool, error) {
	var written bool
	e, err := edit(s, r, name, func(e *Epic) (bool, error) {
		if e.Closed {
			return false, nil
		}
		if p := Count(e, ix); p.Done < p.Total && !force {
			return false, fmt.Errorf("%w: %d of %d ticket(s) of %s are not finished", ErrUnfinished, p.Total-p.Done, p.Total, e.Label())
		}
		e.setClosed(true)
		written = true
		return true, nil
	})
	return e, written, err
}

// Reopen takes the closing back, in one write of its ref. It returns the epic
// and whether anything was written; an open epic writes nothing.
func Reopen(s *ticket.Store, r Refs, name string) (*Epic, bool, error) {
	var written bool
	e, err := edit(s, r, name, func(e *Epic) (bool, error) {
		if !e.Closed {
			return false, nil
		}
		e.setClosed(false)
		written = true
		return true, nil
	})
	return e, written, err
}

// edit is one change of an existing epic under the epics lock: read it, let
// change apply itself, and write the ref only when change says it changed
// something. A change that fails writes nothing.
func edit(s *ticket.Store, r Refs, name string, change func(*Epic) (bool, error)) (*Epic, error) {
	if r == nil {
		return nil, ErrNoRefs
	}
	unlock, err := s.Lock(lockName)
	if err != nil {
		return nil, err
	}
	defer unlock()
	e, err := Load(r, name)
	if err != nil {
		return nil, err
	}
	changed, err := change(e)
	if err != nil {
		return nil, err
	}
	if changed {
		if err := r.RecordEpic(name, e.Bytes()); err != nil {
			return nil, err
		}
	}
	return e, nil
}

// Ticket is one ticket counted towards an epic.
type Ticket struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Lane  string `json:"lane"`
	Done  bool   `json:"done"`
	// Direct is true for a member line, false for a ticket that counts
	// because it follows on from one (follows: or parent:).
	Direct bool `json:"direct"`
	// Via is, for a follow-up, the member it is counted through: the line
	// that would have to go to take it out of the epic. Empty for a member.
	Via string `json:"via,omitempty"`
}

// Progress is how far an epic is.
type Progress struct {
	Done    int      `json:"done"`
	Total   int      `json:"total"`
	Tickets []Ticket `json:"tickets"`
}

// Names says which epics count each ticket, by ticket id, as 'epic show'
// counts them: members and what follows or hangs under them. A ticket no epic
// counts has no key; epics that cannot be read give an empty map.
func Names(r Refs, ix *link.Index) map[string][]string {
	names := map[string][]string{}
	epics, err := LoadAll(r)
	if err != nil {
		return names
	}
	for _, e := range epics {
		for _, t := range Count(e, ix).Tickets {
			names[t.ID] = append(names[t.ID], e.Name)
		}
	}
	return names
}

// Count says how far an epic is: its members, plus every ticket that follows
// on from one of them through follows: or parent:, however many steps down,
// wherever it is filed. Done is the index's Satisfied — a terminal lane or the
// logbook — so the epic agrees with the gate about what finished means.
//
// Follow-ups count without a line because they appear while the work goes on:
// closing one ticket often opens two, and a list that had to be kept up by hand
// would always be behind.
func Count(e *Epic, ix *link.Index) Progress {
	members := e.Members()
	ids, via := covered(members, ix)
	p := Progress{Tickets: make([]Ticket, 0, len(ids))}
	for _, id := range ids {
		ref, _ := ix.Lookup(id)
		t := Ticket{ID: id, Title: ref.Title, Lane: ref.Lane, Done: ix.Satisfied(id), Direct: slices.Contains(members, id), Via: via[id]}
		if t.Done {
			p.Done++
		}
		p.Tickets = append(p.Tickets, t)
	}
	p.Total = len(p.Tickets)
	return p
}

// Covered expands a set of member ids by every ticket that follows on from one
// of them, transitively, members first in their order, follow-ups after in id
// order.
func Covered(members []string, ix *link.Index) []string {
	ids, _ := covered(members, ix)
	return ids
}

// covered is Covered, and for every follow-up the member it was reached
// from. A follow-up two members both reach is counted through the first.
func covered(members []string, ix *link.Index) ([]string, map[string]string) {
	kids := map[string][]string{}
	for _, t := range ix.All() {
		for _, up := range []string{t.Follows, t.Parent} {
			if up != "" && up != t.ID {
				kids[up] = append(kids[up], t.ID)
			}
		}
	}
	seen := map[string]bool{}
	via := map[string]string{}
	var out, queue []string
	for _, id := range members {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
			queue = append(queue, id)
		}
	}
	var follow []string
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		for _, kid := range kids[id] {
			if !seen[kid] {
				seen[kid] = true
				via[kid] = cmp.Or(via[id], id)
				follow = append(follow, kid)
				queue = append(queue, kid)
			}
		}
	}
	sort.Strings(follow)
	return append(out, follow...), via
}

// Unassigned returns the open tickets of a board that belong to no epic,
// neither by a member line nor by following on from a member. board is the
// listing the caller already has; tickets in a terminal lane are left out,
// since finished work needs no home.
func Unassigned(epics []*Epic, ix *link.Index, board []*ticket.Ticket) []*ticket.Ticket {
	var members []string
	for _, e := range epics {
		members = append(members, e.members...)
	}
	in := map[string]bool{}
	for _, id := range Covered(members, ix) {
		in[id] = true
	}
	var out []*ticket.Ticket
	for _, t := range board {
		if !in[t.ID] && !ix.Satisfied(t.ID) {
			out = append(out, t)
		}
	}
	return out
}
