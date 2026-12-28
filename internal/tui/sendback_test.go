package tui

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/BeMuCa/jaira/core/ticket"
)

// signoffModel is a board with one ticket in signoff, open on its screen.
func signoffModel(t *testing.T) (*Model, *ticket.Ticket) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(dir, "home"))
	t.Setenv("JAIRA_LANES_DIR", filepath.Join(dir, "no-lanes"))
	t.Setenv("JAIRA_USER", "berk")
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	stamp := time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)
	tk, err := s.Create(map[string]string{
		ticket.FieldID: ticket.NewID(stamp), ticket.FieldTitle: "half done",
		ticket.FieldStatus: "signoff", ticket.FieldCreatedAt: ticket.FormatTime(stamp),
		ticket.FieldUpdatedAt: ticket.FormatTime(stamp), ticket.FieldAssignee: "berk",
		ticket.FieldGoal: "g", ticket.FieldContext: "c", ticket.FieldDoD: "it works",
		"outcome-what": "w", "outcome-why": "y", "outcome-resolves": "r",
	}, nil, "# x\n\n## Definition of Done\n\n- [ ] it works\n")
	if err != nil {
		t.Fatal(err)
	}
	m, err := New(s)
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 150, 32
	for li, c := range m.cols {
		for ci, x := range c.tickets {
			if x.ID == tk.ID {
				m.laneIdx, m.cardIdx = li, ci
			}
		}
	}
	m.openDetail()
	if m.detail == nil || m.detail.ID != tk.ID {
		t.Fatal("the signoff ticket did not open")
	}
	return m, tk
}

func pickLane(t *testing.T, m *Model, id string) {
	t.Helper()
	m.Update(tea.KeyPressMsg{Code: 'm', Text: "m"})
	if m.mode != modeMove {
		t.Fatalf("m opened mode %v, want modeMove", m.mode)
	}
	m.moveTarget = m.lanes.Index(id)
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
}

// A person sends work back out of signoff with m, says what is still open,
// and the ticket lands in the earlier lane with that reason as a note —
// no --force, no follow-up ticket.
func TestSendBackFromSignoffWritesTheReason(t *testing.T) {
	m, tk := signoffModel(t)
	if out := stripANSI(m.render()); !strings.Contains(out, "m send back") {
		t.Errorf("the signoff footer does not name the send-back:\n%s", out)
	}
	pickLane(t, m, "in-progress")
	if m.mode != modeSendBack {
		t.Fatalf("a send-back out of signoff opened mode %v, want the reason prompt", m.mode)
	}
	// No reason, no move: the prompt stays open.
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.mode != modeSendBack {
		t.Fatalf("enter with no reason left mode %v", m.mode)
	}
	typeInto(m, "DoD 2 fehlt noch")
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})

	got, err := m.store.Load(tk.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "in-progress" {
		t.Fatalf("the ticket sits in %q, want in-progress (message: %q)", got.Status, m.message)
	}
	if !strings.Contains(got.Body, "sent back to in-progress from signoff: DoD 2 fehlt noch") {
		t.Errorf("the send-back left no note with its reason:\n%s", got.Body)
	}
	if got.BackBy != ticket.BackByPerson {
		t.Errorf("back-by = %q, want a person's", got.BackBy)
	}
}

// askingModel is signoffModel's ticket in human, open on a screen that shows q.
func askingModel(t *testing.T, q string) (*Model, *ticket.Ticket) {
	t.Helper()
	m, tk := signoffModel(t)
	setTicket(t, m, tk.ID, ticket.FieldStatus, "human")
	setTicket(t, m, tk.ID, ticket.FieldQuestion, q)
	for li, c := range m.cols {
		for ci, x := range c.tickets {
			if x.ID == tk.ID {
				m.laneIdx, m.cardIdx = li, ci
			}
		}
	}
	m.openDetail()
	return m, tk
}

func setTicket(t *testing.T, m *Model, id, field, value string) {
	t.Helper()
	if _, err := m.store.Mutate(id, func(x *ticket.Ticket) error {
		return x.Doc().SetScalar(field, value)
	}); err != nil {
		t.Fatal(err)
	}
	if err := m.reload(); err != nil {
		t.Fatal(err)
	}
}

