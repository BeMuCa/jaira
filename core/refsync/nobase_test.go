package refsync_test

import (
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
)

// handEditedOffline is ada with an unsent note on a file whose updated-by was
// changed by hand, so no state of the ref is known to be its base, and no
// route to the remote until online is called.
func handEditedOffline(t *testing.T) (ada, grace side, id, remote string, online func()) {
	t.Helper()
	ada, grace, id, remote = bothHold(t)
	run(t, ada.dir, "git", "remote", "set-url", "origin", remote+".unreachable")
	put(t, ticketPath(t, ada, id), fm(t, fileOf(t, ada, id), ticket.FieldUpdatedBy, "somebody"))
	write(t, ada, id, func(tk *ticket.Ticket) error {
		return ticket.AppendNote(tk.Doc(), "offline note", time.Now(), "ada")
	})
	return ada, grace, id, remote, func() {
		run(t, ada.dir, "git", "remote", "set-url", "origin", remote)
	}
}

func onRemote(t *testing.T, remote, id string) bool {
	t.Helper()
	return strings.TrimSpace(run(t, remote, "git", "for-each-ref", "refs/jaira/tickets/"+id)) != ""
}

// A delete that supersedes a write of unknown base goes out like any delete:
// only a teammate's change this clone has not seen refuses it.
func TestADeleteAfterAWriteOfUnknownBaseIsSent(t *testing.T) {
	for _, team := range []bool{false, true} {
		name := "alone"
		if team {
			name = "teammate wrote"
		}
		t.Run(name, func(t *testing.T) {
			ada, grace, id, remote, online := handEditedOffline(t)
			if team {
				setField(t, grace, id, "context", "TEAM")
				sent(t, grace)
			}
			if _, err := ada.store.Delete(id, nil); err != nil {
				t.Fatal(err)
			}
			online()
			r := one(t, ada)
			if _, queued := ada.syncer.Pending(id); queued {
				t.Fatalf("still queued: %s %v", r.Outcome, r.Err)
			}
			if !team {
				if onRemote(t, remote, id) {
					t.Errorf("the ref is still there: %s %q", r.Outcome, r.TicketLine())
				}
				return
			}
			if !onRemote(t, remote, id) || !strings.Contains(r.TicketLine(), "someone else wrote it first") {
				t.Fatalf("the teammate's change was deleted or not reported: %s %q", r.Outcome, r.TicketLine())
			}
			has(t, "the remote", remoteOf(t, remote, id), "TEAM")
		})
	}
}

// Filing and rejecting are writes: they merge with the ref, never over it, and
// never bring a removed ticket back.
func TestFilingAfterAWriteOfUnknownBaseKeepsTheTeammate(t *testing.T) {
	ops := map[string]func(s side, id string) error{
		"archive": func(s side, id string) error { _, err := s.store.Archive(id); return err },
		"logbook": func(s side, id string) error { _, err := s.store.Logbook(id, "as-20261222", nil); return err },
		"reject": func(s side, id string) error {
			_, err := s.store.Reject(id, ticket.RejectWontfix, "no", "", time.Now())
			return err
		},
	}
	for name, op := range ops {
		for _, ref := range []string{"unchanged", "teammate", "removed"} {
			t.Run(name+"/"+ref, func(t *testing.T) {
				ada, grace, id, remote, online := handEditedOffline(t)
				switch ref {
				case "teammate":
					setField(t, grace, id, "context", "TEAM")
					sent(t, grace)
				case "removed":
					run(t, remote, "git", "update-ref", "-d", "refs/jaira/tickets/"+id)
				}
				if err := op(ada, id); err != nil {
					t.Fatal(err)
				}
				online()
				var lines []string
				for range 3 {
					for _, r := range flush(t, ada) {
						lines = append(lines, string(r.Outcome)+" "+r.TicketLine())
					}
				}
				t.Log(strings.Join(lines, "\n"))
				switch ref {
				case "removed":
					if onRemote(t, remote, id) {
						t.Error("the removed ticket is back")
					}
				case "teammate":
					has(t, "the remote", remoteOf(t, remote, id), "TEAM")
				}
			})
		}
	}
}
