package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// onDisk brings a ticket created on its ref into the working tree.
func onDisk(t *testing.T, dir string, ids ...string) {
	t.Helper()
	for _, id := range ids {
		cliOK(t, dir, "pull", id)
	}
}

func boardCard(t *testing.T, b *web.Board, id string) map[string]any {
	t.Helper()
	for _, ts := range b.Tickets {
		for _, tk := range ts {
			if tk["id"] == id {
				return tk["card"].(map[string]any)
			}
		}
	}
	t.Fatalf("ticket %s is on no lane", id)
	return nil
}

// The card's rule-bound facts are computed once, here, and the page draws
// them: who is "me" under an alias, the plan and DoD counts, a ticket of a
// lane the board has no file for, and logbook cards that are not in any lane.
func TestWebBoardCardCarriesTheRuleBoundFlags(t *testing.T) {
	dir, _ := twoBoards(t)
	mine := createTicket(t, dir, "Mine", "--assignee", "ada")
	theirs := createTicket(t, dir, "Theirs", "--assignee", "grace")
	ghost := createTicket(t, dir, "Ghost")
	waits := createTicket(t, dir, "Waits", "--blocked-by", mine)
	onDisk(t, dir, mine, ghost)
	cliOK(t, dir, "dod", mine, "1", "--done", "--proof", "x")

	// A ticket in a lane no file describes.
	src := webSrc(t, dir)
	tk, _, err := src.s.LoadAnywhere(ghost)
	if err != nil {
		t.Fatal(err)
	}
	p := tk.Path
	raw, _ := os.ReadFile(p)
	if err := os.WriteFile(p, []byte(strings.Replace(string(raw), "status: backlog", "status: nowhere", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	src = webSrc(t, dir)

	b, err := src.Board("")
	if err != nil {
		t.Fatal(err)
	}
	if c := boardCard(t, b, mine); c["assignee_me"] != true || c["dod_done"] != 1 || c["dod_total"] != 1 {
		t.Errorf("own ticket card = %v", c)
	}
	if c := boardCard(t, b, waits); c["blocked"] != true {
		t.Errorf("a ticket behind an open blocker is not blocked: %v", c)
	}
	if c := boardCard(t, b, mine); c["blocked"] != false || c["unworked"] != false {
		t.Errorf("backlog lane owes nothing, card = %v", c)
	}
	if c := boardCard(t, b, theirs); c["assignee_me"] != false || c["band"] != "" {
		t.Errorf("a teammate's ticket card = %v", c)
	}
	var last web.Lane
	last = b.Lanes[len(b.Lanes)-1]
	if last.ID != "nowhere" || !last.Unknown || len(b.Tickets["nowhere"]) != 1 {
		t.Errorf("last lane = %+v with %d tickets, want the unknown lane holding the ticket", last, len(b.Tickets["nowhere"]))
	}
	if b.Me != "ada" {
		t.Errorf("me = %q", b.Me)
	}
}

// A ticket filed into the logbook is a card under the terminal lane with its
// day, of this board only, and counts in no lane.
func TestWebBoardLogbookCards(t *testing.T) {
	dir, _ := twoBoards(t)
	id := createTicket(t, dir, "Finished")
	other := createTicket(t, dir, "Elsewhere")
	onDisk(t, dir, id, other)
	src := webSrc(t, dir)
	day := time.Now().Format("20060102")
	for _, x := range []string{id, other} {
		if _, err := src.s.Logbook(x, "ada-"+day); err != nil {
			t.Fatal(err)
		}
	}
	b, err := src.Board("")
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Logbook) != 2 {
		t.Fatalf("logbook = %d cards, want 2", len(b.Logbook))
	}
	if got := b.Logbook[0]["filed"]; got != time.Now().Format("2006-01-02") {
		t.Errorf("filed = %v", got)
	}
	for l, ts := range b.Tickets {
		if len(ts) != 0 {
			t.Errorf("lane %s holds %d tickets, filed ones belong to no lane", l, len(ts))
		}
	}
}

// bandOf is the terminal board's snake rule.
func TestBandOf(t *testing.T) {
	ask := &lane.Lane{ID: "human", RequiresQuestion: true}
	sign := &lane.Lane{ID: "signoff", RequiresHumanExit: true}
	work := &lane.Lane{ID: "work", Context: lane.ContextShared}
	fresh := &lane.Lane{ID: "review", Context: lane.ContextFresh}
	done := &lane.Lane{ID: "done", Terminal: true, RequiresQuestion: true}
	live := &ticket.Ticket{ID: "A", ClaimedBy: "s", ClaimedAt: time.Now()}
	old := &ticket.Ticket{ID: "A", ClaimedBy: "s", ClaimedAt: time.Now().Add(-48 * time.Hour)}
	none := &ticket.Ticket{ID: "A"}
	for _, c := range []struct {
		name  string
		l     *lane.Lane
		known bool
		t     *ticket.Ticket
		want  string
	}{
		{"question lane, unclaimed", ask, true, none, bandHuman},
		{"signoff lane, unclaimed", sign, true, none, bandHuman},
		{"work lane, live claim", work, true, live, bandAgent},
		{"fresh lane, live claim", fresh, true, live, bandReview},
		{"work lane, no claim", work, true, none, bandNone},
		{"work lane, expired claim without a process", work, true, old, bandNone},
		{"terminal lane never", done, true, live, bandNone},
		{"unknown lane never", work, false, live, bandNone},
	} {
		if got := bandOf(c.l, c.known, c.t); got != c.want {
			t.Errorf("%s: band = %q, want %q", c.name, got, c.want)
		}
	}
}

// The logbook folder is read by the board, so it is watched and a new day's
// folder moves the fingerprint.
func TestWebScanSeesTheLogbook(t *testing.T) {
	dir, _ := twoBoards(t)
	src := webSrc(t, dir)
	fp := func() string {
		sc, err := src.Scan()
		if err != nil {
			t.Fatal(err)
		}
		return sc.Fingerprint
	}
	watched := false
	for _, d := range src.WatchDirs() {
		watched = watched || d == src.s.LogbookDir()
	}
	if !watched {
		t.Error("the logbook directory is not watched")
	}
	before := fp()
	if err := os.MkdirAll(filepath.Join(src.s.LogbookDir(), "ada-20260101"), 0o755); err != nil {
		t.Fatal(err)
	}
	if fp() == before {
		t.Error("a new logbook folder did not move the fingerprint")
	}
}
