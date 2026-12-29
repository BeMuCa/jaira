package tui

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
)

// retype tabs to a field and replaces what it holds, key by key.
func retype(t *testing.T, m *Model, field, value string) {
	t.Helper()
	for range editableFields {
		if editableFields[m.editIdx].field == field {
			for range []rune(m.editBuf) {
				m.key(key("backspace"))
			}
			typeInto(m, value)
			return
		}
		m.key(key("tab"))
	}
	t.Fatalf("no field %q", field)
}

// blockDir puts a plain file where a folder belongs and returns how to undo it.
func blockDir(t *testing.T, path string) func() {
	t.Helper()
	aside := path + ".aside"
	if err := os.Rename(path, aside); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	return func() {
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(aside, path); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
	}
}

// writes keeps the bytes of every record of a ticket.
type writes struct{ recorded []string }

func (w *writes) Record(_ string, content []byte) error {
	w.recorded = append(w.recorded, string(content))
	return nil
}
func (w *writes) RecordFiled(string, []byte) error { return nil }
func (w *writes) RecordDelete(string) error        { return nil }

// Everything the draft holds is in the first write of the ticket: the only
// other one is its readiness. There is no second write that could fail alone.
func TestFollowUpIsSavedInOneWrite(t *testing.T) {
	m := newTestModel(t, 140, 40)
	openATicket(t, m)
	rec := &writes{}
	m.store.Recorder = rec
	press(m, "n")
	typed := map[string]string{
		ticket.FieldTitle:         "the title",
		ticket.FieldGoal:          "the goal",
		ticket.FieldContext:       "the context",
		ticket.FieldAssignee:      "somebody",
		ticket.FieldModelTier:     "strong",
		ticket.FieldQuestion:      "the question",
		ticket.FieldMode:          ticket.ModeConversational,
		ticket.FieldBlockedReason: "the wait",
	}
	for f, v := range typed {
		retype(t, m, f, v)
	}
	m.key(save())

	if len(rec.recorded) != 2 {
		t.Fatalf("%d writes, want the ticket and its readiness; message %q", len(rec.recorded), m.message)
	}
	for _, v := range typed {
		if !strings.Contains(rec.recorded[0], v) {
			t.Errorf("%q is not in the first write:\n%s", v, rec.recorded[0])
		}
	}
	if !strings.Contains(rec.recorded[0], "## Definition of Done") {
		t.Errorf("the body is not in the first write:\n%s", rec.recorded[0])
	}
}

// A save that wrote nothing keeps the draft, and the next one writes the ticket
// as the draft stands then.
func TestFollowUpSaveThatFailsKeepsTheDraft(t *testing.T) {
	m := newTestModel(t, 140, 40)
	src := openATicket(t, m)
	before := ticketCount(t, m)
	press(m, "n")
	retype(t, m, ticket.FieldGoal, "first goal")
	retype(t, m, ticket.FieldQuestion, "which one?")
	unblock := blockDir(t, m.store.TicketsDir())
	m.key(save())

	if m.editDraft() == nil || m.message == "" {
		t.Fatalf("mode %v, message %q, want the draft open with a message", m.mode, m.message)
	}
	if out := stripANSI(m.render()); !strings.Contains(out, "ctrl+s save") {
		t.Errorf("the editor is not behind the message:\n%s", out)
	}
	press(m, "esc")
	if d := m.editDraft(); m.mode != modeEdit || d == nil || d.fields[ticket.FieldGoal] != "first goal" || d.fields[ticket.FieldQuestion] != "which one?" {
		t.Fatalf("closing the message left mode %v, want the draft in the editor", m.mode)
	}
	unblock()

	retype(t, m, ticket.FieldTitle, "second title")
	retype(t, m, ticket.FieldGoal, "second goal")
	retype(t, m, ticket.FieldQuestion, "which other?")
	m.key(save())

	if after := ticketCount(t, m); after != before+1 || m.mode != modeDetail {
		t.Fatalf("%d -> %d tickets, mode %v, message %q", before, after, m.mode, m.message)
	}
	got := m.detail
	if got.Follows != src.ID || got.Title != "second title" || got.Goal != "second goal" || got.Question != "which other?" {
		t.Errorf("title %q, goal %q, question %q", got.Title, got.Goal, got.Question)
	}
}

func TestFollowUpWithARefusedModeWritesNoTicket(t *testing.T) {
	m := newTestModel(t, 140, 40)
	openATicket(t, m)
	before := ticketCount(t, m)
	press(m, "n")
	retype(t, m, ticket.FieldMode, "conversatonal")
	m.key(save())

	if m.editDraft() == nil || !strings.Contains(m.message, "conversatonal") {
		t.Errorf("message %q, want the refusal over the open draft", m.message)
	}
	if after := ticketCount(t, m); after != before {
		t.Errorf("a refused save wrote a ticket: %d -> %d", before, after)
	}
}

// Once the ticket is written the draft is gone: a board that cannot be read
// again is said over the open ticket, and no further save makes a second one.
func TestFollowUpIsClosedOnceWrittenEvenIfTheReloadFails(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a file where the milestones folder belongs reads as no folder there, so the reload does not fail")
	}
	m := newTestModel(t, 140, 40)
	src := openATicket(t, m)
	before := ticketCount(t, m)
	press(m, "n")
	unblock := blockDir(t, filepath.Join(m.store.Root, ticket.DirName, "milestones"))
	m.key(save())

	if m.editDraft() != nil || m.detail == nil || m.detail.Follows != src.ID {
		t.Fatalf("mode %v, message %q, want the new ticket open", m.mode, m.message)
	}
	if m.mode != modeMessage || !strings.Contains(m.message, "milestones") {
		t.Errorf("mode %v, message %q, want the reload failure shown", m.mode, m.message)
	}
	press(m, "esc")
	m.key(save())
	unblock()
	if after := ticketCount(t, m); after != before+1 || m.mode != modeDetail {
		t.Errorf("%d -> %d tickets, mode %v", before, after, m.mode)
	}
}

// The keys act on the card under the cursor, so closing a saved follow-up puts
// the cursor back on the ticket it was written for, which is the one on screen.
func TestClosingASavedFollowUpPutsTheCursorBackOnItsSource(t *testing.T) {
	for name, width := range map[string]int{"two panes": 140, "one pane": 70} {
		t.Run(name, func(t *testing.T) {
			m := newTestModel(t, width, 40)
			src := openATicket(t, m)
			press(m, "n")
			m.key(save())
			if m.detail == nil || m.detail.ID == src.ID {
				t.Fatalf("the follow-up was not saved: %q", m.message)
			}
			press(m, "esc")
			if m.detail == nil || m.detail.ID != src.ID {
				t.Fatalf("esc did not come back to the source, mode %v", m.mode)
			}
			press(m, "m")
			if got := m.selected(); m.mode != modeMove || got == nil || got.ID != src.ID {
				t.Errorf("m in mode %v acts on %v, want the source %s", m.mode, got, ticket.Handle(src.ID))
			}
		})
	}
}
