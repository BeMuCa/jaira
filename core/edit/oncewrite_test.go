package edit

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
)

// Each of these writes is one write, the ready flag with it: nothing is left
// that can fail once the change is in the file.
func TestEditsWriteTheTicketOnce(t *testing.T) {
	body := "## Definition of done\n\n- [ ] one\n\nnew text\n"
	done := ticket.StateDone
	for _, tc := range []struct {
		name  string
		write func(*ticket.Store, string) error
		mark  string
	}{
		{"set goal", func(s *ticket.Store, id string) error {
			_, err := Set(s, nil, id, ParseAssignments([]string{"goal=new goal"}), false)
			return err
		}, "new goal"},
		{"patch body", func(s *ticket.Store, id string) error {
			change, err := PatchChange(s, nil, nil, &body)
			if err == nil {
				_, err = s.Mutate(id, change)
			}
			return err
		}, "new text"},
		{"checklist", func(s *ticket.Store, id string) error {
			_, err := Checklist(s, id, ticket.SectionDoD, 1, ItemEdit{State: &done, Text: "reworded"})
			return err
		}, "reworded"},
		{"add items", func(s *ticket.Store, id string) error {
			_, err := AddItems(s, id, ticket.SectionDoD, []string{"second"})
			return err
		}, "second"},
		{"set body", func(s *ticket.Store, id string) error {
			_, err := SetBody(s, id, body)
			return err
		}, "new text"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, fail := range []failingWrite{{}, {checkAt: 2}, {checkAt: 1}} {
				s, err := ticket.At(t.TempDir())
				if err != nil {
					t.Fatal(err)
				}
				c, err := Create(s, nil, Spec{Title: "x", DoD: []string{"one"}}, time.Now())
				if err != nil {
					t.Fatal(err)
				}
				read := func() string {
					data, err := os.ReadFile(c.Ticket.Path)
					if err != nil {
						t.Fatal(err)
					}
					return string(data)
				}
				before := read()
				f := fail
				s.Recorder = &f
				err = tc.write(s, c.Ticket.ID)
				if fail.checkAt == 1 {
					if err == nil || read() != before {
						t.Errorf("a failed write: err = %v, file changed = %v", err, read() != before)
					}
					s.Recorder = nil
					if err := tc.write(s, c.Ticket.ID); err != nil || strings.Count(read(), tc.mark) != 1 {
						t.Errorf("again: err = %v\n%s", err, read())
					}
					continue
				}
				if err != nil || f.records != 1 || f.checks != 1 || !strings.Contains(read(), tc.mark) {
					t.Errorf("%+v: err = %v, %d records, %d checks", fail, err, f.records, f.checks)
				}
			}
		})
	}
}

// The ready flag of that one write is judged on the ticket as it is after it.
func TestOneWriteFlipsReadyBothWays(t *testing.T) {
	s, err := ticket.At(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	c, err := Create(s, nil, Spec{Title: "x", Goal: "g", Context: "c", Assignee: "a", Body: "# x\n"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if c.Ticket.Ready {
		t.Fatal("ready with no definition of done")
	}
	got, err := AddItems(s, c.Ticket.ID, ticket.SectionDoD, []string{"one"})
	if err != nil || !got.Ready {
		t.Fatalf("after AddItems: %v, ready = %v", err, got != nil && got.Ready)
	}
	res, err := Set(s, nil, c.Ticket.ID, ParseAssignments([]string{"goal="}), false)
	if err != nil || res.Ticket.Ready {
		t.Fatalf("after emptying the goal: %v, ready = %v", err, res != nil && res.Ticket.Ready)
	}
}
