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
// or that this checkout does not hold all of it: a part of the change is never
// returned as the whole.
func (r *Repo) ChangeOf(t *ticket.Ticket, uncommitted bool) ([]ChangedFile, error) {
	for _, sha := range t.Commits {
		if name, _, ok := ForeignCommit(sha); ok {
			return nil, fmt.Errorf("part of it is in repository %s, which cannot be measured from here", name)
		}
	}
	shas, err := r.CommitsForTicket(t.Path, t.ID)
	if err != nil {
		return nil, err
	}
	shas = ticket.MergeCommits(shas, t.Commits)
	if err := r.holdsAllOf(t, shas); err != nil {
		return nil, err
	}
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

// holdsAllOf refuses a checkout that lacks code commits of t which another
// branch has: measured there, a large change would look small. A commit that was
// rebased keeps its author and author date, so its older copy on another branch
// is no missing one.
func (r *Repo) holdsAllOf(t *ticket.Ticket, shas []string) error {
	if !ticket.ValidID(t.ID) {
		return fmt.Errorf("the ticket's id %q is damaged", t.ID)
	}
	out, err := r.run("log", "--branches", "--remotes", "--not", "HEAD", "--no-merges", "--extended-regexp", "--regexp-ignore-case",
		"--grep="+namesTicket(t.ID), "--format=%at %ae%x09%h", "--", ":/", ":(exclude).jaira")
	if err != nil {
		return err
	}
	if out = strings.TrimSpace(out); out == "" {
		return nil
	}
	here := ""
	if len(shas) > 0 {
		if here, err = r.run(append([]string{"log", "--no-walk=unsorted", "--format=%at %ae"}, shas...)...); err != nil {
			return err
		}
	}
	have := map[string]bool{}
	for _, l := range strings.Split(here, "\n") {
		have[strings.TrimSpace(l)] = true
	}
	for _, l := range strings.Split(out, "\n") {
		if who, sha, _ := strings.Cut(strings.TrimSpace(l), "\t"); !have[who] {
			return fmt.Errorf("its commit %s is on another branch and not in this checkout: run it where its code is", sha)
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
