package lane

import (
	"errors"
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
# its title: goal, context, assignee. Without this file:
# "ideas: context" and "backlog".
`

// NewTicketFields are the fields a lane can ask of a new ticket, in the order
// they are listed. Only what every way of creating one can supply: the
// definition of done is a checklist in the body, which the board's editor does
// not write, and the promotion gate asks for it before work starts anyway.
var NewTicketFields = []string{ticket.FieldGoal, ticket.FieldContext, ticket.FieldAssignee}

// newTicketsDefault is the rule of a board whose file is absent or names none
// of its lanes. An idea is described and no more; the backlog takes a title.
var newTicketsDefault = map[string][]string{"ideas": {ticket.FieldContext}, "backlog": nil}

// ErrNoNewTicketLane is a rule for new tickets that would leave them nowhere.
var ErrNoNewTicketLane = errors.New("at least one lane has to take new tickets")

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
		id, fields := newTicketsLine(line)
		if id == "" {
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

// newTicketsLine reads one line of the file; id is "" for a comment or a blank.
func newTicketsLine(line string) (id, fields string) {
	line, _, _ = strings.Cut(line, "#")
	id, fields, _ = strings.Cut(line, ":")
	return strings.TrimSpace(id), fields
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

// UpdateNewTickets changes which lanes of board name take new tickets. change
// gets the board and its rule as the files have them now, a lane id to the
// fields it needs, and reports whether it changed the rule. Reading and saving
// happen under one lock, so two people changing it at once lose neither change.
func UpdateNewTickets(root, name string, change func(set *Set, rule map[string][]string) bool) error {
	unlock, err := (&ticket.Store{Root: root}).Lock(newTicketsFileName)
	if err != nil {
		return err
	}
	defer unlock()
	set, err := LoadBoard(root, name)
	if err != nil {
		return err
	}
	rule := map[string][]string{}
	for _, id := range set.NewTicketLanes() {
		rule[id], _ = set.TakesNew(id)
	}
	if !change(set, rule) {
		return nil
	}
	return saveNewTickets(root, name, set, rule)
}

// saveNewTickets writes which lanes of set, board name's lanes, take new
// tickets: rule maps a lane id to the fields it needs. Lines about anything
// else — a comment, a lane set does not have — stay as they are: a person may
// have written them. A rule naming no lane is refused, because its file would
// read as the default again.
func saveNewTickets(root, name string, set *Set, rule map[string][]string) error {
	if !slices.ContainsFunc(set.Lanes, func(l *Lane) bool { _, ok := rule[l.ID]; return ok }) {
		return ErrNoNewTicketLane
	}
	path := NewTicketsPath(root, name)
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		b = []byte(newTicketsHeader)
	} else if err != nil {
		return err
	}
	written := map[string]bool{}
	entry := func(id string) string {
		written[id] = true
		if needs := rule[id]; len(needs) > 0 {
			return id + ": " + strings.Join(needs, ", ")
		}
		return id
	}
	var out []string
	for _, line := range strings.Split(strings.TrimRight(string(b), "\r\n"), "\n") {
		line = strings.TrimRight(line, "\r")
		id, _ := newTicketsLine(strings.TrimPrefix(line, "\ufeff"))
		if _, onBoard := set.byID[id]; !onBoard {
			out = append(out, line)
			continue
		}
		if _, takes := rule[id]; !takes || written[id] {
			continue
		}
		next := entry(id)
		if _, comment, ok := strings.Cut(line, "#"); ok {
			next += " #" + comment
		}
		out = append(out, next)
	}
	for _, l := range set.Lanes {
		if _, takes := rule[l.ID]; takes && !written[l.ID] {
			out = append(out, entry(l.ID))
		}
	}
	return ticket.WriteAtomic(path, []byte(strings.Join(out, "\n")+"\n"))
}
