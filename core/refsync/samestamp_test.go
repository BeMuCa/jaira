package refsync_test

import (
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/ticket"
)

// fm returns content with one frontmatter field set and no other touched.
func fm(t *testing.T, content, key, val string) string {
	t.Helper()
	d, err := ticket.ParseDoc([]byte(content))
	if err != nil {
		t.Fatal(err)
	}
	set := d.SetScalar
	if key == ticket.FieldUpdatedAt {
		set = d.SetRaw // unquoted, as jaira writes it
	}
	if err := set(key, val); err != nil {
		t.Fatal(err)
	}
	return string(d.Bytes())
}

// settle sends until nothing is left to send or the write is held.
func settle(t *testing.T, s side, id string) (held bool) {
	t.Helper()
	for range 4 {
		for _, r := range flush(t, s) {
			if r.Outcome == outbox.Held {
				return true
			}
		}
		if _, ok := s.syncer.Pending(id); !ok {
			return false
		}
	}
	t.Fatal("the write never settled")
	return false
}

func fetch(t *testing.T, s side) {
	t.Helper()
	if err := s.syncer.Repo.Fetch(); err != nil {
		t.Fatal(err)
	}
}

// A file that never held the ref's current state is not put over it, also
// when both carry the same updated-at.
//
// Left out, a known limit: an unsent copy from another worktree with the same
// updated-by. Nothing in the file tells the two apart.
func TestAnEqualStampNeverPutsAnOldFileOverTheRef(t *testing.T) {
	for _, file := range []string{"hand-edit", "worktree", "unsent-copy"} {
		for _, by := range []string{"ada", "grace"} {
			for _, fetched := range []bool{true, false} {
				if file == "unsent-copy" && by == "ada" {
					continue
				}
				name := file + "/" + by
				if fetched {
					name += "/fetched"
				}
				t.Run(name, func(t *testing.T) {
					ada, grace, id, remote := bothHold(t)
					writer := ada
					var old string
					switch file {
					case "hand-edit":
						old = fileOf(t, ada, id) + "- MINE\n"
					case "worktree":
						run(t, ada.dir, "git", "commit", "--quiet", "--allow-empty", "-m", "first")
						writer = worktreeOf(t, ada, "ada2")
						old = fileOf(t, ada, id) + "- MINE\n"
					case "unsent-copy":
						run(t, ada.dir, "git", "commit", "--quiet", "--allow-empty", "-m", "first")
						writer = worktreeOf(t, ada, "ada2")
						setField(t, ada, id, "goal", "UNSENT")
						old = newestText(t, ada, id) + "- MINE\n"
					}
					put(t, ticketPath(t, writer, id), old)
					onRef(t, grace, id, func(c string) string {
						// The teammate's clock is behind by just enough.
						d, _ := ticket.ParseDoc([]byte(old))
						at, _, _ := d.Scalar(ticket.FieldUpdatedAt)
						c = fm(t, fm(t, c, "context", "TEAM"), ticket.FieldUpdatedBy, by)
						return fm(t, c, ticket.FieldUpdatedAt, at)
					})
					if fetched {
						fetch(t, writer)
					}
					setField(t, writer, id, "external", "ADA")
					held := settle(t, writer, id)
					got := remoteOf(t, remote, id)
					has(t, "the remote", got, "TEAM")
					if !held {
						has(t, "the remote", got, "MINE", "ADA")
					}
				})
			}
		}
	}
}

// Guards: a plain hand edit on the current state is sent, unmerged and unheld.
func TestAHandEditOnTheCurrentStateIsSent(t *testing.T) {
	for _, what := range []string{"body", "field-set-twice"} {
		for _, fetched := range []bool{true, false} {
			name := what
			if fetched {
				name += "/fetched"
			}
			t.Run(name, func(t *testing.T) {
				ada, _, id, remote := bothHold(t)
				file := fileOf(t, ada, id) + "- MINE\n"
				if what == "field-set-twice" {
					setField(t, ada, id, "goal", "first")
					sent(t, ada)
					setField(t, ada, id, "goal", "second")
					sent(t, ada)
					file = fm(t, newestText(t, ada, id), "goal", "MINE")
				}
				put(t, ticketPath(t, ada, id), file)
				if fetched {
					fetch(t, ada)
				}
				setField(t, ada, id, "external", "ADA")
				r := one(t, ada)
				if r.Outcome != outbox.Sent || r.Merged {
					t.Fatalf("got %s merged=%v", r.Outcome, r.Merged)
				}
				has(t, "the remote", remoteOf(t, remote, id), "MINE", "ADA")
			})
		}
	}
}

// nextSecond waits until the wall clock shows a new second.
func nextSecond() {
	time.Sleep(time.Until(time.Now().Truncate(time.Second).Add(time.Second)))
}

