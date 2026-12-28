package ticket

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// FieldHandoversSeen lists the ids of the handovers a move had in front of
// it: every other one is new to whoever works the lane the ticket is in. It
// is written by a move and only on a ticket that has handovers, so a ticket
// nobody hands anything to never gets it. Ids, not the time of the move: a
// handover written elsewhere before a move can reach the ticket after it.
const FieldHandoversSeen = "handovers-seen"

// Handover is what one ticket's worker told another's: a note on the
// receiving ticket whose text starts "handover from <HANDLE>: ".
//
// It is a note rather than a section of its own so that it is seen wherever
// notes are — 'jaira show', resume, the board — and a person can write one by
// hand in the same shape. It lives on the receiver because the receiver is
// who reads it: its lane input is built from its own ticket, and "how often
// did X hand over to Y" is a count on Y.
type Handover struct {
	// ID is made from the entry itself, so every clone gives one handover the
	// same one and the note needs no field for it.
	ID   string
	From string // the sender's handle
	By   string // who wrote it
	At   time.Time
	Text string
	// Known says the sender resolved to a ticket — on the board, on a ref
	// nobody pulled, or filed away — when Store.Senders checked it. A sender
	// that did not (deleted, unreadable, a name typed by hand) stays listed,
	// marked, because losing a real handover silently is worse than showing
	// one nobody can vouch for.
	Known bool
}

var handoverText = regexp.MustCompile(`(?s)^handover from ([0-9A-Za-z]+): (.*)$`)

// HandoverText is the note text a handover from the ticket from is written as.
// The text goes through HandoverLine here too, so the file itself never holds a
// second note heading or a "## " heading; Handovers cleans again on reading,
// because a note in this shape may have been written by hand.
func HandoverText(from, text string) string {
	return "handover from " + Handle(from) + ": " + HandoverLine(text)
}

// HandoverLine is what a reader of a handover gets, whoever wrote the note:
// one line, without control characters or bidi controls. The handover
// command checks its text through here too, so text that cleans to nothing
// is refused rather than written.
//
// The lines are kept, joined by " / ", rather than refused: an endpoint and
// its body format on two lines is an ordinary handover. Every control
// character (an escape sequence, a bell, NUL, a tab) becomes a space, so
// nothing reaches a terminal raw; the bidi embedding, override and isolate
// controls are dropped, so the text reads in the order it is stored in; a
// leading byte order mark is dropped. Every other format character stays —
// an emoji joiner, a right-to-left mark or a soft hyphen is ordinary text.
func HandoverLine(text string) string {
	var lines []string
	for _, l := range strings.FieldsFunc(strings.TrimPrefix(text, "\uFEFF"), isLineBreak) {
		l = strings.Map(func(r rune) rune {
			switch {
			case unicode.IsControl(r):
				return ' '
			case r >= '\u202A' && r <= '\u202E', r >= '\u2066' && r <= '\u2069':
				return -1
			}
			return r
		}, l)
		if l = strings.TrimSpace(l); l != "" {
			lines = append(lines, l)
		}
	}
	return strings.Join(lines, " / ")
}

// isLineBreak is every rune that ends a line for some reader: LF, CR, VT, FF,
// NEL and the Unicode line and paragraph separators.
func isLineBreak(r rune) bool {
	switch r {
	case '\n', '\r', '\v', '\f', '\u0085', '\u2028', '\u2029':
		return true
	}
	return false
}

// Handovers reads the handovers out of a body, oldest first. Every reader
// passes through here, so this is where the text and the author are made
// one clean line: a note in handover shape may have been typed by hand.
func Handovers(body string) []Handover {
	var out []Handover
	same := map[string]int{}
	for _, n := range Notes(body) {
		m := handoverText.FindStringSubmatch(n.Text)
		if m == nil {
			continue
		}
		// A note that cleans to nothing hands over nothing, as the command
		// refuses to write one.
		text := HandoverLine(m[2])
		if text == "" {
			continue
		}
		h := Handover{From: strings.ToUpper(m[1]), By: HandoverLine(n.Author), At: n.At, Text: text}
		sum := sha256.Sum256([]byte(strings.Join([]string{FormatTime(h.At), h.By, h.From, h.Text}, "\n")))
		h.ID = hex.EncodeToString(sum[:6])
		// The same words twice within one minute are two handovers.
		if same[h.ID]++; same[h.ID] > 1 {
			h.ID += "-" + strconv.Itoa(same[h.ID])
		}
		out = append(out, h)
	}
	return out
}

// Senders checks who each handover names as its sender and sets Known. Every
// reader that tells a worker or a gate who handed something over goes
// through here. A handover from self is left out — the command refuses one,
// so only a hand-written note can say it; every other one stays, Known or
// not.
func (s *Store) Senders(hs []Handover, self string) []Handover {
	var out []Handover
	for _, h := range hs {
		if h.From == Handle(self) {
			continue
		}
		t, _, err := s.LoadAnywhere(h.From)
		if err == nil && t.ID == self {
			continue
		}
		h.Known = err == nil
		// One sender, one name: a hand-typed note may spell it as the full
		// id or a longer prefix, and a gate that groups by From must not
		// count it twice.
		if h.Known {
			h.From = Handle(t.ID)
		}
		out = append(out, h)
	}
	return out
}

// HandoversSeen is the set of ids in the ticket's handovers-seen. It is empty
// when the field is absent or no list, which makes every handover new.
func HandoversSeen(d *Doc) map[string]bool {
	seen := map[string]bool{}
	if d == nil {
		return seen
	}
	ids, _ := d.List(FieldHandoversSeen)
	for _, id := range ids {
		seen[id] = true
	}
	return seen
}

// StampHandoversSeen adds the ticket's handovers to handovers-seen and
// returns those that were not in it. It takes no id out, so a merge can unite
// two clones' lists. Without a new handover the ticket is left as it is.
func StampHandoversSeen(d *Doc) ([]Handover, error) {
	seen := HandoversSeen(d)
	ids, _ := d.List(FieldHandoversSeen)
	var fresh []Handover
	for _, h := range Handovers(d.Body()) {
		if !seen[h.ID] {
			fresh = append(fresh, h)
			ids = append(ids, h.ID)
		}
	}
	if len(fresh) == 0 {
		return nil, nil
	}
	return fresh, d.SetList(FieldHandoversSeen, ids)
}
