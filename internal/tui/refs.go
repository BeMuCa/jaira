package tui

import (
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/milestone"
	"github.com/BeMuCa/jaira/core/notify"
	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/pr"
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
//
// refTick looks more often than that whether the time has come, so that an interval made
// shorter on the settings page counts at once and not after the old one is over.
func refFetchEvery() time.Duration { return interval(settings.EveryFetch) }

// fetchDue fetches when the interval since the last fetch of this board is over.
func fetchDue(y *refsync.Syncer) tea.Cmd {
	if y == nil || y.Store == nil || !isFetchDue(y.Store.Root) {
		return nil
	}
	return fetchRefs(y)
}

// fetchTried marks when the board started a fetch, whatever became of it. The page shows
// the ones that had a remote to ask.
const fetchTried = "fetch-tried"

func isFetchDue(root string) bool {
	return time.Since(ranAt(root, fetchTried)) >= refFetchEvery()
}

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
	// keyed says this fetch put this computer's message key on the people list.
	keyed bool
	err   error
}

// newSyncer wires the board's ticket writes to the refs they travel on, with
// the same settings and the same idea of "me" the CLI uses.
func newSyncer(s *ticket.Store, me string) *refsync.Syncer {
	y := refsync.New(s, settings.Load().RemoteFor(s.Root), me)
	y.PR = &refsync.PRPoll{Run: pr.Exec, Look: exec.LookPath, Every: func() time.Duration { return interval(settings.EveryPullRequests) }}
	y.IsMine = func(assignee string) bool {
		return assignee != "" && identity.IsMe(s.Root, assignee)
	}
	y.Me = identity.Aliases(s.Root)
	y.WhoIsMe = func() func(string) bool { return identity.Matcher(s.Root) }
	y.Name = func(who string) string { return boardPeople.Load().Canonical(who) }
	s.Source = y
	return y
}

// refMarks is the local, network-free half: which tickets hold a write that has
// not reached the remote.
//
// It reads the outbox, which is files already on disk, and the refs as the board
// last read them, because this runs on the two-second timer and nothing on that
// path may wait for a remote or start git. Tickets that live only on a ref need
// no counting here: the store hands them to List like any other ticket, so they
// are cards.
func (m *Model) refMarks() {
	m.unsent = map[string]bool{}
	m.refused = ""
	if m.refSync == nil || m.refSync.Usable() != nil {
		return
	}
	if entries, err := m.refSync.Box.List(); err == nil {
		for _, e := range entries {
			m.unsent[e.ID] = true
			if e.Kind == outbox.KindRoad {
				// Until it is sent no ref says so, and no event will.
				m.refsAt = time.Time{}
			}
		}
	}
	if m.notFetched {
		m.notFetched = m.refSync.NeverFetched() // a fetch beside the board may have worked
	}
	for _, id := range m.refs.Unsent() { // written in another working tree
		m.unsent[id] = true
	}
	m.refused = refusedLine(m.refSync.LostRaces())
}

// notFetchedLine stands on the board until this clone has fetched its tickets
// once: from then on nothing of the board is missing here.
func (m *Model) notFetchedLine() string {
	if !m.notFetched {
		return ""
	}
	return "tickets may be missing: not fetched from " + m.refSync.Repo.RemoteName() + " yet, 'jaira fetch' gets them"
}

// refusedLine says which writes the remote refused because somebody else had
// written first, and what to do. The board shows it for as long as they are on
// file and never takes them off: a board nobody looks at has told nobody. A
// 'jaira fetch' tells the rest and ends it.
func refusedLine(lost []refsync.LostRace) string {
	var who, kept, filed []string
	for _, l := range lost {
		if !l.Unsent() {
			continue
		}
		name := ticket.Handle(l.ID)
		if l.Kind == outbox.KindMilestone {
			name, _, _ = milestone.FileIdentity(strings.TrimSuffix(l.File, ".md"))
		}
		if l.Taken {
			if l.Winner != nil && l.Winner.UpdatedBy != "" {
				name += " (" + l.Winner.UpdatedBy + ")"
			}
		} else if l.Winner != nil && l.Winner.UpdatedBy != "" {
			name += " (" + l.Winner.UpdatedBy + " wrote it first)"
		} else if l.Winner == nil && l.Kind == outbox.KindTicket {
			name += " (taken off its ref)"
		}
		list := &who
		if l.Op == outbox.OpDelete {
			list = &kept // no file here a fetch could bring up
		} else if l.Taken {
			list = &filed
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
	if len(filed) > 0 {
		parts = append(parts, "filed without somebody else's change, 'jaira fetch' says more: "+strings.Join(filed, ", "))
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
	if y.Store != nil {
		noteRun(y.Store.Root, fetchTried)
	}
	return func() tea.Msg {
		if y.Store != nil && y.Usable() == nil {
			noteRun(y.Store.Root, settings.EveryFetch)
		}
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
		// After the fetch, so the keys others published are seen first.
		keyed, _ := y.PublishKey() // the Chat tab offers another try, which says why
		// Milestones ride the same fetch, exactly as 'jaira fetch' takes them:
		// a board that needed a command beside it to show a teammate's
		// milestones would not be showing the team's plan.
		ms, err := y.FetchMilestones(y.Store)
		var re *milestone.RecordError
		if errors.As(err, &re) {
			err = nil // written here, only the queueing failed: a warning, as in the CLI
		}
		return refFetchedMsg{arrivals: arrivals, milestones: ms, merged: merged, warn: re, keyed: keyed, err: err}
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
	return tea.Tick(maxTick, func(time.Time) tea.Msg { return refTickMsg{} })
}

type refTickMsg struct{}

// announceArrivals raises a desktop notification for each ticket this fetch put
// in the inbox as assigned to this user. The banner on the board shows it from
// then on until it is acked.
//
// Only what this fetch recorded is news: a ticket that was already waiting, or a
// note on a ticket that is already mine, raises nothing.
func (m *Model) announceArrivals(arrivals []refsync.Arrival) {
	if !settings.Load().NotifyEnabled() {
		return
	}
	for _, a := range arrivals {
		if !a.Recorded {
			continue
		}
		title := a.Title
		if title == "" {
			title = ticket.Handle(a.ID)
		}
		notify.Send("jaira: a ticket is yours", fmt.Sprintf("%s — %s", ticket.Handle(a.ID), title))
	}
}
