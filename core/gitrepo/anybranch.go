package gitrepo

import (
	"slices"
	"strings"

	"github.com/BeMuCa/jaira/core/ticket"
)

// TicketCommits is what CommitsOnAnyBranch found: the commits that carry a
// ticket, oldest first, and where they are.
type TicketCommits struct {
	SHAs     []string
	Here     bool     // HEAD reaches at least one of them
	Branches []string // branches that hold the ones HEAD does not reach
}

// CommitsOnAnyBranch finds the commits that carry a ticket on HEAD and on every
// local and remote branch, for showing them to a person. CommitsForTicket stays
// the source for what is written onto a ticket: it reads HEAD alone, so a
// ticket is never stamped with work that has not arrived there.
//
// A commit whose subject names only other tickets in its scope is theirs and is
// left out, whether it mentions this one in its text or carried its file along.
// Of a commit that exists twice, rebased or cherry-picked, one copy is
// returned: the one on HEAD, else the newest on a branch. Merges on other
// branches are left out: the commits they bring in are found themselves. On
// other branches the handle alone is searched for, not the full id: jaira's
// snapshot branch (core/snapshot) lists tickets by full id in its messages, and
// its commits are copies of the board, not anybody's work. A commit recorded on
// the ticket stays in the list even when git cannot show it, as MergeCommits
// keeps it.
func (r *Repo) CommitsOnAnyBranch(t *ticket.Ticket) (TicketCommits, error) {
	var found TicketCommits
	here, err := r.CommitsForTicket(t.Path, t.ID)
	if err != nil {
		return found, err
	}
	branchOf := map[string]string{}
	// The rebased commits of a branch often share one second. git keeps the
	// order they are given in then, so they go in as the log lists them.
	ask := slices.Clone(here)
	if ticket.ValidID(t.ID) {
		// --ignore-missing is for a HEAD without a commit. origin/HEAD is a
		// second name for a branch that is listed anyway.
		out, err := r.run("log", "--ignore-missing", "--branches", "--exclude=*/HEAD", "--remotes", "--not", "HEAD",
			"--no-merges", "--source", "--format=%H%x00%S", "--extended-regexp", "--regexp-ignore-case", "--grep="+asReference(ticket.Handle(t.ID)))
		if err != nil {
			return found, err
		}
		for _, line := range strings.Split(out, "\n") {
			if sha, ref, ok := strings.Cut(strings.TrimSpace(line), "\x00"); ok {
				ask = append(ask, sha)
				branchOf[sha] = strings.TrimPrefix(strings.TrimPrefix(ref, "refs/heads/"), "refs/remotes/")
			}
		}
	}

	var recorded []string
	for _, c := range t.Commits {
		if c = strings.TrimSpace(c); c == "" {
			continue
		}
		recorded = append(recorded, c)
		if IsSHA(c) {
			ask = append(ask, c)
		}
	}
	if len(ask) == 0 {
		found.SHAs = recorded
		return found, nil
	}
	out, err := r.run(append([]string{"log", "--ignore-missing", "--no-walk=sorted", "--format=%H%x00%an%x00%ae%x00%at%x00%s"}, ask...)...)
	if err != nil {
		return found, err
	}

	// rank says which copy of a commit is kept: on HEAD, on a branch, or only
	// recorded on the ticket.
	rank := func(sha string) int {
		if slices.Contains(here, sha) {
			return 2
		}
		if branchOf[sha] != "" {
			return 1
		}
		return 0
	}
	isRecorded := func(sha string) bool {
		return slices.ContainsFunc(recorded, func(c string) bool { return strings.HasPrefix(sha, strings.ToLower(c)) })
	}
	handle := ticket.Handle(t.ID)
	var shas, known []string // newest first; known also holds what was left out
	at := map[string]int{}   // a commit's identity -> its index in shas
	for _, line := range strings.Split(out, "\n") {
		// Author, author time and subject survive a rebase, also one whose
		// conflicts changed the patch.
		sha, identity, ok := strings.Cut(strings.TrimSpace(line), "\x00")
		if !ok {
			continue
		}
		known = append(known, sha)
		subject := identity[strings.LastIndex(identity, "\x00")+1:]
		if owners := HandlesInSubjects(subject); len(owners) > 0 && !slices.Contains(owners, handle) && !isRecorded(sha) {
			continue
		}
		i, copied := at[identity]
		switch {
		case !copied || rank(sha) == 2 && rank(shas[i]) == 2:
			// Two on HEAD are two commits of one history.
			at[identity] = len(shas)
			shas = append(shas, sha)
		case rank(sha) > rank(shas[i]):
			shas[i] = sha
		}
	}

	var away []string // the ones only a branch holds, newest first
	for _, sha := range shas {
		switch rank(sha) {
		case 2:
			found.Here = true
		case 1:
			away = append(away, sha)
		}
	}
	// git names one branch per commit, and two commits of one branch may get
	// two names where another branch was cut between them. Take the branch of
	// the newest commit, and a further one only for what that does not hold.
	for len(away) > 0 {
		branch := branchOf[away[0]]
		found.Branches = append(found.Branches, branch)
		rest := slices.DeleteFunc(slices.Clone(away), func(sha string) bool { return branchOf[sha] == branch })
		if len(rest) > 0 {
			held, err := r.run("rev-list", branch, "--")
			if err != nil {
				return found, err
			}
			rest = slices.DeleteFunc(rest, func(sha string) bool { return strings.Contains(held, sha) })
		}
		away = rest
	}

	slices.Reverse(shas)
	for _, c := range recorded {
		if !slices.ContainsFunc(known, func(sha string) bool { return strings.HasPrefix(sha, strings.ToLower(c)) }) {
			shas = append(shas, c)
		}
	}
	found.SHAs = shas
	return found, nil
}
