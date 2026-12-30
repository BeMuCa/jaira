package tui

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/bgrun"
	"github.com/BeMuCa/jaira/core/settings"
)

// recurringPage opens the page behind S and gives what it draws, whole, on one line.
func recurringPage(t *testing.T) (*Model, func() string) {
	t.Helper()
	m := newTestModel(t, 150, 40)
	m.key(key("esc"))
	m.key(key("S"))
	for range settingsRow(settingsActionRecurring) {
		m.key(key("j"))
	}
	m.key(key("enter"))
	if m.settingsScreen.recurring == nil {
		t.Fatalf("the page did not open: %s", m.settingsScreen.recurringErr)
	}
	return m, func() string {
		t.Helper()
		return strings.Join(strings.Fields(stripANSI(m.settingsScreen.render(150, 4000))), " ")
	}
}

func TestThePageTellsEveryTaskItsIntervalItsLastRunAndWhatStartsIt(t *testing.T) {
	m, page := recurringPage(t)
	boardRuns.Clear() // of the boards of other tests
	state := m.store.RepoStateDir()
	noteRun(m.store.Root, settings.EveryBoardFiles)
	bgrun.Note(state, settings.EveryComputers)
	at := time.Now().Add(-5 * time.Minute).UTC().Format(time.RFC3339)
	if err := os.WriteFile(filepath.Join(settings.Home(), cockpitRuns), []byte(`{"cockpit-minute":"`+at+`"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got := page()
	for _, r := range settings.Recurrings {
		for _, want := range []string{r.Name, r.Does, r.Also, r.Fixed, r.Why, r.Till} {
			if !strings.Contains(got, strings.Join(strings.Fields(want), " ")) {
				t.Errorf("%s: %q is not on the page", r.ID, want)
			}
		}
	}
	for _, want := range []string{
		"Fetch the refs every 10m · last run not noted", "Look at the ticket files every 2s · just now", "Workers on other computers every 20s · just now",
		"The cockpit's look at the board every 1m · last 5 min ago", "Also: the start of the board;", "pull, msg, handover, reject",
		"Messages for the teamlead every 20s", "Journal of merges and releases with the fetch",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q on the page:\n%s", want, got)
		}
	}
}

func TestAnIntervalIsChangedOnThePageAndCountsInTheOpenBoard(t *testing.T) {
	m, page := recurringPage(t)
	typeIn := func(text string) {
		m.key(key("enter"))
		for range 10 {
			m.key(key("backspace"))
		}
		for _, r := range text {
			m.key(key(string(r)))
		}
		m.key(key("enter"))
	}
	boardRuns.Store(boardRun{m.store.Root, fetchTried}, time.Now().Add(-4*time.Minute))
	if isFetchDue(m.store.Root) {
		t.Error("a fetch is due after 4 of 10 minutes")
	}
	typeIn("5s") // the first row is the fetch
	if got := page(); !strings.Contains(got, "at least 1m, as each one asks the server") || interval(settings.EveryFetch) != 10*time.Minute {
		t.Errorf("below the floor: %v\n%s", interval(settings.EveryFetch), got)
	}
	m.key(key("esc"))
	typeIn("3m")
	if got := page(); !strings.Contains(got, "Fetch the refs every 3m (default 10m)") {
		t.Errorf("not on the page:\n%s", got)
	}
	if interval(settings.EveryFetch) != 3*time.Minute {
		t.Errorf("the board goes on with %v", interval(settings.EveryFetch))
	}
	if !isFetchDue(m.store.Root) {
		t.Error("the open board does not fetch though 4 of 3 minutes are over")
	}
	typeIn("")
	if interval(settings.EveryFetch) != 10*time.Minute {
		t.Errorf("empty is %v, want the default", interval(settings.EveryFetch))
	}
	// A task that cannot be changed opens nothing.
	m.key(key("j"))
	m.key(key("enter"))
	if m.settingsScreen.open != "" {
		t.Error("the interval of a fixed task opened for typing")
	}
	m.key(key("esc"))
	if m.settingsScreen == nil || m.settingsScreen.recurring != nil {
		t.Error("esc does not go back to the settings")
	}
}

// Two boards in one process, one after the other: neither shows the runs of the other.
func TestTheRunsOfOneBoardAreNotAnothers(t *testing.T) {
	noteRun("/a", settings.EveryFetch)
	if at := lastRun(settings.EveryFetch, "/b", t.TempDir()); !at.IsZero() {
		t.Errorf("the other board fetched at %v", at)
	}
	noteRun("/a", fetchTried)
	if isFetchDue("/a") || !isFetchDue("/b") {
		t.Error("the fetch of one board counts for the other")
	}
	noteRun("", "board-version")
	if lastRun("board-version", "/b", t.TempDir()).IsZero() {
		t.Error("what is of no board is shown on none")
	}
}

// What cannot be read is said on the page, which shows the defaults and is no higher for
// it, wherever the file lies.
func TestThePageSaysThatTheEntryCannotBeRead(t *testing.T) {
	t.Setenv("JAIRA_HOME", filepath.Join(t.TempDir(), strings.Repeat("long", 20)))
	m, page := recurringPage(t)
	heights := func() (all []int) {
		m.settingsScreen.recurring.idx = 0
		for range settings.Recurrings {
			out := stripANSI(m.settingsScreen.render(60, 16))
			if !strings.Contains(out, "esc back") {
				t.Errorf("the keys are gone:\n%s", out)
			}
			all = append(all, strings.Count(out, "\n")+1)
			m.key(key("j"))
		}
		return all
	}
	sound := heights()
	if err := os.MkdirAll(settings.Home(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(settings.Home(), "settings.json"), []byte(`{"every":"often"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	m.key(key("esc"))
	m.key(key("enter"))
	if got := page(); !strings.Contains(got, `"every" in settings.json cannot be read: the defaults count`) || !strings.Contains(got, "Look at the refs in the clone every 30s ·") {
		t.Errorf("the page:\n%s", got)
	}
	if got := heights(); !slices.Equal(got, sound) {
		t.Errorf("rows are %v lines high, without the problem %v", got, sound)
	}
}

// The last run is when the work was done, not when a timer for it was.
func TestTheLastRunIsNotedWhereTheWorkIsDone(t *testing.T) {
	m := newTestModel(t, 150, 40)
	root := m.store.Root
	for _, id := range []string{settings.EveryBoardFiles, settings.EveryBoardReparse} {
		if ranAt(root, id).IsZero() {
			t.Errorf("%s: not noted though the board has just opened", id)
		}
	}
	old := time.Now().Add(-time.Hour)
	for _, id := range []string{settings.EveryBoardFiles, settings.EveryBoardRefs} {
		boardRuns.Store(boardRun{root, id}, old)
	}
	if err := m.reload(); err != nil {
		t.Fatal(err)
	}
	if ranAt(root, settings.EveryBoardFiles).Equal(old) || ranAt(root, settings.EveryBoardRefs).Equal(old) {
		t.Error("a look a change started is not noted")
	}
	// No remote: tried, so not again with the next tick, and no run to show.
	if m.refSync.Usable() == nil {
		t.Fatal("the test board has a remote")
	}
	boardRuns.Delete(boardRun{root, settings.EveryFetch})
	fetchRefs(m.refSync)()
	if !ranAt(root, settings.EveryFetch).IsZero() || isFetchDue(root) {
		t.Errorf("fetched %v, due again %v", ranAt(root, settings.EveryFetch), isFetchDue(root))
	}
}

// A short terminal keeps the row that is chosen and the keys.
func TestThePageFitsAShortTerminal(t *testing.T) {
	m, _ := recurringPage(t)
	for i := range settings.Recurrings {
		out := stripANSI(m.settingsScreen.render(60, 16))
		if n := strings.Count(out, "\n") + 1; n > 16 || !strings.Contains(out, settings.Recurrings[i].Name) || !strings.Contains(out, "esc back") {
			t.Errorf("row %d: %d lines\n%s", i, n, out)
		}
		m.key(key("j"))
	}
}
