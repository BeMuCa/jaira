package refsync

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/merge"
	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/ticket"
)

// A ticket write lies in two places until the remote has it. The local ref
// (gitref.LocalRoot) is the state itself: every working tree of the clone reads
// it, and it is what is sent. The outbox entry says which tree wrote, so that
// tree is told what became of it; its content is sent only where the local ref
// does not hold it, which is an entry an older jaira queued.

var (
	// errContested means the state here and the one on the remote changed the
	// same thing, so bringing them together would drop one of the two.
	errContested = errors.New("refsync: somebody else changed the same field")

	// ErrGone means the ticket was taken off the remote while a state the
	// remote never had is still here.
	ErrGone = errors.New("refsync: the ticket was taken off its ref by somebody else, and a change that was never sent is still here")
)

// judgement is what CheckFresh found for a ticket file it passed: the lease and
// the refs the write is made on.
type judgement struct {
	lease string
	refs  gitref.Local
}

// judge takes the judgement CheckFresh left for id, or reads the refs as they
// are for a write nothing was checked for.
func (y *Syncer) judge(id string) (judgement, error) {
	if j, ok := y.judged.LoadAndDelete(id); ok {
		return j.(judgement), nil
	}
	l, err := y.Repo.Local(id)
	return judgement{lease: l.Confirmed, refs: l}, err
}

// writeLocal puts a write on the local ref; nil content is a deletion. known
// says that a ticket gone from the remote is put back knowingly.
func (y *Syncer) writeLocal(id string, content []byte, was gitref.Local, known bool) error {
	base := was.Base
	switch {
	case was.Tip == "":
		base = was.Confirmed
	case was.Gone() && known:
		base = ""
	}
	_, err := y.Repo.WriteLocal(id, content, was, base)
	if !errors.Is(err, gitref.ErrMoved) {
		return err
	}
	now, err := y.Repo.Local(id)
	if err != nil {
		return err
	}
	if on := was.Newest(); now.Tip == "" && y.Repo.Contains(now.Confirmed, on) {
		// What this write was made on has been sent in the meantime.
		_, err = y.Repo.WriteLocal(id, content, gitref.Local{Confirmed: on, Base: now.Base}, on)
	}
	if errors.Is(err, gitref.ErrMoved) {
		err = nil
	}
	// Anything else: the outbox entry has the write, and its send judges it.
	return err
}

// pushLocal sends the local ref of a ticket and returns the commit the remote
// has then. The caller has just fetched. The lease is the state the change was
// made on: the ref goes out only where the remote's state is part of its chain,
// and otherwise the two are brought together first.
func (y *Syncer) pushLocal(id string) (string, error) {
	for range 2 * rebaseAttempts { // a lost push and the merge after it are two
		l, err := y.Repo.Local(id)
		if err != nil {
			return "", err
		}
		switch {
		case l.Tip == "":
			return l.Confirmed, nil
		case l.Gone():
			return "", ErrGone
		case l.Confirmed != "" && !y.Repo.Contains(l.Tip, l.Confirmed):
			if err = y.mergeLocal(id, l); err != nil && !errors.Is(err, gitref.ErrMoved) {
				return "", err
			}
			continue
		}
		if err = y.Repo.SendLocal(id, l); err == nil {
			if y.Repo.IsDeletion(l.Tip) {
				return "", nil
			}
			return l.Tip, nil
		}
		if !errors.Is(err, gitref.ErrRaceLost) {
			return "", err
		}
		if ferr := y.fetch(); ferr != nil {
			return "", ferr
		}
		if now, lerr := y.Repo.Local(id); lerr == nil && now.Tip == l.Tip && now.Confirmed == l.Confirmed {
			return "", fmt.Errorf("%w: %s", ErrRefused, reason(err))
		}
	}
	return "", errors.New("somebody else keeps writing it")
}

