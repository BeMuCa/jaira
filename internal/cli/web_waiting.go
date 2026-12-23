package cli

import (
	"errors"
	"fmt"
	"os/exec"
	"sort"
	"strings"

	"github.com/BeMuCa/jaira/core/gitrepo"
	coreidentity "github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// Waiting is every ticket in a person's lane, on any board, that is assigned
// to whoever runs 'jaira web'.
func (w *webSource) Waiting() (web.Waiting, error) {
	out, found, err := w.waiting()
	if err != nil {
		return web.Waiting{}, err
	}
	// Outside mu: git is asked several times per ticket, and a drop on the
	// other page must not wait for that.
	trees := worktrees(w.s.WorkTree())
	for i, t := range found {
		if hunt, known := huntFor(t, trees, w.s.WorkTree()); known {
			out.Tickets[i].Ticket["bughunt"] = hunt
		}
	}
	return out, nil
}

// waiting is Waiting without the bug hunts, and the tickets in the same order.
func (w *webSource) waiting() (web.Waiting, []*ticket.Ticket, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	// Read on every call, as cards() does: a rename arrives with any fetch.
	who := coreidentity.People(w.s.Root)
	out := web.Waiting{Me: who.Canonical(coreidentity.Current(w.s.Root)), Lanes: map[string][]map[string]any{}}
	all, err := w.s.List()
	if err != nil {
		var pe *ticket.PartialError
		if !errors.As(err, &pe) {
			return web.Waiting{}, nil, err
		}
		out.Problems = append(out.Problems, pe.Error())
	}
	boards := map[string]*lane.Set{}
	var found []*ticket.Ticket
	for _, t := range all {
		assignee := who.Canonical(t.Assignee)
		if assignee == "" || !strings.EqualFold(assignee, out.Me) {
			continue
		}
		// Not BoardOf: a board line no board can have would read as today's.
		name, err := lane.NormalizeBoard(t.Board)
		if err != nil {
			out.Problems = append(out.Problems, fmt.Sprintf("%s: %v", ticket.Handle(t.ID), err))
			continue
		}
		set, seen := boards[name]
		if !seen {
			if set, err = lane.LoadBoard(w.s.Root, name); err != nil {
				out.Problems = append(out.Problems, fmt.Sprintf("%s: %v", ticket.Handle(t.ID), err))
			}
			boards[name] = set
		}
		if set == nil {
			continue
		}
		if l, ok := set.Get(t.Status); ok && personsLane(l) {
			found = append(found, t)
		}
	}
	// By the last change: jaira does not record when a ticket entered its lane.
	sort.SliceStable(found, func(i, j int) bool { return found[i].UpdatedAt.Before(found[j].UpdatedAt) })
	for _, t := range found {
		name := lane.BoardOf(t)
		if out.Lanes[name] == nil {
			out.Lanes[name] = lanesJSON(boards[name])
			for _, l := range out.Lanes[name] {
				// The prompt is most of the answer, the source a path on this
				// machine; the page shows neither.
				delete(l, "prompt")
				delete(l, "source")
			}
		}
		j := ticketJSON(t, boards[name])
		j["assignee"] = out.Me
		j["body"] = decisionNotes(t.Body)
		for _, long := range []string{"context", "plan_items", "commits"} {
			delete(j, long)
		}
		out.Tickets = append(out.Tickets, web.WaitingTicket{Board: name, Ticket: j})
	}
	return out, found, nil
}

// personsLane is a lane work leaves only through a person, as the agent block
// in CLAUDE.md marks it.
func personsLane(l *lane.Lane) bool { return l.RequiresHumanExit || l.RequiresQuestion }

// decisionNotes is a body holding only the notes the cockpit's rules read: a
// long ticket's other notes would be most of what a phone loads.
func decisionNotes(body string) string {
	var b strings.Builder
	b.WriteString(ticket.NoteHeading + "\n")
	for _, n := range ticket.Notes(body) {
		for _, lead := range []string{"explain:", "decision:", "Given back from ", "Accepted from "} {
			if strings.HasPrefix(n.Text, lead) {
				b.WriteString(n.Raw + "\n")
				break
			}
		}
	}
	return b.String()
}

type worktree struct{ path, branch string }

// worktrees lists the checkouts of the repository dir is in, none when git
// cannot say.
func worktrees(dir string) []worktree {
	raw, err := exec.Command("git", "-C", dir, "worktree", "list", "--porcelain").Output()
	if err != nil {
		return nil
	}
	var out []worktree
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSuffix(line, "\r")
		if path, ok := strings.CutPrefix(line, "worktree "); ok {
			out = append(out, worktree{path: path})
		} else if ref, ok := strings.CutPrefix(line, "branch "); ok && len(out) > 0 {
			out[len(out)-1].branch = strings.TrimPrefix(ref, "refs/heads/")
		}
	}
	return out
}

// ticketsTree is the worktree a ticket's code is in, fallback where it has
// none: the choice worktreeFor makes in the cockpit's board.ts. A review
// checkout's branch, review/feat/<id>, ends in the id too, so the branch with
// the fewest parts wins; a detached tree ranks between the two.
func ticketsTree(trees []worktree, handle, fallback string) string {
	slug := strings.ToLower(handle)
	best, bestParts := fallback, 0.0
	for _, w := range trees {
		onBranch := strings.HasSuffix(w.branch, "/"+slug) //wintrap:ok a git refname
		if !onBranch && !strings.HasSuffix(w.path, "-"+slug) {
			continue
		}
		parts := 2.5
		if w.branch != "" {
			parts = float64(strings.Count(w.branch, "/") + 1)
		}
		if bestParts == 0 || parts < bestParts {
			best, bestParts = w.path, parts
		}
	}
	return best
}

// huntFor is the newest bug hunt judged against the checkout the ticket's code
// is in, nil when none finished. known is false where that checkout does not
// hold the hunt's commit: jaira says fail there, which says nothing about the
// code, and the cockpit shows it as unknown.
func huntFor(t *ticket.Ticket, trees []worktree, fallback string) (hunt *gitrepo.Hunt, known bool) {
	dir := ticketsTree(trees, ticket.Handle(t.ID), fallback)
	hunt = (&gitrepo.Repo{Dir: dir}).LastHunt(t)
	if hunt != nil && hunt.State == gitrepo.HuntFail && hunt.At != "" &&
		exec.Command("git", "-C", dir, "merge-base", "--is-ancestor", hunt.At, "HEAD").Run() != nil {
		return nil, false
	}
	return hunt, true
}
