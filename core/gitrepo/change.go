package gitrepo

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/BeMuCa/jaira/core/ticket"
)

// ChangedFile is one file a ticket changed, named from the repository root,
// and how many lines it added plus removed there. A binary file has 0.
type ChangedFile struct {
	Path  string
	Lines int
}

// ChangeOf lists what a ticket changed so far: its commits, merges left out —
// they carry other people's work — and, with uncommitted, the working tree.
// Board data is no part of a change. Lines are summed over the commits, so
// code written and rewritten counts twice. An error means git could not say,
// or that the change is not in this checkout.
func (r *Repo) ChangeOf(t *ticket.Ticket, uncommitted bool) ([]ChangedFile, error) {
	for _, sha := range t.Commits {
		if name, _, ok := ForeignCommit(sha); ok {
			return nil, fmt.Errorf("part of it is in repository %s, which cannot be measured from here", name)
		}
		if !IsSHA(sha) { // the field is hand-editable, and a dash would make it an option
			return nil, fmt.Errorf("%q in its commits is no commit id", sha)
		}
	}
	if err := r.onOwnBranch(t); err != nil {
		return nil, err
	}
	shas, err := r.CommitsForTicket(t.Path, t.ID)
	if err != nil {
		return nil, err
	}
	shas = ticket.MergeCommits(shas, t.Commits)
	var stats []string
	numstat := []string{"-c", "core.quotePath=false", "-c", "diff.relative=false"}
	if len(shas) > 0 { // git log without a commit shows HEAD
		out, err := r.run(append(append(numstat, "log", "--no-walk=unsorted", "--no-merges", "--no-renames", "--no-ext-diff", "--no-textconv", "--format=", "--numstat", "-z"), shas...)...)
		if err != nil {
			return nil, err
		}
		stats = append(stats, out)
	}
	var untracked string
	if uncommitted {
		out, err := r.run(append(numstat, "diff", "HEAD", "--no-renames", "--no-ext-diff", "--no-textconv", "--numstat", "-z")...)
		if err != nil {
			return nil, err
		}
		stats = append(stats, out)
		if untracked, err = r.run("ls-files", "--full-name", "--others", "--exclude-standard", "-z", "--", ":/"); err != nil {
			return nil, err
		}
	}

	prefix := r.boardPrefix()
	lines := map[string]int{}
	var order []string
	add := func(path string, n int) {
		if !isCode(prefix, path) {
			return
		}
		if _, seen := lines[path]; !seen {
			order = append(order, path)
		}
		lines[path] += n
	}
	for _, out := range stats {
		for _, rec := range strings.Split(out, "\x00") {
			f := strings.SplitN(strings.TrimLeft(rec, "\n"), "\t", 3)
			if len(f) != 3 {
				continue
			}
			added, _ := strconv.Atoi(f[0]) // "-" for a binary file
			removed, _ := strconv.Atoi(f[1])
			add(f[2], added+removed)
		}
	}
	if untracked != "" {
		root, err := r.Root()
		if err != nil {
			return nil, err
		}
		for _, p := range strings.Split(untracked, "\x00") {
			if p == "" {
				continue
			}
			n, err := lineCount(filepath.Join(root, filepath.FromSlash(p)))
			if err != nil {
				return nil, err
			}
			add(p, n)
		}
	}
	if uncommitted && len(order) == 0 {
		return nil, fmt.Errorf("no change of %s is in this checkout: run it where its code is", ticket.Handle(t.ID))
	}
	files := make([]ChangedFile, 0, len(order))
	for _, p := range order {
		files = append(files, ChangedFile{Path: p, Lines: lines[p]})
	}
	return files, nil
}

// onOwnBranch refuses a checkout that may lack work of t: where branches are
// named after it, local or remote, the checked-out one has to be one of them and
// hold the tip of every other. Measured elsewhere, or behind one of them, a large
// change would look small. Without such a branch the work is taken to be here.
func (r *Repo) onOwnBranch(t *ticket.Ticket) error {
	h := ticket.Handle(t.ID)
	own, err := r.branchesNamed(h)
	if err != nil || len(own) == 0 {
		return err
	}
	if !namesHandle(r.Branch(), h) {
		return fmt.Errorf("its work is on branch %s, which is not checked out here: run it where that branch is", own[0])
	}
	for _, b := range own {
		if _, err := r.run("merge-base", "--is-ancestor", b, "HEAD"); err != nil {
			return fmt.Errorf("branch %s has commits this checkout does not: bring them in, or put the ticket on the full path", b)
		}
	}
	return nil
}

// lineCount counts a new file's lines as git would, 0 for a binary one and
// for anything that is no regular file.
func lineCount(path string) (int, error) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return 0, err
	}
	b, err := os.ReadFile(path)
	if err != nil || bytes.IndexByte(b[:min(len(b), 8000)], 0) >= 0 {
		return 0, err
	}
	n := bytes.Count(b, []byte("\n"))
	if len(b) > 0 && b[len(b)-1] != '\n' {
		n++
	}
	return n, nil
}
