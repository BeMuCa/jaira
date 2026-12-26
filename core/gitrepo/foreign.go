package gitrepo

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/BeMuCa/jaira/core/ticket"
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
	if r.sameRepository(boardRoot) {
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
// every worktree of one repository records the same name. Letters of any
// script with their combining marks, digits and ".-_" survive; anything else
// becomes "-" — a space or a comma would split the entry when it is typed
// back on a command line, and an "@" would split it in two. One repository
// under two directory names (two clones, or NFC on Linux and NFD on macOS)
// records two names: a known limit, the entries only read twice.
func (r *Repo) name() (string, error) {
	common := ticket.CommonGitDir(r.Dir)
	if common == "" {
		return "", fmt.Errorf("cannot find the git directory of %s", r.Dir)
	}
	base := filepath.Base(common)
	if base == ".git" {
		base = filepath.Base(filepath.Dir(common))
	} else {
		base = strings.TrimSuffix(base, ".git")
	}
	clean := strings.Map(func(c rune) rune {
		switch {
		case unicode.IsLetter(c), unicode.IsMark(c), unicode.IsDigit(c), c == '.', c == '_', c == '-':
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
func (r *Repo) sameRepository(dir string) bool {
	if dir == "" {
		return false
	}
	mine := ticket.CommonGitDir(r.Dir)
	return mine != "" && mine == ticket.CommonGitDir(dir)
}
