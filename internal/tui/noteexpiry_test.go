package tui

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/settings"
)

// openSettingsRow opens S and moves to the row with this name.
func openSettingsRow(t *testing.T, m *Model, name string) {
	t.Helper()
	m.mode = modeBoard
	press(m, "S")
	for _, e := range settingsEntries {
		if e.name == name {
			return
		}
		press(m, "j")
	}
	t.Fatalf("no row %q in the settings", name)
}

// Both times notifications stay are rows of S, in days, 0 is never, and what is no
// number of days is said and not saved.
func TestSettingsHaveHowLongNotificationsStay(t *testing.T) {
	m := newTestModel(t, 150, 60)
	screen := func() string { return stripANSI(m.render()) }
	press(m, "S")
	if out := stripANSI(m.settingsScreen.render(150, 200)); !strings.Contains(out, "Seen notifications  3 days") || !strings.Contains(out, "All notifications  30 days") {
		t.Fatalf("the rows do not show the defaults:\n%s", out)
	}
	for _, row := range []struct {
		name string
		get  func() int
	}{
		{"Seen notifications", func() int { n, _ := settings.Load().NotificationDays(); return n }},
		{"All notifications", func() int { _, n := settings.Load().NotificationDays(); return n }},
	} {
		was := row.get()
		openSettingsRow(t, m, row.name)
		press(m, "enter")
		press(m, "x")
		if !strings.Contains(screen(), "a number of days, 0 or more") {
			t.Errorf("%s: a letter is not explained:\n%s", row.name, screen())
		}
		pressKey(m, "backspace")
		pressKey(m, "backspace")
		press(m, "enter")
		if row.get() != was || !strings.Contains(screen(), "a number of days, 0 or more") {
			t.Errorf("%s: an empty value: %d days\n%s", row.name, row.get(), screen())
		}
		press(m, "7")
		press(m, "enter")
		if row.get() != 7 || !strings.Contains(screen(), row.name+"  7 days") {
			t.Errorf("%s: %d days after 7\n%s", row.name, row.get(), screen())
		}
		press(m, "enter")
		pressKey(m, "backspace")
		press(m, "0")
		press(m, "enter")
		if row.get() != 0 || !strings.Contains(screen(), row.name+"  never") {
			t.Errorf("%s: %d days after 0\n%s", row.name, row.get(), screen())
		}
	}
	if settings.Load().LogbookDays != nil {
		t.Error("the logbook days were written as well")
	}
	if err := os.MkdirAll(filepath.Dir(settings.Path()), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(settings.Path(), []byte(`{"notifications-days": -5}`), 0o600); err != nil {
		t.Fatal(err)
	}
	openSettingsRow(t, m, "All notifications")
	if !strings.Contains(screen(), "All notifications  never") || !strings.Contains(screen(), "settings.json says -5, which is no number of days: nothing goes away") {
		t.Errorf("a wrong number in the file is not named:\n%s", screen())
	}
}

// The board takes an entry away that is over by the settings, for good, and keeps
// it where they say never.
func TestTheBoardDropsWhatIsOver(t *testing.T) {
	for _, never := range []bool{false, true} {
		m := oldAndNew(t)
		if never {
			zero := 0
			if err := settings.Save(settings.Settings{NotificationsSeenDays: &zero, NotificationsDays: &zero}); err != nil {
				t.Fatal(err)
			}
		}
		dir := m.store.RepoStateDir()
		st, err := inbox.Load(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, k := range []string{"seen", "fresh"} {
			st.Since[k] = st.Since[k].AddDate(0, 0, -31)
		}
		writeInbox(t, dir, st)
		for range 2 {
			if err := m.reload(); err != nil {
				t.Fatal(err)
			}
		}
		want := 1
		if never {
			want = 3
		}
		if st, err = inbox.Load(dir); err != nil || len(m.inboxEntries) != want || len(st.Entries) != want {
			t.Errorf("never %v: %d entries on the board, %d in the file, want %d (%v)", never, len(m.inboxEntries), len(st.Entries), want, err)
		}
	}
}

func writeInbox(t *testing.T, dir string, st *inbox.State) {
	t.Helper()
	raw, err := json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, inbox.FileName), raw, 0o600); err != nil {
		t.Fatal(err)
	}
}
