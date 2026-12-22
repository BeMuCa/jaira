package tui

import (
	"errors"
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/milestone"
	"github.com/BeMuCa/jaira/core/notify"
	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/ticket"
)

// refFetchEvery answers how often the board looks at the remote, from the same
// setting the CLI's background fetch uses.
//
// It used to be a constant here, and that was a quiet trap: somebody who set
// 'fetch-every' in their settings would have found the board carrying on at
// its own pace, with nothing saying why. Two seconds is right for the local
// rescan; a network round trip on that cadence is not.
func refFetchEvery() time.Duration { return settings.Load().FetchInterval() }

// refFetchedMsg carries the result of a background fetch back into the update
// loop.
type refFetchedMsg struct {
	arrivals   []refsync.Arrival
	milestones refsync.MilestonesFetched
	// merged names the milestones whose queued edit the remote refused and
	// that were merged into the version that won.
	merged []string
	// held and tickets are what the flush did to tickets that did not simply
	// go out; held apart because those need a person and are said first.
	held    []string
	tickets []string
	// warn is a milestone written here whose ref write could not be queued:
	// the fetch worked, so it is not err, but the milestone will not reach
	// anybody until it is, and nothing else would say so.
	warn *milestone.RecordError
	err  error
}

// newSyncer wires the board's ticket writes to the refs they travel on, with
// the same settings and the same idea of "me" the CLI uses.
func newSyncer(s *ticket.Store, me string) *refsync.Syncer {
	y := refsync.New(s, settings.Load().RemoteFor(s.Root), me)
	y.IsMine = func(assignee string) bool {
		return assignee != "" && identity.IsMe(s.Root, assignee)
	}
	y.Name = func(who string) string { return boardPeople.Load().Canonical(who) }
	s.Source = y
	return y
}

// refMarks is the local, network-free half: which tickets hold a write that has
// not reached the remote.
//
// It reads the outbox, which is files already on disk, because this runs inside
// reload on the two-second timer and nothing on that path may wait for a
// remote. Tickets that live only on a ref need no counting here: the store
// hands them to List like any other ticket, so they are cards.
func (m *Model) refMarks() {
	m.unsent = map[string]bool{}
	if m.refSync == nil || m.refSync.Usable() != nil {
		return
	}
	if entries, err := m.refSync.Box.List(); err == nil {
		for _, e := range entries {
			m.unsent[e.ID] = true
		}
	}
}

// fetchRefs asks the remote what the ticket refs now say, off the update loop.
//
// It is a command rather than a call inside Update for the reason every network
// touch in a TUI has to be: View and Update must never block. Bubble Tea runs
// the returned function on its own goroutine and delivers the result as a
// message, which is the documented way to do exactly this.
func fetchRefs(y *refsync.Syncer) tea.Cmd {
	if y == nil {
		return nil
	}
	return func() tea.Msg {
		// Send before reading. The board queues every write it makes and had
		// no other moment to send them: Flush ran only after a CLI command, so
		// somebody working a whole day in the board left the team looking at
		// yesterday's tickets — and their own accepted work came back as a
		// card, because the ref still said what it said this morning.
		reports, flushErr := y.Flush()
		var merged []string
		held, tickets := ticketNews(reports)
		for _, r := range reports {
			if r.Kind == outbox.KindTicket {
				continue
			}
			if r.Merged {
				name := milestoneName(r)
				if len(r.Conflicts) > 0 {
					var fields []string
					for _, c := range r.Conflicts {
						fields = append(fields, c.Field)
					}
					name += " (both changed " + strings.Join(fields, ", ") + ": theirs kept, yours is a comment in the file)"
				}
				merged = append(merged, name)
			}
		}
		if flushErr != nil {
			return refFetchedMsg{merged: merged, held: held, tickets: tickets, err: flushErr}
		}
		arrivals, err := y.Incoming()
		if err != nil || y.Store == nil {
			return refFetchedMsg{arrivals: arrivals, merged: merged, held: held, tickets: tickets, err: err}
		}
		// Milestones ride the same fetch, exactly as 'jaira fetch' takes them:
		// a board that needed a command beside it to show a teammate's
		// milestones would not be showing the team's plan.
		ms, err := y.FetchMilestones(y.Store)
		var re *milestone.RecordError
		if errors.As(err, &re) {
			err = nil // written here, only the queueing failed: a warning, as in the CLI
		}
		return refFetchedMsg{arrivals: arrivals, milestones: ms, merged: merged, held: held, tickets: tickets, warn: re, err: err}
	}
}

