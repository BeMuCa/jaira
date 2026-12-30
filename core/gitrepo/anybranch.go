package gitrepo

import (
	"io/fs"
	"os"
	"regexp"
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
// A commit whose subject claims it for other tickets of this board alone is
// theirs and is left out, whether it mentions this one in its text or carried
// its file along. Of a commit that exists twice, rebased or cherry-picked, one
// copy is returned: the one on HEAD, else the newest on a branch. A copy whose
// patch changed on the way, by a settled conflict, is returned beside the
// first: code shown twice is seen, code left out is not. Merges on
// other branches are left out: the commits they bring in are found themselves.
// A commit recorded on the ticket stays in the list even when git cannot show
// it, as MergeCommits keeps it.
func (r *Repo) CommitsOnAnyBranch(t *ticket.Ticket) (TicketCommits, error) {
	var found TicketCommits
	here, err := r.CommitsForTicket(t.Path, t.ID)
	if err != nil {
		return found, err
	}
	branchOf := map[string]string{}
	// The rebased commits of a branch often share one second. git keeps the
	// order they are given in then, so they go in newest first, as it lists
	// them, and before those on HEAD: nothing on HEAD builds on them.
	var ask []string
	if ticket.ValidID(t.ID) {
		// --ignore-missing is for a HEAD without a commit. origin/HEAD is a
		// second name for a branch that is listed anyway.
		named, err := r.namedOffHead(t.ID, "--ignore-missing", "--no-merges", "--branches", "--exclude=*/HEAD", "--remotes", "--not", "HEAD")
		if err != nil {
			return found, err
		}
		for _, c := range named {
			ask = append(ask, c.sha)
			branchOf[c.sha] = c.branch
		}
	}

	for _, sha := range slices.Backward(here) {
		ask = append(ask, sha)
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
	out, err := r.run(append([]string{"log", "--ignore-missing", "--no-walk=sorted", "--format=%H%x00%an%x00%ae%x00%at%x00%s"}, append(ask, "--")...)...)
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
	var shas, known []string // newest first; known also holds what was left out
	at := map[string][]int{} // a commit's identity -> its indexes in shas
	for _, line := range strings.Split(out, "\n") {
		sha, identity, ok := strings.Cut(strings.TrimSpace(line), "\x00")
		if !ok {
			continue
		}
		known = append(known, sha)
		subject := identity[strings.LastIndex(identity, "\x00")+1:]
		if !isRecorded(sha) && r.claimedByOthers(subject, t.ID, sha, branchOf[sha]) {
			continue
		}
		// A copy keeps author, author time and subject, makes the same patch and
		// stands beside the first, not on top of it. Short of all that it is a
		// second commit, and leaving it out would hide code.
		twin := slices.IndexFunc(at[identity], func(i int) bool {
			base := r.MergeBase(sha, shas[i])
			return base != sha && base != shas[i] && r.samePatch(sha, shas[i])
		})
		if twin < 0 {
			at[identity] = append(at[identity], len(shas))
			shas = append(shas, sha)
		} else if i := at[identity][twin]; rank(sha) > rank(shas[i]) {
			shas[i] = sha
		}
	}

	// A copy took the place of the one it replaced; back to git's order.
	slices.SortFunc(shas, func(a, b string) int { return slices.Index(known, a) - slices.Index(known, b) })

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
		away = slices.DeleteFunc(away, func(sha string) bool { return branchOf[sha] == branch })
		if len(away) > 0 {
			held, err := r.run("rev-list", branch, "--")
			if err != nil {
				return found, err
			}
			away = slices.DeleteFunc(away, func(sha string) bool { return strings.Contains(held, sha) })
		}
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

// namedCommit is a commit that names a ticket, and a branch that holds it.
type namedCommit struct{ sha, branch string }

// snapshotSubject is the subject jaira's snapshot branch commits under
// (core/snapshot). Their text lists tickets by id, but they hold copies of the
// board, not anybody's work, and the branch can have any name.
var snapshotSubject = regexp.MustCompile(`^board: [0-9]+ ticket\(s\)`)

// namedOffHead lists the commits that name the ticket among what the given 'git
// log' arguments select, newest first. The ticketID must be a ValidID.
func (r *Repo) namedOffHead(ticketID string, args ...string) ([]namedCommit, error) {
	args = append([]string{"log", "--source", "--format=%H%x00%S%x00%s",
		"--extended-regexp", "--regexp-ignore-case", "--grep=" + namesTicket(ticketID)}, args...)
	// The closing -- keeps a file named HEAD from making HEAD ambiguous.
	out, err := r.run(append(args, "--")...)
	if err != nil {
		return nil, err
	}
	var named []namedCommit
	for _, line := range strings.Split(out, "\n") {
		f := strings.SplitN(strings.TrimSpace(line), "\x00", 3)
		if len(f) == 3 && !snapshotSubject.MatchString(f[2]) {
			named = append(named, namedCommit{f[0], strings.TrimPrefix(strings.TrimPrefix(f[1], "refs/heads/"), "refs/remotes/")})
		}
	}
	return named, nil
}

// samePatch reports whether two commits make the same change between the same
// surrounding lines, at whatever line number. Ticket files are left out, as
// Diff leaves them out.
func (r *Repo) samePatch(a, b string) bool {
	patch := func(sha string) (string, error) {
		out, err := r.run(pathspec("show", "--format=", "--unified=3", "--no-ext-diff", "--no-textconv", "--no-color", sha)...)
		var kept []string
		for _, l := range strings.Split(out, "\n") {
			if !strings.HasPrefix(l, "@@ ") && !strings.HasPrefix(l, "index ") {
				kept = append(kept, l)
			}
		}
		return strings.Join(kept, "\n"), err
	}
	pa, errA := patch(a)
	pb, errB := patch(b)
	return errA == nil && errB == nil && pa == pb
}

// claimedByOthers reports a commit whose subject names other tickets of this
// board in its scope and not this one; revs is where isTicket looks. A word that only looks like a handle,
// docs(README) or fix(SHA256), claims nothing.
func (r *Repo) claimedByOthers(subject, ticketID string, revs ...string) bool {
	m := subjectScope.FindStringSubmatch(subject)
	if m == nil {
		return false
	}
	words := BranchSegments(strings.ToUpper(m[1]))
	for i, w := range words {
		if ticket.ValidID(w) {
			words[i] = ticket.Handle(w)
		}
	}
	if slices.Contains(words, strings.ToUpper(ticket.Handle(ticketID))) {
		return false
	}
	return slices.ContainsFunc(words, func(w string) bool { return handleShape.MatchString(w) && r.isTicket(w, revs...) })
}

// isTicket reports whether handle is a ticket this clone knows: one with a ref,
// or with a file on the board, in the logbook or in the archive, on disk or in
// one of revs: the commit and its branch. Without a remote a ticket is on the
// branch it is worked on and nowhere else.
func (r *Repo) isTicket(handle string, revs ...string) bool {
	if out, err := r.run("for-each-ref", "--count=1", "--format=%(refname)", "refs/jaira/tickets/*"+handle); err == nil && strings.TrimSpace(out) != "" {
		return true
	}
	for _, rev := range revs {
		if rev == "" {
			continue // a commit no other branch holds
		}
		if out, err := r.run("ls-tree", "-r", "--name-only", rev, "--", ".jaira"); err == nil && strings.Contains(out, handle+"-") {
			return true
		}
	}
	for _, pattern := range []string{".jaira/*/*" + handle + "-*.md", ".jaira/*/*/*" + handle + "-*.md"} {
		if files, err := fs.Glob(os.DirFS(r.Dir), pattern); err == nil && len(files) > 0 {
			return true
		}
	}
	return false
}
