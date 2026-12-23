package lane

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BeMuCa/jaira/core/ticket"
)

// newTicketsFileName names the lanes a new ticket may be created in, one per
// line, each with what a ticket needs there from the start:
//
//	ideas: context
//	backlog
//
// It sits beside a board's order and description files rather than in the lane
// files: a lane file somebody changed counts as their own and gets no update
// from 'jaira update --lanes' any more, which is no price for a switch.
const newTicketsFileName = "new-tickets"

const newTicketsHeader = `# The lanes new tickets may be created in, one per line; every other lane
# refuses them. After a colon, what a ticket needs there from the start besides
# its title: goal, context, definition-of-done, assignee. Without this file:
# "ideas: context" and "backlog".
`

// NewTicketFields are the fields a lane can ask of a new ticket, in the order
// they are listed: the ones the promotion gate asks for before work starts.
var NewTicketFields = []string{ticket.FieldGoal, ticket.FieldContext, ticket.FieldDoD, ticket.FieldAssignee}

// newTicketsDefault is the rule of a board whose file is absent or names none
// of its lanes. An idea is described and no more; the backlog takes a title.
var newTicketsDefault = map[string][]string{"ideas": {ticket.FieldContext}, "backlog": nil}

// NewTicketsPath is where board name says which lanes take new tickets,
// whether or not the file is there.
func NewTicketsPath(root, name string) string {
	return filepath.Join(filepath.Dir(DescriptionPath(root, name)), newTicketsFileName)
}

// readNewTickets sets which lanes of s take new tickets from the file at path.
// What it cannot read is a warning, never a board without a rule.
func (s *Set) readNewTickets(path string) {
	b, err := os.ReadFile(path)
	if err != nil {
		if !os.IsNotExist(err) {
			s.Warnings = append(s.Warnings, fmt.Sprintf("%s: %v; the default applies", newTicketsFileName, err))
		}
		return
	}
	rule := map[string][]string{}
	for _, line := range strings.Split(strings.TrimPrefix(string(b), "\ufeff"), "\n") {
		line, _, _ = strings.Cut(line, "#")
		id, fields, _ := strings.Cut(line, ":")
		if id = strings.TrimSpace(id); id == "" {
			continue
		}
		if _, ok := s.byID[id]; !ok {
			s.Warnings = append(s.Warnings, fmt.Sprintf("%s names lane %q, which this board does not have", newTicketsFileName, id))
			continue
		}
		var needs []string
		for _, f := range strings.Split(fields, ",") {
			if f = strings.TrimSpace(f); f == "" {
				continue
			}
			if !slices.Contains(NewTicketFields, f) {
				s.Warnings = append(s.Warnings, fmt.Sprintf("%s: %q is nothing lane %s can ask for; it can ask for %s",
					newTicketsFileName, f, id, strings.Join(NewTicketFields, ", ")))
				continue
			}
			needs = append(needs, f)
		}
		rule[id] = needs
	}
	if len(rule) > 0 {
		s.newTickets = rule
	}
}

// TakesNew reports whether a ticket may be created in lane id, and the fields
// it needs there from the start.
func (s *Set) TakesNew(id string) (needs []string, ok bool) {
	if s.newTickets != nil {
		needs, ok = s.newTickets[id]
		return needs, ok
	}
	if _, onBoard := s.byID[id]; !onBoard {
		return nil, false
	}
	if needs, ok = newTicketsDefault[id]; ok {
		return needs, true
	}
	for other := range newTicketsDefault {
		if _, there := s.byID[other]; there {
			return nil, false
		}
	}
	return nil, s.Default().ID == id
}

// NewTicketLanes lists the lanes a ticket may be created in, in board order.
// A board with lanes always has at least one.
func (s *Set) NewTicketLanes() []string {
	var out []string
	for _, l := range s.Lanes {
		if _, ok := s.TakesNew(l.ID); ok {
			out = append(out, l.ID)
		}
	}
	return out
}

// NewTicketLane is the lane a ticket created without naming one lands in: the
// default lane, or the first that takes new tickets where that one does not.
func (s *Set) NewTicketLane() string {
	if d := s.Default(); d != nil {
		if _, ok := s.TakesNew(d.ID); ok {
			return d.ID
		}
	}
	if ids := s.NewTicketLanes(); len(ids) > 0 {
		return ids[0]
	}
	return ""
}

// SaveNewTickets writes which lanes of set, board name's lanes, take new
// tickets: rule maps a lane id to the fields it needs. A rule naming no lane
// is refused, because its file would read as the default again.
func SaveNewTickets(root, name string, set *Set, rule map[string][]string) error {
	var sb strings.Builder
	sb.WriteString(newTicketsHeader)
	n := 0
	for _, l := range set.Lanes {
		needs, ok := rule[l.ID]
		if !ok {
			continue
		}
		n++
		sb.WriteString(l.ID)
		if len(needs) > 0 {
			sb.WriteString(": " + strings.Join(needs, ", "))
		}
		sb.WriteByte('\n')
	}
	if n == 0 {
		return fmt.Errorf("at least one lane has to take new tickets")
	}
	return ticket.WriteAtomic(NewTicketsPath(root, name), []byte(sb.String()))
}
