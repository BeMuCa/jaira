package journal

import (
	"maps"
	"slices"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/ticket"
)

// OffBoard stands where a lane would for a ticket whose ref went away before
// it was seen in a last lane.
const OffBoard = "off the board"

// ReadRefs writes the lane changes the ticket refs carry and the journal does
// not hold yet: this machine's and every other one's. A ref is a chain with
// one commit per sent state of the ticket, and each state says when it was
// written and by whom. Several changes sent at once are one commit, and the
// lanes between them are lost.
//
// A ref can also be gone, deleted elsewhere before this clone fetched its last
// states. They cannot be read any more, so the journal says that the ticket
// left the board - unless finished says it had reached the end already.
func (j *Journal) ReadRefs(repo *gitref.Repo, finished func(*ticket.Ticket) bool) error {
	return j.update(func(st *state) ([]Entry, error) {
		tips, err := repo.ListHashes()
		if err != nil {
			return nil, err
		}
		if st.Refs == nil || maps.Equal(tips, st.Refs) {
			st.Refs = tips
			return nil, nil
		}
		var facts []Entry
		chains, err := repo.Chains(tips, st.Refs)
		if err != nil {
			return nil, err
		}
		for _, id := range slices.Sorted(maps.Keys(chains)) {
			facts = append(facts, laneChanges(chains[id])...)
		}

		var gone []string
		for _, id := range slices.Sorted(maps.Keys(st.Refs)) {
			if tips[id] == "" {
				gone = append(gone, id)
			}
		}
		last, err := repo.ReadMany(gone, st.Refs)
		if err != nil {
			return nil, err
		}
		for _, id := range gone {
			if t := decode(last[id]); t != nil && !finished(t) {
				from := t.Status
				t.Status, t.UpdatedBy, t.UpdatedAt = OffBoard, "", time.Now()
				facts = append(facts, LaneChange(t, from))
			}
		}
		st.Refs = tips
		return facts, nil
	})
}

// decode reads one state of a ticket, nil when it says no lane.
func decode(content []byte) *ticket.Ticket {
	d, err := ticket.ParseDoc(content)
	if err != nil {
		return nil
	}
	t, err := ticket.Decode(d, "")
	if err != nil || t.Status == "" {
		return nil
	}
	return t
}

// laneChanges compares each state of a ticket with the one before it. The
// first is only what the next is compared with.
func laneChanges(states [][]byte) []Entry {
	var out []Entry
	from := ""
	for _, content := range states {
		t := decode(content)
		if t == nil {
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
	return Entry{At: t.UpdatedAt, Kind: Lane, Tickets: []string{ticket.Handle(t.ID)}, Text: t.Title,
		By: t.UpdatedBy, From: from, To: t.Status}
}
