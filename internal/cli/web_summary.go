package cli

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/BeMuCa/jaira/core/journal"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/question"
	"github.com/BeMuCa/jaira/core/session"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// summaryEvents is how many journal lines the page gets at most: it shows
// seven and counts the rest.
const summaryEvents = 200

// Summary is read from the journal, the board and the questions the cockpit
// keeps in files. Each is read on its own: what cannot be is named, and the
// rest is still shown.
func (w *webSource) Summary() (web.Summary, error) {
	out := web.Summary{At: time.Now().UTC(), Working: []web.SummaryTicket{}, Events: []web.SummaryEvent{}, Questions: []web.SummaryQuestion{}, Problems: []string{}}
	missing := func(what string, err error) { out.Problems = append(out.Problems, fmt.Sprintf("%s: %v", what, err)) }

	kinds, remarks := w.laneKinds()
	for _, why := range remarks {
		missing("the lanes of a board have a problem", errors.New(why))
	}
	if j, err := journal.In(w.s, w.refs.RepoState()); err != nil {
		missing("the journal could not be read", err)
	} else {
		if out.Written, err = j.Summary(); err != nil {
			missing("the last summary could not be read", err)
		}
		if all, err := j.All(); err != nil {
			missing("the journal could not be read", err)
		} else {
			lines := len(all)
			out.Lines = &lines
			out.Now, out.Next = newest(all, journal.Now), newest(all, journal.Next)
			out.Events, out.IsCut = eventsOf(all, kinds)
		}
		if p := j.Forge().Problem; p != "" {
			missing("merged pull requests and releases could not be read", errors.New(p))
		}
	}
	var err error
	if out.Working, err = w.working(kinds); err != nil {
		missing("not every ticket could be read", err)
	}
	asked, err := w.asked()
	if err != nil {
		missing("not every question could be read", err)
	}
	for _, q := range asked {
		if !q.IsAnswered {
			out.Questions = append(out.Questions, summaryQuestion(q))
		}
	}
	return out, nil
}

func summaryQuestion(q question.Question) web.SummaryQuestion {
	return web.SummaryQuestion{Ticket: q.Ticket, Question: journal.OneLine(q.Head()), Asked: q.Asked, ChatQuestion: closableQuestion(q)}
}

// laneKinds is the kind of each lane by its id, over all boards. A journal line
// does not say which board its ticket is on; today's goes first. remarks is
// what a board has to say about its lanes: one that is missing from kinds, or
// only a remark about the setup.
func (w *webSource) laneKinds() (kinds map[string]string, remarks []string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	kinds = map[string]string{}
	add := func(set *lane.Set, err error) {
		if err != nil {
			remarks = append(remarks, err.Error())
			return
		}
		remarks = append(remarks, set.Warnings...)
		for _, l := range set.Lanes {
			if kinds[l.ID] == "" {
				kinds[l.ID] = laneKind(l)
			}
		}
	}
	add(lane.Load(w.s.Root))
	for _, name := range lane.Boards(w.s.Root) {
		add(lane.LoadBoard(w.s.Root, name))
	}
	return kinds, remarks
}

// working is every ticket in an agent's lane that a session holds. One in a
// lane nobody can read counts: it is held all the same.
func (w *webSource) working(kinds map[string]string) ([]web.SummaryTicket, error) {
	w.mu.Lock()
	all, err := w.s.List()
	w.mu.Unlock()
	out := []web.SummaryTicket{}
	for _, t := range oncePerTicket(all) {
		_, isHeld := ClaimActive(t, "")
		if kind := kinds[t.Status]; (kind == web.LaneWork || kind == "") && (isHeld || session.ClaimProcessAlive(t.ID, t.ClaimedBy)) {
			out = append(out, web.SummaryTicket{Handle: ticket.Handle(t.ID), Title: t.Title, Lane: t.Status})
		}
	}
	return out, err
}

// newest is the line of kind that is about the latest moment.
func newest(all []journal.Entry, kind journal.Kind) *journal.Entry {
	var found *journal.Entry
	for i, e := range all {
		if e.Kind == kind && (found == nil || !e.At.Before(found.At)) {
			found = &all[i]
		}
	}
	return found
}

// eventsOf is what a person who was away wants to know, the newest first:
// results, decisions, what is stuck, merges, releases, and of a ticket's lane
// changes the last, where it took the ticket out of the agents' hands. That it
// is finished is left out where another line says so already.
func eventsOf(all []journal.Entry, kinds map[string]string) (events []web.SummaryEvent, isCut bool) {
	last := map[string]int{}
	isTold := map[string]bool{} // done or merged
	for i, e := range all {
		for _, id := range e.Tickets {
			switch e.Kind {
			case journal.Lane:
				if at, ok := last[id]; !ok || !e.At.Before(all[at].At) {
					last[id] = i
				}
			case journal.Done, journal.Merged:
				isTold[id] = true
			}
		}
	}
	events = []web.SummaryEvent{}
	for i, e := range all {
		v := web.SummaryEvent{Entry: e, Line: i + 1}
		switch e.Kind {
		case journal.Now, journal.Next:
			continue
		case journal.Lane:
			if len(e.Tickets) == 0 || last[e.Tickets[0]] != i {
				continue
			}
			v.LaneKind = kinds[e.To]
			isOver := v.LaneKind == web.LaneTerminal || e.To == journal.OffBoard
			if isOver && isTold[e.Tickets[0]] || !isOver && v.LaneKind != web.LaneHuman && v.LaneKind != web.LaneParking {
				continue
			}
		}
		events = append(events, v)
	}
	// By the place in the journal, not by the time: a line written late under an
	// old time is news too.
	if len(events) > summaryEvents {
		events, isCut = events[len(events)-summaryEvents:], true
	}
	slices.SortStableFunc(events, func(a, b web.SummaryEvent) int { return b.At.Compare(a.At) })
	return events, isCut
}

// filed is what the cockpit filed for the board's project, those answered just now
// or closed among them.
func (w *webSource) filed() ([]question.Question, error) {
	return question.NewReader(settings.Home(), w.s.Root).Open()
}

// asked is filed without the questions a move of their ticket settled.
func (w *webSource) asked() ([]question.Question, error) {
	asked, err := w.filed()
	if !slices.ContainsFunc(asked, func(q question.Question) bool { return q.Lane != "" }) {
		return asked, err
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	all, listed := w.s.List()
	return question.Current(w.s, all, asked), errors.Join(err, listed)
}
