package ticket

import (
	"regexp"
	"strings"
	"time"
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
}

var handoverText = regexp.MustCompile(`(?s)^handover from ([0-9A-Za-z]+): (.*)$`)

// HandoverText is the note text a handover from the ticket from is written as.
func HandoverText(from, text string) string {
	return "handover from " + Handle(from) + ": " + strings.TrimSpace(text)
}

// Handovers reads the handovers out of a body, oldest first.
func Handovers(body string) []Handover {
	var out []Handover
	for _, n := range Notes(body) {
		m := handoverText.FindStringSubmatch(n.Text)
		if m == nil {
			continue
		}
		out = append(out, Handover{From: strings.ToUpper(m[1]), By: n.Author, At: n.At, Text: strings.TrimSpace(m[2])})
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