// Every move of the terminal board empties only the question its screen showed.
// One another session set since, or one where none was shown, stays.
func TestTerminalMoveKeepsAQuestionNotShown(t *testing.T) {
	enter := tea.KeyPressMsg{Code: tea.KeyEnter}
	f := tea.KeyPressMsg{Code: 'f', Text: "f"}
	y := tea.KeyPressMsg{Code: 'y', Text: "y"}
	for _, c := range []struct {
		name, to string
		// act runs the move; meanwhile is called between screen and write.
		act func(m *Model, to string, meanwhile func())
	}{
		{"send-back", "in-progress", func(m *Model, to string, meanwhile func()) {
			pickLane(t, m, to)
			typeInto(m, "why")
			meanwhile()
			m.Update(enter)
		}},
		{"move", "review", func(m *Model, to string, meanwhile func()) {
			m.Update(tea.KeyPressMsg{Code: 'm', Text: "m"})
			m.moveTarget = m.lanes.Index(to)
			meanwhile()
			m.Update(enter)
		}},
		{"forced move", "done", func(m *Model, to string, meanwhile func()) {
			pickLane(t, m, to)
			meanwhile()
			m.Update(f)
			m.Update(y)
		}},
	} {
		for _, shown := range []string{"old?", ""} {
			m, tk := askingModel(t, shown)
			c.act(m, c.to, func() { setTicket(t, m, tk.ID, ticket.FieldQuestion, "new?") })
			got, err := m.store.Load(tk.ID)
			if err != nil {
				t.Fatal(err)
			}
			// A move on is refused on a ticket changed since it was shown.
			to := c.to
			if c.name != "send-back" {
				to = "human"
			}
			if got.Status != to || got.Question != "new?" || strings.Contains(got.Body, "Question was: new?") {
				t.Errorf("%s, shown %q: status %q, question %q, message %q\n%s", c.name, shown, got.Status, got.Question, m.message, got.Body)
			}
		}
		// The question that was shown is emptied and kept as a note.
		m, tk := askingModel(t, "old?")
		c.act(m, c.to, func() {})
		got, err := m.store.Load(tk.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.Status != c.to || got.Question != "" || strings.Count(got.Body, "Question was: old?") != 1 {
			t.Errorf("%s: status %q, question %q, message %q\n%s", c.name, got.Status, got.Question, m.message, got.Body)
		}
	}
}

// esc on the reason prompt moves nothing.
func TestSendBackCanBeCancelled(t *testing.T) {
	m, tk := signoffModel(t)
	pickLane(t, m, "in-progress")
	typeInto(m, "egal")
	m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.mode != modeDetail {
		t.Errorf("esc left mode %v, want the ticket still open", m.mode)
	}
	got, err := m.store.Load(tk.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "signoff" {
		t.Errorf("esc moved the ticket to %q", got.Status)
	}
}

// Forward stays the accept key's alone: m into done is refused, and asks
// for no reason, since it is no send-back.
func TestMoveDialogCannotAcceptOutOfSignoff(t *testing.T) {
	m, tk := signoffModel(t)
	pickLane(t, m, "done")
	if m.mode == modeSendBack {
		t.Fatal("a move forward asked for a send-back reason")
	}
	got, err := m.store.Load(tk.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "signoff" {
		t.Errorf("the move dialog accepted the ticket into %q", got.Status)
	}
	if !strings.Contains(m.message, "human checkpoint") {
		t.Errorf("the refusal does not say why: %q", m.message)
	}
}

// The prompt belongs to the ticket it was opened on. A ticket that left the
// lane while the reason was typed is not moved on that reason — the board
// reloads every two seconds, and the cursor is no witness to which ticket
// the person meant.
func TestSendBackDoesNotMoveATicketThatMovedMeanwhile(t *testing.T) {
	m, tk := signoffModel(t)
	pickLane(t, m, "in-progress")
	typeInto(m, "DoD 2 fehlt")

	// Another session moves it on while the person types.
	full, err := m.store.Load(tk.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.store.Mutate(full.ID, func(x *ticket.Ticket) error {
		return x.Doc().SetScalar(ticket.FieldStatus, "review")
	}); err != nil {
		t.Fatal(err)
	}
	if err := m.reload(); err != nil {
		t.Fatal(err)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})

	got, err := m.store.Load(tk.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "review" {
		t.Errorf("a ticket that moved meanwhile was sent back anyway, to %q", got.Status)
	}
	if !strings.Contains(m.message, "DoD 2 fehlt") {
		t.Errorf("the typed reason was dropped silently: %q", m.message)
	}
}

// A message raised while the reason is typed returns to the prompt, the
// reason still in it, not to the board.
func TestMessageOverTheSendBackPromptReturnsToIt(t *testing.T) {
	m, _ := signoffModel(t)
	pickLane(t, m, "in-progress")
	typeInto(m, "halb")
	m.notify("fetch failed", true)
	m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.mode != modeSendBack {
		t.Fatalf("dismissing the message left mode %v, want the prompt", m.mode)
	}
	if m.input != "halb" {
		t.Errorf("the typed reason is %q after the message, want it kept", m.input)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.mode != modeDetail {
		t.Errorf("esc from the prompt left mode %v, want the ticket open", m.mode)
	}
}

// After a message over the prompt, the send-back still finishes on the
// ticket's page, and no key afterwards finds a prompt with nothing behind it.
func TestSendBackAfterAMessageFinishesCleanly(t *testing.T) {
	m, tk := signoffModel(t)
	pickLane(t, m, "in-progress")
	typeInto(m, "halb")
	m.notify("fetch failed", true)
	m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})

	got, err := m.store.Load(tk.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "in-progress" {
		t.Fatalf("the ticket sits in %q, want in-progress", got.Status)
	}
	if m.mode == modeSendBack {
		t.Fatal("the finished move reopened the reason prompt")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
}
