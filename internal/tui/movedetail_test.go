package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"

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
			if bar := stripANSI(m.statusBar(m.height)); m.mode != modeMove || !strings.Contains(bar, "move "+ticket.Handle(id)+" to:") {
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

// openOfDocs opens a ticket of the board docs, whose proof lane is a person's
// and whose published lane is terminal, while the default board is on the screen. Without an outcome the last lane
// refuses it.
func openOfDocs(t *testing.T, status, outcome string) *Model {
	t.Helper()
	t.Setenv("JAIRA_USER", "berk")
	m := newInboxModel(t, 150, 40)
	addBoard(t, m, "docs", "Draft", "Proof", "Done", "Published")
	for id, flags := range map[string]string{
		"proof":     "name: Proof\nprecedence: 20\nrequires-human-exit: true",
		"published": "name: Published\nprecedence: 40\nterminal: true",
	} {
		file := filepath.Join(m.store.Root, ticket.DirName, "boards", "docs", "lanes", id+".md")
		if err := os.WriteFile(file, []byte("---\nid: "+id+"\n"+flags+"\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now()
	tk, err := m.store.Create(map[string]string{
		ticket.FieldID: ticket.NewID(now), ticket.FieldTitle: "Of another board",
		ticket.FieldStatus: status, ticket.FieldBoard: "docs", ticket.FieldAssignee: "berk",
		ticket.FieldGoal: "g", ticket.FieldDoD: "d", ticket.FieldContext: "c",
		ticket.FieldCreatedAt: ticket.FormatTime(now), ticket.FieldUpdatedAt: ticket.FormatTime(now),
		ticket.FieldOutcomeWhat: outcome, ticket.FieldOutcomeWhy: outcome, ticket.FieldOutcomeResolves: outcome,
	}, map[string][]string{ticket.FieldBlockedBy: nil, ticket.FieldCommits: nil}, "## Definition of Done\n\n- [x] d\n")
	if err != nil {
		t.Fatal(err)
	}
	if err := m.reload(); err != nil {
		t.Fatal(err)
	}
	m.showDetailWithoutAck(tk)
	return m
}

// A ticket of another board is moved, forced and accepted by the lanes of its
// own board: those of the board on the screen are not lanes it can sit in.
func TestATicketOfAnotherBoardGoesByItsOwnLanes(t *testing.T) {
	for _, c := range []struct {
		name, from, outcome, want string
		act                       func(m *Model)
	}{
		{"move", "draft", "", "proof", func(m *Model) {
			press(m, "m")
			if bar := stripANSI(m.statusBar(m.height)); !strings.HasSuffix(bar, "[Draft] Proof Published") || strings.Contains(bar, "Backlog") {
				t.Errorf("the picker offers %q, want the lanes of docs", bar)
			}
			press(m, "j")
			press(m, "enter")
		}},
		{"force", "draft", "", "published", func(m *Model) {
			press(m, "m")
			m.moveTarget = 3
			press(m, "enter")
			if m.pending == nil {
				t.Fatalf("the last lane took it without an outcome: %s", m.message)
			}
			press(m, "f")
			press(m, "y")
		}},
		{"accept", "proof", "o", "published", func(m *Model) { press(m, "a") }},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := openOfDocs(t, c.from, c.outcome)
			id := m.detail.ID
			c.act(m)
			if tk, err := m.store.Load(id); err != nil || tk.Status != c.want {
				t.Errorf("in %q, %v; want %s. message: %s", tk.Status, err, c.want, m.message)
			}
		})
	}
}

// Whether a blocker is finished is judged by the lanes of the ticket's own
// board: done ends the work on the board on the screen, and not on docs.
func TestABlockerOnAnotherBoardIsFinishedByItsOwnLanes(t *testing.T) {
	m := openOfDocs(t, "proof", "o")
	id, now := m.detail.ID, time.Now().Add(time.Second)
	blocker, err := m.store.Create(map[string]string{
		ticket.FieldID: ticket.NewID(now), ticket.FieldTitle: "Not published yet",
		ticket.FieldStatus: "done", ticket.FieldBoard: "docs",
		ticket.FieldCreatedAt: ticket.FormatTime(now), ticket.FieldUpdatedAt: ticket.FormatTime(now),
	}, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	tk, err := m.store.Mutate(id, func(x *ticket.Ticket) error {
		return x.Doc().SetList(ticket.FieldBlockedBy, []string{blocker.ID})
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := m.reload(); err != nil {
		t.Fatal(err)
	}
	m.detail = tk
	press(m, "a")
	if got, err := m.store.Load(id); err != nil || got.Status != "proof" || !strings.Contains(m.message, "blocked") {
		t.Errorf("in %q, %v, message %q; want it refused as blocked", got.Status, err, m.message)
	}
}

// A lane file added while a lane is being picked does not change which one
// enter means.
func TestTheMovePickerKeepsItsLanesOverAReload(t *testing.T) {
	m := openOfDocs(t, "draft", "o")
	id := m.detail.ID
	m.boardName = "docs"
	if err := m.reload(); err != nil {
		t.Fatal(err)
	}
	press(m, "m")
	press(m, "j")
	first := filepath.Join(m.store.Root, ticket.DirName, "boards", "docs", "lanes", "a.md")
	if err := os.WriteFile(first, []byte("---\nid: a\nname: A\nprecedence: 5\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := m.reload(); err != nil {
		t.Fatal(err)
	}
	press(m, "enter")
	if tk, err := m.store.Load(id); err != nil || tk.Status != "proof" {
		t.Errorf("in %q, %v; want proof, the lane that was picked", tk.Status, err)
	}
}

// However narrow the terminal, the picker shows the lane enter would move to.
func TestTheMovePickerAlwaysShowsThePickedLane(t *testing.T) {
	for _, w := range []int{60, 80, 120, 240} {
		m := newTestModel(t, w, 32)
		m.laneIdx, m.cardIdx = 0, 0
		press(m, "m")
		for i, l := range m.lanes.Lanes {
			m.moveTarget = i
			bar := stripANSI(m.statusBar(m.height))
			if !strings.Contains(bar, "["+l.Name+"]") || !strings.HasPrefix(bar, "move "+ticket.Handle(m.moving.ID)+" to: ") || lipgloss.Width(bar) > w {
				t.Errorf("w=%d, %s picked: %q", w, l.ID, bar)
			}
		}
	}
}
