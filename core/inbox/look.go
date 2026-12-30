package inbox

import (
	"maps"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/milestone"
	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/question"
	"github.com/BeMuCa/jaira/core/ticket"
)

// Looked is the notifications as a person sees them, in Comms and on the page of
// 'jaira web' alike.
type Looked struct {
	// Entries are section by section (see Section), each newest first.
	Entries []Entry
	// Read are the keys of the entries looked at before.
	Read map[string]bool
	// Upkeep is what to write down with Keep, unless it is None.
	Upkeep Upkeep
}

// Look reads the notifications of the clone s is in: the recorded entries and the
// ones the board state and the questions of the chats imply. asked is what
// question.Reader found, l how long an entry stays, the other arguments are
// DeriveBoard's.
func Look(s *ticket.Store, tickets []*ticket.Ticket, ms []*milestone.Milestone, mine func(string) bool, hasPR func(id string) bool, asked []question.Question, l Limits) (Looked, error) {
	st, err := Load(s.RepoStateDir())
	if err != nil {
		return Looked{}, err
	}
	derived := WithChat(DeriveBoard(s, tickets, ms, mine, hasPR), asked, tickets)
	current, up := Current(*st, derived, l, time.Now())
	up.Gone = ReadGone(s, st.Read, derived, tickets, ms)
	out := Looked{Entries: unproven(current), Read: map[string]bool{}, Upkeep: up}
	sort.SliceStable(out.Entries, func(i, j int) bool {
		a, _ := Section(out.Entries[i].Kind)
		b, _ := Section(out.Entries[j].Kind)
		return a < b
	})
	for k := range st.Read {
		out.Read[k] = true
	}
	return out, nil
}

// unproven makes a message that does not say what it wants a Plain one: every message
// that was proven says it, so this one was recorded by a jaira older than the
// signatures, and the chat, where one answers, holds no such message.
func unproven(entries []Entry) []Entry {
	for i, e := range entries {
		if e.Kind == Message && e.Ask == "" {
			entries[i].Kind = Plain
		}
	}
	return entries
}

// Slugs is the chat partner each inbox slug belongs to, for every name on the
// people list: a person has one inbox per name and is one partner.
type Slugs map[string]string

// Partner is who slug belongs to: the slug itself unless it is made from another
// name of a listed person.
func (s Slugs) Partner(slug string) string {
	if p, ok := s[slug]; ok {
		return p
	}
	return slug
}

// Wrote says whether e is a message from this partner, under any of their names.
// An entry about a ref that cannot be read names the slug itself.
func (s Slugs) Wrote(e Entry, partner string) bool {
	return e.Kind == Message && (s.Partner(e.From) == partner || s.Partner(Slug(e.From)) == partner)
}

// Circle is who a person can chat with.
type Circle struct {
	// Partners are inbox slugs: everybody there are messages with, then, for a reader
	// with a mailbox, everybody else who has one (HasMailbox), each group by name. A
	// person is there once, whichever of their names on the people list the messages
	// are under, and the reader is not.
	Partners []string
	// Names is what a partner is called, and Talks the messages with them.
	Names map[string]string
	Talks map[string][]ChatLine
	Slugs Slugs
	// Of is the partner a message is shown with, by its key.
	Of map[string]string
}

// Name is what a partner is shown as: the name the people list has now, else the
// one on their tickets or their newest message, else the slug without the hash Slug adds.
func (c Circle) Name(l *people.List, partner string) string {
	if p := BySlug(l, partner); p != nil {
		return p.Name
	}
	if name := c.Names[partner]; name != "" {
		return name
	}
	return Unslug(partner)
}

// Around is what CircleOf reads.
type Around struct {
	List *people.List
	Me   []string // the names of the reader
	// Talks are the messages there are, see Box.Chats, and Stands the reader's mailbox.
	Talks  map[string][]ChatLine
	Stands Mailbox
	// Waiting are entries of the reader. A message among them that Talks does not
	// have, missing in this computer's copy or sent to another name of the reader,
	// joins it, and whoever wrote a message that waits is a partner.
	Waiting []Entry
	Tickets []*ticket.Ticket
	// Open is the partner whose chat is open, and Kept are others with something to
	// come back to: they stay in the list whatever became of them, called as Names
	// has it.
	Open  string
	Kept  []string
	Names map[string]string
}