// mergeLocal brings the state here and the remote's together on the local ref.
// Only changes to different fields go together: a rule that picks a side, as for
// two claims at once, would take back a write the remote has accepted, and
// errContested leaves that to the person.
func (y *Syncer) mergeLocal(id string, was gitref.Local) error {
	unlock, err := y.lockTicket(id)
	if err != nil {
		return err
	}
	defer unlock()
	theirs, err := y.Repo.ReadAt(id, was.Confirmed)
	if err != nil {
		return err
	}
	if y.Repo.IsDeletion(was.Tip) {
		if !y.Box.Held(id, theirs) {
			return errContested
		}
		_, err := y.Repo.MergeLocal(id, nil, was)
		return err
	}
	ours, err := y.Repo.ReadAt(id, was.Tip)
	if err != nil {
		return err
	}
	merged := ours
	// The remote's state may be one this tree's file has moved on from, with
	// the ref here having fallen behind it.
	if !y.Box.HeldBefore(id, theirs, ours) {
		shared := y.Repo.SharedState(id, was)
		if shared == "" {
			return errContested
		}
		base, err := y.Repo.ReadAt(id, shared)
		if err != nil {
			return err
		}
		if !bytes.Equal(base, theirs) {
			if merged, err = mergeApart(y.Repo.Dir, base, ours, theirs); err != nil {
				return err
			}
		}
	}
	if _, err := y.Repo.MergeLocal(id, merged, was); err != nil {
		return err
	}
	return y.takeMerged(id, ours, merged)
}

// mergeApart merges two states that changed different fields.
func mergeApart(root string, base, ours, theirs []byte) ([]byte, error) {
	lanes := &lane.Set{}
	if t, ok := decodeTicket("", ours); ok {
		if set, err := lane.LoadBoard(root, t.Board); err == nil {
			lanes = set
		}
	}
	res, err := merge.Merge(base, ours, theirs, lanes)
	if err != nil {
		return nil, err
	}
	if !res.Clean() || len(res.Contested) > 0 {
		return nil, errContested
	}
	return res.Merged, nil
}

// takeMerged puts the merged state into this tree's file while the file still is
// the state that was merged. Any other file is behind the ref now, and the next
// write says so. The caller holds the ticket's lock.
func (y *Syncer) takeMerged(id string, ours, merged []byte) error {
	path, ok := y.localPath(id)
	if !ok || bytes.Equal(ours, merged) {
		return nil
	}
	have, err := os.ReadFile(path)
	if err != nil || !sameText(have, ours) {
		return nil
	}
	t, ok := decodeTicket(id, merged)
	if !ok {
		return nil
	}
	dst := filepath.Join(filepath.Dir(path), ticket.Filename(id, t.Title))
	if err := ticket.WriteAtomic(dst, merged); err != nil {
		return err
	}
	if dst != path {
		if err := os.Remove(path); err != nil {
			return err
		}
	}
	return y.Box.Hold(id, merged)
}

// lockTicket is the lock every write of a ticket here is made under, for a tree
// that may be gone.
func (y *Syncer) lockTicket(id string) (func(), error) {
	if y.Store != nil {
		return y.Store.LockTicket(id)
	}
	return ticket.LockIn(y.RepoState(), id)
}

