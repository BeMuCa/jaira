package tui

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/BeMuCa/jaira/core/edit"
	"github.com/BeMuCa/jaira/core/ticket"
)

// failingWrites makes one store write of a save fail. A save writes the new
// ticket, then its readiness, then the fields create has no flag for: failing
// the second CheckFresh stops that third write before the file is touched,
// failing the third Record reports an error after the file was written.
type failingWrites struct {
	checkAt, recordAt, checks, records int
}

var errWrite = errors.New("disk full")

func (f *failingWrites) CheckFresh(*ticket.Ticket) error {
	if f.checks++; f.checks == f.checkAt {
		return errWrite
	}
	return nil
}

func (f *failingWrites) Record(string, []byte) error {
	if f.records++; f.records == f.recordAt {
		return errWrite
	}
	return nil
}

func (f *failingWrites) RecordFiled(string, []byte) error { return nil }
func (f *failingWrites) RecordDelete(string) error        { return nil }

func ctrlS(m *Model) { m.key(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl}) }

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

// failedSave opens a follow-up, fills goal and question and saves it with the
// second write failing; it closes the message and hands back the new ticket.
func failedSave(t *testing.T, fail *failingWrites) (*Model, *ticket.Ticket) {
	t.Helper()
	m := newTestModel(t, 140, 40)
	src := openATicket(t, m)
	m.store.Recorder = fail
	before := ticketCount(t, m)
	press(m, "n")
	retype(t, m, ticket.FieldGoal, "first goal")
	retype(t, m, ticket.FieldQuestion, "which one?")
	ctrlS(m)

	if ticketCount(t, m) != before+1 || m.follow == nil || m.follow.draft == nil {
		t.Fatalf("want one new ticket and the draft open, mode %v, message %q", m.mode, m.message)
	}
	var created *ticket.Ticket
	ts, err := m.store.List()
	if err != nil {
		t.Fatal(err)
	}
	for _, tk := range ts {
		if tk.Follows == src.ID {
			created = tk
		}
	}
	for _, want := range []string{ticket.Handle(created.ID), "not written", "disk full"} {
		if !strings.Contains(m.message, want) {
			t.Errorf("message = %q, want %q in it", m.message, want)
		}
	}
	if out := stripANSI(m.render()); !strings.Contains(out, "ctrl+s save") {
		t.Errorf("the editor is not behind the message:\n%s", out)
	}
	press(m, "esc")
	if m.mode != modeEdit || m.editDraft() == nil || m.editDraft().fields[ticket.FieldGoal] != "first goal" {
		t.Fatalf("closing the message left mode %v, want the draft in the editor", m.mode)
	}
	return m, created
}

func loaded(t *testing.T, m *Model, id string) *ticket.Ticket {
	t.Helper()
	tk, err := m.store.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	return tk
}

// Every field is on the ticket as the draft holds it at the save that works.
func TestFollowUpRetryWritesWhatTheDraftHoldsNow(t *testing.T) {
	m, created := failedSave(t, &failingWrites{checkAt: 2})
	count := ticketCount(t, m)
	want := map[string]string{
		ticket.FieldTitle:     "second title",
		ticket.FieldGoal:      "second goal",
		ticket.FieldContext:   "second context",
		ticket.FieldAssignee:  "somebody",
		ticket.FieldModelTier: "strong",
		ticket.FieldQuestion:  "which other?",
	}
	for f, v := range want {
		retype(t, m, f, v)
	}
	ctrlS(m)

	if m.mode != modeDetail || ticketCount(t, m) != count {
		t.Fatalf("mode %v, message %q, %d tickets", m.mode, m.message, ticketCount(t, m))
	}
	got := loaded(t, m, created.ID)
	for _, f := range editableFields {
		if v, ok := want[f.field]; ok && f.get(got) != v {
			t.Errorf("%s = %q, want %q", f.name, f.get(got), v)
		}
	}
}

// A write that reported an error may be in the file, so emptying the field
// again has to empty it there too.
func TestFollowUpRetryEmptiesAFieldTheFailedWriteReached(t *testing.T) {
	m, created := failedSave(t, &failingWrites{recordAt: 3})
	if q := loaded(t, m, created.ID).Question; q == "" {
		t.Fatal("the failed write was meant to reach the file")
	}
	retype(t, m, ticket.FieldQuestion, "")
	ctrlS(m)
	if q := loaded(t, m, created.ID).Question; q != "" || m.mode != modeDetail {
		t.Errorf("question = %q, mode %v, want it empty and the draft saved", q, m.mode)
	}
}

// A field somebody else changed and the draft did not survives; one both
// changed takes the text just saved.
func TestFollowUpRetryKeepsAnotherWritersField(t *testing.T) {
	m, created := failedSave(t, &failingWrites{checkAt: 2})
	if _, err := edit.Set(m.store, nil, created.ID, []edit.Assignment{
		{Key: ticket.FieldGoal, Value: "their goal"},
		{Key: ticket.FieldTitle, Value: "their title"},
	}, false); err != nil {
		t.Fatal(err)
	}
	retype(t, m, ticket.FieldTitle, "my title")
	ctrlS(m)
	got := loaded(t, m, created.ID)
	if got.Goal != "their goal" || got.Title != "my title" {
		t.Errorf("goal = %q, title = %q", got.Goal, got.Title)
	}
}

// What cannot be written keeps the draft open and makes no second ticket.
func TestFollowUpRetryThatCannotWriteKeepsTheDraft(t *testing.T) {
	for _, tc := range []struct {
		name  string
		spoil func(t *testing.T, m *Model, id string)
	}{
		{"ticket gone", func(t *testing.T, m *Model, id string) {
			if _, err := m.store.Delete(id); err != nil {
				t.Fatal(err)
			}
		}},
		{"title emptied", func(t *testing.T, m *Model, _ string) { retype(t, m, ticket.FieldTitle, "") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, created := failedSave(t, &failingWrites{checkAt: 2})
			tc.spoil(t, m, created.ID)
			count := ticketCount(t, m)
			ctrlS(m)
			if m.editDraft() == nil || !strings.Contains(m.message, "not written") {
				t.Errorf("message = %q, draft %v", m.message, m.editDraft())
			}
			if ticketCount(t, m) != count {
				t.Error("a second ticket was written")
			}
		})
	}
}
