package refsync_test

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

// Rewrite takes a ticket with no current file here, leaves an old file byte for
// byte as it is, and writes what a write of a file writes.
func TestRewriteTakesARefOnlyAndABehindTicket(t *testing.T) {
	note := func(t *ticket.Ticket) error {
		t.Doc().SetBody(t.Doc().Body() + "\nsee /home/someone/x\n")
		if err := t.Doc().SetScalar(ticket.FieldHandoverMessage, "old"); err != nil {
			return err
		}
		return t.Doc().SetScalar(ticket.FieldAssignee, "grace")
	}
	for _, place := range []string{"ref", "behind", "file", "current", "queued"} {
		t.Run(place, func(t *testing.T) {
			t.Setenv("HOME", "/home/someone")
			t.Setenv("USERPROFILE", "/home/someone")
			ada, _, _ := twoSides(t)
			id, f := sentTicket(t, ada, "Rewritten")
			switch place {
			case "ref":
				if err := os.Remove(f.Path); err != nil {
					t.Fatal(err)
				}
			case "behind":
				moveRef(t, ada, id)
			case "queued":
				if _, err := ada.store.Mutate(id, func(*ticket.Ticket) error { return nil }); err != nil {
					t.Fatal(err)
				}
			}
			old, _ := os.ReadFile(f.Path)
			before, _ := ada.syncer.Repo.SHA(id)
			change := note
			if place == "file" {
				// The same change through the store, to compare with.
				got, err := ada.store.Mutate(id, change)
				if err != nil {
					t.Fatal(err)
				}
				checkAmended(t, got)
				return
			}
			got, err := ada.syncer.Rewrite(id, change)
			after, _ := ada.syncer.Repo.SHA(id)
			if now, _ := os.ReadFile(f.Path); string(now) != string(old) {
				t.Errorf("the file was written:\n%s", now)
			}
			switch place {
			case "current", "queued":
				want := refsync.ErrFileCurrent
				if place == "queued" {
					want = refsync.ErrUnsent
				}
				if !errors.Is(err, want) || after != before {
					t.Fatalf("%v, ref moved %v; want %v", err, after != before, want)
				}
				return
			}
			if err != nil || after == before {
				t.Fatalf("%v, ref moved %v", err, after != before)
			}
			if got.ReadOnly != (place == "ref") || got.BehindRef != (place == "behind") || (got.Path == "") != (place == "ref") {
				t.Errorf("says it lies: read only %v, behind %v, path %q", got.ReadOnly, got.BehindRef, got.Path)
			}
			checkAmended(t, got)
		})
	}
}

func checkAmended(t *testing.T, got *ticket.Ticket) {
	t.Helper()
	text := got.Doc().String()
	if !strings.Contains(text, "see ~/x") || strings.Contains(text, "/home/someone") {
		t.Errorf("home directory:\n%s", text)
	}
	if by, _, _ := got.Doc().Scalar(ticket.FieldAssignedBy); by == "" || got.UpdatedBy == "" || got.UpdatedAt.IsZero() {
		t.Errorf("assigned-by %q, updated-by %q at %v", by, got.UpdatedBy, got.UpdatedAt)
	}
	// Written in the same change as the assignee, so it stays.
	if m, _, _ := got.Doc().Scalar(ticket.FieldHandoverMessage); m != "old" {
		t.Errorf("handover %q", m)
	}
}

func TestRewriteEndsTheLastHandover(t *testing.T) {
	ada, _, _ := twoSides(t)
	id, f := sentTicket(t, ada, "Handed")
	if _, err := ada.store.Mutate(id, func(t *ticket.Ticket) error {
		return t.Doc().SetScalar(ticket.FieldHandoverBranch, "feat/x")
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := ada.syncer.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(f.Path); err != nil {
		t.Fatal(err)
	}
	got, err := ada.syncer.Rewrite(id, func(t *ticket.Ticket) error {
		return t.Doc().SetScalar(ticket.FieldAssignee, "grace")
	})
	if err != nil {
		t.Fatal(err)
	}
	if b, _, _ := got.Doc().Scalar(ticket.FieldHandoverBranch); b != "" {
		t.Errorf("handover-branch %q left", b)
	}
}
