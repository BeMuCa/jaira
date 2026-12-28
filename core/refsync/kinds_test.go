package refsync_test

import (
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/milestone"
	"github.com/BeMuCa/jaira/core/ticket"
)

// mutate applies change to a ticket on this side and pushes it, as a jaira move
// or reject does.
func mutate(t *testing.T, s side, id string, change func(*ticket.Ticket) error) {
	t.Helper()
	if _, err := s.store.Mutate(id, change); err != nil {
		t.Fatalf("mutate %s: %v", id, err)
	}
	flush(t, s)
}

// onlyOf returns the one entry of kind in got.
func onlyOf(t *testing.T, got []inbox.Entry, kind inbox.Kind) inbox.Entry {
	t.Helper()
	var out []inbox.Entry
	for _, e := range got {
		if e.Kind == kind {
			out = append(out, e)
		}
	}
	if len(out) != 1 {
		t.Fatalf("%d %s entries in %+v, want one", len(out), kind, got)
	}
	return out[0]
}

// recordMilestone writes milestone id's ref from this side and pushes it.
func recordMilestone(t *testing.T, s side, id, body string) {
	t.Helper()
	if err := s.syncer.RecordMilestone(id, "q4-"+id+".md", []byte(body)); err != nil {
		t.Fatal(err)
	}
	flush(t, s)
}

// A give-back of a ticket of mine from signoff records an entry from the person
// who gave it back, with the reason of the note the move wrote.
func TestAGiveBackOfMyTicketRecordsAnEntry(t *testing.T) {
	ada, grace, _ := twoSides(t)
	grace.syncer.IsMine = me("grace")
	id := createSent(t, ada, "to sign off")
	assign(t, ada, id, "grace")
	mutate(t, ada, id, func(tk *ticket.Ticket) error {
		return tk.Doc().SetScalar(ticket.FieldStatus, "signoff")
	})
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	mutate(t, ada, id, func(tk *ticket.Ticket) error {
		d := tk.Doc()
		for k, v := range map[string]string{
			ticket.FieldStatus:   "in-progress",
			ticket.FieldBackFrom: "signoff",
			ticket.FieldBackBy:   ticket.BackByPerson,
		} {
			if err := d.SetScalar(k, v); err != nil {
				return err
			}
		}
		return ticket.AppendNote(d, "the login check is missing", time.Now(), "ada")
	})
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	e := onlyOf(t, entriesOf(t, grace), inbox.GaveBack)
	if e.ID != id || e.From != "ada" || e.Text != "the login check is missing" {
		t.Errorf("give-back entry %+v, want %s from ada with the note as its reason", e, id)
	}
}

// My own give-back, made in this clone, is not news to me.
func TestMyOwnGiveBackRecordsNothing(t *testing.T) {
	ada, _, _ := twoSides(t)
	ada.syncer.IsMine = me("ada")
	id := createSent(t, ada, "mine to return")
	mutate(t, ada, id, func(tk *ticket.Ticket) error {
		return tk.Doc().SetScalar(ticket.FieldStatus, "signoff")
	})
	if _, err := ada.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	mutate(t, ada, id, func(tk *ticket.Ticket) error {
		d := tk.Doc()
		if err := d.SetScalar(ticket.FieldStatus, "in-progress"); err != nil {
			return err
		}
		return d.SetScalar(ticket.FieldBackFrom, "signoff")
	})
	if _, err := ada.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	if got := entriesOf(t, ada); len(got) != 0 {
		t.Errorf("own give-back recorded %+v, want nothing", got)
	}
}

// A rejection of a ticket of mine records an entry with the rejection's why.
func TestARejectionOfMyTicketRecordsAnEntry(t *testing.T) {
	ada, grace, _ := twoSides(t)
	grace.syncer.IsMine = me("grace")
	id := createSent(t, ada, "not wanted")
	assign(t, ada, id, "grace")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	mutate(t, ada, id, func(tk *ticket.Ticket) error {
		d := tk.Doc()
		for k, v := range map[string]string{
			ticket.FieldRejectedKind: ticket.RejectWontfix,
			ticket.FieldRejectedWhy:  "the board does not do this",
			ticket.FieldRejectedBy:   "ada",
		} {
			if err := d.SetScalar(k, v); err != nil {
				return err
			}
		}
		return nil
	})
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	e := onlyOf(t, entriesOf(t, grace), inbox.Rejected)
	if e.ID != id || e.From != "ada" || e.Text != "the board does not do this" {
		t.Errorf("rejection entry %+v, want %s from ada with the why", e, id)
	}
}

// A milestone that arrives after the first fetch is new, from whoever wrote its
// ref; the one that was there at the first fetch is not.
func TestANewMilestoneRecordsAnEntry(t *testing.T) {
	ada, grace, _ := twoSides(t)
	grace.syncer.IsMine = me("grace")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	id := milestone.LegacyID("q4")
	recordMilestone(t, ada, id, "---\ncolor: 45\n---\n")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	e := onlyOf(t, entriesOf(t, grace), inbox.NewMilestone)
	if e.Title != id || e.From != "ada" {
		t.Errorf("milestone entry %+v, want %s from ada", e, id)
	}
}

// An epic that arrives after the first fetch is new, from whoever wrote it.
func TestANewEpicRecordsAnEntry(t *testing.T) {
	ada, grace, _ := twoSides(t)
	grace.syncer.IsMine = me("grace")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	if _, err := ada.syncer.Repo.WriteEpic("launch", []byte("# launch\n"), ""); err != nil {
		t.Fatal(err)
	}
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	e := onlyOf(t, entriesOf(t, grace), inbox.NewEpic)
	if e.Title != "launch" || e.From != "ada" {
		t.Errorf("epic entry %+v, want launch from ada", e)
	}
}

// A milestone that gains its after: line after the first fetch is a roadmap
// entry; one that already had it is not.
func TestAMilestonePlacedOnTheRoadmapRecordsAnEntry(t *testing.T) {
	ada, grace, _ := twoSides(t)
	grace.syncer.IsMine = me("grace")
	id := milestone.LegacyID("q4")
	recordMilestone(t, ada, id, "---\ncolor: 45\n---\n")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	recordMilestone(t, ada, id, "---\ncolor: 45\nafter: []\n---\n")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	e := onlyOf(t, entriesOf(t, grace), inbox.Roadmap)
	if e.Title != id || e.From != "ada" {
		t.Errorf("roadmap entry %+v, want %s from ada", e, id)
	}
}

// Milestones and epics that exist at the first fetch are the baseline: their
// tips are kept, and nothing is reported.
func TestMilestonesAndEpicsAtTheFirstFetchRecordNothing(t *testing.T) {
	ada, grace, _ := twoSides(t)
	grace.syncer.IsMine = me("grace")
	recordMilestone(t, ada, milestone.LegacyID("q4"), "---\ncolor: 45\n---\n")
	if _, err := ada.syncer.Repo.WriteEpic("launch", []byte("# launch\n"), ""); err != nil {
		t.Fatal(err)
	}
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	for _, e := range entriesOf(t, grace) {
		if strings.HasPrefix(string(e.Kind), "new_") || e.Kind == inbox.Roadmap {
			t.Errorf("first fetch recorded %+v, want nothing for refs", e)
		}
	}
}
