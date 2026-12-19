package gitrepo

import (
	"os/exec"
	"slices"
	"strings"
)

// Stat is 'git show --stat' of the commits a ticket names, for the screens that
// show a ticket's Commits block (the terminal board and the web panel).
func Stat(root string, shas []string) (string, error) {
	// Every sha, not the first: the heading over this block says "Commits",
	// and a five-commit ticket whose stat shows one misrepresents the change
	// more politely than the plain sha list ever would.
	// Only commit ids reach git: commits: is hand-editable, and an entry such
	// as "--output=<path>" would be read as an option (see IsSHA).
	// A commit recorded from a second repository ("<repo>@<sha>") is not in
	// this git; it is named after the stat, so a ticket with local commits too
	// does not show it as having none there.
	args := []string{"-C", root, "show", "--stat=120", "--format=%h %s"}
	n := len(args)
	var elsewhere []string
	for _, sha := range shas {
		if IsSHA(sha) {
			args = append(args, sha)
		} else if name, _, ok := ForeignCommit(sha); ok {
			elsewhere = append(elsewhere, sha+"  (in repository "+name+")")
		}
	}
	var stat string
	if len(args) > n {
		out, err := exec.Command("git", args...).Output()
		if err != nil {
			return "", err
		}
		stat = strings.TrimRight(string(out), "\n")
	}
	return strings.Join(slices.DeleteFunc(append([]string{stat}, elsewhere...), func(s string) bool { return s == "" }), "\n"), nil
}
