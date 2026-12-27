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
	change, err := ChecklistChange(s, sec, n, e)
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
	return s.Mutate(cur.ID, func(t *ticket.Ticket) error {
		if err := CheckVersion(t, e.IfVersion); err != nil {
			return err
		}
		return change(t)
	})
}

// ChecklistChange is Checklist's write (as PatchChange); e.IfVersion is the
// caller's to check.
func ChecklistChange(s *ticket.Store, sec ticket.Section, n int, e ItemEdit) (func(*ticket.Ticket) error, error) {
	text, err := CleanLine("the item text", e.Text)
	if err != nil {
		return nil, err
	}
	proof, err := CleanText("the proof", e.Proof)
	if err != nil {
		return nil, err
	}
	return func(t *ticket.Ticket) error {
		if _, err := Writable(s, t); err != nil {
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
		// The body changed, so readiness may have too.
		return setReady(t)
	}, nil
}

// AddItems appends new items to a section, inside the right heading: a checkbox
// only counts under its own, so appending to the end of the file would put it
// somewhere it does not count.
func AddItems(s *ticket.Store, id string, sec ticket.Section, items []string) (*ticket.Ticket, error) {
	change, err := AddItemsChange(s, sec, items)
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
	return s.Mutate(cur.ID, change)
}

// AddItemsChange is AddItems' write (as PatchChange).
func AddItemsChange(s *ticket.Store, sec ticket.Section, items []string) (func(*ticket.Ticket) error, error) {
	clean := make([]string, len(items))
	for i, it := range items {
		c, err := CleanLine("the item text", it)
		if err != nil {
			return nil, err
		}
		clean[i] = c
	}
	return func(t *ticket.Ticket) error {
		if _, err := Writable(s, t); err != nil {
			return err
		}
		body := t.Doc().Body()
		for _, text := range clean {
			next, err := ticket.AddItem(body, sec, text)
			if err != nil {
				return refuse(Usage, "empty_item", "%v", err)
			}
			body = next
		}
		t.Doc().SetBody(body)
		// The definition of done feeds readiness.
		return setReady(t)
	}, nil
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
// Each of also runs first, inside the same write: one that fails leaves the
// ticket unwritten.
func Note(s *ticket.Store, id, text, who string, now time.Time, also ...func(*ticket.Ticket) error) (*ticket.Ticket, error) {
	change, err := NoteChange(text, who, now, also...)
	if err != nil {
		return nil, err
	}
	return s.Mutate(id, change)
}

// NoteChange is Note's write, for a caller that makes it elsewhere than in the
// file (Write).
func NoteChange(text, who string, now time.Time, also ...func(*ticket.Ticket) error) (func(*ticket.Ticket) error, error) {
	text, err := CleanNote("the note", strings.TrimSpace(text))
	if err != nil {
		return nil, err
	}
	if text == "" {
		return nil, refuse(Usage, "usage", "a note with no text records nothing")
	}
	return func(t *ticket.Ticket) error {
		for _, f := range also {
			if err := f(t); err != nil {
				return err
			}
		}
		return ticket.AppendNote(t.Doc(), text, now, who)
	}, nil
}
