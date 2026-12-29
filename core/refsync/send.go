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
// the line. Milestones and epics pass through: Flush merges those itself.
type sender struct {
	*gitref.Repo
	y *Syncer
}

func (s sender) Write(id string, content []byte, lease string) (string, error) {
	return s.send(id, outbox.OpWrite, content, lease)
}

func (s sender) Delete(id, lease string) error {
	_, err := s.send(id, outbox.OpDelete, nil, lease)
	return err
}

func (s sender) push(id string, op outbox.Op, content []byte, lease string) (string, error) {
	if op == outbox.OpDelete {
		return "", s.Repo.Delete(id, lease)
	}
	return s.Repo.Write(id, content, lease)
}

// send pushes one ticket entry and judges a refusal. Its answer decides what
// happens to the entry (outbox.Flush): nil when the ref says what the entry
// says; ErrRaceLost when somebody else beat it: a write stays queued and Flush
// merges it into theirs (mergeRefusedTicket), a delete is on file and dropped;
// lostError, which is an ErrRaceLost too, says that it is on file, as for a
// write that cannot be merged and is kept instead; ErrSuperseded when it is no longer the queued one;
// any other error leaves it queued.
func (s sender) send(id string, op outbox.Op, content []byte, lease string) (string, error) {
	sha, done, err := s.sendLocal(id, op, content)
	if done {
		return sha, err
	}
	var tip string
	var now []byte
	e, ok := s.y.Box.Pending(id)
	contested := ok && e.Contested
	if contested {
		// Pushed on its lease it could go over the write that won.
		if now, tip, err = s.current(id); err != nil {
			return "", err
		}
	} else {
		sha, err = s.push(id, op, content, lease)
		if !errors.Is(err, gitref.ErrRaceLost) {
			return sha, err
		}
		if now, tip, err = s.refused(id, lease, err); err != nil {
			return "", err
		}
	}
	if op == outbox.OpDelete && tip == "" {
		return "", nil // gone already
	}
	if op == outbox.OpWrite && tip != "" && bytes.Equal(now, content) {
		return tip, nil // the ref says exactly this already
	}
	if s.superseded(id, op, content) {
		return "", s.elsewhere(id, op, content)
	}
	ours := !contested && s.y.Box.Held(id, now)
	if op == outbox.OpWrite {
		ours = s.builtOn(e, now)
	}
	if tip != "" && ours {
		// The ref holds an earlier state of this tree's own file. Lost again,
		// it is judged again at the next send rather than here.
		sha, err = s.push(id, op, content, tip)
		if errors.Is(err, gitref.ErrRaceLost) {
			err = fmt.Errorf("the second push was refused as well: %s", reason(err))
		}
		return sha, err
	}
	return "", s.beaten(id, op, content, lease)
}

// beaten is the answer for a write or a delete somebody else beat. A write is
// merged by Flush, except where there is no file to merge into, its tree being
// gone, and where the ref holds what this tree wrote after it (the write waited
// in a second outbox): merging would bring old values back. That one, and a
// delete, is told and dropped (lost).
func (s sender) beaten(id string, op outbox.Op, content []byte, ours string) error {
	if op == outbox.OpWrite && s.y.Store != nil {
		now, _, err := s.Repo.Read(id)
		if err != nil && !errors.Is(err, gitref.ErrNoRef) {
			return err
		}
		if !s.y.Box.HeldBefore(id, content, now) {
			return fmt.Errorf("%w: somebody else wrote it", gitref.ErrRaceLost)
		}
	}
	return s.lost(id, op, content, ours)
}

// builtOn reports whether the entry was made on top of the state now, so that
// it may go over it: now is the file it was first written from or a write it
// superseded. An entry whose base is unknown never is; one an older build
// queued names none, and there the states the file has been in decide.
func (s sender) builtOn(e outbox.Entry, now []byte) bool {
	if e.Base == "" && len(e.Over) == 0 {
		return e.Lease != gitref.NoBase && s.y.Box.HeldBefore(e.ID, now, []byte(e.Content))
	}
	return e.Continues(now) || sameText([]byte(e.Base), now)
}

// superseded reports whether the entry being sent is no longer the one that is
// queued: another process sent or judged it, or the file has been written
// again, after this one listed the outbox. Sending it now would put an older
// state over a newer one.
func (s sender) superseded(id string, op outbox.Op, content []byte) bool {
	e, ok := s.y.Box.Pending(id)
	return !ok || e.Op != op || e.Content != string(content)
}

// elsewhere is the answer for an entry that is superseded. One that another send
// had refused is on file, and no less refused for this one, whose caller may be
// waiting to say what became of the write.
func (s sender) elsewhere(id string, op outbox.Op, content []byte) error {
	if !s.y.Box.Lost(id, op, content) {
		return outbox.ErrSuperseded
	}
	r := Report{Kept: s.y.Box.Refused(id)}
	if w, err := s.y.winner(id); err == nil {
		r.Winner = w
	}
	return lostError{r}
}

// reason is what git said about a refused push.
func reason(err error) string {
	return strings.TrimPrefix(err.Error(), gitref.ErrRaceLost.Error()+": ")
}

