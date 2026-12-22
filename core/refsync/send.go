package refsync

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/ticket"
)

// sender is the transport a flush pushes tickets through: the repository, with
// a verdict on every refusal. "The remote refused this lease" is not yet
// "somebody else wrote the ticket". The lease is the local ref, and that can be
// behind the remote by a write of this very tree — two jaira commands at once,
// a command killed between its push and its bookkeeping, a fetch that put an
// older tip back. Told as somebody else's write, that taught everyone to ignore
// the line. Milestones and epics pass through: Flush merges those.
type sender struct {
	*gitref.Repo
	y *Syncer
}

func (s sender) Write(id string, content []byte, lease string) (string, error) {
	sha, err := s.Repo.Write(id, content, lease)
	if !errors.Is(err, gitref.ErrRaceLost) {
		return sha, err
	}
	now, tip, err := s.refused(id, lease, err)
	if err == nil {
		if tip != "" && string(now) == string(content) {
			return tip, nil // the ref says exactly this already
		}
		if tip == "" || !s.y.Box.Held(id, now) {
			err = fmt.Errorf("%w: somebody else wrote it", gitref.ErrRaceLost)
		} else {
			// The ref holds an earlier state of this tree's own file.
			sha, err = s.Repo.Write(id, content, tip)
		}
	}
	if errors.Is(err, gitref.ErrRaceLost) {
		if rerr := s.y.Box.Refuse(id, content); rerr != nil {
			return "", rerr // the entry stays queued and is judged again
		}
	}
	return sha, err
}

func (s sender) Delete(id, lease string) error {
	err := s.Repo.Delete(id, lease)
	if !errors.Is(err, gitref.ErrRaceLost) {
		return err
	}
	now, tip, err := s.refused(id, lease, err)
	switch {
	case err != nil:
		return err
	case tip == "":
		return nil // gone already
	case s.y.Box.Held(id, now):
		return s.Repo.Delete(id, tip)
	}
	return fmt.Errorf("%w: somebody else wrote it", gitref.ErrRaceLost)
}

// refused reads what the ref holds after a refusal: its content and tip, both
// empty when there is no ref. A ref still at the lease lost no race — the
// server refused the push for a reason of its own — and that comes back as an
// error that keeps the write queued, as does a remote gone in the meantime.
func (s sender) refused(id, lease string, cause error) ([]byte, string, error) {
	if err := s.y.fetch(); err != nil {
		return nil, "", err
	}
	now, tip, err := s.Repo.Read(id)
	if err != nil && !errors.Is(err, gitref.ErrNoRef) {
		return nil, "", err
	}
	if tip == lease {
		why := strings.TrimPrefix(cause.Error(), gitref.ErrRaceLost.Error()+": ")
		return nil, "", fmt.Errorf("the remote refused it: %s", why)
	}
	return now, tip, nil
}

// waitingDir holds one file per working tree of this clone whose outbox is not
// empty, named after the tree's state directory and holding the tree's path.
// The outboxes are per tree and nothing else says which of them belong to one
// repository, so without it a write that found no network waited for the next
// write in the same tree — for hours, once its ticket had left the worktree.
func (y *Syncer) waitingDir() string { return filepath.Join(y.RepoState(), "waiting") }

// RepoState is the store's RepoStateDir, asked of git once per process: every
// command needs it for several things after it has run, and each asking is a
// git process.
func (y *Syncer) RepoState() string {
	y.repoStateOnce.Do(func() {
		if y.repoState == "" {
			y.repoState = y.Store.RepoStateDir()
		}
	})
	return y.repoState
}

// noteWaiting brings this tree's file in waitingDir in line with its outbox.
func (y *Syncer) noteWaiting() {
	dir := y.waitingDir()
	mark := filepath.Join(dir, filepath.Base(filepath.Dir(y.Box.Dir)))
	entries, err := y.Box.List()
	if err != nil {
		return
	}
	if len(entries) == 0 {
		_ = os.Remove(mark)
		return
	}
	if os.MkdirAll(dir, 0o755) == nil {
		_ = ticket.WriteAtomic(mark, []byte(y.root+"\n"))
	}
}

// Waiting reports whether any working tree of this clone has a write that has
// not been sent. It reads one directory and no network.
func (y *Syncer) Waiting() bool {
	if y == nil || y.Usable() != nil {
		return false
	}
	entries, err := os.ReadDir(y.waitingDir())
	return err == nil && len(entries) > 0
}

// FlushAll is Flush for every working tree of this clone: this one first, then
// each other one with a write waiting. A report about another tree carries its
// Root. It stops at an unreachable remote, which is unreachable for all.
func (y *Syncer) FlushAll() ([]Report, error) {
	reports, err := y.Flush()
	if err != nil || y == nil || y.Usable() != nil || unreachable(reports) {
		return reports, err
	}
	entries, err := os.ReadDir(y.waitingDir())
	if err != nil {
		return reports, nil // nobody has ever waited here
	}
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(y.waitingDir(), e.Name()))
		root := strings.TrimSpace(string(data))
		if err != nil || root == "" || root == y.root {
			continue
		}
		other := y.inTree(root)
		got, err := other.Flush()
		for i := range got {
			if other.Store != nil {
				got[i].Root = root
			}
		}
		reports = append(reports, got...)
		if err != nil {
			return reports, err
		}
		if unreachable(got) {
			break
		}
	}
	return reports, nil
}

// inTree is this syncer for another working tree of the same clone. Git runs
// in this tree, because the other may have been removed since; a removed one
// also gets no Store, so a refused milestone write is not merged into a file
// that is gone.
func (y *Syncer) inTree(root string) *Syncer {
	s := &ticket.Store{Root: root, Actor: y.Actor}
	o := New(s, y.Repo.Remote, y.Actor)
	o.Repo, o.IsMine, o.Name, o.repoState = y.Repo, y.IsMine, y.Name, y.RepoState()
	if _, err := os.Stat(root); err != nil {
		o.Store = nil
	}
	return o
}

func unreachable(reports []Report) bool {
	for _, r := range reports {
		if r.Outcome == outbox.Unsent && isOffline(r.Err) {
			return true
		}
	}
	return false
}

func isOffline(err error) bool {
	return errors.Is(err, gitref.ErrOffline) || errors.Is(err, gitref.ErrNoGit)
}

// TakeRefused puts the ref's version into every ticket file here whose write
// was refused, and reports them. It is the second half of a conflict: the
// person has been told that somebody wrote first and to fetch, and the command
// they repeat then runs on that person's version instead of over it.
func (y *Syncer) TakeRefused() ([]*Pulled, error) {
	if y == nil || y.Store == nil || y.Usable() != nil {
		return nil, nil
	}
	var out []*Pulled
	for _, id := range y.Box.RefusedIDs() {
		if path, ok := y.localPath(id); ok {
			p, err := y.refresh(id, path)
			if errors.Is(err, ErrUnsent) {
				continue // a newer write is on its way and is judged first
			}
			if err != nil {
				return out, err
			}
			if !p.AlreadyHere {
				out = append(out, p)
			}
		}
		if err := y.Box.ClearRefused(id); err != nil {
			return out, err
		}
	}
	return out, nil
}
