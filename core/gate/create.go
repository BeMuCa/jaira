package gate

import (
	"fmt"
	"slices"
	"strings"

	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/ticket"
)

// NotCreated is why Create wrote no ticket: the board does not take new
// tickets in Lane, or the lane needs fields the ticket came without.
type NotCreated struct {
	Lane    string
	Allowed []string // the lanes that do take new tickets
	Missing []string // empty when the lane takes none at all
}

func (e *NotCreated) Error() string {
	if len(e.Missing) > 0 {
		return fmt.Sprintf("a new ticket in lane %q needs %s", e.Lane, strings.Join(e.Missing, ", "))
	}
	return fmt.Sprintf("lane %q takes no new tickets; create it in: %s", e.Lane, strings.Join(e.Allowed, ", "))
}

// Create writes a new ticket, or returns *NotCreated and writes nothing. Every
// way to a new ticket goes through it — the CLI, the TUI, the task mirror —
// because a ticket created in a lane passed none of the gates in front of it:
// before this rule, 'create --lane done' was an acceptance nobody gave. There
// is no force; a person opens a lane in the board's settings instead (see
// lane.NewTicketsPath). set is the lanes of the board the ticket is for.
func Create(s *ticket.Store, set *lane.Set, fields map[string]string, lists map[string][]string, body string) (*ticket.Ticket, error) {
	if err := CheckNew(set, fields, lists, body); err != nil {
		return nil, err
	}
	return s.Create(fields, lists, body)
}

// CheckNew is Create's rule without the writing: *NotCreated for a ticket
// Create would refuse.
func CheckNew(set *lane.Set, fields map[string]string, lists map[string][]string, body string) error {
	id := fields[ticket.FieldStatus]
	needs, ok := set.TakesNew(id)
	if !ok {
		return &NotCreated{Lane: id, Allowed: set.NewTicketLanes()}
	}
	if len(needs) == 0 {
		return nil
	}
	t, err := ticket.Decode(ticket.NewDoc(fields, lists, body), "")
	if err != nil {
		return err
	}
	// The criterion a new body is seeded with, "<A checkable statement ...>",
	// is a place for one and no definition of done.
	t.DoDItems = slices.DeleteFunc(t.DoDItems, func(it ticket.DoDItem) bool { return strings.HasPrefix(it.Text, "<") })
	var missing []string
	for _, f := range needs {
		if !fieldFilled(t, f) {
			missing = append(missing, f)
		}
	}
	if len(missing) > 0 {
		return &NotCreated{Lane: id, Allowed: set.NewTicketLanes(), Missing: missing}
	}
	return nil
}
