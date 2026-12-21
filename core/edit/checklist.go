package edit

import (
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
)

// ItemEdit is what a write does to one checklist item. A nil State leaves the
// marker alone, and an empty Text or Proof is not written: --proof on its own
// records evidence without changing the marker, and a proof set again on the
// same item replaces the line rather than stacking a second one.
type ItemEdit struct {
	State *ticket.State
	Text  string
	Proof string
	// IfVersion is the ticket's Version the caller read the item numbers from;
	// non-empty, a ticket written since is refused as Patch refuses it.
	IfVersion string
}

// Checklist edits item n (1-based, as 'jaira show' numbers them) of a section.
// The text is reworded before the proof is written, so evidence recorded in the
// same call attaches to the wording it was written against. A ticket in a lane
// this installation does not have is read-only.
func Checklist(s *ticket.Store, id string, sec ticket.Section, n int, e ItemEdit) (*ticket.Ticket, error) {
	text, err := CleanLine("the item text", e.Text)
	if err != nil {
		return nil, err
	}
	proof, err := CleanText("the proof", e.Proof)
	if err != nil {
		return nil, err
	}
	cur, err := s.Load(id)
	if err != nil {
		return nil, err
	}
	if _, err := Writable(s, cur); err != nil {
		return nil, err
	}
	wrote, err := s.Mutate(cur.ID, func(t *ticket.Ticket) error {
		if err := stale(t, e.IfVersion); err != nil {
			return err
		}
		body := t.Doc().Body()
		if e.State != nil {
			next, err := ticket.SetItemState(body, sec, n-1, *e.State)
			if err != nil {
				return refuse(Invalid, "no_such_item", "%s", err.Error())
			}
			body = next
		}
		if text != "" {
			next, err := ticket.SetItemText(body, sec, n-1, text)
			if err != nil {
				return refuse(Invalid, "no_such_item", "%s", err.Error())
			}
			body = next
		}
		if proof != "" {
			next, err := ticket.SetItemProof(body, sec, n-1, proof)
			if err != nil {
				return refuse(Invalid, "no_such_item", "%s", err.Error())
			}
			body = next
		}
		t.Doc().SetBody(body)
		return nil
	})
	if err != nil {
		return nil, err
	}
	// The body changed, so readiness may have too.
	return refreshOwn(s, wrote)
}

// AddItems appends new items to a section, inside the right heading: a checkbox
// only counts under its own, so appending to the end of the file would put it
// somewhere it does not count.
func AddItems(s *ticket.Store, id string, sec ticket.Section, items []string) (*ticket.Ticket, error) {
	clean := make([]string, len(items))
	for i, it := range items {
		c, err := CleanLine("the item text", it)
		if err != nil {
			return nil, err
		}
		clean[i] = c
	}
	cur, err := s.Load(id)
	if err != nil {
		return nil, err
	}
	if _, err := Writable(s, cur); err != nil {
		return nil, err
	}
	t, err := s.Mutate(cur.ID, func(t *ticket.Ticket) error {
		body := t.Doc().Body()
		for _, text := range clean {
			next, err := ticket.AddItem(body, sec, text)
			if err != nil {
				return refuse(Usage, "empty_item", "%v", err)
			}
			body = next
		}
		t.Doc().SetBody(body)
		return nil
	})
	if err != nil {
		return nil, err
	}
	// The definition of done feeds readiness, so it has to be recomputed.
	return refreshReady(s, t.ID)
}

// Section is the checklist a name addresses: dod, plan or after-done.
func Section(name string) (ticket.Section, bool) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "dod":
		return ticket.SectionDoD, true
	case "plan":
		return ticket.SectionPlan, true
	case "after-done", "after_done":
		return ticket.SectionAfterDone, true
	}
	return 0, false
}

// Note appends a timestamped note to a ticket's Progress section, written under
// who. A note with no text records nothing and is refused.
func Note(s *ticket.Store, id, text, who string, now time.Time) (*ticket.Ticket, error) {
	text, err := CleanNote("the note", strings.TrimSpace(text))
	if err != nil {
		return nil, err
	}
	if text == "" {
		return nil, refuse(Usage, "usage", "a note with no text records nothing")
	}
	return s.Mutate(id, func(t *ticket.Ticket) error {
		return ticket.AppendNote(t.Doc(), text, now, who)
	})
}