// milestoneName is the name a report's milestone goes by.
func milestoneName(r refsync.Report) string {
	if r.File == "" {
		return r.ID
	}
	name, _, _ := milestone.FileIdentity(strings.TrimSuffix(r.File, ".md"))
	return name
}

// ticketNews words what a flush did that did not simply go out, the held
// tickets apart. A merged milestone is worded by milestoneNews; an unsent
// write (no remote reached) is the card's marker, not news.
func ticketNews(reports []refsync.Report) (held, other []string) {
	for _, r := range reports {
		line := r.TicketLine()
		if line == "" {
			name := r.ID
			switch r.Kind {
			case outbox.KindTicket:
				name = ticket.Handle(r.ID)
			case outbox.KindMilestone:
				name = "milestone " + milestoneName(r)
			case outbox.KindEpic:
				name = "epic " + r.ID
			}
			switch {
			case r.Outcome == outbox.Failed:
				line = fmt.Sprintf("%s could not be sent: %v", name, r.Err)
			case r.Outcome == outbox.Rejected && !r.Merged:
				line = name + " was not sent: someone else wrote it first"
			}
		}
		switch {
		case line == "":
		case r.Outcome == outbox.Held:
			held = append(held, line)
		default:
			other = append(other, line)
		}
	}
	return held, other
}

// milestoneNews says what a fetch did to milestone files. Names, not counts: a
// round of work you are in has changed, and that is a name.
func milestoneNews(f refsync.MilestonesFetched, merged []string) []string {
	var parts []string
	if len(merged) > 0 {
		parts = append(parts, "your edit of "+strings.Join(merged, ", ")+" was refused, a teammate wrote first; merged into theirs, sent next")
	}
	if len(f.Wrote) > 0 {
		parts = append(parts, "milestones updated: "+strings.Join(f.Wrote, ", "))
	}
	if len(f.Filed) > 0 {
		parts = append(parts, "milestones filed elsewhere: "+strings.Join(f.Filed, ", "))
	}
	if len(f.Moved) > 0 {
		parts = append(parts, fmt.Sprintf("moved %d milestone file(s) to ID names", len(f.Moved)))
	}
	if len(f.Published) > 0 {
		parts = append(parts, "milestones queued for the remote for the first time: "+strings.Join(f.Published, ", "))
	}
	if len(f.Conflicts) > 0 {
		parts = append(parts, fmt.Sprintf("%d milestone edit(s) of an older build clashed with yours, yours kept", len(f.Conflicts)))
	}
	return parts
}

// refTick re-arms the background fetch.
func refTick() tea.Cmd {
	return tea.Tick(refFetchEvery(), func(time.Time) tea.Msg { return refTickMsg{} })
}

type refTickMsg struct{}

// arrivalNews says what arrived, and raises a desktop notification for a
// ticket that has just become mine.
//
// Only mine, and only changed: a ticket that has been assigned to me since last
// week is not news, and a board that pops up on every fetch teaches the user to
// ignore it.
func arrivalNews(arrivals []refsync.Arrival) []string {
	notifyOK := settings.Load().NotifyEnabled()
	var mine []refsync.Arrival
	for _, a := range arrivals {
		if a.Mine && a.Changed {
			mine = append(mine, a)
		}
	}
	if len(mine) == 0 {
		return nil
	}
	for _, a := range mine {
		if !notifyOK {
			break
		}
		title := a.Title
		if title == "" {
			title = ticket.Handle(a.ID)
		}
		notify.Send("jaira: a ticket is yours", fmt.Sprintf("%s — %s", ticket.Handle(a.ID), title))
	}
	// Shown as a line on the board, never as a screen of its own. An arrival is
	// news the person did not ask for, arriving while they are in the middle of
	// something: taking the screen for it would interrupt them and could
	// swallow the keystroke they were already typing.
	if len(mine) == 1 {
		return []string{fmt.Sprintf("%s is yours: %s", ticket.Handle(mine[0].ID), mine[0].Title)}
	}
	return []string{fmt.Sprintf("%d tickets were assigned to you", len(mine))}
}
