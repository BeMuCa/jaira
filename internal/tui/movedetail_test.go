package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/ticket"
)

// Whatever opened the details, m moves the ticket they show, the picker names
// it, and the card under the board cursor stays where it was.
func TestMMovesTheOpenTicketWhateverOpenedIt(t *testing.T) {
	enterOn := func(t *testing.T, m *Model, id string) {
		if !m.selectByID(id) {
			t.Fatal("the card is not on the board")
		}
		press(m, "enter")
	}
	for _, c := range []struct {
		name string
		// open shows the ticket id in the details; the cursor starts on another.
		open func(t *testing.T, m *Model, id, other string)
	}{
		{"board", func(t *testing.T, m *Model, id, _ string) { enterOn(t, m, id) }},
		{"lane focus", func(t *testing.T, m *Model, id, _ string) {
			m.mode = modeLaneFocus
			enterOn(t, m, id)
		}},
		{"milestone", func(t *testing.T, m *Model, id, _ string) { m.openMember(memberRow{id: id}) }},
		{"comms notification", func(t *testing.T, m *Model, id, _ string) {
			tk, err := m.store.Load(id)
			if err != nil {
				t.Fatal(err)
			}
			recordInbox(t, m, assignedEntry(tk, "alex"))
			press(m, "i")
			for i, e := range m.inboxEntries {
				if e.ID == id {
					m.commsIdx = i
				}
			}
			press(m, "enter")
		}},
		{"chat reference", func(t *testing.T, m *Model, id, _ string) {
			m.openComms()
			m.commsTab, m.chatFocus = commsChat, chatConversation
			m.chatPartners, m.chatIdx = []string{inbox.Slug("grace")}, 0
			m.chatLines = []inbox.ChatLine{{Mail: inbox.Mail{At: time.Now().UTC(), From: "grace", Text: "see @" + ticket.Handle(id)}}}
			m.chatMsgIdx = 0
			press(m, "m")
		}},
		{"link window", func(t *testing.T, m *Model, id, other string) {
			enterOn(t, m, other)
			press(m, "l")
			press(m, "enter")
		}},
		{"blocker", func(t *testing.T, m *Model, id, other string) {
			enterOn(t, m, other)
			press(m, "b")
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("JAIRA_USER", "berk")
			m := newInboxModel(t, 150, 40)
			now := time.Now()
			mk := func(title string, blockedBy []string) string {
				now = now.Add(time.Millisecond)
				tk, err := m.store.Create(map[string]string{
					ticket.FieldID:        ticket.NewID(now),
					ticket.FieldTitle:     title,
					ticket.FieldStatus:    "backlog",
					ticket.FieldGoal:      "g",
					ticket.FieldDoD:       "d",
					ticket.FieldContext:   "c",
					ticket.FieldCreatedAt: ticket.FormatTime(now),
					ticket.FieldUpdatedAt: ticket.FormatTime(now),
				}, map[string][]string{ticket.FieldBlockedBy: blockedBy, ticket.FieldCommits: nil}, "")
				if err != nil {
					t.Fatal(err)
				}
				return tk.ID
			}
			id := mk("The open one", nil)
			other := mk("The one under the cursor", []string{id})
			if err := m.reload(); err != nil {
				t.Fatal(err)
			}
			m.selectByID(other)

			c.open(t, m, id, other)
			if m.mode != modeDetail || m.detail == nil || m.detail.ID != id {
				t.Fatalf("mode %v, detail %v; want %s open", m.mode, m.detail, ticket.Handle(id))
			}
			press(m, "m")
			if bar := stripANSI(m.statusBar()); m.mode != modeMove || !strings.Contains(bar, "move "+ticket.Handle(id)+" to:") {
				t.Fatalf("mode %v, the picker does not name %s: %q", m.mode, ticket.Handle(id), bar)
			}
			m.moveTarget = laneOrder(t, m, "todo")
			press(m, "enter")

			if m.isErr {
				t.Fatalf("the move was refused: %s", m.message)
			}
			if m.mode != modeDetail || m.detail.ID != id || m.detail.Status != "todo" {
				t.Errorf("after the move: mode %v, detail %v", m.mode, m.detail)
			}
			for want, tid := range map[string]string{"todo": id, "backlog": other} {
				if tk, err := m.store.Load(tid); err != nil || tk.Status != want {
					t.Errorf("%s: %v, %v; want it in %s", ticket.Handle(tid), tk, err, want)
				} else if tid == other && tk.Assignee != "" {
					t.Errorf("the ticket nobody moved was assigned to %q", tk.Assignee)
				}
			}
		})
	}
}

// Comms, a ticket out of it, m, and esc all the way back: the board is on the
// screen, and m there takes the card under the cursor.
func TestEscAfterMInATicketFromCommsEndsOnTheBoard(t *testing.T) {
	m := newInboxModel(t, 150, 40)
	tk := focusBacklog(t, m, "Rate limit the login endpoint")
	recordInbox(t, m, assignedEntry(tk, "alex"))
	press(m, "i")
	press(m, "enter")
	press(m, "m")
	press(m, "esc")
	press(m, "esc")
	if m.mode != modeComms {
		t.Fatalf("esc in the ticket: mode %v, want Comms", m.mode)
	}
	press(m, "esc")
	if m.mode != modeBoard {
		t.Fatalf("esc in Comms: mode %v, want the board", m.mode)
	}
	press(m, "m")
	if m.mode != modeMove || m.moving != m.selected() {
		t.Errorf("m on the board: mode %v, moving %v", m.mode, m.moving)
	}
}

// The ticket the picker was opened for leaves the board while a lane is being
// picked, and the cursor drops onto its neighbour: that one is not moved.
func TestTheMovePickerKeepsItsTicketOverAReload(t *testing.T) {
	m := newTestModel(t, 150, 40)
	focusBacklog(t, m, "Investigate flaky logout test")
	id := m.selected().ID
	press(m, "m")
	if _, err := m.store.Archive(id); err != nil {
		t.Fatal(err)
	}
	if err := m.reload(); err != nil {
		t.Fatal(err)
	}
	next := m.selected()
	if next == nil || next.ID == id {
		t.Fatalf("the cursor is on %v, want a neighbour", next)
	}
	m.moveTarget = laneOrder(t, m, "todo")
	press(m, "enter")
	if m.mode != modeMessage || !m.isErr {
		t.Errorf("mode %v, message %q; want the refusal", m.mode, m.message)
	}
	if tk, err := m.store.Load(next.ID); err != nil || tk.Status != next.Status {
		t.Errorf("the neighbour was moved: %v, %v", tk, err)
	}
}

// An open logbook ticket stays read-only after the board has read the logbook
// anew, which it does every two seconds.
func TestAnOpenLogbookTicketStaysReadOnlyOverAReload(t *testing.T) {
	s := newTestStore(t)
	id := fileIntoLogbook(t, s, "Filed yesterday", 1)
	m, err := New(s)
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 200, 40
	if !m.selectByID(id) {
		t.Fatal("the logbook card is not on the board")
	}
	press(m, "enter")
	if err := m.reload(); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"m", "e", "E", "X", "R"} {
		press(m, k)
		if m.mode != modeMessage || !strings.Contains(m.message, "jaira restore") {
			t.Errorf("%s: mode %v, message %q; want the refusal", k, m.mode, m.message)
		}
		press(m, "esc")
	}
}
