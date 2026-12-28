package cli

import (
	"cmp"
	"context"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/gitrepo"
)

// Before a press that is judged by commits the page fetches the branches: work
// merged on the server is in a remote-tracking branch of the served checkout
// only once somebody fetched, and nobody may have.

// fetchWait is how long a press waits for the fetch.
const fetchWait = 15 * time.Second

// fetchDeadline ends a fetch that hangs, so that a later press starts another.
const fetchDeadline = 10 * time.Minute

// branchFetch is one fetch, running or done; err is read once done is closed.
type branchFetch struct {
	done chan struct{}
	err  error
}

// needsBranches says a move to lane to is judged by commits for one of ids:
// the lane requires them, or a person releases it, which asks for a bug hunt.
// It also returns the handle to fetch with, and the remotes: the board's, and
// the one the served branch tracks. The lock is held for this only, not for the
// fetch.
func (w *webSource) needsBranches(ids []string, to string) (*gitref.Repo, []string) {
	defer w.begin()()
	needs := slices.ContainsFunc(ids, func(id string) bool {
		t, err := w.s.Load(id)
		if err != nil {
			return false // the move says what is wrong with it
		}
		t = w.s.Newest(t) // the version moveOne judges: the file may be behind
		env, err := w.moveGateEnv(t)
		if err != nil {
			return false
		}
		target, ok := env.Lanes.Get(strings.TrimSpace(to))
		return ok && t.Status != target.ID && (target.RequiresCommits || target.RequiresHumanExit)
	})
	if !needs {
		return nil, nil
	}
	// A handle of its own: actAsNow renames the syncer's while this one runs.
	repo := &gitref.Repo{Dir: w.y.Repo.Dir, Env: w.y.Repo.Env}
	dir := w.s.WorkTree()
	have := gitref.Remotes(dir)
	tracked := ""
	if branch := (&gitrepo.Repo{Dir: dir}).Branch(); branch != "" {
		out, _ := exec.Command("git", "-C", dir, "config", "branch."+branch+".remote").Output()
		tracked = strings.TrimSpace(string(out))
	}
	var remotes []string
	for _, r := range []string{w.y.Repo.RemoteName(), tracked} {
		if slices.Contains(have, r) && !slices.Contains(remotes, r) {
			remotes = append(remotes, r)
		}
	}
	return repo, remotes
}

// fetchOutcome is how fetchFor went: problem is "" when the branches are current
// or there is nothing to fetch, and noAnswer says the fetch is still running
// after the wait.
type fetchOutcome struct {
	problem  string
	noAnswer bool
	offline  bool // set by MoveMany: a card before this one did not reach the remote
}

// fetchFor brings the branches up to date for a move of ids to lane to. A fetch
// that outlasts the wait goes on, so a big first fetch is not thrown away, and
// the next press joins it instead of starting another, until fetchDeadline ends
// it.
func (w *webSource) fetchFor(ids []string, to string) fetchOutcome {
	repo, remotes := w.needsBranches(ids, to)
	if len(remotes) == 0 {
		return fetchOutcome{}
	}
	fetch, wait, deadline := repo.FetchBranches, fetchWait, fetchDeadline
	if w.fetchBranches != nil {
		fetch, wait, deadline = w.fetchBranches, w.fetchWait, cmp.Or(w.fetchDeadline, deadline)
	}
	w.fetchMu.Lock()
	f := w.fetching
	if f != nil {
		select {
		case <-f.done:
			f = nil
		default:
		}
	}
	if f == nil {
		f = &branchFetch{done: make(chan struct{})}
		w.fetching = f
		go func() {
			defer close(f.done)
			ctx, cancel := context.WithTimeout(context.Background(), deadline)
			defer cancel()
			for _, r := range remotes {
				if err := fetch(ctx, r); err != nil && f.err == nil {
					f.err = err
				}
			}
		}()
	}
	w.fetchMu.Unlock()
	select {
	case <-f.done:
		if f.err == nil {
			return fetchOutcome{}
		}
		return fetchOutcome{problem: strings.Join(strings.Fields(f.err.Error()), " ")}
	case <-time.After(wait):
		return fetchOutcome{problem: fmt.Sprintf("no answer in %s", wait), noAnswer: true}
	}
}