// sendLocal sends one outbox entry off the local ref. done is false when the ref
// does not hold the entry's write, which is then sent by itself.
func (s sender) sendLocal(id string, op outbox.Op, content []byte) (sha string, done bool, err error) {
	if s.superseded(id, op, content) {
		return "", true, outbox.ErrSuperseded
	}
	l, err := s.Repo.Local(id)
	if err != nil {
		return "", true, err
	}
	if l.Tip == "" {
		// Another tree of this clone may have sent it with a write of its own.
		if op == outbox.OpWrite && s.Repo.HadAt(l.Confirmed, content) {
			return l.Confirmed, true, s.filedAsSent(id, l.Confirmed, content)
		}
		return "", false, nil
	}
	if op == outbox.OpDelete && !s.Repo.IsDeletion(l.Tip) {
		// Queued by an older jaira, or another tree wrote in the same moment.
		// Only a state this tree had is deleted with it; any other one stays
		// here, and Departed says so.
		tip, err := s.Repo.ReadAt(id, l.Tip)
		if err != nil || !s.y.Box.Held(id, tip) {
			return "", false, nil
		}
		if err := s.y.writeLocal(id, nil, l, false); err != nil {
			return "", true, err
		}
		if l, err = s.Repo.Local(id); err != nil || !s.Repo.IsDeletion(l.Tip) {
			return "", false, err
		}
	}
	if op == outbox.OpWrite && !s.Repo.HadAt(l.Tip, content) {
		// An older jaira in this tree may have written on from the state here.
		tip, err := s.Repo.ReadAt(id, l.Tip)
		if err != nil || !s.y.Box.HeldBefore(id, tip, content) {
			return "", false, nil
		}
		if err := s.y.writeLocal(id, content, l, false); err != nil {
			return "", true, err
		}
	}
	sha, err = s.y.pushLocal(id)
	switch {
	case errors.Is(err, errContested):
		// Read again: a merge on the way there may have moved it.
		if l, err = s.Repo.Local(id); err != nil {
			return "", true, err
		}
		if s.superseded(id, op, content) {
			return "", true, outbox.ErrSuperseded
		}
		// First, because it says no when another tree has just written on; then
		// the entry stays and is judged with that write at the next send.
		if err := s.Repo.RefuseLocal(id, l); err != nil {
			return "", true, err
		}
	case err == nil && op == outbox.OpWrite:
		return sha, true, s.filedAsSent(id, sha, content)
	case !errors.Is(err, ErrGone):
		return sha, true, err
	}
	if op == outbox.OpWrite {
		if _, err := s.y.Box.Refuse(id, content); err != nil {
			return "", true, err
		}
	}
	return "", true, s.lost(id, op)
}

// filedAsSent judges the entry of a filed ticket. Its file lands in a branch as
// it is and has no next write, so where the remote has anything else, merged or
// written on top, whichever tree sent it, that is told like a write that lost.
func (s sender) filedAsSent(id, sha string, content []byte) error {
	if e, ok := s.y.Box.Pending(id); !ok || !e.Filed {
		return nil
	}
	now, err := s.Repo.ReadAt(id, sha)
	if err != nil || sameText(now, content) {
		return err
	}
	if _, err := s.y.Box.Refuse(id, content); err != nil {
		return err
	}
	return s.lost(id, outbox.OpWrite)
}

// sendOrphans sends the local refs no working tree has an outbox entry for: an
// older jaira took the entry off its queue without knowing of the ref.
func (y *Syncer) sendOrphans() ([]Report, error) {
	locals, err := y.Repo.Locals()
	if err != nil {
		return nil, err
	}
	var out []Report
	for _, id := range slices.Sorted(maps.Keys(locals)) {
		l := locals[id]
		if l.Tip == "" || l.Gone() || y.queued(id) { // Gone: Departed says it
			continue
		}
		_, err := y.pushLocal(id)
		rep := Report{Result: outbox.Result{ID: id, Kind: outbox.KindTicket, Op: outbox.OpWrite, Outcome: outbox.Failed, Err: err}}
		switch {
		case err == nil, errors.Is(err, ErrGone):
			continue
		case isOffline(err), errors.Is(err, gitref.ErrDenied):
			return out, nil // for the next one too
		case errors.Is(err, errContested):
			if l, err = y.Repo.Local(id); err != nil {
				return out, err
			}
			if content, rerr := y.Repo.ReadAt(id, l.Tip); rerr == nil {
				if rep.Kept, err = y.Box.Keep(id, content); err != nil {
					return out, err
				}
			}
			rep.Outcome = outbox.Rejected
			if rep.Winner, err = y.winner(id); err != nil {
				return out, err
			}
			if err := y.fileLost(rep); err != nil {
				return out, err
			}
			if err := y.Repo.RefuseLocal(id, l); err != nil && !errors.Is(err, gitref.ErrMoved) {
				return out, err
			}
		}
		out = append(out, rep)
	}
	return out, nil
}

// queued reports whether any working tree of this clone has an outbox entry for
// the ticket.
func (y *Syncer) queued(id string) bool {
	return slices.ContainsFunc(y.waitingTrees(), func(o *Syncer) bool {
		_, ok := o.Box.Pending(id)
		return ok
	})
}

