package cli

import (
	"errors"
	"fmt"
	"os/exec"
	"path"
	"path/filepath"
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
	trees := worktrees(w.s.Root)
	for i, t := range found {
		dir := w.s.WorkTree()
		own := ticketsTree(trees, ticket.Handle(t.ID))
		if own != "" {
			dir = own
		}
		out.Tickets[i].Commit = workCommit(w.s.Root, own, ticket.Handle(t.ID))
		leftOut := false
		if lanes, err := boardLanes(w.s, t.Board); err == nil {
			leftOut = lanes.HuntLeftOut(t)
		}
		if hunt, known := huntIn(dir, t, leftOut); known {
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
	out := web.Waiting{Me: who.Canonical(coreidentity.Current(w.s.Root)), Lanes: map[string][]map[string]any{}, Gone: map[string]bool{}}
	var pe *ticket.PartialError
	all, err := w.s.List()
	if err != nil {
		if !errors.As(err, &pe) {
			return web.Waiting{}, nil, err
		}
		out.Problems = append(out.Problems, pe.Error())
	}
	// A file here that cannot be read may be the newest state of its ticket,
	// whatever a second file, its ref or the logbook says; of any ticket where
	// its name does not say which.
	unread, unnamed := map[string]bool{}, false
	if pe != nil {
		for _, p := range pe.Problems {
			if file, _, ok := strings.Cut(p, ".md: "); ok {
				id := ticket.NormalizeIDPrefix(ticket.IDFromFilename(file))
				unread[id] = true
				unnamed = unnamed || !ticket.ValidID(id)
			}
		}
	}
	gone := func(id string) {
		if !unnamed && !unread[id] {
			out.Gone[id] = true
		}
	}
	// One of these with a file on the board as well is judged by that below.
	onBoard := map[string]bool{}
	for _, t := range all {
		onBoard[t.ID] = true
	}
	for _, t := range w.s.RejectedOffBoard() {
		if !onBoard[t.ID] {
			gone(t.ID)
		}
	}
	for id := range w.s.FiledAwayIDs() {
		if !onBoard[id] {
			gone(id)
		}
	}
	// Every ticket of mine this cannot place is named, each one: a list that
	// is short without saying so is what the person would act on.
	missing := func(t *ticket.Ticket, why any) {
		out.Problems = append(out.Problems, fmt.Sprintf("%s: %v", ticket.Handle(t.ID), why))
	}
	type board struct {
		lanes *lane.Set
		err   error
	}
	boards := map[string]board{}
	var found []*ticket.Ticket
	// The board's rule for "mine", every name of the person: a name chosen
	// without a remote is not yet tied to the git name in any list.
	isMe := coreidentity.Matcher(w.s.Root)
	for _, t := range oncePerTicket(all) {
		if !isMe(t.Assignee) {
			gone(t.ID)
			continue
		}
		// Not BoardOf: a board line no board can have would read as today's.
		name, err := lane.NormalizeBoard(t.Board)
		if err != nil {
			missing(t, err)
			continue
		}
		b, seen := boards[name]
		if !seen {
			b.lanes, b.err = lane.LoadBoard(w.s.Root, name)
			boards[name] = b
		}
		if b.err != nil {
			missing(t, b.err)
			continue
		}
		l, ok := b.lanes.Get(t.Status)
		if !ok {
			missing(t, fmt.Sprintf("its lane %q is not on its board", t.Status))
			continue
		}
		if !personsLane(l) {
			gone(t.ID)
			continue
		}
		found = append(found, t)
	}
	// By the last change: jaira does not record when a ticket entered its lane.
	sort.SliceStable(found, func(i, j int) bool { return found[i].UpdatedAt.Before(found[j].UpdatedAt) })
	for _, t := range found {
		name := lane.BoardOf(t)
		if out.Lanes[name] == nil {
			out.Lanes[name] = lanesJSON(boards[name].lanes)
			for _, l := range out.Lanes[name] {
				// The prompt is most of the answer, the source a path on this
				// machine; the page shows neither.
				delete(l, "prompt")
				delete(l, "source")
			}
		}
		j := ticketJSONAs(t, boards[name].lanes, who.Canonical)
		j["assignee"] = out.Me
		j["body"] = decisionNotes(t.Body)
		for _, long := range []string{"context", "plan_items", "commits"} {
			delete(j, long)
		}
		out.Tickets = append(out.Tickets, web.WaitingTicket{Board: name, Stand: standOf(t, boards[name].lanes), Ticket: j})
	}
	return out, found, nil
}

// oncePerTicket is all with one entry per id, in the same order. A ticket in
// two files is listed twice, and List names both files; the one written last
// counts, whatever lane the older still says. By id alone: List may put the
// very same ticket, the state on its ref, in place of several files.
func oncePerTicket(all []*ticket.Ticket) []*ticket.Ticket {
	at := map[string]int{}
	var out []*ticket.Ticket
	for _, t := range all {
		i, twice := at[t.ID]
		switch {
		case !twice:
			at[t.ID] = len(out)
			out = append(out, t)
		case t.UpdatedAt.After(out[i].UpdatedAt):
			out[i] = t
		}
	}
	return out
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
		for _, lead := range []string{"explain:", "decision:", "Given back from ", "sent back to ", "Accepted from "} {
			if strings.HasPrefix(n.Text, lead) {
				b.WriteString(n.Raw + "\n")
				break
			}
		}
	}
	return b.String()
}

type worktree struct{ top, dir, branch string }

// worktrees lists the checkouts of the repository the board at root is in,
// each by the directory the board has there: a board may live in a
// subdirectory, and gitrepo tells its files from code by the directory it is
// asked in. None when git cannot say.
func worktrees(root string) []worktree {
	raw, err := exec.Command("git", "-C", root, "worktree", "list", "--porcelain").Output()
	if err != nil {
		return nil
	}
	_, probe, ok := gitrepo.Locate(filepath.Join(root, "x"))
	if !ok {
		return nil
	}
	sub := path.Dir(probe)
	var out []worktree
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSuffix(line, "\r")
		if top, ok := strings.CutPrefix(line, "worktree "); ok {
			out = append(out, worktree{top: top, dir: filepath.Join(filepath.FromSlash(top), filepath.FromSlash(sub))})
		} else if ref, ok := strings.CutPrefix(line, "branch "); ok && len(out) > 0 {
			out[len(out)-1].branch = strings.TrimPrefix(ref, "refs/heads/")
		}
	}
	return out
}

