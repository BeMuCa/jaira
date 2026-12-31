package gitrepo

import (
	"slices"
	"strings"
)

// Unit is the tickets of a shipment that can only be tested together, because
// a commit names more than one of them, and the commits that are theirs.
type Unit struct {
	Handles []string
	Commits []string // short hashes, oldest first
}

type pick struct{ sha, subject string }

// Trials is what a search through a shipment is made of: the units of the
// shipment and every commit of base..head in the order it was made.
type Trials struct {
	Units []Unit

	r       *Repo
	base    string
	commits []pick
	// unit is, per commit, the index into Units, -1 for one that names no member.
	unit []int
}

// Trials reads base..head for members. after lists, by handle, the members
// that member needs: a unit comes after those it needs, else in the order of
// its first commit. A member without a commit is in no unit.
func (r *Repo) Trials(base, head string, members []string, after map[string][]string) (*Trials, error) {
	out, err := r.run("log", "--reverse", "--topo-order", "--no-merges", "--format=%H%x00%s", base+".."+head, "--")
	if err != nil {
		return nil, err
	}
	t := &Trials{r: r, base: base}
	root := map[string]string{} // union-find over handles
	find := func(h string) string {
		for root[h] != h {
			h = root[h]
		}
		return h
	}
	var order []string
	var named [][]string
	for _, line := range strings.Split(out, "\n") {
		sha, subject, ok := strings.Cut(line, "\x00")
		if !ok {
			continue
		}
		hs := slices.DeleteFunc(HandlesInSubjects(subject), func(h string) bool { return !slices.Contains(members, h) })
		for _, h := range hs {
			if root[h] == "" {
				root[h] = h
				order = append(order, h)
			}
			root[find(h)] = find(hs[0])
		}
		t.commits = append(t.commits, pick{sha, subject})
		named = append(named, hs)
	}

	// The units in first-commit order, then each moved behind those it needs.
	var roots []string
	handles := map[string][]string{}
	for _, h := range order {
		u := find(h)
		if handles[u] == nil {
			roots = append(roots, u)
		}
		handles[u] = append(handles[u], h)
	}
	var sorted []string
	seen := map[string]bool{}
	var place func(u string)
	place = func(u string) {
		if seen[u] {
			return
		}
		seen[u] = true
		for _, h := range handles[u] {
			for _, need := range after[h] {
				if root[need] != "" {
					place(find(need))
				}
			}
		}
		sorted = append(sorted, u)
	}
	for _, u := range roots {
		place(u)
	}
	index := map[string]int{}
	for i, u := range sorted {
		index[u] = i
		t.Units = append(t.Units, Unit{Handles: handles[u]})
	}
	for i, c := range t.commits {
		u := -1
		if len(named[i]) > 0 {
			u = index[find(named[i][0])]
			t.Units[u].Commits = append(t.Units[u].Commits, c.sha[:9])
		}
		t.unit = append(t.unit, u)
	}
	return t, nil
}

// Build writes the commit that holds base and the first n units, without a
// ref and without touching a working tree. ok is false where they do not
// apply without the later ones; then they cannot be tested on their own.
func (t *Trials) Build(n int) (sha string, ok bool, err error) {
	head, err := t.r.Resolve(t.base)
	if err != nil {
		return "", false, err
	}
	for i, c := range t.commits {
		if t.unit[i] >= n {
			continue
		}
		tree, err := t.r.runTolerating(1, "merge-tree", "--write-tree", "--no-messages", "--name-only", "--merge-base="+c.sha+"^", head, c.sha)
		if err != nil {
			return "", false, err
		}
		lines := strings.Split(strings.TrimSpace(tree), "\n")
		if len(lines) > 1 {
			return "", false, nil
		}
		next, err := t.r.run("commit-tree", lines[0], "-p", head, "-m", c.subject)
		if err != nil {
			return "", false, err
		}
		head = strings.TrimSpace(next)
	}
	return head, true, nil
}

// Added is the commits of base..head that name one of handles.
func (r *Repo) Added(base, head string, handles []string) ([]string, error) {
	out, err := r.run("log", "--no-merges", "--format=%h %s", base+".."+head, "--")
	if err != nil {
		return nil, err
	}
	var found []string
	for _, line := range strings.Split(out, "\n") {
		_, subject, _ := strings.Cut(line, " ")
		if slices.ContainsFunc(HandlesInSubjects(subject), func(h string) bool { return slices.Contains(handles, h) }) {
			found = append(found, line)
		}
	}
	return found, nil
}

// Resolve is the commit rev names.
func (r *Repo) Resolve(rev string) (string, error) {
	if strings.HasPrefix(rev, "-") {
		return "", ErrNoSuchRef
	}
	out, err := r.run("rev-parse", "--verify", rev+"^{commit}")
	return strings.TrimSpace(out), err
}

// SameCode reports whether a and b differ in nothing but .jaira: a test result
// for one holds for the other.
func (r *Repo) SameCode(a, b string) bool {
	if a == "" || strings.HasPrefix(a, "-") || !r.IsCommit(a) {
		return false
	}
	_, err := r.run("diff", "--quiet", a, b, "--", ":/", ":(exclude,top).jaira")
	return err == nil
}

// Scratch checks sha out into dir, detached, as a worktree of its own. remove
// takes it away again.
func (r *Repo) Scratch(dir, sha string) (remove func(), err error) {
	if _, err := r.run("worktree", "add", "-q", "--detach", "--", dir, sha); err != nil {
		return nil, err
	}
	return func() { _, _ = r.run("worktree", "remove", "--force", "--", dir) }, nil
}
