package ticket

import (
	"regexp"
	"strings"
	"time"
	"unicode"
)

// FieldHandoversSeen is when the ticket last moved while it carried
// handovers: every handover written at or after it is new to whoever works
// the lane the ticket is in. It is written by a move and only on a ticket
// that has handovers, so a ticket nobody hands anything to never gets it.
// Minute precision, because a handover's time is a note's, and a note's
// heading carries no seconds.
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
// The text goes through oneLine here too, so the file itself never holds a
// second note heading or a "## " heading; Handovers cleans again on reading,
// because a note in this shape may have been written by hand.
func HandoverText(from, text string) string {
	return "handover from " + Handle(from) + ": " + oneLine(text)
}

// oneLine is what a reader of a handover gets, whoever wrote the note: one
// line, without control or format characters.
//
// The lines are kept, joined by " / ", rather than refused: an endpoint and
// its body format on two lines is an ordinary handover. Every other control
// character (an escape sequence, a bell, NUL, a tab) and every format
// character (a bidi override such as U+202E, a zero-width space) becomes a
// space, so nothing in the text reaches a terminal raw, or reads in an order
// other than the one it is stored in.
func oneLine(text string) string {
	var lines []string
	for _, l := range strings.FieldsFunc(text, isLineBreak) {
		l = strings.Map(func(r rune) rune {
			if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
				return ' '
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
	for _, n := range Notes(body) {
		m := handoverText.FindStringSubmatch(n.Text)
		if m == nil {
			continue
		}
		out = append(out, Handover{From: strings.ToUpper(m[1]), By: oneLine(n.Author), At: n.At, Text: oneLine(m[2])})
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
		out = append(out, h)
	}
	return out
}

// HandoversSeen is the ticket's handovers-seen stamp; zero when absent,
// unreadable or there is no document, which makes every handover new.
func HandoversSeen(d *Doc) time.Time {
	if d == nil {
		return time.Time{}
	}
	v, _, _ := d.Scalar(FieldHandoversSeen)
	return parseTime(strings.TrimSpace(v))
}

// IsNew reports whether h was written at or after seen. At or after, not
// after: both sides are minutes, and a handover in the minute of the stamp
// may have come after it — saying it twice beats not saying it.
func (h Handover) IsNew(seen time.Time) bool {
	return !h.At.Before(seen)
}

// StampHandoversSeen records now as the moment the ticket's handovers were
// last shown, and returns those that were new until then. A ticket without
// handovers is left as it is.
func StampHandoversSeen(d *Doc, now time.Time) ([]Handover, error) {
	hs := Handovers(d.Body())
	if len(hs) == 0 {
		return nil, nil
	}
	seen := HandoversSeen(d)
	var fresh []Handover
	for _, h := range hs {
		if h.IsNew(seen) {
			fresh = append(fresh, h)
		}
	}
	return fresh, d.SetRaw(FieldHandoversSeen, FormatTime(now.UTC().Truncate(time.Minute)))
}
