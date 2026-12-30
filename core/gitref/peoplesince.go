package gitref

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// PeopleSince is the commit the people ref is at, and the people file as every commit has
// it that came onto the ref after since. isKnown is false when the ref does not stand on
// since: it was rewritten, and nothing can be said about what it held in between. A git
// that failed is an error and never that answer.
func (r *Repo) PeopleSince(since string) (now string, files [][]byte, isKnown bool, err error) {
	// One call says of both whether they are there, and fails only when git does.
	out, errb, err := r.run(since+"\n"+PeopleRef+"\n", "cat-file", "--batch-check=%(objectname)")
	if err != nil {
		return "", nil, false, gitFailed("cat-file", errb, err)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 2 {
		return "", nil, false, fmt.Errorf("gitref: cat-file --batch-check answered %q", out)
	}
	if lines[1] != PeopleRef+" missing" {
		now = lines[1]
	}
	if now == "" || lines[0] != since {
		return now, nil, false, nil
	}
	if now == since {
		return now, nil, true, nil
	}
	if _, errb, err := r.run("", "merge-base", "--is-ancestor", since, now); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() == 1 {
			return now, nil, false, nil
		}
		return now, nil, false, gitFailed("merge-base", errb, err)
	}
	if out, err = r.value("rev-list", since+".."+now); err != nil {
		return now, nil, false, err
	}
	specs := strings.Fields(out)
	for i, commit := range specs {
		specs[i] = commit + ":" + PeopleFile
	}
	files, err = r.catFile(specs)
	return now, files, err == nil, err
}

func gitFailed(what, stderr string, err error) error {
	if errors.Is(err, ErrNoGit) {
		return err
	}
	return fmt.Errorf("gitref: %s: %w: %s", what, err, strings.TrimSpace(stderr))
}
