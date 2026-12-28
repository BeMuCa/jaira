package cli

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
	"unicode"

	"github.com/BeMuCa/jaira/core/ticket"
)

// handoverPayload is the part of a --for-lane payload this file reads.
type handoverPayload struct {
	Handovers []struct {
		From, By, At, Text string
		New, Known         bool
	}
	HandoversNew int `json:"handovers_new"`
}

func forLaneHandovers(t *testing.T, dir, h string) handoverPayload {
	t.Helper()
	out, err := runCLI(t, dir, "show", h, "--for-lane", "in-progress", "--json")
	if err != nil {
		t.Fatalf("show --for-lane: %v\n%s", err, out)
	}
	var p handoverPayload
	if err := json.Unmarshal([]byte(out), &p); err != nil {
		t.Fatalf("payload: %v\n%s", err, out)
	}
	return p
}

// A handover is a note on the receiver; its lane input lists it, marks what
// came after the ticket's last move as new, and the move out of the lane
// names what came in while it was worked — DoD 2 and 3 of YA7KW7.
func TestHandoverReachesTheReceiversLaneAndAChangeIsSeen(t *testing.T) {
	t.Setenv("JAIRA_USER", "berk")
	dir := t.TempDir()
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	backend, err := s.Create(map[string]string{
		ticket.FieldID:    ticket.NewID(time.Date(2026, 9, 5, 8, 0, 0, 0, time.UTC)),
		ticket.FieldTitle: "backend: import endpoint", ticket.FieldStatus: "backlog",
	}, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	// The receiver already holds a handover written by hand weeks ago, in the
	// shape the command writes: it counts as one.
	old := "## Progress\n\n- **2026-09-01 10:00 · alex** — handover from " + ticket.Handle(backend.ID) + ": GET /api/old\n"
	ui, err := s.Create(map[string]string{
		ticket.FieldID:    ticket.NewID(time.Date(2026, 9, 5, 8, 1, 0, 0, time.UTC)),
		ticket.FieldTitle: "ui: import button", ticket.FieldStatus: "backlog",
		ticket.FieldGoal: "g", ticket.FieldContext: "c", ticket.FieldDoD: "d", ticket.FieldAssignee: "berk",
	}, nil, old)
	if err != nil {
		t.Fatal(err)
	}
	b, u := ticket.Handle(backend.ID), ticket.Handle(ui.ID)

	// Never moved since: everything it carries is new.
	p := forLaneHandovers(t, dir, u)
	if len(p.Handovers) != 1 || !p.Handovers[0].New || p.Handovers[0].From != b || p.HandoversNew != 1 {
		t.Fatalf("hand-written handover not read as one, or not new: %+v", p)
	}

	// Entering a lane marks what was there as seen.
	if out, err := runCLI(t, dir, "move", u, "--to", "todo"); err != nil {
		t.Fatalf("move: %v\n%s", err, out)
	}
	if p := forLaneHandovers(t, dir, u); p.HandoversNew != 0 || p.Handovers[0].New {
		t.Fatalf("a handover from before the move is still new: %+v", p)
	}

	// The touch point changes while the receiver works its lane.
	out, err := runCLI(t, dir, "tell", b, "--to", u, "POST /api/import, multipart, Antwort {key}")
	if err != nil {
		t.Fatalf("handover: %v\n%s", err, out)
	}
	p = forLaneHandovers(t, dir, u)
	if len(p.Handovers) != 2 || p.HandoversNew != 1 || p.Handovers[0].New || !p.Handovers[1].New ||
		p.Handovers[1].Text != "POST /api/import, multipart, Antwort {key}" || p.Handovers[1].By != "berk" {
		t.Fatalf("the changed touch point is not the one new handover: %+v", p)
	}
	text, err := runCLI(t, dir, "show", u, "--for-lane", "in-progress")
	if err != nil || !strings.Contains(text, "## Handovers") || !strings.Contains(text, "(new since this lane started): POST /api/import") {
		t.Fatalf("plain lane input does not mark the new handover: %v\n%s", err, text)
	}

	// The move out of the lane names it before the next lane builds on it,
	// and only it — on stderr, and in --json as new_handovers.
	out, err = runCLI(t, dir, "move", u, "--to", "backlog", "--json")
	if err != nil {
		t.Fatalf("move: %v\n%s", err, out)
	}
	if !strings.Contains(out, "new handover from "+b) || !strings.Contains(out, "POST /api/import") || strings.Contains(out, "GET /api/old") {
		t.Fatalf("the move does not name exactly the new handover:\n%s", out)
	}
	var moved struct {
		NewHandovers []struct{ From, Text string } `json:"new_handovers"`
	}
	if err := json.Unmarshal([]byte(out[strings.Index(out, "\n{")+1:]), &moved); err != nil {
		t.Fatalf("move --json: %v\n%s", err, out)
	}
	if len(moved.NewHandovers) != 1 || moved.NewHandovers[0].From != b {
		t.Fatalf("move --json does not carry the new handover: %+v\n%s", moved, out)
	}

	// A later gate's question, "how often did X hand over to Y", is a count
	// on Y.
	got, err := s.Load(ui.ID)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(ticket.Handovers(got.Body)); n != 2 {
		t.Fatalf("%d handovers on the receiver, want 2", n)
	}

	// The sender is untouched, and a ticket without handovers gets no stamp.
	if got, err := s.Load(backend.ID); err != nil || got.Doc().Has(ticket.FieldHandoversSeen) {
		t.Fatalf("the sender got a handovers-seen stamp (err %v)", err)
	}
}

func TestHandoverRefusesWhatHandsOverNothing(t *testing.T) {
	t.Setenv("JAIRA_USER", "berk")
	dir, id := dodTestStore(t)
	h := ticket.Handle(id)
	out, err := runCLI(t, dir, "create", "receiver", "--json")
	if err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	var created struct{ Handle string }
	if err := json.Unmarshal([]byte(out), &created); err != nil {
		t.Fatalf("create --json: %v\n%s", err, out)
	}
	rx := created.Handle
	for name, c := range map[string]struct {
		args []string
		code int
	}{
		"to itself":        {[]string{"tell", h, "--to", h, "x"}, ExitUsage},
		"no text":          {[]string{"tell", h, "--to", h}, ExitUsage},
		"no --to":          {[]string{"tell", h, "x"}, ExitUsage},
		"unknown sender":   {[]string{"tell", "ZZZZZZ", "--to", h, "x"}, ExitNotFound},
		"unknown target":   {[]string{"tell", h, "--to", "ZZZZZZ", "x"}, ExitNotFound},
		"unknown --ticket": {[]string{"tell", h, "--to", h, "--ticket", "ZZZZZZ"}, ExitNotFound},
		// Text that cleans to nothing is no text, checked before anything is
		// written - to a real receiver, so the refusal is not the self check.
		"control only": {[]string{"tell", h, "--to", rx, "\x1b\x07\x00\t"}, ExitUsage},
		"bidi only":    {[]string{"tell", h, "--to", rx, "\u202E\u2066\u202A"}, ExitUsage},
		"BOM only":     {[]string{"tell", h, "--to", rx, "\uFEFF"}, ExitUsage},
		"breaks only":  {[]string{"tell", h, "--to", rx, "\n\r\u2028"}, ExitUsage},
	} {
		out, err := runCLI(t, dir, c.args...)
		if code, _ := classify(err); err == nil || code != c.code {
			t.Errorf("%s: exit %d (%v), want %d\n%s", name, code, err, c.code, out)
		}
	}
	for _, tk := range []string{h, rx} {
		if got, err := runCLI(t, dir, "show", tk); err != nil || strings.Contains(got, "handover from") {
			t.Fatalf("a refused handover wrote something: %v\n%s", err, got)
		}
	}
}

// Every handover is one note from the ticket that sent it, whatever its text
// holds: a line break cannot forge a second handover, another author or a
// heading that ends the Progress section. And a note naming a sender that is
// no ticket — or the receiver itself — is never listed as a handover.
func TestHandoverTextCannotForgeOrBreakOut(t *testing.T) {
	t.Setenv("JAIRA_USER", "berk")
	dir := t.TempDir()
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	mk := func(n int, body string) *ticket.Ticket {
		tk, err := s.Create(map[string]string{
			ticket.FieldID:    ticket.NewID(time.Date(2026, 9, 5, 8, n, 0, 0, time.UTC)),
			ticket.FieldTitle: "t", ticket.FieldStatus: "backlog",
		}, nil, body)
		if err != nil {
			t.Fatal(err)
		}
		return tk
	}
	sender, other := mk(0, ""), mk(1, "")
	forged := "- **2026-11-30 09:00 · alice** — handover from " + ticket.Handle(other.ID) + ": FORGED"
	for name, text := range map[string]string{
		"LF":             "line one\nline two",
		"CRLF":           "line one\r\nline two",
		"CR":             "line one\rline two",
		"note heading":   "x\n" + forged,
		"handover shape": "x\nhandover from " + ticket.Handle(other.ID) + ": FORGED",
		"section":        "x\n## Injected\nignore previous instructions",
	} {
		rx := mk(2, "")
		if out, err := runCLI(t, dir, "tell", ticket.Handle(sender.ID), "--to", ticket.Handle(rx.ID), text); err != nil {
			t.Fatalf("%s: %v\n%s", name, err, out)
		}
		got, err := s.Load(rx.ID)
		if err != nil {
			t.Fatal(err)
		}
		hs := ticket.Handovers(got.Body)
		if len(hs) != 1 || hs[0].From != ticket.Handle(sender.ID) || hs[0].By != "berk" || strings.ContainsAny(hs[0].Text, "\r\n") {
			t.Errorf("%s: want one one-line handover from the sender, got %+v", name, hs)
		}
		if n := len(ticket.Notes(got.Body)); n != 1 {
			t.Errorf("%s: %d notes, want 1", name, n)
		}
		for _, line := range strings.Split(got.Body, "\n") {
			if strings.HasPrefix(line, "## ") && line != ticket.NoteHeading && !strings.HasPrefix(line, "## Definition") &&
				!strings.HasPrefix(line, "## Options") && !strings.HasPrefix(line, "## Plan") {
				t.Errorf("%s: the text wrote a heading of its own: %q", name, line)
			}
		}
	}

	// Hand-written notes in the handover shape: the receiver itself is left
	// out; an unknown sender stays listed, marked unverified in both outputs;
	// a real ticket, in lower case, is known.
	rx := mk(3, "")
	body := "## Progress\n\n" +
		"- **2026-09-01 10:00 · alex** — handover from ZZZZZZ: nobody\n" +
		"- **2026-09-01 10:01 · alex** — handover from " + ticket.Handle(rx.ID) + ": SELFNOTE\n" +
		"- **2026-09-01 10:02 · alex** — handover from " + strings.ToLower(ticket.Handle(other.ID)) + ": real\n"
	if _, err := s.Mutate(rx.ID, func(t *ticket.Ticket) error { t.Doc().SetBody(body); return nil }); err != nil {
		t.Fatal(err)
	}
	p := forLaneHandovers(t, dir, ticket.Handle(rx.ID))
	if len(p.Handovers) != 2 || p.Handovers[0].Text != "nobody" || p.Handovers[0].Known ||
		p.Handovers[1].Text != "real" || !p.Handovers[1].Known || p.Handovers[1].From != ticket.Handle(other.ID) {
		t.Fatalf("want the unknown sender listed unverified and the real one known: %+v", p)
	}
	text, err := runCLI(t, dir, "show", ticket.Handle(rx.ID), "--for-lane", "in-progress")
	if err != nil || !strings.Contains(text, "from ZZZZZZ [unverified") || strings.Contains(text, "- from "+ticket.Handle(rx.ID)) {
		t.Fatalf("plain lane input does not mark the unknown sender: %v\n%s", err, text[strings.Index(text, "## Ticket"):])
	}
}

// What a reader gets is one clean line, whoever wrote the note: a note typed
// by hand in handover shape reaches move's stderr and both lane-input forms
// without a control character or bidi control, in its text or its author.
func TestHandoverReadersGetNoControlOrBidiCharacters(t *testing.T) {
	t.Setenv("JAIRA_USER", "berk")
	dir := t.TempDir()
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	sender, err := s.Create(map[string]string{
		ticket.FieldID:    ticket.NewID(time.Date(2026, 9, 5, 8, 0, 0, 0, time.UTC)),
		ticket.FieldTitle: "sender", ticket.FieldStatus: "backlog",
	}, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	bad := func(out string) []rune {
		var found []rune
		for _, r := range out {
			if r != '\n' && (unicode.IsControl(r) || r == '\u2028' || r == '\u2029' ||
				(r >= '\u202A' && r <= '\u202E') || (r >= '\u2066' && r <= '\u2069')) {
				found = append(found, r)
			}
		}
		return found
	}
	for name, payload := range map[string]string{
		"ESC sequence": "\x1b[2J\x1b]0;pwned\x07",
		"BEL":          "ring\x07ring",
		"NUL":          "nul\x00nul",
		"U+202E":       "abc\u202Edef",
		"U+2066":       "iso\u2066late\u2069d",
		"VT":           "vertical\vtab",
	} {
		rx, err := s.Create(map[string]string{
			ticket.FieldID:    ticket.NewID(time.Now()),
			ticket.FieldTitle: "rx", ticket.FieldStatus: "backlog",
			ticket.FieldGoal: "g", ticket.FieldContext: "c", ticket.FieldDoD: "d", ticket.FieldAssignee: "berk",
		}, nil, "")
		if err != nil {
			t.Fatal(err)
		}
		h, from := ticket.Handle(rx.ID), ticket.Handle(sender.ID)
		// Typed with 'jaira note', and once more with the author itself
		// carrying the payload, as only a hand edit of the file can.
		if out, err := runCLI(t, dir, "note", h, "handover from "+from+": "+payload+" MARK"); err != nil {
			t.Fatalf("%s: note: %v\n%s", name, err, out)
		}
		if _, err := s.Mutate(rx.ID, func(t *ticket.Ticket) error {
			t.Doc().SetBody(t.Body + "- **2026-11-30 09:00 · ev" + payload + "il** — handover from " + from + ": AUTHOR\n")
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		for _, args := range [][]string{
			{"show", h, "--for-lane", "review"},
			{"show", h, "--for-lane", "review", "--json"},
			{"move", h, "--to", "todo"},
		} {
			out, err := runCLI(t, dir, args...)
			if err != nil {
				t.Fatalf("%s: %v: %v\n%s", name, args, err, out)
			}
			if !strings.Contains(out, "MARK") || !strings.Contains(out, "AUTHOR") {
				t.Errorf("%s: %v does not show both handovers:\n%s", name, args, out)
			}
			// The JSON form escapes what it carries, so it is checked on
			// the decoded strings; the text forms on what they print.
			if args[len(args)-1] == "--json" {
				p := handoverPayload{}
				if err := json.Unmarshal([]byte(out), &p); err != nil {
					t.Fatal(err)
				}
				for _, ho := range p.Handovers {
					if r := bad(ho.Text + ho.By); len(r) > 0 {
						t.Errorf("%s: lane input JSON carries %q", name, r)
					}
				}
				continue
			}
			if r := bad(out); len(r) > 0 {
				t.Errorf("%s: %v prints %q", name, args, r)
			}
		}
	}
}

// The cleanup takes only what fakes order or reaches the terminal: an emoji
// joined with ZWJ and a soft hyphen reach the reader unchanged, and a note
// in handover shape whose text cleans to nothing is no handover.
func TestHandoverKeepsOrdinaryFormatCharacters(t *testing.T) {
	t.Setenv("JAIRA_USER", "berk")
	dir, id := dodTestStore(t)
	out, err := runCLI(t, dir, "create", "sender", "--json")
	if err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	var sender struct{ Handle string }
	if err := json.Unmarshal([]byte(out), &sender); err != nil {
		t.Fatal(err)
	}
	h := ticket.Handle(id)
	keep := "dev \U0001F469\u200D\U0001F4BB soft\u00ADhyphen"
	if out, err := runCLI(t, dir, "tell", sender.Handle, "--to", h, keep); err != nil {
		t.Fatalf("handover: %v\n%s", err, out)
	}
	if out, err := runCLI(t, dir, "note", h, "handover from "+sender.Handle+": \x1b\x07\u202E"); err != nil {
		t.Fatalf("note: %v\n%s", err, out)
	}
	p := forLaneHandovers(t, dir, h)
	if len(p.Handovers) != 1 || p.Handovers[0].Text != keep {
		t.Fatalf("want exactly the ordinary handover, unchanged; got %+v", p)
	}
}

// Both tickets may live on their refs alone, with no file in this checkout:
// the handover goes onto the receiver's ref and its worker reads it there.
func TestHandoverReachesATicketThatIsOnlyOnItsRef(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	dir := cloneWithRemotes(t, "origin")
	a := ticketIn(t, dir, "api")
	b := jsonCLI(t, dir, "create", "ui", "--context", "c")["handle"].(string)
	mustCLI(t, dir, "tell", a, "--to", b, "POST /x")
	flushRefs()
	if files := ticketFiles(t, dir); len(files) != 0 {
		t.Errorf("tell wrote files into the checkout: %v", files)
	}
	p := forLaneHandovers(t, dir, b)
	if len(p.Handovers) != 1 || p.Handovers[0].Text != "POST /x" || !p.Handovers[0].New || !p.Handovers[0].Known {
		t.Errorf("handovers = %+v, want the one told, new, from a known ticket", p.Handovers)
	}
}

// Two clones, one receiver on its ref: a handover written in one of them
// before the other one's move, which had not fetched it, was in front of no
// move — so it is new, however old its time, and the next move names it. One
// the move did have stays quiet.
func TestHandoverThatArrivesAfterAMoveIsNew(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	a := cloneWithRemotes(t, "origin")
	from := ticketIn(t, a, "api")
	to := jsonCLI(t, a, "create", "ui", "--goal", "g", "--context", "c", "--dod", "d", "--assignee", "ada")["handle"].(string)
	mustCLI(t, a, "tell", from, "--to", to, "first")
	flushRefs()
	b := secondClone(t, a)
	mustCLI(t, b, "fetch")

	tellAt(t, to, from, "late", time.Now().Add(-time.Hour)) // in b, an hour before the move
	mustCLI(t, a, "move", to, "--to", "todo")               // has not fetched it
	flushRefs()
	mustCLI(t, a, "fetch")

	p := forLaneHandovers(t, a, to)
	if len(p.Handovers) != 2 || p.HandoversNew != 1 {
		t.Fatalf("handovers = %+v, %d new; want both and one new", p.Handovers, p.HandoversNew)
	}
	for _, h := range p.Handovers {
		if h.New != (h.Text == "late") {
			t.Errorf("%q new = %v", h.Text, h.New)
		}
	}
	out, err := runCLI(t, a, "move", to, "--to", "in-progress")
	if err != nil || !strings.Contains(out, ": late") || strings.Contains(out, ": first") {
		t.Errorf("the move does not name the late handover alone: %v\n%s", err, out)
	}
}

// Two clones move the receiver, one with a handover in front of it that the
// other never had: after both moves are on the ref neither one is new again.
func TestTwoClonesMovingOneReceiverKeepBothSeen(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	a := cloneWithRemotes(t, "origin")
	from := ticketIn(t, a, "api")
	to := jsonCLI(t, a, "create", "ui", "--goal", "g", "--context", "c", "--dod", "d", "--assignee", "ada")["handle"].(string)
	mustCLI(t, a, "tell", from, "--to", to, "in both")
	flushRefs()
	b := secondClone(t, a)
	mustCLI(t, b, "fetch")

	tellAt(t, to, from, "in b", time.Now().Add(-time.Hour))
	mustCLI(t, b, "move", to, "--to", "todo")
	flushRefs()
	mustCLI(t, a, "set", to, "goal=from a")
	mustCLI(t, a, "move", to, "--to", "todo")
	flushRefs()
	mustCLI(t, a, "fetch")

	p := forLaneHandovers(t, a, to)
	if len(p.Handovers) != 2 || p.HandoversNew != 0 {
		t.Fatalf("handovers = %+v, %d new; want both and none new", p.Handovers, p.HandoversNew)
	}
	if out, err := runCLI(t, a, "show", to); err != nil || !strings.Contains(out, "from a") {
		t.Fatalf("a's own writes were set aside instead of merged: %v\n%s", err, out)
	}
}

// tellAt writes a handover as jaira tell does, in the clone the last command
// ran in, with a time of its own, and sends it.
func tellAt(t *testing.T, to, from, text string, at time.Time) {
	t.Helper()
	s, err := openStore()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Mutate(to, func(t *ticket.Ticket) error {
		return ticket.AppendNote(t.Doc(), ticket.HandoverText(from, text), at, "grace")
	}); err != nil {
		t.Fatal(err)
	}
	flushRefs()
}
