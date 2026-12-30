package gitrepo

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// CombinedPrefix starts the name of a branch Combine builds. branchesNamed
// skips it: it carries the commits of several tickets and is no ticket's own,
// although a shipment is often named after its first one.
const CombinedPrefix = "jaira-ship-"

// Combined is the one branch that carries the work of every member.
type Combined struct {
	Branch string `json:"branch"`
	// Merged says Branch is a branch Combine wrote, not a member's own.
	Merged bool `json:"merged"`
	// From is the branch each member's work was read off, by handle.
	From map[string]string `json:"from"`
	// Without lists the members no branch holds commits of.
	Without []string `json:"without,omitempty"`
	// Arrived says the base holds the work already and nothing is left to
	// bring there; Branch is then the base.
	Arrived bool `json:"arrived,omitempty"`
}

// ErrMissing is work of a member that the result would not carry.
type ErrMissing struct{ Commits []string }

func (e *ErrMissing) Error() string {
	return "the branch would leave out work of its members: " + strings.Join(e.Commits, "; ") +
		" — bring these onto the member's branch, or delete the branch that only holds an old copy"
}

// ErrConflict is two members whose branches do not merge.
type ErrConflict struct {
	First, Second string // handles; First is "" where the base itself is in the way
	Branch        string // Second's branch
	Files         []string
}

func (e *ErrConflict) Error() string {
	with := e.First
	if with == "" {
		with = "the base"
	}
	return fmt.Sprintf("conflict between %s and %s in %s: %s does not merge — the worker of %s merges the other side into it and commits",
		with, e.Second, strings.Join(e.Files, ", "), e.Branch, e.Second)
}

type tip struct{ handle, ref, sha string }

// Combine puts the branches of the members, given by handle, into one, without squash: every commit
// keeps its author and subject. Nothing is checked out; the branch is written
// with merge-tree and commit-tree, and only ever moves forward. Where one
// member's branch already holds all of them, that branch is the answer and
// nothing is written.
func (r *Repo) Combine(name, base string, members []string) (Combined, error) {
	out := Combined{From: map[string]string{}}
	if base == "" || strings.HasPrefix(base, "-") || !r.IsCommit(base) {
		return out, ErrNoSuchRef
	}
	var tips []tip
	var heads []string // every member's, merged ones too
	arrived := false
	for _, m := range members {
		ref, err := r.memberBranch(m, base)
		if err != nil {
			return out, err
		}
		if ref == "" {
			in, err := r.namedIn(base, m)
			if err != nil {
				return out, err
			}
			if in {
				arrived = true
				continue
			}
			out.Without = append(out.Without, m)
			continue
		}
		sha, err := r.run("rev-parse", "--verify", ref+"^{commit}")
		if err != nil {
			return out, err
		}
		heads = append(heads, strings.TrimSpace(sha))
		out.From[m] = strings.TrimPrefix(strings.TrimPrefix(ref, "refs/heads/"), "refs/remotes/")
		if !r.isAncestor(strings.TrimSpace(sha), base) {
			tips = append(tips, tip{m, ref, strings.TrimSpace(sha)})
			continue
		}
		in, err := r.namedIn(base, m)
		if err != nil {
			return out, err
		}
		arrived = arrived || in
	}
	// A branch another one holds brings nothing of its own.
	var own []tip
	for i, t := range tips {
		held := slices.ContainsFunc(own, func(o tip) bool { return o.sha == t.sha })
		for j, o := range tips {
			held = held || i != j && o.sha != t.sha && r.isAncestor(t.sha, o.sha)
		}
		if !held {
			own = append(own, t)
		}
	}
	if len(own) == 0 && arrived {
		// A fix committed on the combined branch after it arrived still counts.
		if err := r.holdsAll(base, base, members); err != nil {
			return out, err
		}
		out.Branch, out.Arrived = base, true
		return out, nil
	}
	if len(own) == 0 {
		return out, errors.New("no member has a branch with anything the base does not have")
	}
	if len(own) == 1 && strings.HasPrefix(own[0].ref, "refs/heads/") {
		if err := r.holdsAll(own[0].sha, base, members); err != nil {
			return out, err
		}
		out.Branch = strings.TrimPrefix(own[0].ref, "refs/heads/")
		return out, nil
	}

	branch, head, err := r.combinedStart(name, base, members, heads)
	if err != nil {
		return out, err
	}
	var old string
	// A copy on origin that is ahead is where it goes on: pushed from another
	// computer, or with a fix committed there.
	if old, head, err = r.combinedHead(branch); err != nil {
		return out, err
	}
	if head == "" {
		if head, err = r.run("rev-parse", "--verify", base+"^{commit}"); err != nil {
			return out, err
		}
		head = strings.TrimSpace(head)
	}
	var merged []tip
	for _, t := range own {
		if r.isAncestor(t.sha, head) {
			merged = append(merged, t)
			continue
		}
		tree, err := r.runTolerating(1, "-c", "core.quotePath=false", "merge-tree", "--write-tree", "--no-messages", "--name-only", head, t.sha)
		if err != nil {
			return out, err
		}
		lines := strings.Split(strings.TrimSpace(tree), "\n")
		if len(lines) > 1 {
			return out, r.conflict(base, t, merged, lines[1:])
		}
		subject := fmt.Sprintf("chore(%s): merge %s into %s", t.handle, out.From[t.handle], branch)
		commit, err := r.run("commit-tree", lines[0], "-p", head, "-p", t.sha, "-m", subject)
		if err != nil {
			return out, err
		}
		head = strings.TrimSpace(commit)
		merged = append(merged, t)
	}
	// Asked before the branch moves: a result that lacks work is not written.
	if err := r.holdsAll(head, base, members); err != nil {
		return out, err
	}
	if head != old {
		// Where the branch is checked out, the worktree moves with it; a
		// fast-forward refuses to overwrite anything uncommitted there.
		if wt := r.WorktreeOf(branch); wt != "" {
			if _, err := (&Repo{Dir: wt}).run("merge", "--ff-only", "-q", head); err != nil {
				return out, err
			}
		} else if _, err := r.run("update-ref", "refs/heads/"+branch, head, old); err != nil {
			return out, err
		}
	}
	out.Branch, out.Merged = branch, true
	return out, nil
}

