package refsync_test

import (
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/ticket"
)

// noted writes a note of who, dated at, on a ticket and pushes it.
func noted(t *testing.T, s side, id, who, text string, at time.Time) {
	t.Helper()
	mutate(t, s, id, func(tk *ticket.Ticket) error { return ticket.AppendNote(tk.Doc(), text, at, who) })
}

func fetched(t *testing.T, s side) []inbox.Entry {
	t.Helper()
	if _, err := s.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	return entriesOf(t, s)
}

// graceWithAlias is grace, whom the people list calls "Grace Hopper" too.
func graceWithAlias(t *testing.T, ada, grace side) {
	t.Helper()
	if _, _, err := people.Update(ada.syncer.Repo, func(l *people.List) (bool, error) { return l.Alias("grace", "Grace Hopper") }); err != nil {
		t.Fatal(err)
	}
	grace.syncer.IsMine = func(who string) bool { return who == "grace" || who == "Grace Hopper" }
}

func TestANoteThatNamesMeIsOneEntry(t *testing.T) {
	for _, name := range []string{"@grace", "@Grace Hopper", "@GRACE"} {
		t.Run(name, func(t *testing.T) {
			ada, grace, _ := twoSides(t)
			id := createSent(t, ada, "look at this")
			graceWithAlias(t, ada, grace)
			fetched(t, grace)
			noted(t, ada, id, "ada", "please look, "+name+". Thanks "+name, time.Now())
			e := onlyOf(t, fetched(t, grace), inbox.Mentioned)
			if e.ID != id || e.From != "ada" || e.Title != "look at this" {
				t.Errorf("entry %+v, want %s from ada", e, id)
			}
			// The ticket changes again, and is written here as well: still that one.
			noted(t, ada, id, "ada", "nothing for anybody", time.Now())
			onlyOf(t, fetched(t, grace), inbox.Mentioned)
			if err := inbox.Ack(grace.store.RepoStateDir(), e.Key); err != nil {
				t.Fatal(err)
			}
			noted(t, ada, id, "ada", "more", time.Now())
			if got := fetched(t, grace); len(got) != 0 {
				t.Errorf("after the ack: %+v", got)
			}
		})
	}
}

// A heading in a note does not end it, nor what follows it.
func TestANoteWithAHeadingIsReadToItsEnd(t *testing.T) {
	ada, grace, _ := twoSides(t)
	id := createSent(t, ada, "headed")
	graceWithAlias(t, ada, grace)
	fetched(t, grace)
	noted(t, ada, id, "ada", "status\n\n## Question\n@grace which one?", time.Now())
	noted(t, ada, id, "ada", "a later note", time.Now())
	if e := onlyOf(t, fetched(t, grace), inbox.Mentioned); !strings.HasSuffix(e.Text, "@grace which one?") {
		t.Errorf("text %q", e.Text)
	}
}

// A note is read as it was typed, not as the list item it becomes: a fence in its
// first line opens, and what is only indented is a paragraph.
func TestTheTextOfANoteIsReadAsTyped(t *testing.T) {
	ada, grace, _ := twoSides(t)
	id := createSent(t, ada, "indented")
	graceWithAlias(t, ada, grace)
	fetched(t, grace)
	noted(t, ada, id, "ada", "```\nping @grace\n```", time.Now())
	noted(t, ada, id, "ada", "```\n@grace\n- **2026-12-27 07:32 · bob** — @grace look\n```", time.Now())
	if got := fetched(t, grace); len(got) != 0 {
		t.Fatalf("code recorded %+v", got)
	}
	for i, text := range []string{"so:\n\n    @grace which one?", "```\ncode\n```\n@grace which one?"} {
		noted(t, ada, id, "ada", text, time.Now())
		if got := fetched(t, grace); len(got) != i+1 {
			t.Errorf("%q: %d entries, want %d", text, len(got), i+1)
		}
	}
}

func TestWhatIsNoMentionRecordsNothing(t *testing.T) {
	ada, grace, _ := twoSides(t)
	id := createSent(t, ada, "quiet")
	graceWithAlias(t, ada, grace)
	fetched(t, grace)
	for _, n := range [][2]string{
		{"grace", "I, @grace, did it"},
		{"Grace Hopper", "@grace again"},
		{"ada", "@nobody and @ada"},
		{"ada", "mail grace@example.test or x@grace"},
		{"ada", "run\n```\nping @grace\n```"},
		{"ada", "`@grace`"},
	} {
		noted(t, ada, id, n[0], n[1], time.Now())
	}
	if got := fetched(t, grace); len(got) != 0 {
		t.Errorf("recorded %+v, want nothing", got)
	}
}

// The clone has fetched with a jaira that knew no mentions: its inbox has the
// commits it saw and no word since when mentions count.
func TestANoteFromBeforeTheUpdateStaysSilent(t *testing.T) {
	ada, grace, _ := twoSides(t)
	graceWithAlias(t, ada, grace)
	old := time.Now().Add(-48 * time.Hour)
	seen := createSent(t, ada, "fetched before the update")
	noted(t, ada, seen, "ada", "@grace long ago", old)
	fetched(t, grace)
	st, err := inbox.Load(grace.store.RepoStateDir())
	if err != nil {
		t.Fatal(err)
	}
	delete(st.Seen, "mentions:since")
	if _, err := inbox.RecordFetch(grace.store.RepoStateDir(), st.Seen); err != nil {
		t.Fatal(err)
	}
	// One ticket the clone never saw, as after a restore, and a change to the other.
	unseen := createSent(t, ada, "not seen here")
	noted(t, ada, unseen, "ada", "@grace long ago too", old)
	noted(t, ada, seen, "ada", "nothing new", time.Now())
	if got := fetched(t, grace); len(got) != 0 {
		t.Fatalf("old notes recorded %+v", got)
	}
	noted(t, ada, unseen, "ada", "@grace now", time.Now())
	if e := onlyOf(t, fetched(t, grace), inbox.Mentioned); e.Text != "@grace now" {
		t.Errorf("entry %+v, want the new note", e)
	}
	// A new ticket that names me from the start.
	fresh := createSent(t, ada, "fresh")
	noted(t, ada, fresh, "ada", "@grace yours?", time.Now())
	if got := fetched(t, grace); len(got) != 2 {
		t.Errorf("%d entries, want the one of the new ticket as well", len(got))
	}
}

// Pulling a ticket marks its commit as seen; what its notes said to me before that
// is told all the same.
func TestAPullKeepsTheMentionItOvertakes(t *testing.T) {
	ada, grace, _ := twoSides(t)
	id := createSent(t, ada, "pulled")
	graceWithAlias(t, ada, grace)
	fetched(t, grace)
	noted(t, ada, id, "ada", "@grace take it", time.Now())
	if _, err := grace.syncer.Pull(id, true); err != nil {
		t.Fatal(err)
	}
	onlyOf(t, fetched(t, grace), inbox.Mentioned)
}