// refused reads what the ref holds after a refusal: its content and tip, both
// empty when there is no ref. A ref still at the lease lost no race — the
// server refused the push for a reason of its own — and that comes back as an
// error that keeps the write queued, as does a remote gone in the meantime.
func (s sender) refused(id, lease string, cause error) ([]byte, string, error) {
	now, tip, err := s.current(id)
	if err != nil {
		return nil, "", err
	}
	if tip == lease {
		return nil, "", gitref.Refused(cause)
	}
	return now, tip, nil
}

// current is what the remote's ref holds now, both empty when there is none.
func (s sender) current(id string) ([]byte, string, error) {
	if err := s.y.fetch(); err != nil {
		return nil, "", err
	}
	now, tip, err := s.Repo.Read(id)
	if err != nil && !errors.Is(err, gitref.ErrNoRef) {
		return nil, "", err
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

// markName is the name of this tree's file in waitingDir.
func (y *Syncer) markName() string { return filepath.Base(filepath.Dir(y.Box.Dir)) }

// noteWaiting brings this tree's file in waitingDir in line with its outbox.
func (y *Syncer) noteWaiting() { y.Box.NoteWaiting(y.waitingMark()) }

// waitingMark is that file and what is in it.
func (y *Syncer) waitingMark() (file, text string) {
	return filepath.Join(y.waitingDir(), y.markName()), y.realRoot + "\n"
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
// Root. It stops when the remote fails, which fails for all, and at nothing else:
// a tree that cannot send keeps no other one from it. err is the remote's or this
// tree's own failure, others are those of the other trees, each with its Root.
func (y *Syncer) FlushAll() (reports []Report, others, err error) {
	if y == nil || y.Usable() != nil {
		return nil, nil, nil
	}
	type mark struct {
		file, root string
		tree       *Syncer
	}
	var marks []mark
	entries, _ := os.ReadDir(y.waitingDir()) // none: nobody has ever waited here
	for _, e := range entries {
		file := filepath.Join(y.waitingDir(), e.Name())
		data, rerr := os.ReadFile(file)
		if root := strings.TrimSpace(string(data)); rerr == nil && root != "" {
			marks = append(marks, mark{file, root, y.inTree(root)})
		}
	}

	// A tree has two marks when an older build knew it by a symlink as well, and
	// its old outbox may hold a refusal of what waits in the new one. So all are
	// taken over before anything is sent, and each tree is sent once.
	own := y.markName()
	sent := map[string]bool{} // by tree; false for one that failed
	var failed []error
	fail := func(m mark, cause error) {
		name := m.tree.markName()
		if name == own {
			err = cause
		} else {
			failed = append(failed, fmt.Errorf("%s: %w", m.root, cause))
		}
		sent[name] = false
	}
	for _, m := range marks {
		if cause := m.tree.adopted(); cause != nil {
			fail(m, cause)
		}
	}

	if _, broken := sent[own]; !broken {
		reports, err = y.Flush()
		sent[own] = err == nil
		if remoteFailed(reports, err) {
			return reports, errors.Join(failed...), err
		}
	}
	for _, m := range marks {
		name := m.tree.markName()
		if _, seen := sent[name]; !seen {
			got, cause := m.tree.Flush()
			for i := range got {
				got[i].Root, got[i].Gone = m.root, m.tree.Store == nil
			}
			reports = append(reports, got...)
			if remoteFailed(got, cause) {
				return reports, errors.Join(failed...), errors.Join(err, cause)
			}
			sent[name] = true
			if cause != nil {
				fail(m, cause)
			}
		}
		if sent[name] && filepath.Base(m.file) != name {
			// Left under the key an older build gave the tree. Its outbox has been
			// taken over, and what still waits there is marked under the new one.
			_ = os.Remove(m.file)
		}
	}
	return reports, errors.Join(failed...), err
}

// fetchError is a failure of the remote, which every working tree shares.
type fetchError struct{ error }

func (e fetchError) Unwrap() error { return e.error }

func remoteFailed(reports []Report, err error) bool {
	return unreachable(reports) || errors.As(err, new(fetchError))
}

// inTree is this syncer for another working tree of the same clone. Git runs
// in this tree, because the other may have been removed since; a removed one
// also gets no Store, so a refused milestone write is kept instead of merged
// into a file that is gone.
func (y *Syncer) inTree(root string) *Syncer {
	s := &ticket.Store{Root: root, Actor: y.Actor}
	o := New(s, y.Repo.Remote, y.Actor)
	o.Repo, o.IsMine, o.Name, o.repoState, o.filed = y.Repo, y.IsMine, y.Name, y.RepoState(), y.filed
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

// TakeRefused puts the ref's version into every ticket file here that holds a
// write that was refused, and reports them with the file their own version is kept
// in. A file that is a copy of the ref never held the write and stays as it is. It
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
		if !ok || y.isCopy(id, path) { // no file here that could go over anything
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

// isCopy reports whether a ticket file is a state the ticket's ref has or had,
// and the ref is still on the remote.
func (y *Syncer) isCopy(id, path string) bool {
	l, err := y.Repo.Local(id)
	if err != nil || l.Confirmed == "" {
		return false
	}
	b, err := os.ReadFile(path)
	return err == nil && y.hadText(id, b)
}
