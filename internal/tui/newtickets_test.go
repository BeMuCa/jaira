package tui

import (
	"os"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/lane"
)

func TestSettingsNewTickets(t *testing.T) {
	m := newTestModel(t, 100, 24)
	m.key(key("S"))
	for range settingsEntries {
		m.key(key("j"))
	}
	screen := func() string { return stripANSI(m.View().Content) }
	// The last entry of a menu longer than the terminal.
	if out := screen(); !strings.Contains(out, "▌ New tickets") {
		t.Fatalf("the selected entry is off the screen:\n%s", out)
	}
	m.key(key("enter"))
	if out := screen(); !strings.Contains(out, "▌ [x] Backlog  needs title") || !strings.Contains(out, "[ ] Done") {
		t.Fatalf("the default rule is not shown:\n%s", out)
	}
	m.key(key("j"))
	m.key(key("g")) // a lane that takes no tickets needs nothing from them
	if _, err := os.Stat(lane.NewTicketsPath(m.store.Root, "")); !os.IsNotExist(err) {
		t.Errorf("a key that changes nothing wrote the file: %v", err)
	}
	m.key(key("k"))
	m.key(key("enter")) // the only lane that takes any
	if out := screen(); !strings.Contains(out, "at least one lane") || !strings.Contains(out, "[x] Backlog") {
		t.Errorf("the last lane was switched off:\n%s", out)
	}
	m.key(key("d"))
	m.key(key("g"))
	if out := screen(); !strings.Contains(out, "[x] Backlog  needs title, goal, definition-of-done") {
		t.Errorf("g and d did not add the fields:\n%s", out)
	}
	m.key(key("esc"))
	if m.mode != modeSettings {
		t.Fatalf("mode = %v, want the settings menu", m.mode)
	}
	m.key(key("esc"))

	// The board follows the new rule at once, without a restart.
	before := len(m.tickets)
	m.createTicket("only a title")
	if m.mode != modeMessage || !strings.Contains(m.message, "needs goal, definition-of-done") {
		t.Errorf("message = %q, want the missing fields", m.message)
	}
	if len(m.tickets) != before {
		t.Error("a refused ticket was created")
	}
}

func TestNewTicketGoesToTheLaneTheBoardOpened(t *testing.T) {
	m := newTestModel(t, 100, 24)
	if err := os.WriteFile(lane.NewTicketsPath(m.store.Root, ""), []byte("todo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := m.reload(); err != nil {
		t.Fatal(err)
	}
	m.createTicket("a thought")
	if m.detail == nil || m.detail.Status != "todo" {
		t.Fatalf("detail = %+v, want a ticket in todo", m.detail)
	}
	fields, _, _ := m.followUpFields(m.detail, "")
	if fields["status"] != "todo" {
		t.Errorf("a follow-up goes to %q, want todo", fields["status"])
	}
}
