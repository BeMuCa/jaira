package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/pr"
	"github.com/BeMuCa/jaira/core/session"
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

func boardCard(t *testing.T, b *web.Board, id string) web.Card {
	t.Helper()
	for _, ts := range b.Tickets {
		for _, tk := range ts {
			if tk["id"] == id {
				return tk["card"].(web.Card)
			}
		}
	}
	t.Fatalf("ticket %s is on no lane", id)
	return web.Card{}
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

	b, err := src.Board("", "")
	if err != nil {
		t.Fatal(err)
	}
	if c := boardCard(t, b, mine); !c.AssigneeMe || c.DoDDone != 1 || c.DoDTotal != 1 {
		t.Errorf("own ticket card = %v", c)
	}
	if c := boardCard(t, b, waits); !c.Blocked {
		t.Errorf("a ticket behind an open blocker is not blocked: %v", c)
	}
	if c := boardCard(t, b, mine); c.Blocked || c.Unworked {
		t.Errorf("backlog lane owes nothing, card = %v", c)
	}
	if c := boardCard(t, b, theirs); c.AssigneeMe || c.Band != "" {
		t.Errorf("a teammate's ticket card = %v", c)
	}
	var last web.Lane
	last = b.Lanes[len(b.Lanes)-1]
	if last.ID != "nowhere" || !last.Unknown || len(b.Tickets["nowhere"]) != 1 {
		t.Errorf("last lane = %+v with %d tickets, want the unknown lane holding the ticket", last, len(b.Tickets["nowhere"]))
	}
	if b.StaleAfterMS != session.StaleAfter.Milliseconds() {
		t.Errorf("stale_after_ms = %d", b.StaleAfterMS)
	}
}

