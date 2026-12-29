package tui

import (
	"errors"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
)

// failingWrite fails the n-th record, or the n-th freshness check.
type failingWrite struct{ recordAt, checkAt, records, checks int }

func (f *failingWrite) Record(string, []byte) error {
	if f.records++; f.records == f.recordAt {
		return errors.New("disk full")
	}
	return nil
}
func (f *failingWrite) Base(string, *ticket.Ticket) (*ticket.Ticket, error) {
	if f.checks++; f.checks == f.checkAt {
		return nil, errors.New("disk full")
	}
	return nil, nil
}
func (f *failingWrite) RecordRef(string, []byte) error         { return nil }
func (f *failingWrite) Replacing(*ticket.Ticket) (bool, error) { return false, nil }
func (f *failingWrite) RecordFiled(string, []byte) error       { return nil }
func (f *failingWrite) RecordDelete(string) error              { return nil }

// written checks that one ticket was made, is open, and is named by the message
// with what failed; it returns after the message is closed.
func written(t *testing.T, m *Model, before int) *ticket.Ticket {
	t.Helper()
	if after := ticketCount(t, m); after != before+1 {
		t.Fatalf("%d -> %d tickets, message %q", before, after, m.message)
	}
	if m.detail == nil {
		t.Fatalf("the written ticket is not open, message %q", m.message)
	}
	for _, want := range []string{ticket.Handle(m.detail.ID), "is written", "disk full"} {
		if !strings.Contains(m.message, want) {
			t.Errorf("message = %q, want %q in it", m.message, want)
		}
	}
	press(m, "esc")
	return m.detail
}

func TestFollowUpThatFailsLateIsOneTicket(t *testing.T) {
	for name, fail := range map[string]failingWrite{
		"recording":              {recordAt: 1},
		"readiness not recorded": {recordAt: 2},
		"readiness not written":  {checkAt: 1},
	} {
		t.Run(name, func(t *testing.T) {
			m := newTestModel(t, 140, 40)
			src := openATicket(t, m)
			before := ticketCount(t, m)
			m.store.Recorder = &fail
			press(m, "n")
			retype(t, m, ticket.FieldGoal, "typed goal")
			retype(t, m, ticket.FieldQuestion, "typed question")
			m.key(save())

			got := written(t, m, before)
			if got.Follows != src.ID || got.Goal != "typed goal" || got.Question != "typed question" {
				t.Errorf("follows %q, goal %q, question %q", got.Follows, got.Goal, got.Question)
			}
			if m.mode != modeDetail || m.editDraft() != nil {
				t.Errorf("mode %v, want the ticket open and no draft", m.mode)
			}
			m.key(save())
			if after := ticketCount(t, m); after != before+1 {
				t.Errorf("a second save made another ticket: %d", after)
			}
		})
	}
}

func TestPromptAndSignOffThatFailLateOpenTheTicket(t *testing.T) {
	for name, create := range map[string]func(*Model){
		"new ticket prompt": func(m *Model) { m.createTicket("typed title") },
		"sign-off":          func(m *Model) { m.followUp() },
	} {
		t.Run(name, func(t *testing.T) {
			m := newTestModel(t, 140, 40)
			openATicket(t, m)
			before := ticketCount(t, m)
			m.store.Recorder = &failingWrite{recordAt: 1}
			create(m)

			written(t, m, before)
			if m.mode != modeEdit {
				t.Errorf("mode %v, want the field editor", m.mode)
			}
		})
	}
}
