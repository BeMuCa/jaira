package edit

import (
	"errors"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
)

// The changes run on the ticket that is written, which on a ref is not the one
// the caller read: what refuses has to refuse there, and nothing is written.
func TestTheChangesRefuseInsideTheWrite(t *testing.T) {
	s, err := ticket.At(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	c, err := Create(s, nil, Spec{Title: "Changes", DoD: []string{"first"}}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	id, done, goal := c.Ticket.ID, ticket.StateDone, []Assignment{{Key: ticket.FieldGoal, Value: "g"}}
	change := func(f func(*ticket.Ticket) error, err error) func(*ticket.Ticket) error {
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	_, _, tags, err := TagChange(s, []string{"web"}, nil)
	changes := map[string]func(*ticket.Ticket) error{
		"patch": change(PatchChange(s, nil, goal, nil)),
		"item":  change(ChecklistChange(s, ticket.SectionDoD, 1, ItemEdit{State: &done})),
		"add":   change(AddItemsChange(s, ticket.SectionDoD, []string{"second"})),
		"tag":   change(tags, err),
	}
	refused := func(name, reason string, f func(*ticket.Ticket) error) {
		t.Helper()
		before, _ := s.Load(id)
		var r *Refusal
		if _, err := s.Mutate(id, f); !errors.As(err, &r) || r.Reason != reason {
			t.Errorf("%s = %v; want refusal %q", name, err, reason)
		}
		if after, _ := s.Load(id); after.Version() != before.Version() {
			t.Errorf("%s: the refused change was written", name)
		}
	}
	refused("item gone", "no_such_item", change(ChecklistChange(s, ticket.SectionDoD, 2, ItemEdit{State: &done})))
	old := c.Ticket.Version()
	if _, err := s.Mutate(id, changes["add"]); err != nil {
		t.Fatal(err)
	}
	refused("old version", "stale", func(t *ticket.Ticket) error {
		if err := CheckVersion(t, old); err != nil {
			return err
		}
		return changes["patch"](t)
	})
	if _, err := s.Mutate(id, func(t *ticket.Ticket) error { return t.Doc().SetScalar(ticket.FieldStatus, "gone") }); err != nil {
		t.Fatal(err)
	}
	for name, f := range changes {
		refused(name, "unknown_lane", f)
	}
}
