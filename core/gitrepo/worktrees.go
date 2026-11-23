package gitrepo

import (
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
)

// Worktrees is the top of every working tree of root's repository, the main
// one and each linked one, as 'git worktree list' names them.
func Worktrees(root string) ([]string, error) {
	out, err := exec.Command("git", "-C", root, "worktree", "list", "--porcelain").Output()
	if err != nil {
		return nil, err
	}
	var tops []string
	for _, l := range strings.Split(string(out), "\n") {
		if top, ok := strings.CutPrefix(strings.TrimSuffix(l, "\r"), "worktree "); ok {
			tops = append(tops, filepath.FromSlash(top))
		}
	}
	if len(tops) == 0 {
		return nil, errors.New("git worktree list named no working tree")
	}
	return tops, nil
}
