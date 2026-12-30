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
	for _, m := range members {
		ref, err := r.memberBranch(m, base)
		if err != nil {
			return out, err
		}
		if ref == "" {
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
		}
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
	if len(own) == 0 {
		return out, errors.New("no member has a branch with anything the base does not have")
	}
	if len(own) == 1 && strings.HasPrefix(own[0].ref, "refs/heads/") {
		out.Branch = strings.TrimPrefix(own[0].ref, "refs/heads/")
		return out, nil
	}

	branch, head, err := r.combinedStart(name, base, members, heads)
	if err != nil {
		return out, err
	}
	old := head
	if old == "" {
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
		sha, verr := r.run("rev-parse", "--verify", "--quiet", "refs/heads/"+branch)
		if verr != nil {
			return branch, "", nil
		}
		// What a member's own branch holds is that member's, whatever its
		// subject names. Only what sits on the combined branch alone can be
		// somebody else's.
		args := append([]string{"log", "--format=%s", base + "..refs/heads/" + branch, "--not"}, heads...)
		subjects, err := r.run(append(args, "--")...)
		if err != nil {
			return "", "", err
		}
		stranger := slices.ContainsFunc(HandlesInSubjects(subjects), func(h string) bool { return !slices.Contains(members, h) })
		if !stranger {
			return branch, strings.TrimSpace(sha), nil
		}
	}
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

// memberBranch is the branch a member's work is on: the one named after it,
// else the one holding the newest commit that names it, its own before one it
// shares a subject with. A local branch goes before a remote one of another
// name; of one name, the newer copy. "" where the ticket has no commit
// anywhere.
func (r *Repo) memberBranch(handle, base string) (string, error) {
	named, err := r.branchesNamed(handle)
	if err != nil {
		return "", err
	}
	full := func(name string) string {
		if _, err := r.run("rev-parse", "--verify", "--quiet", "refs/heads/"+name); err == nil {
			return "refs/heads/" + name
		}
		return "refs/remotes/" + name
	}
	for _, n := range named {
		if ref := full(n); strings.HasPrefix(ref, "refs/heads/") {
			return r.newest(ref)
		}
	}
	if len(named) > 0 {
		return full(named[0]), nil
	}
	// Without merges: the merge commits Combine writes name a member and sit
	// on no branch of its own.
	log, err := r.run("log", "--branches", "--remotes", "--no-merges", "--not", base, "--format=%H %s", "--")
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
	// The newest commit a branch of a member's holds: one that only a
	// combined branch holds any more says nothing.
	for _, sha := range append(alone, shared...) {
		holders, err := r.run("for-each-ref", "--contains", sha, "--format=%(refname)", "refs/heads", "refs/remotes")
		if err != nil {
			return "", err
		}
		var local, remote []string
		for _, ref := range strings.Fields(holders) {
			switch {
			case strings.HasSuffix(ref, "/HEAD") || strings.Contains(ref, "/"+CombinedPrefix): //wintrap:ok git refnames
			case strings.HasPrefix(ref, "refs/heads/"):
				local = append(local, ref)
			default:
				remote = append(remote, ref)
			}
		}
		switch {
		case len(local) > 1:
			return "", fmt.Errorf("%s is on several branches, name one after it: %s", handle, strings.Join(local, ", "))
		case len(local) == 1:
			return r.newest(local[0])
		case len(remote) > 0:
			return remote[0], nil
		}
	}
	return "", nil
}

// newest is the local branch ref, or a remote's copy of it that is ahead: a
// worker on another machine pushed there. Two copies that went apart are
// refused, since either would leave commits out.
func (r *Repo) newest(local string) (string, error) {
	name := strings.TrimPrefix(local, "refs/heads/")
	remotes, err := r.run("remote")
	if err != nil {
		return "", err
	}
	ref := local
	for _, remote := range strings.Fields(remotes) {
		copyOf := "refs/remotes/" + remote + "/" + name
		if _, err := r.run("rev-parse", "--verify", "--quiet", copyOf); err != nil || r.isAncestor(copyOf, ref) {
			continue
		}
		if !r.isAncestor(ref, copyOf) {
			return "", fmt.Errorf("%s and %s/%s went apart: bring them together first", name, remote, name)
		}
		ref = copyOf
	}
	return ref, nil
}
