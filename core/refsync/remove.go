package refsync

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/ticket"
)

// KeepAside writes content into the state directory's replaced/ folder, outside
// the repository, and returns the file.
func (y *Syncer) KeepAside(id string, content []byte) (string, error) {
	dir := filepath.Join(y.Store.StateDir(), "replaced")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, fmt.Sprintf("%s-%d.md", id, time.Now().UnixNano()))
	return path, ticket.WriteAtomic(path, content)
}

// Remove deletes a ticket that lives only on its ref: the ref's last text is kept
// in replaced/ first, and kept is that copy. Like Rewrite it is synchronous and
// takes the same tickets; check is asked of the ticket as it is on the ref, and
// the ref is deleted only while it still is that one. A refusal removes nothing.
func (y *Syncer) Remove(id string, check func(*ticket.Ticket) error) (kept string, err error) {
	if err := y.fetchUnqueued(id); err != nil {
		return "", err
	}
	unlock, err := y.Store.LockTicket(id)
	if err != nil {
		return "", err
	}
	defer unlock()
	if err := y.noFile(id); err != nil {
		return "", err
	}
	t, lease, err := y.readTicket(id)
	if errors.Is(err, gitref.ErrNoRef) {
		return "", fmt.Errorf("%s: %w", ticket.Handle(id), ticket.ErrNotFound)
	}
	if err != nil {
		return "", err
	}
	if err := check(t); err != nil {
		return "", err
	}
	if kept, err = y.KeepAside(id, t.Doc().Bytes()); err != nil {
		return "", err
	}
	if err := y.Repo.Delete(id, lease); err != nil {
		return "", y.pushRefused(id, lease, err)
	}
	y.ForgetDeparted(id)
	return kept, nil
}

// DropCopy removes the filed copy at path where it was made off the ref alone:
// it says what the ref says or said and never was a file of this checkout, so
// restoring it needs no ticket file. false leaves it for the caller to move
// back, and every doubt is false: one file too many beats a lost ticket.
func (y *Syncer) DropCopy(id, path string) (bool, error) {
	if y == nil || y.Usable() != nil {
		return false, nil
	}
	// A copy git tracks may be merged, and the snapshot run then takes the ref
	// down: it has to come back as a file.
	if !(&gitrepo.Repo{Dir: filepath.Dir(path)}).NotTracked(filepath.Base(path)) {
		return false, nil
	}
	// The local ref alone proves nothing: it may be gone on the remote.
	if err := y.fetch(); err != nil {
		return false, nil
	}
	unlock, err := y.Store.LockTicket(id)
	if err != nil {
		return false, err
	}
	defer unlock()
	l, err := y.Repo.Local(id)
	// A state that waits here is not what the remote has.
	if err != nil || l.Tip != "" {
		return false, nil
	}
	ref, _ := y.ticketAt(id, l.Confirmed)
	sha := l.Confirmed
	// A rejection on the ref is taken off a file, as it always is.
	if ref == nil || ref.Rejected.Kind != "" {
		return false, nil
	}
	have, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	lf := toLF(have)
	if y.Box.Held(id, have) || y.Box.Held(id, lf) || !y.Repo.HadAt(sha, have) && !y.Repo.HadAt(sha, lf) {
		return false, nil
	}
	// Git was asked since the read: a copy written meanwhile is not dropped.
	if now, err := os.ReadFile(path); err != nil || !bytes.Equal(now, have) {
		return false, nil
	}
	return true, os.Remove(path)
}
