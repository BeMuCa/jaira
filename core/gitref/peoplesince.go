package gitref

import (
	"errors"
	"strings"
)

// PeopleSince is the people file as every commit has it that came onto its ref after
// since and up to now. isKnown is false when now does not stand on since: the ref was
// rewritten, and nothing can be said about what it held in between.
func (r *Repo) PeopleSince(since, now string) (files [][]byte, isKnown bool, err error) {
	if since == now {
		return nil, true, nil
	}
	if since == "" || now == "" {
		return nil, false, nil
	}
	if _, _, err := r.run("", "merge-base", "--is-ancestor", since, now); err != nil {
		if errors.Is(err, ErrNoGit) {
			return nil, false, err
		}
		return nil, false, nil
	}
	out, err := r.value("rev-list", since+".."+now)
	if err != nil {
		return nil, false, err
	}
	specs := strings.Fields(out)
	for i, commit := range specs {
		specs[i] = commit + ":" + PeopleFile
	}
	files, err = r.catFile(specs)
	return files, err == nil, err
}
