package refsync_test

import (
	"errors"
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
	return at
}

// Every queued entry followed by every new one, over a file edited by hand, the
// teammate writing before or after the queued one: their change goes only with
// a delete that had fetched it, the own write arrives or is held or refused,
// and a removed ref stays removed. A file that left the board is brought back
// as 'git checkout' does. 'logbook' stands for every filing: they all queue
// through RecordFiled. "merged" and "held" are a write the remote refused,
// waiting with the teammate's change merged into it.
func TestNoPairOfQueuedAndNewEntryLosesTheTeammate(t *testing.T) {
	queuedKinds := []string{"write", "delete", "note+delete", "logbook", "note+logbook",
		"merged", "merged+delete", "merged+logbook", "held", "held+delete", "held+logbook"}
	for _, queued := range queuedKinds {
		for _, next := range []string{"write", "delete", "logbook"} {
			for _, by := range []string{"same by", "other by"} {
				for _, team := range []string{"same stamp", "later", "removed"} {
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
	before := when == "fetched before the queued"
	// Older than this table: once the removal is fetched and nothing is queued,
	// nothing says the ticket ever had a ref (QW6F9B).
	if team == "removed" && before && (queued == "logbook" || queued == "delete" && next != "delete") {
		t.Skip("QW6F9B: the next write brings the removed ticket back")
	}
	checks := 0
	check := func(ok bool, format string, args ...any) {
		t.Helper()
		checks++
		if !ok {
			t.Errorf(format, args...)
		}
	}
	defer func() {
		if checks == 0 && !t.Failed() {
			t.Error("the row asserted nothing")
		}
	}()

	ada, grace, id, remote := bothHold(t)
	path := ticketPath(t, ada, id)
	first, after, _ := strings.Cut(queued, "+")
	switch first {
	case "note":
		first = after
	case "merged", "held":
		field := "size"
		if first == "held" {
			field = "goal" // ada writes it too
		}
		onRef(t, grace, id, func(c string) string {
			return fm(t, fm(t, c, field, "GRACE1"), ticket.FieldUpdatedBy, "grace")
		})
		setField(t, ada, id, "goal", "ADA1")
		flush(t, ada)
		if e, ok := ada.syncer.Pending(id); !ok || (first == "held") != (len(e.Held()) > 0) {
			t.Fatalf("no %s entry waits: %v %+v", first, ok, e)
		}
		first = after
	}
	edited := fileOf(t, ada, id) + "- MINE\n"
	if by == "other by" {
		edited = fm(t, edited, ticket.FieldUpdatedBy, "somebody")
	}
	put(t, path, edited)
	if queued == "write" || strings.HasPrefix(queued, "note+") {
		write(t, ada, id, func(tk *ticket.Ticket) error {
			return ticket.AppendNote(tk.Doc(), "n", time.Now(), "ada")
		})
	}
	if first == "write" {
		first = ""
	}
	teammate := func(seen string) {
		if team == "removed" {
			run(t, remote, "git", "update-ref", "-d", "refs/jaira/tickets/"+id)
			return
		}
		at := stampOf(t, seen)
		if team == "later" {
			at = at.Truncate(time.Second).Add(time.Second)
		}
		onRef(t, grace, id, func(c string) string {
			c = fm(t, fm(t, c, "context", "TEAM"), ticket.FieldUpdatedBy, "grace")
			return fm(t, c, ticket.FieldUpdatedAt, ticket.FormatStamp(at))
		})
	}
	if before {
		teammate(fileOf(t, ada, id))
		fetch(t, ada)
	}
	// What 'git checkout' brings back after the file left.
	kept := fileOf(t, ada, id)
	var filed string
	if first != "" {
		// A refusal leaves the file where it is.
		if p, err := entryOps[first](ada, id); err == nil {
			filed = p
		}
	}
	if !before {
		teammate(kept)
		if when == "fetched after it" {
			fetch(t, ada)
		}
	}
	if first != "" {
		if filed != "" {
			if err := os.Remove(filed); err != nil {
				t.Fatal(err)
			}
		}
		put(t, path, kept)
	}

	file := fileOf(t, ada, id)
	_, refused := entryOps[next](ada, id)
	if refused != nil {
		check(errors.Is(refused, ticket.ErrStale), "refused without the reason: %v", refused)
		check(fileOf(t, ada, id) == file, "refused, and the file changed:\n%s", fileOf(t, ada, id))
	}
	held, deleteRefused := false, false
	for range 4 {
		for _, r := range flush(t, ada) {
			held = held || r.Outcome == outbox.Held
			deleteRefused = deleteRefused || r.Op == outbox.OpDelete && r.Outcome == outbox.Rejected
		}
		if _, ok := ada.syncer.Pending(id); !ok || held {
			break
		}
	}
	_, pending := ada.syncer.Pending(id)
	check(held || !pending, "neither sent nor held: the entry still waits")

	if team == "removed" {
		check(!onRemote(t, remote, id), "the removed ticket is back")
		return
	}
	// Only a delete takes the teammate's change along, and only one that had
	// it: the new one, or the queued one where the write after it was refused.
	mayDelete := next == "delete" && when != "unfetched" ||
		refused != nil && strings.HasSuffix(queued, "delete") && before
	if !onRemote(t, remote, id) {
		check(mayDelete, "the ref is gone, with a change this clone had not seen or did not delete")
		return
	}
	ref := remoteOf(t, remote, id)
	check(strings.Contains(ref, "TEAM"), "the teammate's text is gone:\n%s", ref)
	if strings.HasPrefix(queued, "merged") || strings.HasPrefix(queued, "held") {
		check(strings.Contains(ref, "GRACE1"), "the teammate's first change is gone:\n%s", ref)
	}
	switch {
	case refused != nil || held:
	case next == "delete":
		check(deleteRefused, "the delete was neither carried out nor refused")
	case next == "write":
		check(strings.Contains(ref, "MINE") && strings.Contains(ref, "ADA"), "the own write did not arrive:\n%s", ref)
	default:
		check(strings.Contains(ref, "MINE"), "the filed ticket did not arrive:\n%s", ref)
	}
}
