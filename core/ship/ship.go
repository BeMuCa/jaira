// Package ship reads the shipment field: tickets that are tested, accepted and
// merged together carry the same name in ships-with. The name on each ticket is
// all there is - no list file and no ref of its own - so two clones that add
// tickets to one shipment write two different tickets and lose neither, and a
// ticket is in one shipment at most.
package ship

import (
	"cmp"
	"slices"
	"strconv"

	"github.com/BeMuCa/jaira/core/link"
	"github.com/BeMuCa/jaira/core/tag"
	"github.com/BeMuCa/jaira/core/ticket"
)

// NormalizeName is the name a shipment is stored under: the rule of a tag.
func NormalizeName(raw string) (string, error) {
	name, _, err := tag.Normalize(raw)
	return name, err
}

// Ticket is one member of a shipment.
type Ticket struct {
	ID     string `json:"id"`
	Handle string `json:"handle"`
	Title  string `json:"title"`
	Lane   string `json:"lane"`
	Done   bool   `json:"done"`
}

// Shipment is how far one shipment is.
type Shipment struct {
	Name    string   `json:"name"`
	Done    int      `json:"done"`
	Total   int      `json:"total"`
	Tickets []Ticket `json:"tickets"`
}

// All reads every shipment off the tickets of ix, filed ones included, sorted
// by name. A rejected ticket ships nothing and is left out. Done is the
// index's Satisfied, so it agrees with the gate about what finished means.
func All(ix *link.Index) []Shipment {
	by := map[string]*Shipment{}
	for _, t := range ix.All() {
		if t.ShipsWith == "" || t.Rejected.Kind != "" {
			continue
		}
		s := by[t.ShipsWith]
		if s == nil {
			s = &Shipment{Name: t.ShipsWith}
			by[t.ShipsWith] = s
		}
		ref, _ := ix.Lookup(t.ID)
		m := Ticket{ID: t.ID, Handle: ticket.Handle(t.ID), Title: ref.Title, Lane: ref.Lane, Done: ix.Satisfied(t.ID)}
		if m.Done {
			s.Done++
		}
		s.Total++
		s.Tickets = append(s.Tickets, m)
	}
	out := make([]Shipment, 0, len(by))
	for _, s := range by {
		slices.SortFunc(s.Tickets, func(a, b Ticket) int { return cmp.Compare(a.ID, b.ID) })
		out = append(out, *s)
	}
	slices.SortFunc(out, func(a, b Shipment) int { return cmp.Compare(a.Name, b.Name) })
	return out
}

// ByName is All, looked up by name.
func ByName(ix *link.Index) map[string]Shipment {
	out := map[string]Shipment{}
	for _, s := range All(ix) {
		out[s.Name] = s
	}
	return out
}

// Label is "name (2 of 3 done)".
func (s Shipment) Label() string {
	return s.Name + " (" + strconv.Itoa(s.Done) + " of " + strconv.Itoa(s.Total) + " done)"
}

// Dependents returns the members of the shipment that cannot ship without one
// of removed: those blocked by it, or by another of them, and not done.
// removed are full ids; they are not in the result.
func Dependents(members []*ticket.Ticket, removed []string) []*ticket.Ticket {
	out := slices.Clone(removed)
	var dep []*ticket.Ticket
	for grew := true; grew; {
		grew = false
		for _, m := range members {
			if slices.Contains(out, m.ID) {
				continue
			}
			if slices.ContainsFunc(m.BlockedBy, func(b string) bool { return slices.Contains(out, b) }) {
				out = append(out, m.ID)
				dep = append(dep, m)
				grew = true
			}
		}
	}
	return dep
}