// waitingTrees is this working tree and every other one of the clone with a
// write that has not been sent.
func (y *Syncer) waitingTrees() []*Syncer {
	out := []*Syncer{y}
	marks, _ := os.ReadDir(y.waitingDir())
	for _, m := range marks {
		if root, err := os.ReadFile(filepath.Join(y.waitingDir(), m.Name())); err == nil {
			out = append(out, y.inTree(string(bytes.TrimSpace(root))))
		}
	}
	return out
}

// DropUnsent takes a ticket's write off the queue of every working tree of this
// clone, for a ticket that has just been dropped: sent later, it would put the
// ticket back.
func (y *Syncer) DropUnsent(id string) error {
	if y == nil || y.Usable() != nil {
		return nil
	}
	var errs []error
	for _, o := range y.waitingTrees() {
		errs = append(errs, o.Box.Drop(id))
		o.noteWaiting()
	}
	return errors.Join(errs...)
}

// settleLocal sends what waits here for one ticket, before a write that goes
// straight to the remote and would be made on the remote's state alone.
func (y *Syncer) settleLocal(id string) error {
	sha, err := y.pushLocal(id)
	if errors.Is(err, errContested) {
		return fmt.Errorf("%w, and somebody else changed the same field: 'jaira fetch' says which version stands", ErrUnsent)
	}
	if err != nil {
		return err
	}
	if e, ok := y.Box.Pending(id); ok && e.Op == outbox.OpWrite && y.Repo.HadAt(sha, []byte(e.Content)) {
		if e.Filed {
			if err := y.tellFiled(e, sha); err != nil {
				return err
			}
		}
		err = y.Box.Settle(e)
		y.noteWaiting()
	}
	return err
}

// tellFiled is filedAsSent for a ticket about to be written on the remote by
// this command. It is told now, while the ref still says who wrote, and without
// a refused mark: that is for a file on the board, and the filed one is not.
func (y *Syncer) tellFiled(e outbox.Entry, sha string) error {
	now, err := y.Repo.ReadAt(e.ID, sha)
	if err != nil || sameText(now, []byte(e.Content)) {
		return err
	}
	r := Report{Result: outbox.Result{ID: e.ID, Kind: outbox.KindTicket, Op: e.Op}}
	if r.Kept, err = y.Box.Keep(e.ID, []byte(e.Content)); err != nil {
		return err
	}
	if r.Winner, err = y.winner(e.ID); err != nil {
		return err
	}
	return y.fileLost(r)
}

// putBack sends the state here of a ticket that is gone from the remote.
func (y *Syncer) putBack(id string) error {
	l, err := y.Repo.Local(id)
	if err != nil {
		return err
	}
	content, _, err := y.Repo.ReadNewest(id)
	if err != nil {
		return err
	}
	if err := y.writeLocal(id, content, l, true); err != nil {
		return err
	}
	return y.settleLocal(id)
}

// Unsent lists the tickets with a state here that the remote has not taken,
// whichever working tree wrote it.
func (y *Syncer) Unsent() []string {
	if y == nil || y.Usable() != nil {
		return nil
	}
	_, unsent, err := y.Repo.NewestHashes()
	if err != nil {
		return nil
	}
	return slices.Sorted(maps.Keys(unsent))
}

// ofLostChain reports whether a file is of a chain that lost to somebody else's
// write. The tree that wrote it has a mark of its own (outbox.Refuse); this
// finds the file in any other tree that took the state over before it lost.
// The answer is cached: a board asks it every two seconds.
func (y *Syncer) ofLostChain(l gitref.Local, file []byte) bool {
	if l.Refused == "" {
		return false
	}
	lf := toLF(file)
	sum := sha256.Sum256(lf)
	key := "lost " + l.Refused + l.Newest() + string(sum[:])
	y.hadMu.Lock()
	v, ok := y.hadCache[key]
	y.hadMu.Unlock()
	if ok {
		return v
	}
	v = y.Repo.HadAt(l.Refused, lf) && !y.Repo.HadAt(l.Newest(), lf)
	y.hadMu.Lock()
	defer y.hadMu.Unlock()
	if y.hadCache == nil {
		y.hadCache = map[string]bool{}
	}
	y.hadCache[key] = v
	return v
}
