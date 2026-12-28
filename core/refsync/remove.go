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

// keepAside writes content into the state directory's replaced/ folder, outside
// the repository, and returns the file.
func (y *Syncer) keepAside(id string, content []byte) (string, error) {
	dir := filepath.Join(y.Store.StateDir(), "replaced")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, fmt.Sprintf("%s-%d.md", id, time.Now().UnixNano()))
	return path, ticket.WriteAtomic(path, content)
}

// OldFile is a ticket file that was older than its ref and left tickets/.
type OldFile struct {
	// Path is where it was, "" where there was none; Kept the copy of it.
	Path, Kept string
	// Unsent says it held something the ref never had.
	Unsent bool
}

// keepOld keeps a copy of the old file at path. ref is the ticket's text on its
// ref and sha the commit it is from, which say whether the file holds more.
func (y *Syncer) keepOld(id, path string, ref []byte, sha string) (OldFile, error) {
	out := OldFile{Path: path}
	if path == "" {
		return out, nil
	}
	have, err := os.ReadFile(path)
	if err != nil {
		return out, err
	}
	out.Unsent = !sameText(have, ref) && !y.hadBefore(id, have, ref, sha)
	out.Kept, err = y.keepAside(id, have)
	return out, err
}

// dropOld removes an old file whose copy is kept. A refusal recorded for it
// goes with it. The push or the write since the copy was made takes a while, so
// a file that no longer equals its copy stays.
func (y *Syncer) dropOld(id string, old OldFile) error {
	if old.Path == "" {
		return nil
	}
	have, err := os.ReadFile(old.Path)
	if err != nil {
		return err
	}
	kept, err := os.ReadFile(old.Kept)
	if err != nil {
		return err
	}
	if !bytes.Equal(have, kept) {
		return fmt.Errorf("%s was written to meanwhile and differs from the copy in %s, so it is kept", old.Path, old.Kept)
	}
	if err := ticket.RemoveFile(old.Path); err != nil {
		return err
	}
	return y.Box.ClearRefused(id)
}

// Removed is what Remove took away.
type Removed struct {
	// Ticket is the ticket as its ref held it, Kept the copy of that text.
	Ticket *ticket.Ticket
	Kept   string
	Old    OldFile
}

// Remove deletes a ticket that has no current file here: its ref, and an old
// file of it, which would otherwise be a card again. Both are kept in replaced/
// first. Like Rewrite it is synchronous and takes the same tickets; check is
// asked of the ticket as it is on the ref, and the ref is deleted only while it
// still is that one. A refusal removes nothing.
func (y *Syncer) Remove(id string, check func(*ticket.Ticket) error) (*Removed, error) {
	if err := y.fetchUnqueued(id); err != nil {
		return nil, err
	}
	unlock, err := y.Store.LockTicket(id)
	if err != nil {
		return nil, err
	}
	defer unlock()
	path, err := y.oldFile(id)
	if err != nil {
		return nil, err
	}
	t, lease, err := y.readTicket(id)
	if errors.Is(err, gitref.ErrNoRef) {
		return nil, fmt.Errorf("%s: %w", ticket.Handle(id), ticket.ErrNotFound)
	}
	if err != nil {
		return nil, err
	}
	if err := check(t); err != nil {
		return nil, err
	}
	content := t.Doc().Bytes()
	out := &Removed{Ticket: t}
	if out.Kept, err = y.keepAside(id, content); err != nil {
		return nil, err
	}
	if out.Old, err = y.keepOld(id, path, content, lease); err != nil {
		return nil, err
	}
	if err := y.Repo.Delete(id, lease); err != nil {
		return nil, y.pushRefused(id, lease, err)
	}
	y.ForgetDeparted(id)
	if err := y.dropOld(id, out.Old); err != nil {
		return out, fmt.Errorf("its ref is deleted, but the old file is not removed: %w", err)
	}
	return out, nil
}

// FileCopy is filing for a ticket that was just written on its ref (Rewrite):
// the bytes the ref took become a new file in dir, the archive or a logbook
// folder, and an old file here leaves tickets/, kept in replaced/. The ref
// stays, as it does for a filed file. No existing file is written over.
func (y *Syncer) FileCopy(t *ticket.Ticket, dir string) (dst string, old OldFile, err error) {
	unlock, err := y.Store.LockTicket(t.ID)
	if err != nil {
		return "", old, err
	}
	defer unlock()
	// Under the lock: a pull since the write may have made the file current.
	path, err := y.oldFile(t.ID)
	if err != nil {
		return "", old, err
	}
	sha, err := y.Repo.SHA(t.ID)
	if err != nil {
		return "", old, err
	}
	content := t.Doc().Bytes()
	// Kept before the copy is made: filed beside an old file that could not be
	// kept, that file could never leave.
	if old, err = y.keepOld(t.ID, path, content, sha); err != nil {
		return "", old, err
	}
	dst = filepath.Join(dir, ticket.Filename(t.ID, t.Title))
	board := dir
	for filepath.Base(board) != ticket.DirName && board != filepath.Dir(board) {
		board = filepath.Dir(board)
	}
	if err := ticket.InBoard(filepath.Dir(board), dst); err != nil {
		return "", old, err
	}
	if err := writeNew(dst, content); err != nil {
		return "", old, err
	}
	if err := y.dropOld(t.ID, old); err != nil {
		return dst, old, fmt.Errorf("it is filed, but the old file is not removed: %w", err)
	}
	return dst, old, nil
}

// writeNew writes a file that must not be there yet, and leaves none behind
// where it fails.
func writeNew(path string, content []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = f.Write(content)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(path)
	}
	return err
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
