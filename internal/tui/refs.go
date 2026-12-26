package tui

import (
	"errors"
	"fmt"
	"slices"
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
	y.WhoIsMe = func() func(string) bool { return identity.Matcher(s.Root) }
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
	m.refused = ""
	if m.refSync == nil || m.refSync.Usable() != nil {
		return
	}
	if entries, err := m.refSync.Box.List(); err == nil {
		for _, e := range entries {
			m.unsent[e.ID] = true
		}
	}
	m.refused = refusedLine(m.refSync.LostRaces())
}

// refusedLine says which writes the remote refused because somebody else had
// written first, and what to do. The board shows it for as long as they are on
// file and never takes them off: a board nobody looks at has told nobody. A
// 'jaira fetch' tells the rest and ends it.
func refusedLine(lost []refsync.LostRace) string {
	var who, kept []string
	for _, l := range lost {
		if !l.Unsent() {
			continue
		}
		name := ticket.Handle(l.ID)
		if l.Kind == outbox.KindMilestone {
			name, _, _ = milestone.FileIdentity(strings.TrimSuffix(l.File, ".md"))
		}
		if l.Winner != nil && l.Winner.UpdatedBy != "" {
			name += " (" + l.Winner.UpdatedBy + " wrote it first)"
		} else if l.Winner == nil && l.Kind == outbox.KindTicket {
			name += " (taken off its ref)"
		}
		list := &who
		if l.Op == outbox.OpDelete {
			list = &kept // no file here a fetch could bring up
		}
		if !slices.Contains(*list, name) {
			*list = append(*list, name)
		}
	}
	var parts []string
	if len(who) > 0 {
		parts = append(parts, "not sent, run 'jaira fetch' and repeat: "+strings.Join(who, ", "))
	}
	if len(kept) > 0 {
		parts = append(parts, "not deleted, 'jaira show' prints their version: "+strings.Join(kept, ", "))
	}
	return strings.Join(parts, " · ")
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
		// After a background fetch of another process rather than beside it.
		// This one still runs, late if need be: it is what tells the board.
		release, _ := y.HoldFetch(time.Minute)
		defer release()
		// Send before reading. The board queues every write it makes and had
		// no other moment to send them: Flush ran only after a CLI command, so
		// somebody working a whole day in the board left the team looking at
		// yesterday's tickets — and their own accepted work came back as a
		// card, because the ref still said what it said this morning.
		reports, err := y.Flush()
		if err != nil {
			return refFetchedMsg{err: err}
		}
		var merged []string
		for _, r := range reports {
			if r.Merged {
				name, _, _ := milestone.FileIdentity(strings.TrimSuffix(r.File, ".md"))
				if r.File == "" {
					name = r.ID
				}
				merged = append(merged, name)
			}
		}
		arrivals, err := y.Incoming()
		if err != nil || y.Store == nil {
			return refFetchedMsg{arrivals: arrivals, merged: merged, err: err}
		}
		// Milestones ride the same fetch, exactly as 'jaira fetch' takes them:
		// a board that needed a command beside it to show a teammate's
		// milestones would not be showing the team's plan.
		ms, err := y.FetchMilestones(y.Store)
		var re *milestone.RecordError
		if errors.As(err, &re) {
			err = nil // written here, only the queueing failed: a warning, as in the CLI
		}
		return refFetchedMsg{arrivals: arrivals, milestones: ms, merged: merged, warn: re, err: err}
	}
}

// announceMilestones says what a fetch did to milestone files, as one line on
// the board like arrivals. Names, not counts: a round of work you are in has
// changed, and that is a name.
func (m *Model) announceMilestones(f refsync.MilestonesFetched, merged []string) {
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
	if len(parts) > 0 {
		m.flash(strings.Join(parts, "; "))
	}
}

// refTick re-arms the background fetch.
func refTick() tea.Cmd {
	return tea.Tick(refFetchEvery(), func(time.Time) tea.Msg { return refTickMsg{} })
}

type refTickMsg struct{}

// announceArrivals says what arrived, and raises a desktop notification for a
// ticket that has just become mine.
//
// Only mine, and only changed: a ticket that has been assigned to me since last
// week is not news, and a board that pops up on every fetch teaches the user to
// ignore it.
func (m *Model) announceArrivals(arrivals []refsync.Arrival) {
	notifyOK := settings.Load().NotifyEnabled()
	var mine []refsync.Arrival
	for _, a := range arrivals {
		if a.Mine && a.Changed {
			mine = append(mine, a)
		}
	}
	if len(mine) == 0 {
		return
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
		m.flash(fmt.Sprintf("%s is yours: %s", ticket.Handle(mine[0].ID), mine[0].Title))
		return
	}
	m.flash(fmt.Sprintf("%d tickets were assigned to you", len(mine)))
}
