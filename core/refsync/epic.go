package refsync

import (
	"errors"
	"fmt"
	"sort"

	"github.com/BeMuCa/jaira/core/epic"
	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/outbox"
)

// The Syncer is where epics are kept: they live on refs only, so the ref and
// the outbox together are the whole store. These three methods are
// epic.Refs.

// EpicNames lists every epic this clone knows: the local refs, and the epics
// written here that have not reached the remote yet.
func (y *Syncer) EpicNames() ([]string, error) {
	if y == nil || y.Usable() != nil {
		return nil, epic.ErrNoRefs
	}
	names, err := y.Repo.ListEpics()
	if err != nil {
		return nil, err
	}
	entries, err := y.Box.List()
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, n := range names {
		seen[n] = true
	}
	for _, e := range entries {
		if e.Kind == outbox.KindEpic && !seen[e.ID] {
			seen[e.ID] = true
			names = append(names, e.ID)
		}
	}
	sort.Strings(names)
	return names, nil
}

// EpicContent reads one epic. An unsent write wins over the ref: it is newer,
// and with no file on disk it is the only copy of that edit.
func (y *Syncer) EpicContent(name string) ([]byte, error) {
	if y == nil || y.Usable() != nil {
		return nil, epic.ErrNoRefs
	}
	if e, ok := y.Box.PendingEpic(name); ok {
		return []byte(e.Content), nil
	}
	content, _, err := y.Repo.ReadEpic(name)
	if errors.Is(err, gitref.ErrNoRef) {
		return nil, fmt.Errorf("%w: %s", epic.ErrNotFound, name)
	}
	return content, err
}

// RecordEpic queues an epic's whole content for its ref, leased against the
// SHA the remote last confirmed — the same rule a ticket write follows.
func (y *Syncer) RecordEpic(name string, content []byte) error {
	if y == nil || y.Usable() != nil {
		return epic.ErrNoRefs
	}
	lease, err := y.Repo.EpicSHA(name)
	if err != nil && !errors.Is(err, gitref.ErrNoRef) {
		return err
	}
	if err := y.Box.QueueEpic(name, content, lease, y.Actor); err != nil {
		return err
	}
	y.dirty = true
	return nil
}

// mergeEpics unites two unsent edits of one epic made in two outboxes of one
// tree: newer's changes since its lease, put onto older. The result builds on
// older's lease. With that state unreadable every member of both is kept.
func (y *Syncer) mergeEpics(older, newer outbox.Entry) []byte {
	var base []byte
	if newer.Lease != "" {
		if b, err := y.Repo.ReadEpicAt(newer.ID, newer.Lease); err == nil {
			base = b
		}
	}
	return epic.Merge(newer.ID, base, []byte(newer.Content), []byte(older.Content))
}

// rebaseAttempts bounds how often one flush re-merges an epic that keeps
// losing. Each loss means somebody else wrote it in the meantime, so a few
// rounds are plenty; beyond that the write goes back in the queue.
const rebaseAttempts = 3

// rebaseEpic answers a lost race for an epic by merging instead of dropping the
// edit. A ticket's loser keeps its local file and the board shows both sides;
// an epic has no local file, so the queued entry is the only copy of the edit
// and dropping it would lose a ticket somebody sorted in. Flush leaves it
// queued; the merge keeps both sides' member changes (epic.Merge), is sent
// again at once, and replaces the entry only once it is sent or requeued.
func (y *Syncer) rebaseEpic(r outbox.Result) outbox.Result {
	e, ok := y.Box.PendingEpic(r.ID)
	if !ok {
		return r
	}
	// ours is always the text of a merge onto the ref at oursLease: that pair
	// is what goes back in the queue when it is not sent. Leasing it on any
	// newer state would let the next flush push it over a write it never saw.
	name, ours, oursLease := r.ID, []byte(e.Content), e.Lease
	var base []byte
	if e.Lease != "" {
		b, err := y.Repo.ReadEpicAt(name, e.Lease)
		if err != nil {
			// The common state is unreadable, so there is nothing to merge
			// against; the edit stays queued rather than guessed at.
			r.Outcome, r.Err = outbox.Failed, err
			return r
		}
		base = b
	}
	for range rebaseAttempts {
		theirs, lease, err := y.Repo.ReadEpic(name)
		if err != nil && !errors.Is(err, gitref.ErrNoRef) {
			r.Err = err
			break
		}
		merged := epic.Merge(name, base, ours, theirs)
		_, err = y.Repo.WriteEpic(name, merged, lease)
		switch {
		case err == nil:
			// Only the entry read above goes: an edit queued during the push
			// was made on ours, not on the merge, and stays leased where it
			// is, to lose the next push and be merged in turn.
			r.Outcome, r.Err = outbox.Sent, y.Box.Settle(e)
			return r
		case errors.Is(err, gitref.ErrRaceLost):
			// Somebody wrote it again between our read and our push: their
			// state is now the one to merge onto, ours stays what it was.
			base, ours, oursLease = theirs, merged, lease
			if ferr := y.fetch(); ferr != nil {
				err = ferr
			} else {
				continue
			}
		}
		r.Err = err
		break
	}
	// Not sent: queue what we have, leased on the ref it was merged onto, so
	// the next command tries again and loses the race to every write it has
	// not merged yet — not on the ref as it stands now, which after the fetch
	// above may hold a write this text never saw. It replaces only the entry
	// read above: an edit queued since stays, and is merged on the next try.
	if err := y.Box.Replace(e, ours, oursLease, y.Actor); err != nil {
		r.Err = err
	} else {
		y.dirty = true
	}
	r.Outcome = outbox.Unsent
	return r
}
