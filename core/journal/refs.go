package journal

import (
	"encoding/json"
	"maps"
	"os"
	"slices"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/ticket"
)

// refsFile holds the commit of each ticket ref up to which lane changes are
// in the journal.
const refsFile = "refs.json"

// ReadRefs writes the lane changes the ticket refs carry and the journal does
// not hold yet: this machine's and every other one's. A ref is a chain with
// one commit per sent state of the ticket, and each state says when it was
// written and by whom. Several changes sent at once are one commit, and the
// lanes between them are lost.
//
// The first run only remembers where the refs stand: a journal starts now, it
// is not a history of the board.
func (j *Journal) ReadRefs(repo *gitref.Repo) error {
	tips, err := repo.ListHashes()
	if err != nil {
		return err
	}
	unlock, err := j.lock()
	if err != nil {
		return err
	}
	defer unlock()

	var done map[string]string
	b, err := os.ReadFile(j.file(refsFile))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if json.Unmarshal(b, &done) == nil && done != nil {
		if maps.Equal(tips, done) {
			return nil
		}
		chains, err := repo.Chains(tips, done)
		if err != nil {
			return err
		}
		var facts []Entry
		for _, id := range slices.Sorted(maps.Keys(chains)) {
			facts = append(facts, laneChanges(chains[id])...)
		}
		if err := j.addFacts(byTime(facts)); err != nil {
			return err
		}
	}
	if b, err = json.Marshal(tips); err != nil {
		return err
	}
	return ticket.WriteAtomic(j.file(refsFile), b)
}

// laneChanges compares each state of a ticket with the one before it. The
// first is only what the next is compared with.
func laneChanges(states [][]byte) []Entry {
	var out []Entry
	from := ""
	for _, content := range states {
		d, err := ticket.ParseDoc(content)
		if err != nil {
			continue
		}
		t, err := ticket.Decode(d, "")
		if err != nil || t.Status == "" {
			continue
		}
		if from != "" && t.Status != from {
			out = append(out, LaneChange(t, from))
		}
		from = t.Status
	}
	return out
}

// LaneChange is the line for t having left the lane from.
func LaneChange(t *ticket.Ticket, from string) Entry {
	at := t.UpdatedAt
	if at.IsZero() {
		at = time.Now()
	}
	return Entry{At: at, Kind: Lane, Tickets: []string{ticket.Handle(t.ID)}, Text: t.Title,
		By: t.UpdatedBy, From: from, To: t.Status}
}