// isFor says a worktree is one of the ticket's: its branch or its directory
// ends in the handle.
func (w worktree) isFor(handle string) bool {
	slug := strings.ToLower(handle)
	return strings.HasSuffix(w.branch, "/"+slug) || strings.HasSuffix(w.top, "-"+slug) //wintrap:ok a git refname
}

// ticketsTree is the board's directory in the worktree a ticket's code is in,
// "" where it has none: the choice worktreeFor makes in the cockpit's
// board.ts. A review checkout's branch, review/feat/<id>, ends in the id too,
// so the branch with the fewest parts wins; a detached tree ranks between the
// two.
func ticketsTree(trees []worktree, handle string) string {
	best, bestParts := "", 0.0
	for _, w := range trees {
		if !w.isFor(handle) {
			continue
		}
		parts := 2.5
		if w.branch != "" {
			parts = float64(strings.Count(w.branch, "/") + 1)
		}
		if bestParts == 0 || parts < bestParts {
			best, bestParts = w.dir, parts
		}
	}
	return best
}

// huntIn is the newest bug hunt judged against the checkout dir is in, nil
// when none finished. known is false where that checkout does not hold the
// hunt's commit: jaira says fail there, which says nothing about the code, and
// the cockpit shows it as unknown.
func huntIn(dir string, t *ticket.Ticket, leftOut bool) (hunt *gitrepo.Hunt, known bool) {
	hunt = (&gitrepo.Repo{Dir: dir}).LastHunt(t, leftOut)
	if hunt != nil && hunt.State == gitrepo.HuntFail && hunt.At != "" &&
		exec.Command("git", "-C", dir, "merge-base", "--is-ancestor", hunt.At, "HEAD").Run() != nil {
		return nil, false
	}
	return hunt, true
}
