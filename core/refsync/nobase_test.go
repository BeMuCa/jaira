package refsync_test

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/outbox"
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
				case "unchanged":
					// Nobody else wrote, but the base is unknown: held, not put over.
					if !strings.Contains(strings.Join(lines, "\n"), string(outbox.Held)) {
						t.Errorf("not held:\n%s", strings.Join(lines, "\n"))
					}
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

// entryOps are the commands that queue an entry. Each returns the path of the
// copy it filed off the board, or "".
var entryOps = map[string]func(s side, id string) (string, error){
	"write": func(s side, id string) (string, error) {
		_, err := s.store.Mutate(id, func(tk *ticket.Ticket) error { return tk.Doc().SetScalar("external", "ADA") })
		return "", err
	},
	"delete": func(s side, id string) (string, error) {
		_, err := s.store.Delete(id, nil)
		return "", err
	},
	"archive": func(s side, id string) (string, error) { return s.store.Archive(id) },
	"logbook": func(s side, id string) (string, error) { return s.store.Logbook(id, "as-20261222", nil) },
	"reject": func(s side, id string) (string, error) {
		return s.store.Reject(id, ticket.RejectWontfix, "no", "", time.Now())
	},
}

func stampOf(t *testing.T, content string) time.Time {
	t.Helper()
	_, rest, _ := strings.Cut(content, "\n"+ticket.FieldUpdatedAt+": ")
	line, _, _ := strings.Cut(rest, "\n")
	at, err := time.Parse(time.RFC3339Nano, strings.Trim(line, `"`))
	if err != nil {
		t.Fatal(err)
	}
	return at.Truncate(time.Second)
}

// Every queued entry followed by every new one, over a file edited by hand, the
// teammate writing before or after the queued one: their change goes only with
// a delete or filing that had fetched it, the own write arrives or is held or
// refused, and a removed ref stays removed. A file that left the board is
// brought back as 'git checkout' does. 'logbook' stands for every filing: they
// all queue through RecordFiled.
func TestNoPairOfQueuedAndNewEntryLosesTheTeammate(t *testing.T) {
	queuedKinds := []string{"write", "delete", "note+delete", "logbook", "note+logbook"}
	for _, queued := range queuedKinds {
		for _, next := range []string{"write", "delete", "logbook"} {
			for _, by := range []string{"same by", "other by"} {
				for _, team := range []string{"same second", "later", "removed"} {
					for _, when := range []string{"fetched before the queued", "fetched after it", "unfetched"} {
						name := queued + "/" + next + "/" + by + "/" + team + "/" + when
						t.Run(name, func(t *testing.T) { pairRow(t, queued, next, by, team, when) })
					}
				}
			}
		}
	}
}

func pairRow(t *testing.T, queued, next, by, team, when string) {
	// Older than this table: once the removal is fetched and nothing is queued,
	// nothing says the ticket ever had a ref (QW6F9B).
	if team == "removed" && when == "fetched before the queued" &&
		(queued == "logbook" || queued == "delete" && next != "delete") {
		t.Skip("QW6F9B: the next write brings the removed ticket back")
	}
	ada, grace, id, remote := bothHold(t)
	path := ticketPath(t, ada, id)
	edited := fileOf(t, ada, id) + "- MINE\n"
	if by == "other by" {
		edited = fm(t, edited, ticket.FieldUpdatedBy, "somebody")
	}
	put(t, path, edited)
	first, noted := strings.CutPrefix(queued, "note+")
	if noted || first == "write" {
		write(t, ada, id, func(tk *ticket.Ticket) error {
			return ticket.AppendNote(tk.Doc(), "n", time.Now(), "ada")
		})
	}
	teammate := func(seen string) {
		if team == "removed" {
			run(t, remote, "git", "update-ref", "-d", "refs/jaira/tickets/"+id)
			return
		}
		at := stampOf(t, seen)
		if team == "later" {
			at = at.Add(time.Second)
		}
		onRef(t, grace, id, func(c string) string {
			c = fm(t, fm(t, c, "context", "TEAM"), ticket.FieldUpdatedBy, "grace")
			return fm(t, c, ticket.FieldUpdatedAt, at.UTC().Format(time.RFC3339))
		})
	}
	if when == "fetched before the queued" {
		teammate(fileOf(t, ada, id))
		fetch(t, ada)
	}
	// What 'git checkout' brings back after the file left.
	kept := fileOf(t, ada, id)
	var later string
	if first != "write" {
		// A refusal leaves the file where it is.
		if filed, err := entryOps[first](ada, id); err == nil && filed != "" {
			later = filed
		}
	}
	if when != "fetched before the queued" {
		teammate(kept)
		if when == "fetched after it" {
			fetch(t, ada)
		}
	}
	if first != "write" {
		if later != "" {
			if err := os.Remove(later); err != nil {
				t.Fatal(err)
			}
		}
		put(t, path, kept)
	}

	_, refused := entryOps[next](ada, id)
	held := settle(t, ada, id)

	// A delete or filing that had the teammate's state takes it along, the
	// queued delete too where the write after it is refused and it still goes.
	knowingly := next != "write" && when != "unfetched" ||
		refused != nil && strings.HasSuffix(queued, "delete") && when == "fetched before the queued"
	if team == "removed" {
		if onRemote(t, remote, id) {
			t.Errorf("the removed ticket is back:\n%s", remoteOf(t, remote, id))
		}
		return
	}
	if !onRemote(t, remote, id) {
		if !knowingly {
			t.Fatal("the ref is gone, with a change this clone had not seen or did not remove")
		}
		return
	}
	ref := remoteOf(t, remote, id)
	if !strings.Contains(ref, "TEAM") && !knowingly {
		t.Errorf("the teammate's text is gone:\n%s", ref)
	}
	if next == "write" && refused == nil && !held {
		has(t, "the remote", ref, "MINE", "ADA")
	}
}
