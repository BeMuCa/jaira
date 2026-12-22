package refsync

import (
	"bytes"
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
	if err != nil {
		return "", err
	}
	if tip != "" && bytes.Equal(now, content) {
		return tip, nil // the ref says exactly this already
	}
	if sup, ok := s.superseded(id, outbox.OpWrite, content); ok {
		return sup, nil
	}
	if tip != "" && s.y.Box.Held(id, now) {
		// The ref holds an earlier state of this tree's own file. Lost again,
		// it is judged again at the next send rather than here.
		sha, err = s.Repo.Write(id, content, tip)
		if errors.Is(err, gitref.ErrRaceLost) {
			err = errors.New("the ref moved twice during one send")
		}
		return sha, err
	}
	if _, err := s.y.Box.Refuse(id, content); err != nil {
		return "", err // the entry stays queued and is judged again
	}
	return "", fmt.Errorf("%w: somebody else wrote it", gitref.ErrRaceLost)
}

func (s sender) Delete(id, lease string) error {
	err := s.Repo.Delete(id, lease)
	if !errors.Is(err, gitref.ErrRaceLost) {
		return err
	}
	now, tip, err := s.refused(id, lease, err)
	if err != nil {
		return err
	}
	if _, ok := s.superseded(id, outbox.OpDelete, nil); ok || tip == "" {
		return nil // taken back since, or gone already
	}
	if s.y.Box.Held(id, now) {
		return s.Repo.Delete(id, tip)
	}
	return fmt.Errorf("%w: somebody else wrote it", gitref.ErrRaceLost)
}

// superseded reports whether the write being sent is no longer the one that is
// queued: another process sent or judged it, or the file has been written
// again, after this one listed the outbox. Sending it now would put an older
// state over a newer one. The lease returned is the queued entry's own, so
// that settling this write leaves that entry as it is.
func (s sender) superseded(id string, op outbox.Op, content []byte) (string, bool) {
	e, ok := s.y.Box.Pending(id)
	return e.Lease, !ok || e.Op != op || e.Content != string(content)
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
			got[i].Root, got[i].Gone = root, other.Store == nil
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
// also gets no Store, so a refused milestone write is kept instead of merged
// into a file that is gone.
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
// was refused, and reports them with the file their own version is kept in. It
// is the second half of a conflict: the person has been told that somebody
// wrote first and to fetch, and the command they repeat then runs on that
// person's version instead of over it.
func (y *Syncer) TakeRefused() ([]*Pulled, error) {
	if y == nil || y.Store == nil || y.Usable() != nil {
		return nil, nil
	}
	var out []*Pulled
	var errs []error // one broken file does not keep the others from theirs
	for _, id := range y.Box.RefusedIDs() {
		path, ok := y.localPath(id)
		if !ok { // no file here that could go over anything
			if err := y.Box.ClearRefused(id); err != nil {
				errs = append(errs, err)
			}
			continue
		}
		p, err := y.refresh(id, path)
		if errors.Is(err, ErrUnsent) {
			continue // a newer write is on its way and is judged first
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", ticket.Handle(id), err))
			continue
		}
		if !p.AlreadyHere || p.RefGone {
			out = append(out, p)
		}
	}
	return out, errors.Join(errs...)
}
