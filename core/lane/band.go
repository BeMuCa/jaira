package lane

import "github.com/BeMuCa/jaira/core/ticket"

// Band is the kind of animated edge a card carries: the terminal board's snake,
// the web board's border. It says who a ticket is waiting on.
type Band string

// The kinds a card's band has.
const (
	BandNone   Band = ""
	BandAgent  Band = "agent"
	BandReview Band = "review"
	BandHuman  Band = "human"
)

// BandOf is the band of a ticket in lane l (known is false for a lane the board
// has no file for). A lane that waits on a person carries one whoever holds the
// ticket: the work is stopped until somebody answers. Otherwise only a live
// claim does, in review's colour when the lane runs in a fresh context. A
// finished ticket never does.
func BandOf(l *Lane, known, claimLive bool) Band {
	if !known || l.Terminal {
		return BandNone
	}
	if l.RequiresQuestion || l.RequiresHumanExit {
		return BandHuman
	}
	if !claimLive {
		return BandNone
	}
	if l.Context == ContextFresh {
		return BandReview
	}
	return BandAgent
}

// FileReminder is how many finished tickets may sit in the terminal lane before
// a board mentions them.
//
// A number, not a rule: nothing happens at the threshold except a line on the
// board. Ten is enough that a normal day does not trip it and a forgotten
// fortnight does.
const FileReminder = 10

// ReadyToFile counts what is waiting in the terminal lane, or 0 when there is
// not enough of it to be worth a word.
func ReadyToFile(set *Set, tickets []*ticket.Ticket) int {
	if set == nil {
		return 0
	}
	terminal := set.Terminal()
	if terminal == nil {
		return 0
	}
	n := 0
	for _, t := range tickets {
		if t.Status == terminal.ID && !t.ReadOnly {
			n++
		}
	}
	if n < FileReminder {
		return 0
	}
	return n
}
