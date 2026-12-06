package gitrepo

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

// A ticket's code does not always live in the repository its board lives in.
// The commits that carry it then sit in a second repository this git cannot
// see, and the commits: list records them as "<repo>@<sha>": the name says
// where to look, and no machine-local path is written into a file every
// teammate shares.

// ForeignCommit splits a commits: entry recorded from another repository,
// "<repo>@<sha>", into its two halves. An entry without the "@", or whose
// halves are not a name and a commit id, is not one.
func ForeignCommit(entry string) (repo, sha string, ok bool) {
	repo, sha, found := strings.Cut(strings.TrimSpace(entry), "@")
	if !found || repo == "" || !IsSHA(sha) {
		return "", "", false
	}
	return repo, sha, true
}

// ErrSameRepository is what CommitsElsewhere returns for the board's own
// repository: its commits are found without being asked for.
var ErrSameRepository = errors.New("this is the board's own repository")

// CommitsElsewhere finds the commits in r that name the ticket and returns
// them as "<repo>@<sha>" entries, oldest first. boardRoot is the board's own
// working tree: a directory inside the same repository is refused, because
// those commits already count and recording them twice, once under a name,
// would only make the list harder to read.
func (r *Repo) CommitsElsewhere(boardRoot, ticketID string) ([]string, error) {
	if !Available() {
		return nil, ErrNoGit
	}
	if !r.IsRepo() {
		return nil, fmt.Errorf("%s is not inside a git repository", r.Dir)
	}
	name, err := r.name()
	if err != nil {
		return nil, err
	}
	if same, _ := r.sameRepository(boardRoot); same {
		return nil, ErrSameRepository
	}
	// No ticket path: the second repository has no ticket file, only commit
	// messages naming the ticket.
	shas, err := r.CommitsForTicket("", ticketID)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(shas))
	for _, sha := range shas {
		out = append(out, name+"@"+sha)
	}
	return out, nil
}

// name is the repository's own name: the directory of its main checkout, so
// every worktree of one repository records the same name. Only characters a
// commits: entry carries safely survive — a space or a comma would split the
// entry when it is typed back on a command line.
func (r *Repo) name() (string, error) {
	common, err := r.commonDir()
	if err != nil {
		return "", err
	}
	base := filepath.Base(common)
	if base == ".git" {
		base = filepath.Base(filepath.Dir(common))
	} else {
		base = strings.TrimSuffix(base, ".git")
	}
	clean := strings.Map(func(c rune) rune {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '.', c == '_', c == '-':
			return c
		}
		return '-'
	}, base)
	if strings.Trim(clean, "-.") == "" {
		return "", fmt.Errorf("cannot name the repository at %s", r.Dir)
	}
	return clean, nil
}

// sameRepository reports whether dir lies in the same repository as r, its
// worktrees included: both share one common git directory.
func (r *Repo) sameRepository(dir string) (bool, error) {
	if dir == "" {
		return false, nil
	}
	mine, err := r.commonDir()
	if err != nil {
		return false, err
	}
	theirs, err := (&Repo{Dir: dir}).commonDir()
	if err != nil {
		return false, nil
	}
	return mine == theirs, nil
}

// commonDir is the absolute git directory every worktree of the repository
// shares. Asked without --path-format, which git before 2.31 does not know:
// a relative answer is relative to Dir, where git ran.
func (r *Repo) commonDir() (string, error) {
	out, err := r.run("rev-parse", "--git-common-dir")
	if err != nil {
		return "", err
	}
	dir := filepath.FromSlash(strings.TrimSpace(out))
	if !filepath.IsAbs(dir) {
		base, err := filepath.Abs(r.Dir)
		if err != nil {
			return "", err
		}
		dir = filepath.Join(base, dir)
	}
	if resolved, err := filepath.EvalSymlinks(dir); err == nil {
		dir = resolved
	}
	return filepath.Clean(dir), nil
}
