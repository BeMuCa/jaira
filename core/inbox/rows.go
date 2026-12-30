package inbox

import (
	"fmt"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/epic"
	"github.com/BeMuCa/jaira/core/milestone"
	"github.com/BeMuCa/jaira/core/ticket"
)

// Row is what the inbox shows: one entry, or the assignments one fetch brought
// from one person for tickets in the same milestone or epic.
type Row struct {
	Kind    Kind
	From    string
	At      time.Time
	Group   string // the milestone or epic a bundle's tickets share; "" for a single entry
	Entries []Entry
}

// Rows groups entries for display. Assignments and handovers that one fetch
// brought from the same person, for tickets in the same milestone or epic,
// become one row; everything else is a row of its own. group names the
// milestone or epic of a ticket, and "" when it has none.
func Rows(entries []Entry, group func(id string) string) []Row {
	var rows []Row
	bundle := map[string]int{}
	for _, e := range entries {
		g := ""
		if (e.Kind == Assigned || e.Kind == Taken) && group != nil {
			g = group(e.ID)
		}
		if g == "" {
			rows = append(rows, Row{Kind: e.Kind, From: e.From, At: e.At, Entries: []Entry{e}})
			continue
		}
		k := strings.Join([]string{string(e.Kind), e.Batch, e.From, g}, "\x00")
		i, ok := bundle[k]
		if !ok {
			i = len(rows)
			bundle[k] = i
			rows = append(rows, Row{Kind: e.Kind, From: e.From, At: e.At, Group: g})
		}
		rows[i].Entries = append(rows[i].Entries, e)
	}
	return rows
}

// Groups names the milestone or epic each ticket belongs to, for Rows. A
// milestone is named before an epic when a ticket is in both.
func Groups(milestones []*milestone.Milestone, epics []*epic.Epic) func(id string) string {
	groups := map[string]string{}
	for _, m := range milestones {
		for _, id := range m.Members() {
			if _, ok := groups[id]; !ok {
				groups[id] = m.Name
			}
		}
	}
	for _, e := range epics {
		for _, id := range e.Members() {
			if _, ok := groups[id]; !ok {
				groups[id] = e.Name
			}
		}
	}
	return func(id string) string { return groups[id] }
}

// AboutMessages says whether a kind is jaira's own word about messages it does
// not show, about a key, or about a refused command: its text is not a person's.
func AboutMessages(k Kind) bool {
	return k == Forged || k == Unopened || k == Plain || k == NewKey || k == FirstKey || k == OwnLine || k == RefusedCommand
}

// Line is one row as one line of text, for people. name is the sender as the
// board shows it. Names and titles are cleaned of control characters here: the
// text came from another person.
func Line(r Row, name string) string {
	from := Clean(name)
	head := Label(r.Kind)
	if from != "" {
		head += " by " + from
	}
	switch {
	case r.Kind == Message:
		e := r.Entries[0]
		about := ""
		if e.About != "" {
			about = " about " + Clean(e.About)
		} else if e.ID != "" {
			about = " about " + Clean(ticket.Handle(e.ID))
		}
		what := "message"
		if e.Ask != "" {
			what = string(e.Ask)
		}
		return fmt.Sprintf("%s from %s%s: %s", what, from, about, Clean(e.Text))
	case r.Kind == WorkerNews:
		e, about := r.Entries[0], "workers"
		if e.ID != "" {
			about = ticket.Handle(e.ID)
		}
		return about + " on " + from + ": " + Clean(e.Text)
	case r.Kind == ChatQuestion:
		e, about := r.Entries[0], ""
		if e.About != "" {
			about = Clean(e.About) + "  "
		}
		return about + head + ": " + Clean(e.Title)
	case r.Kind == AfterDone:
		e := r.Entries[0]
		return ticket.Handle(e.ID) + "  " + Label(r.Kind) + ": " + Clean(e.Title) + ": " + Clean(e.Text)
	case AboutMessages(r.Kind):
		return Label(r.Kind) + ": " + Clean(r.Entries[0].Text)
	case r.Group != "" && len(r.Entries) > 1:
		line := fmt.Sprintf("%d tickets in %s %s", len(r.Entries), Clean(r.Group), head)
		for _, e := range r.Entries {
			if n := Note(e); n != "" {
				line += " " + n
			}
		}
		return line
	default:
		e := r.Entries[0]
		line := head + ": " + Clean(e.Title)
		if e.ID != "" {
			line = ticket.Handle(e.ID) + "  " + line
		}
		if n := Note(e); n != "" {
			line += " " + n
		}
		return line
	}
}

// Note is the text an entry carries, cleaned and in brackets, or "" when it
// carries none. It is what a person wrote with a handover.
func Note(e Entry) string {
	if t := Clean(e.Text); t != "" {
		return "(note: " + t + ")"
	}
	return ""
}