// holdsAll refuses a result that lacks a commit naming a member: on whichever
// branch, local or a remote's, it sits, and however the branches were chosen.
// What is opened from head would arrive without it. A stale rebased copy is
// refused too, and said, rather than guessed to be one.
func (r *Repo) holdsAll(head, base string, members []string) error {
	// Every branch, the combined ones too: a review fix is committed on one.
	// Named by option, not one argument each, so the line stays short.
	out, err := r.run("log", "--no-merges", "--source", "--format=%h%x00%S%x00%s", "--branches", "--remotes", "--not", base, head, "--")
	if err != nil {
		return err
	}
	var missing []string
	for _, line := range strings.Split(out, "\n") {
		f := strings.SplitN(line, "\x00", 3)
		if len(f) == 3 && slices.ContainsFunc(HandlesInSubjects(f[2]), func(h string) bool { return slices.Contains(members, h) }) {
			missing = append(missing, fmt.Sprintf("%s %s (on %s)", f[0], f[2], strings.TrimPrefix(strings.TrimPrefix(f[1], "refs/heads/"), "refs/remotes/")))
		}
	}
	if len(missing) > 0 {
		return &ErrMissing{Commits: missing}
	}
	return nil
}

// combinedStart picks the branch to write and its current commit, "" for one
// that does not exist yet. One that holds a ticket no longer in the shipment
// is left as it is and the next name taken: rewriting it would need a force
// push.
func (r *Repo) combinedStart(name, base string, members, heads []string) (branch, head string, err error) {
	for i := 1; ; i++ {
		branch = CombinedPrefix + name
		if i > 1 {
			branch = fmt.Sprintf("%s-%d", branch, i)
		}
		_, sha, err := r.combinedHead(branch)
		if err != nil {
			return "", "", err
		}
		if sha == "" {
			return branch, "", nil
		}
		// What a member's own branch holds is that member's, whatever its
		// subject names. Only what sits on the combined branch alone can be
		// somebody else's.
		args := append([]string{"log", "--format=%s", base + ".." + sha, "--not"}, heads...)
		subjects, err := r.run(append(args, "--")...)
		if err != nil {
			return "", "", err
		}
		stranger := slices.ContainsFunc(HandlesInSubjects(subjects), func(h string) bool { return !slices.Contains(members, h) })
		if !stranger {
			return branch, sha, nil
		}
	}
}

// combinedHead is a combined branch's local commit and the one to build on:
// origin's copy where that is ahead or the only one. "" where there is none.
func (r *Repo) combinedHead(branch string) (local, head string, err error) {
	at := func(ref string) string {
		sha, err := r.run("rev-parse", "--verify", "--quiet", ref+"^{commit}")
		if err != nil {
			return ""
		}
		return strings.TrimSpace(sha)
	}
	ref := "refs/heads/" + branch
	if local = at(ref); local == "" {
		return "", at("refs/remotes/origin/" + branch), nil
	}
	newest, err := r.newest(ref)
	if err != nil {
		return "", "", err
	}
	return local, at(newest), nil
}