// Several writes in one second carry a fraction. A teammate who writes the same
// field a moment later, with a correct clock, is not taken for the older side. One
// who had not seen them is asked: her write would take the accepted one back.
func TestAWriteAfterABurstIsNotTakenForTheOlderOne(t *testing.T) {
	for _, fetched := range []bool{true, false} {
		for _, later := range []string{"same-second", "next-second"} {
			name := "unfetched/" + later
			if fetched {
				name = "fetched/" + later
			}
			t.Run(name, func(t *testing.T) {
				ada, grace, id, remote := bothHold(t)
				nextSecond()
				for _, v := range []string{"a", "b", "c", "d", "burst"} {
					setField(t, ada, id, "assignee", v)
				}
				sent(t, ada)
				if fetched {
					gitPull(t, grace, id)
					fetch(t, grace)
				}
				if later == "next-second" {
					nextSecond()
				}
				setField(t, grace, id, "assignee", "LATER")
				if held := settle(t, grace, id); held == fetched {
					t.Fatalf("held: %v", held)
				}
				want := "assignee: burst"
				if fetched {
					want = "assignee: LATER"
				}
				has(t, "the remote", remoteOf(t, remote, id), want)
			})
		}
	}
}

// jaira 0.6.13 wrote several ref states with one updated-at and updated-by.
// sharedStamp is such a history in which key differs between the states, with
// ada's file the newest one plus a hand edit, then set.
func sharedStamp(t *testing.T, key string, edit func(file string) string) (s side, id, remote string) {
	t.Helper()
	ada, _, id, remote := bothHold(t)
	for _, v := range []string{"A", "B"} {
		onRef(t, ada, id, func(c string) string { return fm(t, c, key, v) })
	}
	fetch(t, ada)
	file := run(t, ada.dir, "git", "show", "refs/jaira/tickets/"+id+":"+id+".md")
	put(t, ticketPath(t, ada, id), edit(strings.TrimRight(file, "\n")+"\n"))
	setField(t, ada, id, "external", "ADA")
	return ada, id, remote
}

// A plain hand edit on the current state of such a history is sent. One of the
// very field the states differ in may be of either, so it is asked about.
func TestAHandEditOnASharedStampHistoryIsSent(t *testing.T) {
	for _, c := range []struct {
		name, differs, want string
		edit                func(string) string
	}{
		{"body", "goal", "MINE", func(f string) string { return f + "- MINE\n" }},
		{"other-field", "assignee", "goal: MINE", func(f string) string { return fm(t, f, "goal", "MINE") }},
		{"differing-scalar", "assignee", "assignee: MINE", func(f string) string { return fm(t, f, "assignee", "MINE") }},
	} {
		t.Run(c.name, func(t *testing.T) {
			ada, id, remote := sharedStamp(t, c.differs, c.edit)
			held := settle(t, ada, id)
			if held != (c.name == "differing-scalar") {
				t.Fatalf("held: %v", held)
			}
			if held {
				has(t, "ada's file", fileOf(t, ada, id), c.want, "conflict-theirs-assignee: B")
				return
			}
			has(t, "the remote", remoteOf(t, remote, id), c.want, "ADA")
		})
	}
}

// The one exception: an edit of the prose field that differs between two such
// states is byte for byte the same edit of the older one, so it is held.
func TestAHandEditOfTheDifferingProseOnASharedStampHistoryIsHeld(t *testing.T) {
	ada, id, remote := sharedStamp(t, "goal", func(f string) string { return fm(t, f, "goal", "MINE") })
	r := one(t, ada)
	if r.Outcome != outbox.Held || !strings.Contains(r.TicketLine(), "jaira resolve") {
		t.Fatalf("got %s %q", r.Outcome, r.TicketLine())
	}
	has(t, "the remote", remoteOf(t, remote, id), "goal: B")
}

// Mixed builds: this build leaves a fraction, jaira 0.6.13 writes a whole
// second later, this build writes again. Nothing is dropped.
func TestAWriteAfterAnOlderBuildDropsNothing(t *testing.T) {
	for _, fetched := range []bool{true, false} {
		name := "unfetched"
		if fetched {
			name = "fetched"
		}
		t.Run(name, func(t *testing.T) {
			ada, grace, id, remote := bothHold(t)
			nextSecond()
			setField(t, ada, id, "assignee", "one")
			setField(t, ada, id, "assignee", "two")
			sent(t, ada)
			if now := newestText(t, ada, id); !strings.Contains(now, ".001Z") {
				t.Fatalf("no fraction:\n%s", now)
			}
			nextSecond()
			onRef(t, grace, id, func(c string) string {
				c = fm(t, fm(t, c, "context", "OLD-BUILD"), ticket.FieldUpdatedBy, "grace")
				// 0.6.13 stamps a whole second.
				return fm(t, c, ticket.FieldUpdatedAt, ticket.FormatTime(time.Now()))
			})
			if fetched {
				gitPull(t, ada, id)
				fetch(t, ada)
			}
			setField(t, ada, id, "external", "ADA")
			if settle(t, ada, id) {
				t.Fatal("held")
			}
			has(t, "the remote", remoteOf(t, remote, id), "OLD-BUILD", "ADA", "assignee: two")
		})
	}
}
