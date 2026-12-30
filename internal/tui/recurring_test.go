package tui

import (
	"os"
	"path/filepath"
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
	noteRun(settings.EveryBoardFiles)
	bgrun.Note(state, settings.EveryComputers)
	at := time.Now().Add(-5 * time.Minute).UTC().Format(time.RFC3339)
	if err := os.WriteFile(filepath.Join(settings.Home(), cockpitRuns), []byte(`{"cockpit-minute":"`+at+`"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got := page()
	for _, r := range settings.Recurrings {
		for _, want := range []string{r.Name, r.Does, r.Also, r.Fixed, r.Why} {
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
	boardRuns.Store(settings.EveryFetch, time.Now().Add(-4*time.Minute))
	if isFetchDue() {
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
	if !isFetchDue() {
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

// An interval that is made shorter is not slept out first, whatever the old one was.
func TestTheBoardNeverSleepsLongerThanItNoticesAChange(t *testing.T) {
	t.Setenv("JAIRA_HOME", t.TempDir())
	for value, want := range map[string]time.Duration{"1s": time.Second, "": 2 * time.Second, "1h": maxTick} {
		if _, err := settings.SetInterval(settings.EveryBoardFiles, value); err != nil {
			t.Fatal(err)
		}
		if got := tickEvery(); got != want {
			t.Errorf("every %q the board sleeps %v, want %v", value, got, want)
		}
	}
	if _, err := settings.SetInterval(settings.EveryBoardFiles, "1h"); err != nil {
		t.Fatal(err)
	}
	noteRun(settings.EveryBoardFiles)
	if areFilesDue() {
		t.Error("the files are looked at with every tick, not every hour")
	}
	boardRuns.Store(settings.EveryBoardFiles, time.Now().Add(-61*time.Minute))
	if !areFilesDue() {
		t.Error("the files are not looked at after an hour")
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