// namedIn says whether a commit of ref names the ticket, jaira's own
// bookkeeping left aside.
func (r *Repo) namedIn(ref, handle string) (bool, error) {
	out, err := r.run("log", "--no-merges", "-i", "-F", "--grep="+handle, "--format=%s", ref, "--")
	if err != nil {
		return false, err
	}
	return slices.ContainsFunc(strings.Split(out, "\n"), func(s string) bool {
		return !strings.HasPrefix(s, "jaira:") && slices.Contains(HandlesInSubjects(s), handle)
	}), nil
}

func (r *Repo) conflict(base string, t tip, merged []tip, files []string) error {
	e := &ErrConflict{Second: t.handle, Branch: strings.TrimPrefix(t.ref, "refs/heads/"), Files: files}
	for _, o := range merged {
		out, err := r.run(pathspec(append([]string{"diff", "--name-only", base + "..." + o.sha, "--"}, files...)...)...)
		if err == nil && strings.TrimSpace(out) != "" {
			e.First = o.handle
			break
		}
	}
	return e
}

func (r *Repo) isAncestor(a, b string) bool {
	_, err := r.run("merge-base", "--is-ancestor", a, b)
	return err == nil
}

// memberBranch is the branch a member's work is on: the local one named after
// it, else the local one holding the newest commit that names it, else the
// same two on origin. Nothing is guessed, since what is picked gets pushed:
// two branches named after it are refused, and no other remote is read. ""
// where the ticket has no commit anywhere.
func (r *Repo) memberBranch(handle, base string) (string, error) {
	for _, where := range []string{"refs/heads/", "refs/remotes/origin/"} {
		ref, err := r.namedUnder(where, handle)
		if ref == "" && err == nil {
			ref, err = r.holderUnder(where, handle, base)
		}
		if err != nil {
			return "", err
		}
		if ref != "" {
			if where == "refs/heads/" {
				return r.newest(ref)
			}
			return ref, nil
		}
	}
	return "", nil
}

// refsUnder lists the refs under where that are not a combined branch.
func (r *Repo) refsUnder(where string, args ...string) ([]string, error) {
	out, err := r.run(append(append([]string{"for-each-ref", "--format=%(refname)"}, args...), where)...)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(strings.Fields(out), func(ref string) bool {
		return strings.HasSuffix(ref, "/HEAD") || strings.Contains(ref, "/"+CombinedPrefix) //wintrap:ok git refnames
	}), nil
}

func (r *Repo) namedUnder(where, handle string) (string, error) {
	refs, err := r.refsUnder(where)
	if err != nil {
		return "", err
	}
	named := slices.DeleteFunc(refs, func(ref string) bool { return !namesHandle(strings.TrimPrefix(ref, where), handle) })
	if len(named) > 1 {
		return "", severalBranches(handle, named)
	}
	return strings.Join(named, ""), nil
}

// holderUnder is the branch under where with the newest commit that names the
// ticket, its own subject before a shared one. Where several hold it, the one
// all the others are built on; without such a one, none is picked. Merges are
// left out: the merge commits Combine writes sit on no branch of a member.
func (r *Repo) holderUnder(where, handle, base string) (string, error) {
	log, err := r.run("log", "--no-merges", "--format=%H %s", "--glob="+where+"*", "--not", base, "--")
	if err != nil {
		return "", err
	}
	var alone, shared []string
	for _, line := range strings.Split(log, "\n") {
		sha, subject, ok := strings.Cut(line, " ")
		if !ok {
			continue
		}
		switch named := HandlesInSubjects(subject); {
		case slices.Equal(named, []string{handle}):
			alone = append(alone, sha)
		case slices.Contains(named, handle):
			shared = append(shared, sha)
		}
	}
	for _, sha := range append(alone, shared...) {
		holders, err := r.refsUnder(where, "--contains", sha)
		if err != nil {
			return "", err
		}
		for _, h := range holders {
			if !slices.ContainsFunc(holders, func(o string) bool { return !r.isAncestor(h, o) }) {
				return h, nil
			}
		}
		if len(holders) > 0 {
			return "", severalBranches(handle, holders)
		}
	}
	return "", nil
}

func severalBranches(handle string, refs []string) error {
	return fmt.Errorf("%s is on several branches, and jaira does not pick one: %s — name exactly one after it", handle, strings.Join(refs, ", "))
}

// newest is the local branch ref, or origin's copy of it where that is ahead:
// a worker on another machine pushed there. Two copies that went apart are
// refused, since either would leave commits out.
func (r *Repo) newest(local string) (string, error) {
	name := strings.TrimPrefix(local, "refs/heads/")
	copyOf := "refs/remotes/origin/" + name
	if _, err := r.run("rev-parse", "--verify", "--quiet", copyOf); err != nil || r.isAncestor(copyOf, local) {
		return local, nil
	}
	if !r.isAncestor(local, copyOf) {
		return "", fmt.Errorf("%s and origin/%s went apart: bring them together first", name, name)
	}
	return copyOf, nil
}