// CircleOf is who the reader can chat with. Nothing but the people list joins two
// names: the other side reads its inboxes by it, and an answer to a name it does not
// have would be lost.
func CircleOf(a Around) Circle {
	l := a.List
	c := Circle{Names: map[string]string{}, Talks: map[string][]ChatLine{}, Slugs: Slugs{}, Of: map[string]string{}}
	maps.Copy(c.Talks, a.Talks)
	for _, p := range l.Sorted() {
		for _, n := range l.Names(p.Name) {
			slug, partner := Slug(n), Slug(l.Canonical(n))
			if was, ok := c.Slugs[slug]; ok && was != partner {
				partner = slug // a name of two people with one slug is neither's
			}
			c.Slugs[slug] = partner
		}
		c.Names[Slug(p.Name)] = p.Name
	}
	seen := map[string]bool{"": true}
	for _, n := range a.Me {
		seen[Slug(n)] = true
	}
	add := func(partner string) {
		if !seen[partner] {
			seen[partner] = true
			c.Partners = append(c.Partners, partner)
		}
	}
	for partner, lines := range c.Talks {
		add(partner)
		for _, line := range lines {
			c.Of[line.Key] = partner
		}
	}
	if a.Stands == MailboxOn {
		for _, p := range l.Sorted() {
			if HasMailbox(&p) {
				add(Slug(p.Name))
			}
		}
	}
	for _, e := range a.Waiting {
		if e.Kind != Message {
			continue
		}
		partner, ok := c.Of[e.Key]
		if !ok {
			partner = c.Slugs.Partner(Slug(e.From))
			c.Of[e.Key] = partner
			mail := Mail{From: e.From, Text: e.Text, At: e.At, Ask: e.Ask, About: e.About, Lang: e.Lang}
			lines := append(slices.Clone(c.Talks[partner]), ChatLine{Mail: mail, Key: e.Key})
			sort.SliceStable(lines, func(i, j int) bool { return lines[i].At.Before(lines[j].At) })
			c.Talks[partner] = lines
		}
		if !slices.Contains(c.Partners, partner) {
			c.Partners = append(c.Partners, partner) // the reader too, who may write to themselves
		}
	}
	for _, name := range identity.Active(a.Tickets, nil, l) {
		if partner := Slug(name); c.Names[partner] == "" {
			c.Names[partner] = name
		}
	}
	for partner, lines := range c.Talks { // who neither the list nor a ticket has
		if c.Names[partner] == "" && len(lines) > 0 {
			line := lines[len(lines)-1]
			c.Names[partner] = line.From
			if line.Out {
				c.Names[partner] = line.To
			}
		}
	}
	for _, slug := range append(slices.Clone(a.Kept), a.Open) {
		stays := c.Slugs.Partner(slug)
		if name, ok := a.Names[stays]; ok && c.Names[stays] == "" {
			c.Names[stays] = name
		}
		if stays != "" && !slices.Contains(c.Partners, stays) {
			c.Partners = append(c.Partners, stays)
		}
	}
	sort.Slice(c.Partners, func(i, j int) bool {
		a, b := c.Partners[i], c.Partners[j]
		if talkedA, talkedB := len(c.Talks[a]) > 0, len(c.Talks[b]) > 0; talkedA != talkedB {
			return talkedA
		}
		if nameA, nameB := strings.ToLower(c.Name(l, a)), strings.ToLower(c.Name(l, b)); nameA != nameB {
			return nameA < nameB
		}
		return a < b
	})
	return c
}

// Ref is a ticket, a milestone or a person a message points at with @: one of the
// three ids is set, a person's being their inbox slug. Name is how the message writes it.
type Ref struct {
	Name      string `json:"name"`
	Ticket    string `json:"ticket,omitempty"`
	Milestone string `json:"milestone,omitempty"`
	Person    string `json:"person,omitempty"`
	// Label is what the board calls it, cleaned.
	Label string `json:"label"`
}

// Refs are the tickets and milestones a message names with @: a ticket by its
// handle, a milestone by its name or ID. A name that is neither points at nothing.
// The text is someone else's, so only what exists on this board comes back.
func Refs(text string, tickets []*ticket.Ticket, ms []*milestone.Milestone) []Ref {
	var out []Ref
names:
	for _, name := range Mentions(text) {
		for _, t := range tickets {
			if h := ticket.Handle(t.ID); strings.EqualFold(h, name) {
				out = append(out, Ref{Name: name, Ticket: t.ID, Label: h + "  " + Clean(t.Title)})
				continue names
			}
		}
		for _, m := range ms {
			if m.Name == name || strings.EqualFold(m.ID, name) {
				out = append(out, Ref{Name: name, Milestone: m.ID, Label: "milestone " + Clean(m.Name)})
				break
			}
		}
	}
	return out
}