// "Blocked" means a blocked-by entry has not cleared, and nothing else: a
// ticket in the terminal lane, a filed one and a not-ready one whose blockers
// are finished all show no flag, while one still behind an open blocker does.
func TestWebBoardBlockedFlagMeansWaitingOnly(t *testing.T) {
	dir, _ := twoBoards(t)
	dep := createTicket(t, dir, "Dep")
	open := createTicket(t, dir, "Open dep")
	done := createTicket(t, dir, "Done and blocked", "--blocked-by", dep)
	filed := createTicket(t, dir, "Filed and blocked", "--blocked-by", dep)
	spec := createTicket(t, dir, "Not ready", "--blocked-by", dep)
	waits := createTicket(t, dir, "Waits", "--blocked-by", open)
	onDisk(t, dir, dep, open, done, filed, spec, waits)
	src := webSrc(t, dir)
	toDone := func(id string) {
		t.Helper()
		tk, _, err := src.s.LoadAnywhere(id)
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := os.ReadFile(tk.Path)
		if err := os.WriteFile(tk.Path, []byte(strings.Replace(string(raw), "status: backlog", "status: done", 1)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	toDone(dep)
	toDone(done)
	toDone(filed)
	if _, err := src.s.Logbook(filed, "ada-"+time.Now().Format("20060102")); err != nil {
		t.Fatal(err)
	}
	b, err := webSrc(t, dir).Board("", "")
	if err != nil {
		t.Fatal(err)
	}
	for name, id := range map[string]string{"terminal": done, "not ready, blocker done": spec} {
		if boardCard(t, b, id).Blocked {
			t.Errorf("%s ticket is flagged blocked", name)
		}
	}
	if !boardCard(t, b, waits).Blocked {
		t.Error("a ticket behind an open blocker is not flagged blocked")
	}
	if len(b.Logbook) != 1 || b.Logbook[0]["card"].(web.Card).Blocked {
		t.Errorf("a filed ticket is flagged blocked: %v", b.Logbook)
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
	b, err := src.Board("", "")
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

// A repository whose .jaira went away is named as one without a board, in the
// one wording the page knows, not in the operating system's.
func TestWebScanSaysAGoneBoardIsNoBoard(t *testing.T) {
	dir, _ := twoBoards(t)
	src := webSrc(t, dir)
	if err := os.RemoveAll(src.s.TicketsDir()); err != nil {
		t.Fatal(err)
	}
	if _, err := src.Scan(); !errors.Is(err, ticket.ErrNoStore) {
		t.Errorf("Scan = %v, want ErrNoStore", err)
	}
}

// A ticket blocked by pr#<n> is flagged only while the pull request is open:
// the page reads the same cache the terminal board does.
func TestWebBoardPRBlockerClearsWhenMerged(t *testing.T) {
	dir, _ := twoBoards(t)
	merged := createTicket(t, dir, "Behind merged", "--blocked-by", "pr#12", "--assignee", "ada")
	open := createTicket(t, dir, "Behind open", "--blocked-by", "pr#13", "--assignee", "ada")
	onDisk(t, dir, merged, open)
	src := webSrc(t, dir)
	cache := `{"12":{"state":"merged","at":"2026-01-01T00:00:00Z"},"13":{"state":"open","at":"` + time.Now().UTC().Format(time.RFC3339) + `"}}`
	if err := os.MkdirAll(src.s.RepoStateDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src.s.RepoStateDir(), "pr-state.json"), []byte(cache), 0o644); err != nil {
		t.Fatal(err)
	}
	b, err := src.Board("", "")
	if err != nil {
		t.Fatal(err)
	}
	if boardCard(t, b, merged).Blocked {
		t.Error("a ticket behind a merged pull request is flagged blocked")
	}
	if !boardCard(t, b, open).Blocked {
		t.Error("a ticket behind an open pull request is not flagged blocked")
	}
}

// What the clock and a process decide moves the fingerprint, so the page
// refetches when an agent's lease runs out and when a logbook card ages out.
func TestWebScanSeesTheClock(t *testing.T) {
	dir, _ := twoBoards(t)
	id := createTicket(t, dir, "Claimed")
	onDisk(t, dir, id)
	cliOK(t, dir, "claim", id)
	src := webSrc(t, dir)
	tk, _, err := src.s.LoadAnywhere(id)
	if err != nil {
		t.Fatal(err)
	}
	src.now = func() time.Time { return tk.ClaimedAt.Add(time.Minute) }
	fp := func() string {
		sc, err := src.Scan()
		if err != nil {
			t.Fatal(err)
		}
		return sc.Fingerprint
	}
	inLease := fp()
	if fp() != inLease {
		t.Fatal("the fingerprint moves with no time passing")
	}
	src.now = func() time.Time { return tk.ClaimedAt.Add(ticket.ClaimTTL + time.Minute) }
	if fp() == inLease {
		t.Error("a lease running out did not move the fingerprint")
	}
	afterLease := fp()
	src.now = func() time.Time { return tk.ClaimedAt.AddDate(0, 0, 400) }
	if fp() == afterLease {
		t.Error("a logbook window moving on did not move the fingerprint")
	}
}

// A merged answer written to the PR cache lifts the pr# flag, so the
// fingerprint moves with the file; a missing file is fine.
func TestWebScanSeesThePRCache(t *testing.T) {
	dir, _ := twoBoards(t)
	src := webSrc(t, dir)
	fp := func() string {
		sc, err := src.Scan()
		if err != nil {
			t.Fatal(err)
		}
		return sc.Fingerprint
	}
	missing := fp()
	f := filepath.Join(src.s.RepoStateDir(), pr.CacheFile)
	if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f, []byte(`{"7":{"state":"open"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	open := fp()
	if open == missing {
		t.Error("a PR cache appearing did not move the fingerprint")
	}
	if err := os.WriteFile(f, []byte(`{"7":{"state":"merged","at":"2026-01-01T00:00:00Z"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if fp() == open {
		t.Error("a merged answer did not move the fingerprint")
	}
}

// Epics live on refs, so sorting a ticket in or out moves no file and no
// ticket: the fingerprint has to carry them or an open page never reloads.
func TestWebScanSeesAnEpicChange(t *testing.T) {
	dir, _ := twoBoards(t)
	a := createTicket(t, dir, "Login form")
	if out, err := runCLI(t, dir, "epic", "create", "magic-login", "--title", "Magic login"); err != nil {
		t.Fatalf("epic create: %v\n%s", err, out)
	}
	src := webSrc(t, dir)
	fp := func() string {
		sc, err := src.Scan()
		if err != nil {
			t.Fatal(err)
		}
		return sc.Fingerprint
	}
	before := fp()
	if fp() != before {
		t.Fatal("the fingerprint moves with nothing changed")
	}
	if out, err := runCLI(t, dir, "epic", "add", "magic-login", a); err != nil {
		t.Fatalf("epic add: %v\n%s", err, out)
	}
	if fp() == before {
		t.Error("a ticket added to an epic did not move the fingerprint")
	}
	// An unsent edit moves no ref tip, and a second one to the same queued epic
	// keeps the outbox's id list as it was: only the content tells them apart.
	if src.y.Usable() != nil {
		return
	}
	settled := fp()
	if err := src.y.Box.QueueEpic("magic-login", []byte("first"), "", "t"); err != nil {
		t.Fatal(err)
	}
	first := fp()
	if first == settled {
		t.Error("an unsent epic edit did not move the fingerprint")
	}
	if err := src.y.Box.QueueEpic("magic-login", []byte("second"), "", "t"); err != nil {
		t.Fatal(err)
	}
	if fp() == first {
		t.Error("a second unsent edit to a queued epic did not move the fingerprint")
	}
}
