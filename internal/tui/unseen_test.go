package tui

import (
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
)

// openFirst opens the first card and then changes one field of it the way
// another session does: the board has not read it yet.
func openFirst(t *testing.T, field, value string) (*Model, string) {
	t.Helper()
	m := newTestModel(t, 150, 32)
	m.laneIdx, m.cardIdx = 0, 0
	m.key(key("enter"))
	if m.detail == nil {
		t.Fatal("no ticket is open")
	}
	id := m.detail.ID
	if _, err := m.store.Mutate(id, func(tk *ticket.Ticket) error {
		return tk.Doc().SetScalar(field, value)
	}); err != nil {
		t.Fatal(err)
	}
	return m, id
}

// A save over a field somebody else wrote meanwhile is refused once, with what
// was typed still in the editor; the next one goes over it knowingly.
func TestASaveOverSomebodyElsesTextIsRefusedOnce(t *testing.T) {
	m, id := openFirst(t, ticket.FieldGoal, "theirs")
	m.startEdit()
	m.editBuf = "mine"
	m.key(save())
	if tk, err := m.store.Load(id); err != nil || tk.Goal != "theirs" {
		t.Fatalf("goal %q, %v", tk.Goal, err)
	}
	if !m.isErr || !strings.Contains(m.message, "theirs") {
		t.Errorf("the refusal does not show their text: %q", m.message)
	}
	m.key(key("esc"))
	if m.mode != modeEdit || m.editBuf != "mine" {
		t.Fatalf("what was typed is gone: mode %v, %q", m.mode, m.editBuf)
	}
	m.key(save())
	if tk, err := m.store.Load(id); err != nil || tk.Goal != "mine" {
		t.Errorf("goal %q, %v", tk.Goal, err)
	}
}

// A field nobody else touched is saved, whatever else changed.
func TestASaveBesideSomebodyElsesChangeGoesThrough(t *testing.T) {
	m, id := openFirst(t, ticket.FieldContext, "theirs")
	m.startEdit()
	m.editBuf = "mine"
	m.key(save())
	if tk, err := m.store.Load(id); err != nil || tk.Goal != "mine" || tk.Context != "theirs" {
		t.Errorf("goal %q, context %q, %v", tk.Goal, tk.Context, err)
	}
}

// What a person decides holds for the ticket they looked at, so nothing that
// takes it off the board or on to another lane runs on a state not seen yet.
func TestADecisionOnAnUnseenChangeIsRefused(t *testing.T) {
	for name, act := range map[string]func(*Model){
		"reject": func(m *Model) { m.startReject(m.detail); m.input = "why"; m.confirmReject() },
		"delete": func(m *Model) { m.mode, m.input = modeDelete, ticket.Handle(m.detail.ID); m.confirmDelete() },
		"accept": func(m *Model) { m.accept() },
		"move":   func(m *Model) { m.returnTo, m.mode, m.moveTarget = modeDetail, modeMove, 1; m.applyMove() },
	} {
		t.Run(name, func(t *testing.T) {
			m, id := openFirst(t, ticket.FieldContext, "theirs")
			before, err := m.store.Load(id)
			if err != nil {
				t.Fatal(err)
			}
			act(m)
			after, err := m.store.Load(id)
			if err != nil {
				t.Fatalf("the ticket is gone: %v", err)
			}
			if string(after.Doc().Bytes()) != string(before.Doc().Bytes()) {
				t.Error("the ticket was written")
			}
			if !m.isErr || !strings.Contains(m.message, "changed while you looked at it") {
				t.Errorf("message: %q", m.message)
			}
			if m.detail == nil || m.detail.Context != "theirs" {
				t.Error("the new state is not on the screen")
			}
		})
	}
}
