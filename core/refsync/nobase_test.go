package refsync_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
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
	for _, name := range []string{"archive", "logbook", "reject"} {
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
				if _, err := entryOps[name](ada, id); err != nil {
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
// a removed ref stays removed, and a delete nobody wrote against is carried out.
// A file that left the board is brought back as 'git checkout' does. "merged"
// and "held" are a write the remote refused, waiting with the teammate's change
// merged into it.
//
// Left out, as no code tells it apart from a row that is here:
//   - archive and reject: every filing goes through RecordFiled, as logbook does
//   - a filing over the other entries: Record queues it like the write beside it
//   - the other updated-by after a merge: the write keeps the queued lease
//   - a later stamp with anything but the fetch after the queued entry: isStale
//     refuses it by the time alone
//   - a removal not fetched yet: the flush fetches it first
func TestNoPairOfQueuedAndNewEntryLosesTheTeammate(t *testing.T) {
	const before, after, unfetched = "fetched before the queued", "fetched after it", "unfetched"
	_, _, id, remote := bothHold(t)
	root := filepath.Dir(remote)
	for _, dir := range []string{"board.git", "ada", "grace"} { // two processes less per fetch and push
		run(t, filepath.Join(root, dir), "git", "config", "maintenance.auto", "false")
		run(t, filepath.Join(root, dir), "git", "config", "receive.autogc", "false")
	}
	for _, pair := range []struct {
		queued string
		next   []string
		bys    []string
	}{
		{"write", []string{"write", "delete", "logbook"}, []string{"same by", "other by"}},
		{"delete", []string{"write", "delete", "logbook"}, []string{"same by", "other by"}},
		{"note+delete", []string{"write", "delete"}, []string{"same by", "other by"}},
		{"logbook", []string{"write"}, []string{"same by", "other by"}},
		{"merged", []string{"write", "delete"}, []string{"same by"}},
		{"merged+delete", []string{"write", "delete", "logbook"}, []string{"same by"}},
		{"held", []string{"write", "delete"}, []string{"same by"}},
		{"held+delete", []string{"write", "delete"}, []string{"same by"}},
	} {
		for _, next := range pair.next {
			for _, by := range pair.bys {
				for _, c := range [][2]string{
					{"same stamp", before}, {"same stamp", after}, {"same stamp", unfetched},
					{"later", after}, {"removed", before}, {"removed", after}, {"nobody", after},
				} {
					team, when := c[0], c[1]
					if team == "later" && by == "other by" || team == "nobody" && next != "delete" {
						continue
					}
					t.Run(strings.Join([]string{pair.queued, next, by, team, when}, "/"), func(t *testing.T) {
						t.Parallel() // JAIRA_HOME is set by bothHold, and its state is kept per directory
						pairRow(t, root, id, pair.queued, next, by, team, when)
					})
				}
			}
		}
	}
}

// copyOfBoth is what bothHold made under root, copied instead of cloned. Only
// the repositories: other rows write to the home beside them.
func copyOfBoth(t *testing.T, root string) (ada, grace side, remote string) {
	t.Helper()
	to := t.TempDir()
	for _, dir := range []string{"board.git", "ada", "grace"} {
		if err := os.CopyFS(filepath.Join(to, dir), os.DirFS(filepath.Join(root, dir))); err != nil {
			t.Fatal(err)
		}
	}
	remote = filepath.Join(to, "board.git")
	open := func(name string) side {
		run(t, filepath.Join(to, name), "git", "remote", "set-url", "origin", remote)
		return sideAt(t, filepath.Join(to, name), name)
	}
	return open("ada"), open("grace"), remote
}

func pairRow(t *testing.T, root, id, queued, next, by, team, when string) {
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

	ada, grace, remote := copyOfBoth(t, root)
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
		if first == "merged" {
			offChain(t, ada, id)
		}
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
		if team == "nobody" {
			return
		}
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
	if pending && !held {
		t.Error("neither sent nor held: the entry still waits")
	}

	if team == "nobody" {
		check(!onRemote(t, remote, id), "nobody else wrote, and the delete was not carried out")
		return
	}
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

// A delete over an unsent write whose base is unknown leases the ref as that
// write saw it: what a teammate wrote since stays, fetched or not.
func TestADeleteOverAnUnknownBaseTakesNoLaterWriteAlong(t *testing.T) {
	for _, team := range []string{"nobody", "wrote", "wrote and was fetched", "wrote between two edits"} {
		t.Run(team, func(t *testing.T) {
			ada, grace, id, remote := bothHold(t)
			put(t, ticketPath(t, ada, id), fm(t, fileOf(t, ada, id), ticket.FieldUpdatedBy, "somebody"))
			setField(t, ada, id, "goal", "MINE")
			if e, _ := ada.syncer.Pending(id); e.Lease != gitref.NoBase {
				t.Fatalf("lease %q; the base should be unknown", e.Lease)
			}
			if team != "nobody" {
				setField(t, grace, id, "context", "TEAM")
				sent(t, grace)
			}
			if team == "wrote and was fetched" || team == "wrote between two edits" {
				fetch(t, ada)
			}
			if team == "wrote between two edits" {
				setField(t, ada, id, "goal", "MINE AGAIN")
			}
			if _, err := ada.store.Delete(id, nil); err != nil {
				t.Fatal(err)
			}
			got := flush(t, ada)
			if team == "nobody" {
				if len(got) != 1 || got[0].Outcome != outbox.Sent || onRemote(t, remote, id) {
					t.Fatalf("the delete was not carried out: %+v", got)
				}
				return
			}
			if len(got) != 1 || got[0].Outcome != outbox.Rejected {
				t.Errorf("want the delete refused, got %+v", got)
			}
			if !strings.Contains(remoteOf(t, remote, id), "TEAM") {
				t.Error("the teammate's write is gone from the remote")
			}
			if len(ada.syncer.LostRaces()) != 1 {
				t.Error("the refused delete is not on file for the next command")
			}
		})
	}
}
