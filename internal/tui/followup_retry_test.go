package tui

import (
	"errors"
	"strings"
	"testing"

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
	m.key(save())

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
	m.key(save())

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
	m.key(save())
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
	m.key(save())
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
			m.key(save())
			if m.editDraft() == nil || !strings.Contains(m.message, "not written") {
				t.Errorf("message = %q, draft %v", m.message, m.editDraft())
			}
			if ticketCount(t, m) != count {
				t.Error("a second ticket was written")
			}
		})
	}
}

// Question, mode and waiting on are not written by the create: each is checked
// with another session writing the new ticket between a failed save and the next.
func TestFollowUpRetryOfFieldsCreateDoesNotWrite(t *testing.T) {
	fields := []string{ticket.FieldQuestion, ticket.FieldMode, ticket.FieldBlockedReason}
	for i, field := range fields {
		mine, theirs := "mine", "theirs"
		if field == ticket.FieldMode {
			mine, theirs = ticket.ModeConversational, ticket.ModeConversational
		}
		// Another field of the three, so there is a write to fail when the one
		// under test is left empty.
		other := fields[(i+1)%len(fields)]
		otherValue := "filled"
		if other == ticket.FieldMode {
			otherValue = ticket.ModeConversational
		}
		for _, tc := range []struct {
			name      string
			typed     bool // the person fills the field before the first save
			reached   bool // the failed write got into the file
			theirs    bool // another session then writes the field
			emptied   bool // the person empties it again
			failTwice bool // the next save fails too, before the file
			want      string
		}{
			{name: "untouched, theirs stays", theirs: true, want: theirs},
			{name: "both filled, mine wins", typed: true, theirs: true, want: mine},
			{name: "reached and emptied", typed: true, reached: true, emptied: true, want: ""},
			{name: "reached, emptied, failed again", typed: true, reached: true, emptied: true, failTwice: true, want: ""},
			{name: "not reached and emptied, theirs stays", typed: true, theirs: true, emptied: true, want: theirs},
		} {
			t.Run(field+"/"+tc.name, func(t *testing.T) {
				fail := &failingWrites{checkAt: 2}
				if tc.reached {
					fail = &failingWrites{recordAt: 3}
				}
				m := newTestModel(t, 140, 40)
				src := openATicket(t, m)
				m.store.Recorder = fail
				press(m, "n")
				retype(t, m, other, otherValue)
				if tc.typed {
					retype(t, m, field, mine)
				}
				m.key(save())
				press(m, "esc")
				if m.editDraft() == nil {
					t.Fatalf("the first save was meant to fail, message %q", m.message)
				}
				id := m.editDraft().created
				if tk := loaded(t, m, id); tk.Follows != src.ID {
					t.Fatalf("follows = %q", tk.Follows)
				}
				if tc.theirs {
					if _, err := edit.Set(m.store, nil, id, []edit.Assignment{{Key: field, Value: theirs}}, false); err != nil {
						t.Fatal(err)
					}
				}
				if tc.emptied {
					retype(t, m, field, "")
				}
				if tc.failTwice {
					fail.checkAt = fail.checks + 1
					m.key(save())
					press(m, "esc")
				}
				m.key(save())
				if m.editDraft() != nil {
					t.Fatalf("the draft is still open: %q", m.message)
				}
				got := loaded(t, m, id)
				for _, f := range editableFields {
					if f.field == field && f.get(got) != tc.want {
						t.Errorf("%s = %q, want %q", f.name, f.get(got), tc.want)
					}
				}
			})
		}
	}
}
