package tui

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/ticket"
)

func TestSettingsNewTickets(t *testing.T) {
	m := newTestModel(t, 100, 24)
	m.key(key("S"))
	for range settingsRow(settingsActionNewTickets) {
		m.key(key("j"))
	}
	screen := func() string { return stripANSI(m.View().Content) }
	// An entry far down a menu longer than the terminal.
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
	m.key(key("g"))
	if out := screen(); !strings.Contains(out, "[x] Backlog  needs title, goal") {
		t.Errorf("g did not add the goal:\n%s", out)
	}
	m.key(key("esc"))
	if m.mode != modeSettings {
		t.Fatalf("mode = %v, want the settings menu", m.mode)
	}
	m.key(key("esc"))

	// The board follows the new rule at once: the title alone is not enough,
	// so the editor opens on a draft, and saving it too early keeps it.
	before := len(m.tickets)
	m.createTicket("only a title")
	if m.mode != modeEdit || m.editDraft() == nil || len(m.tickets) != before {
		t.Fatalf("mode %v, draft %v, %d new ticket(s); want the editor on a draft", m.mode, m.editDraft(), len(m.tickets)-before)
	}
	m.key(save())
	if m.mode != modeMessage || !strings.Contains(m.message, "needs goal") {
		t.Fatalf("message = %q, want the missing goal", m.message)
	}
	m.key(key("esc"))
	if m.mode != modeEdit || m.editDraft() == nil {
		t.Fatalf("mode %v, draft %v; want the draft back after a refused save", m.mode, m.editDraft())
	}
	m.editBuf = "why it exists"
	m.key(save())
	if m.mode != modeDetail || m.follow != nil || m.detail == nil || m.detail.Goal != "why it exists" || m.detail.Title != "only a title" {
		t.Errorf("mode %v, detail %+v; want the written ticket open", m.mode, m.detail)
	}
}

// Discarding a draft that follows from nothing goes back to the board.
func TestDiscardingANewTicketDraft(t *testing.T) {
	m := newTestModel(t, 100, 24)
	if err := os.WriteFile(lane.NewTicketsPath(m.store.Root, ""), []byte("backlog: context\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := m.reload(); err != nil {
		t.Fatal(err)
	}
	before := len(m.tickets)
	m.createTicket("a thought")
	if out := stripANSI(m.View().Content); !strings.Contains(out, "a thought") {
		t.Errorf("the draft is not on screen:\n%s", out)
	}
	m.key(key("esc"))
	if m.mode != modeBoard || m.follow != nil || len(m.tickets) != before {
		t.Errorf("mode %v, follow %v, %d new ticket(s); want the board as it was", m.mode, m.follow, len(m.tickets)-before)
	}
	_ = m.View()
}

// The refusal and the keys stand below the list on any height.
func TestNewTicketsFooterStaysOnAShortTerminal(t *testing.T) {
	m := newTestModel(t, 80, 12)
	n, err := openNewTickets(m.store.Root, "")
	if err != nil {
		t.Fatal(err)
	}
	n.idx = max(0, n.set.Index("backlog"))
	n.key("enter")
	for range n.set.Lanes {
		out := stripANSI(n.render(80, 12))
		if lines := strings.Count(out, "\n") + 1; lines > 12 || !strings.Contains(out, "▌") || !strings.Contains(out, "esc back") {
			t.Errorf("row %d: %d lines:\n%s", n.idx, lines, out)
		}
		n.idx = min(n.idx+1, len(n.set.Lanes)-1)
	}
	if !strings.Contains(stripANSI(n.render(80, 12)), "at least one lane") {
		t.Error("the refusal is not on screen")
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
	fields, body := m.followUpFields(m.detail, "")
	if next, err := m.createOnly(fields, body); err != nil || next.Status != "todo" {
		t.Errorf("a follow-up is %+v, %v; want it in todo", next, err)
	}
}

// failingRecorder refuses to hand a written ticket on, as a full disk under
// the outbox does.
type failingRecorder struct{ ticket.WriteRecorder }

func (failingRecorder) Record(string, []byte) error { return errors.New("outbox is full") }

// Once the file is written the draft is over, whatever failed after it: saving
// it again would write the ticket twice.
func TestADraftWrittenButNotRecordedIsNotKept(t *testing.T) {
	m := newTestModel(t, 100, 24)
	before := len(m.tickets)
	m.detail = m.tickets[0]
	m.startFollowUp()
	m.store.Recorder = failingRecorder{}
	m.key(save())
	if m.mode != modeMessage || !strings.Contains(m.message, "outbox is full") {
		t.Fatalf("mode %v, message %q; want what failed", m.mode, m.message)
	}
	m.key(key("esc"))
	if m.editDraft() != nil || m.mode == modeEdit {
		t.Errorf("mode %v: back in the draft of a written ticket", m.mode)
	}
	if len(m.tickets) != before+1 {
		t.Errorf("%d new ticket(s) on the board, want the written one", len(m.tickets)-before)
	}
}
