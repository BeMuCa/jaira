package ticket

import (
	"testing"
	"time"
)

type aheadOf struct{ id string }

func (a aheadOf) Extra(map[string]bool) ([]*Ticket, error) { return nil, nil }

func (a aheadOf) Ahead(ts []*Ticket) map[string]*Ticket {
	out := map[string]*Ticket{}
	for _, t := range ts {
		if t.ID == a.id {
			c := *t
			out[t.ID] = &c
		}
	}
	return out
}

// A file older than its ref is written and filed on the ref's state, so no lane
// rule passes over it: not a doorway, not a cap, not a chosen File away.
func TestALaneRuleTakesAFileBehindItsRef(t *testing.T) {
	for name, run := range map[string]func(s *Store) ([]Trimmed, error){
		"doorway": func(s *Store) ([]Trimmed, error) {
			out, _, err := s.FileLane("done", "al-20261001", "", nil, nil)
			return out, err
		},
		"cap": func(s *Store) ([]Trimmed, error) {
			out, _, err := s.TrimLane("done", 1, "al-20261001", "")
			return out, err
		},
		"chosen": func(s *Store) ([]Trimmed, error) {
			out, _, err := s.FileLane("done", "al-20261001", "", nil, func(*Ticket) bool { return true })
			return out, err
		},
	} {
		t.Run(name, func(t *testing.T) {
			s, err := At(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			var ids []string
			for _, title := range []string{"old", "new", "behind"} {
				c, err := s.Create(map[string]string{FieldID: NewID(time.Now()), FieldTitle: title, FieldStatus: "done"}, nil, "")
				if err != nil {
					t.Fatal(err)
				}
				ids = append(ids, c.ID)
			}
			s.Source = aheadOf{ids[2]}
			out, err := run(s)
			if err != nil {
				t.Fatal(err)
			}
			want := map[string]int{"doorway": 3, "cap": 2, "chosen": 3}[name]
			if len(out) != want {
				t.Errorf("filed %v, want %d", out, want)
			}
		})
	}
}
