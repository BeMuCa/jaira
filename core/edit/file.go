package edit

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/milestone"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

// DeriveCommits is how every way off the board finds a ticket's commits: what
// git names for it, best effort — finding none must not stop the filing. The
// gate's environment uses it too, so the CLI and the board derive alike.
func DeriveCommits(s *ticket.Store) func(*ticket.Ticket) []string {
	repo := &gitrepo.Repo{Dir: s.WorkTree()}
	return func(t *ticket.Ticket) []string {
		shas, err := repo.CommitsForTicket(t.Path, t.ID)
		if err != nil {
			return nil
		}
		return shas
	}
}

// Archive takes a ticket off the board into .jaira/archive/, from any lane. The
// file is moved, never deleted. Before the move every commit git can find for
// the ticket is stamped onto it, best-effort.
func Archive(s *ticket.Store, id string) (t *ticket.Ticket, dst string, err error) {
	if t, err = s.Load(id); err != nil {
		return nil, "", err
	}
	_, _ = s.StampCommits(t, DeriveCommits(s))
	dst, err = s.Archive(t.ID)
	return t, dst, err
}

// LogbookResult is a ticket filed into the logbook.
type LogbookResult struct {
	Ticket  *ticket.Ticket
	Dst     string
	Commits []string
}

// Logbook files a finished ticket under folder (initials-date). Only a ticket
// in the terminal lane may go, and one that still owes an after-done step is
// refused. Every commit is stamped first: this is the moment they are all
// known, and they belong to the ticket record whether or not the move succeeds.
func Logbook(s *ticket.Store, id, folder string) (*LogbookResult, error) {
	t, err := s.Load(id)
	if err != nil {
		return nil, err
	}
	// A copy left behind beside its filed copy is not the ticket: its lane
	// is not the ticket's, and the move a not_terminal refusal advises is
	// refused as well.
	if err := s.LeftBehind(t); err != nil {
		return nil, err
	}
	fileable := fileableIn(s)
	// Before the stamp, which writes the ticket: a refused ticket stays on the
	// board unchanged. Asked again under the lock the file moves under.
	if err := fileable(t); err != nil {
		return nil, err
	}
	merged, err := s.StampCommits(t, DeriveCommits(s))
	if err != nil {
		return nil, err
	}
	dst, err := s.Logbook(t.ID, folder, fileable)
	if err != nil {
		return nil, err
	}
	return &LogbookResult{Ticket: t, Dst: dst, Commits: merged}, nil
}

// LaneFiled is what LogbookLane did. Kept are the tickets still owing an
// after-done step, Left the ones it could not file, nil when there are none.
type LaneFiled struct {
	Lane  string
	Filed []ticket.Trimmed
	Kept  []string
	Left  *ticket.PartialError
}

// LogbookLane files the terminal lane of lanes into folder, commits stamped:
// 'jaira logbook --all' and the web board's File away. only narrows it to the
// tickets it takes; nil takes the whole lane.
func LogbookLane(s *ticket.Store, lanes *lane.Set, folder string, only func(*ticket.Ticket) bool) (*LaneFiled, error) {
	terminal := lanes.Terminal()
	if terminal == nil {
		return nil, refuse(Invalid, "not_terminal", "this board has no terminal lane, so nothing can be finished into the logbook")
	}
	derive := DeriveCommits(s)
	filed, kept, err := s.FileLane(terminal.ID, folder, func(t *ticket.Ticket) error {
		_, err := s.StampCommits(t, derive)
		return err
	}, only)
	res := &LaneFiled{Lane: terminal.ID, Filed: filed, Kept: kept}
	// One unreadable file must not hold the rest of the cut hostage: the
	// readable tickets still leave, and the problem is reported beside them.
	if err != nil && !errors.As(err, &res.Left) {
		return nil, err
	}
	return res, nil
}

// Referencing lists the tickets that point at id, as "HANDLE (field)".
//
// Deleting something another ticket is blocked by leaves a dependency that can
// never clear, which 'jaira validate' reports as an error — so the delete is
// refused rather than quietly breaking the board it just cleaned up. 'follows'
// is reported the same way: it is not a validation error, but the chain it
// records is the answer to "why does this ticket exist".
func Referencing(s *ticket.Store, id string) ([]string, error) {
	all, err := s.List()
	if err != nil {
		// A board with one unreadable ticket can still answer this question for
		// the rest, and refusing to delete because something unrelated is
		// damaged would be its own trap.
		var pe *ticket.PartialError
		if !errors.As(err, &pe) {
			return nil, err
		}
	}
	// A rejected ticket that points at id still points at it.
	all = append(all, s.RejectedOffBoard()...)
	var out []string
	for _, o := range all {
		if o.ID == id {
			continue
		}
		if slices.Contains(o.BlockedBy, id) {
			out = append(out, ticket.Handle(o.ID)+" (blocked-by)")
		}
		if o.Follows == id {
			out = append(out, ticket.Handle(o.ID)+" (follows)")
		}
	}
	return out, nil
}

// Delete removes a ticket's file for good: the one irreversible thing this
// tool does, so it costs a moment's attention. A ticket other tickets still
// point at is refused unless force is set; without force, ask is shown the
// ticket and returns what the person typed back, which has to be its handle —
// a caller with nothing to say returns "", which deletes nothing. A forced
// delete skips both.
func Delete(s *ticket.Store, id string, force bool, ask func(*ticket.Ticket) string, check func(*ticket.Ticket) error) (t *ticket.Ticket, path string, err error) {
	if t, err = s.Load(id); err != nil {
		return nil, "", err
	}
	if err := unreferenced(s, t, force); err != nil {
		return nil, "", err
	}
	if !force {
		if err := confirmHandle(t, ask(t)); err != nil {
			return nil, "", err
		}
	}
	path, err = s.Delete(t.ID, check)
	return t, path, err
}

// unreferenced refuses a delete of a ticket others point at, unless forced.
func unreferenced(s *ticket.Store, t *ticket.Ticket, force bool) error {
	refs, err := Referencing(s, t.ID)
	if err != nil {
		return err
	}
	if len(refs) > 0 && !force {
		return refuse(Invalid, "referenced",
			"%s is still referenced by %s; delete or repair those first", ticket.Handle(t.ID), strings.Join(refs, ", "))
	}
	return nil
}

// confirmHandle checks what was typed back against the ticket's handle.
func confirmHandle(t *ticket.Ticket, typed string) error {
	handle := ticket.Handle(t.ID)
	if !strings.EqualFold(strings.TrimSpace(typed), handle) {
		return refuse(Invalid, "not_confirmed", "that is not %s; nothing was deleted", handle)
	}
	return nil
}

// RestoreFile moves an archived or logged file back onto the board, by the bare
// file name.
func RestoreFile(s *ticket.Store, name string) (src, dst string, err error) {
	src, dst, err = s.RestoreFrom(name)
	if err != nil {
		return "", "", refuse(NotFound, "not_archived", "%s", err.Error())
	}
	return src, dst, nil
}

// Restore brings a ticket back from the archive or the logbook by its id, and
// takes a rejection off it. The milestone lock covers the move, as every write
// that moves a file into a place a milestone write also reads.
func Restore(s *ticket.Store, id string) (*ticket.Ticket, error) {
	t, path, err := s.LoadAnywhere(id)
	if err != nil {
		return nil, err
	}
	// path is empty for a ticket only on its ref, as for one with no filed
	// copy under its name.
	if path == "" || s.FiledAwayIDs()[t.ID] != path {
		kind := Invalid // still on the board: restore does not apply
		if path == "" {
			kind = NotFound // there is no filed copy to restore
		}
		return nil, refuse(kind, "not_archived", "%s is not filed away", ticket.Handle(t.ID))
	}
	unlock, err := s.Lock(milestone.LockName)
	if err != nil {
		return nil, err
	}
	defer unlock()
	if _, _, err := RestoreFile(s, filepath.Base(path)); err != nil {
		return nil, err
	}
	return s.Load(t.ID)
}

// RejectResult is a ticket rejected. OnRef is true when it was written to its
// ref and no file here moved; HeldBy is the assignee a ref rejection cleared.
type RejectResult struct {
	Ticket *ticket.Ticket
	Kind   string
	Dst    string
	OnRef  bool
	HeldBy string
}

// RejectWhy is the reason a rejection carries: its whitespace squeezed to one
// line. Empty is refused — the reason is the whole point of rejecting rather
// than archiving.
func RejectWhy(why string) (string, error) {
	why, err := CleanText("the reason", why)
	if err != nil {
		return "", err
	}
	why = strings.Join(strings.Fields(why), " ")
	if why == "" {
		return "", refuse(Usage, "usage", "reject needs --why <text>: the reason is the whole point of rejecting rather than archiving")
	}
	return why, nil
}

// RejectKind refuses a kind other than wontfix and obsolete; duplicate is made
// by naming the original, which sets the kind itself, so a kind given beside
// duplicateOf is refused. It returns the kind to reject with.
func RejectKind(kind string, given bool, duplicateOf string) (string, error) {
	if duplicateOf != "" && given {
		return "", refuse(Usage, "usage", "--duplicate-of sets the kind to duplicate; drop --kind")
	}
	if !given || duplicateOf != "" {
		kind = ticket.RejectWontfix
	}
	if kind != ticket.RejectWontfix && kind != ticket.RejectObsolete {
		return "", refuse(Usage, "usage", "--kind is %s or %s, not %q", ticket.RejectWontfix, ticket.RejectObsolete, kind)
	}
	return kind, nil
}

// LoadForReject finds the ticket to reject wherever it lives: a file here, or
// only its ref. A person saying "not this" should not have to know which.
//
// Not found here, it fetches once and looks again: a ticket created in another
// clone after this one last fetched is unknown to the local refs, and "not
// found" for a ticket that exists is the wrong answer. A ticket that is already
// filed away — rejected or archived — is named as such, not as unknown.
func LoadForReject(s *ticket.Store, y *refsync.Syncer, arg string) (*ticket.Ticket, error) {
	t, err := s.Load(arg)
	var fetchErr error
	if errors.Is(err, ticket.ErrNotFound) && y != nil && y.Usable() == nil {
		if fetchErr = y.Repo.Fetch(); fetchErr == nil {
			t, err = s.Load(arg)
		}
	}
	if !errors.Is(err, ticket.ErrNotFound) {
		if err == nil && t.ReadOnly && t.Rejected.Kind != "" {
			return nil, alreadyRejected(t)
		}
		return t, err
	}
	if filed, _, ferr := s.LoadAnywhere(arg); ferr == nil {
		if filed.Rejected.Kind != "" {
			return nil, alreadyRejected(filed)
		}
		return nil, refuse(Invalid, "filed_away",
			"%s is already filed away (%s); 'jaira restore' brings it back first",
			ticket.Handle(filed.ID), filepath.Base(filed.Path))
	}
	if fetchErr != nil {
		// Not here, and the remote that might know it could not be asked:
		// "no such ticket" would be a guess.
		return nil, refuse(Failed, "no_remote",
			"%v here, and the remote could not be asked: %v\n  nothing was written; try again when the remote is reachable", err, fetchErr)
	}
	return nil, refuse(NotFound, "not_found", "%v — not on the board, not on a ref, not filed away", err)
}

func alreadyRejected(t *ticket.Ticket) error {
	return refuse(Invalid, "already_rejected", "%s is already rejected (%s by %s): %s",
		ticket.Handle(t.ID), t.Rejected.Kind, t.Rejected.By, t.Rejected.Why)
}

// Reject says why a ticket will not be done and takes it off the board: written
// onto the file and archived, or — a ticket nobody pulled here, t.ReadOnly —
// written to its ref, leaving no file in this checkout. The original of a
// duplicate is resolved before anything is stamped or written, so a wrong one
// leaves the ticket exactly as it was. why is as RejectWhy returns it.
//
// check is asked only of a rejection on the ref, of the ticket that is written.
func Reject(s *ticket.Store, y *refsync.Syncer, t *ticket.Ticket, kind, why, duplicateOf string, now time.Time, check ...func(*ticket.Ticket) error) (*RejectResult, error) {
	if duplicateOf != "" {
		orig, _, err := s.LoadAnywhere(duplicateOf)
		if errors.Is(err, ticket.ErrNotFound) {
			return nil, refuse(NotFound, "not_found", "--duplicate-of %s: no such ticket on the board or filed away", duplicateOf)
		}
		if err != nil {
			return nil, err
		}
		if orig.ID == t.ID {
			return nil, refuse(Usage, "usage", "%s cannot be a duplicate of itself", ticket.Handle(t.ID))
		}
		duplicateOf = orig.ID
	}
	if t.ReadOnly {
		return rejectOnRef(y, t, kind, why, duplicateOf, now, check...)
	}
	// Stamped before the ticket leaves the board, as archive does: a rejected
	// ticket's commits are the record of what was tried.
	_, _ = s.StampCommits(t, DeriveCommits(s))
	dst, err := s.Reject(t.ID, kind, why, duplicateOf, now)
	if err != nil {
		return nil, err
	}
	if duplicateOf != "" {
		kind = ticket.RejectDuplicate
	}
	return &RejectResult{Ticket: t, Kind: kind, Dst: dst}, nil
}

// rejectOnRef rejects a ticket that has no file here on its ref, and writes no
// file anywhere: the rejection reaches everybody with their next fetch, and no
// branch carries an archive file for a ticket nobody worked.
func rejectOnRef(y *refsync.Syncer, t *ticket.Ticket, kind, why, duplicateOf string, now time.Time, check ...func(*ticket.Ticket) error) (*RejectResult, error) {
	h := ticket.Handle(t.ID)
	got, heldBy, err := y.Reject(t.ID, kind, why, duplicateOf, now, check...)
	if errors.Is(err, refsync.ErrAlreadyRejected) {
		return nil, alreadyRejected(got)
	}
	if err != nil {
		return nil, refWriteErr(h, "rejected", "run the same command again", err)
	}
	return &RejectResult{Ticket: got, Kind: got.Rejected.Kind, OnRef: true, HeldBy: heldBy}, nil
}

// refWriteErr words what a write to the ref of ticket h met: doing is what was
// being done to it, again how to retry. Anything else passes through.
func refWriteErr(h, doing, again string, err error) error {
	switch {
	case errors.Is(err, gitref.ErrRaceLost):
		return refuse(Invalid, "race", "%s changed on the remote while it was being %s; nothing was written — %s", h, doing, again)
	case errors.Is(err, refsync.ErrUnsent):
		return refuse(Invalid, "unsent", "%s: %v", h, err)
	case errors.Is(err, refsync.ErrFileCurrent):
		return refuse(Invalid, "race", "%s was brought up to date while it was being %s; nothing was written — %s", h, doing, again)
	case errors.Is(err, ticket.ErrNotFound):
		return refuse(NotFound, "not_found", "%s: no longer on the remote; nothing was written", h)
	case errors.Is(err, gitref.ErrOffline), errors.Is(err, gitref.ErrNoRepo):
		return refuse(Failed, "no_remote",
			"%s can only be written on its ref here, and the ref could not be reached: %v\n  nothing was written; try again when the remote is reachable", h, err)
	}
	return err
}

// Members adds ticket ids to a milestone, or takes them out, in one write of
// its file. touched says which ids changed the file: a re-add of a ticket
// already there is not a write. rec records the milestone's ref (a
// *refsync.Syncer, or nil).
//
// add refuses a name that is no ticket: the line would point at nothing. rm is
// the way such a line goes again, so there a name that is no ticket is matched
// against the milestone's own lines instead, and missing lists the lines taken
// out whose ticket is gone. A ticket that is there but cannot be read is not
// gone: rm names the read error.
func Members(s *ticket.Store, rec milestone.Recorder, name string, refs []string, add bool) (ms *milestone.Milestone, touched, missing []string, err error) {
	var ids []string
	type rmName struct{ arg, id string } // id empty: no ticket answers to arg
	var names []rmName
	if add {
		if ids, err = ResolveAll(s, refs); err != nil {
			return nil, nil, nil, err
		}
	} else {
		for _, a := range refs {
			t, _, err := s.LoadAnywhere(a)
			switch {
			case err == nil:
				names = append(names, rmName{a, t.ID})
			case errors.Is(err, ticket.ErrNotFound) || errors.Is(err, ticket.ErrAmbiguous):
				names = append(names, rmName{a, ""})
			default:
				return nil, nil, nil, unreadableTicket(a, err)
			}
		}
	}
	ms, err = milestone.Edit(s.Root, s, rec, name, func(ms *milestone.Milestone) error {
		for _, n := range names {
			// A name whose ticket is no line here may still be the handle of a
			// line whose own ticket is gone: that line is what rm was asked for.
			if n.id != "" && ms.Has(n.id) {
				ids = append(ids, n.id)
				continue
			}
			id, ok := memberNamed(ms, n.arg)
			if !ok {
				if n.id != "" {
					ids = append(ids, n.id) // a ticket, just not in here
					continue
				}
				return refuse(Invalid, "no_such_ticket",
					"%q names no ticket here and no single line of milestone %q", n.arg, ms.Name)
			}
			gone, err := ticketGone(s, id)
			if err != nil {
				return unreadableTicket(ticket.Handle(id), err)
			}
			ids = append(ids, id)
			if gone && !slices.Contains(missing, id) {
				missing = append(missing, id)
			}
		}
		for _, id := range ids {
			changed := false
			if add {
				changed = ms.Add(id)
			} else {
				changed = ms.Remove(id)
			}
			if changed {
				touched = append(touched, id)
			}
		}
		return nil
	})
	return ms, touched, missing, err
}

// ticketGone says whether the ticket behind a milestone line is gone: no
// file, no ref, not filed. A ticket file that is there but cannot be read is
// not gone; its read error comes back instead. The board's index skips a file
// whose frontmatter does not parse, so such a file is found by its name, which
// starts with the id.
func ticketGone(s *ticket.Store, id string) (bool, error) {
	_, _, err := s.LoadAnywhere(id)
	if err == nil {
		return false, nil
	}
	if !errors.Is(err, ticket.ErrNotFound) {
		return false, err
	}
	paths, err := s.Paths()
	if err != nil {
		return false, err
	}
	for _, p := range paths {
		if !strings.HasPrefix(filepath.Base(p), id) {
			continue
		}
		if _, err := ticket.LoadHeader(p); err != nil {
			return false, fmt.Errorf("%s: %w", filepath.Base(p), err)
		}
		return false, fmt.Errorf("%s declares no ticket id jaira can read", filepath.Base(p))
	}
	return true, nil
}

// unreadableTicket refuses rm for a name whose ticket file is there but
// cannot be read: taking its line out as "missing" would say something untrue.
func unreadableTicket(name string, err error) error {
	return refuse(Invalid, "unreadable_ticket",
		"%q names a ticket jaira cannot read (%v) — fix the file, then run rm again", name, err)
}

// memberNamed finds the one line of ms that ref names, by full id or by
// handle, in any case. It is how rm reaches a line whose ticket is gone: the
// name finds no ticket, or finds another ticket with the same handle that is
// no line of ms.
func memberNamed(ms *milestone.Milestone, ref string) (string, bool) {
	found := ""
	for _, id := range ms.Members() {
		if strings.EqualFold(id, ref) || strings.EqualFold(ticket.Handle(id), ref) {
			if found != "" && found != id {
				return "", false
			}
			found = id
		}
	}
	return found, found != ""
}

// MembersAll puts one ticket into the milestones in add and takes it out of
// those in remove, every file under one lock: a name that does not exist or is
// filed refuses the lot before the first write (milestone.EditAll).
func MembersAll(s *ticket.Store, rec milestone.Recorder, id string, add, remove []string) error {
	return milestone.EditAll(s.Root, s, rec, slices.Concat(add, remove), func(i int, ms *milestone.Milestone) error {
		if i < len(add) {
			ms.Add(id)
		} else {
			ms.Remove(id)
		}
		return nil
	})
}

// fileableIn says what may go into the logbook: a ticket of the terminal lane
// that owes no after-done step.
func fileableIn(s *ticket.Store) func(*ticket.Ticket) error {
	return func(t *ticket.Ticket) error {
		lanes, err := BoardLanes(s, t.Board)
		if err != nil {
			return err
		}
		term := lanes.Terminal()
		if term == nil {
			return refuse(Invalid, "not_terminal",
				"no terminal lane is installed, so there is nowhere for %s to be logged from", ticket.Handle(t.ID))
		}
		if t.Status != term.ID {
			return refuse(Invalid, "not_terminal",
				"%s is in %q, not the terminal lane %q — move it there first with 'jaira move %s --to %s'",
				ticket.Handle(t.ID), t.Status, term.ID, ticket.Handle(t.ID), term.ID)
		}
		if owes := t.AfterDoneRefusal(); owes != nil {
			return refuse(Invalid, "after_done_open", "%v", owes)
		}
		return nil
	}
}

// The three ways off the board for the web page, which also offers them for a
// ticket that has no current file here: no file, or one older than its ref. A
// current file goes the way of Archive, Logbook and Delete. check says whether
// the ticket is the one the person was shown; it is asked of the ticket that is
// written or deleted.

// FiledRef is a ticket filed from its ref. Old is the old file that left
// tickets/ for it.
type FiledRef struct {
	Ticket *ticket.Ticket
	Old    refsync.OldFile
}

// ArchiveAnywhere is Archive wherever the ticket is written. derive finds its
// commits.
func ArchiveAnywhere(s *ticket.Store, y *refsync.Syncer, id string, derive func(*ticket.Ticket) []string, check func(*ticket.Ticket) error) (*FiledRef, error) {
	cur, current, err := hasCurrentFile(s, id)
	if err != nil {
		return nil, err
	}
	if current {
		// shortcut: a file is checked before the write, not inside it, so a
		// command run in the milliseconds between still wins; give
		// Store.Archive a check if that bites.
		if err := check(cur); err != nil {
			return nil, err
		}
		_, _, err := Archive(s, cur.ID)
		return &FiledRef{}, err
	}
	return fileRef(s, y, cur.ID, "archived", s.ArchiveDir(), derive, check)
}

// LogbookAnywhere is Logbook wherever the ticket is written.
func LogbookAnywhere(s *ticket.Store, y *refsync.Syncer, id, folder string, derive func(*ticket.Ticket) []string, check func(*ticket.Ticket) error) (*FiledRef, error) {
	cur, current, err := hasCurrentFile(s, id)
	if err != nil {
		return nil, err
	}
	if current {
		// shortcut: as in ArchiveAnywhere.
		if err := check(cur); err != nil {
			return nil, err
		}
		_, err := Logbook(s, cur.ID, folder)
		return &FiledRef{}, err
	}
	fileable := fileableIn(s)
	return fileRef(s, y, cur.ID, "filed away", filepath.Join(s.LogbookDir(), filepath.Base(folder)), derive, func(t *ticket.Ticket) error {
		if err := check(t); err != nil {
			return err
		}
		return fileable(t)
	})
}

// fileRef files a ticket with no current file: its commits go onto the ref,
// then the bytes the ref took go into dir.
func fileRef(s *ticket.Store, y *refsync.Syncer, id, doing, dir string, derive func(*ticket.Ticket) []string, check func(*ticket.Ticket) error) (*FiledRef, error) {
	h := ticket.Handle(id)
	t, _, err := Write(s, y, id, "", doing, "press again", func(t *ticket.Ticket) error {
		if err := check(t); err != nil {
			return err
		}
		// Asked before the write: refused after it, the ticket would stand on
		// the ref with a change and no filed copy.
		if path, ok := s.FiledAwayIDs()[t.ID]; ok {
			return refuse(Invalid, "filed_away", "%s is already filed away (%s); nothing was written", h, filepath.Base(path))
		}
		if _, err := os.Lstat(filepath.Join(dir, ticket.Filename(t.ID, t.Title))); err == nil {
			return refuse(Invalid, "filed_away", "%s already exists; nothing was written", ticket.Filename(t.ID, t.Title))
		}
		return t.Doc().SetList(ticket.FieldCommits, ticket.MergeCommits(derive(t), t.Commits))
	})
	if err != nil {
		return nil, err
	}
	dst, old, err := y.FileCopy(t, dir)
	if err != nil && dst != "" {
		return &FiledRef{Ticket: t, Old: old}, refuse(Failed, "old_file_left",
			"%s is %s, but its old file %s is still there: remove it by hand (%v).", h, doing, old.Path, errors.Unwrap(err))
	}
	if err != nil {
		return nil, refuse(Failed, "not_filed", "%s is not %s: %v\n  it stays on the board; only its list of commits on the ref is newer", h, doing, err)
	}
	return &FiledRef{Ticket: t, Old: old}, nil
}

// DeleteAnywhere is Delete, without force, wherever the ticket is written:
// confirm is the handle typed back.
func DeleteAnywhere(s *ticket.Store, y *refsync.Syncer, id, confirm string, check func(*ticket.Ticket) error) (*refsync.Removed, error) {
	cur, current, err := hasCurrentFile(s, id)
	if err != nil {
		return nil, err
	}
	if current {
		_, _, err := Delete(s, cur.ID, false, func(*ticket.Ticket) string { return confirm }, check)
		return &refsync.Removed{}, err
	}
	res, err := y.Remove(cur.ID, func(t *ticket.Ticket) error {
		if t.Rejected.Kind != "" {
			return alreadyRejected(t)
		}
		// Asked after the fetch, which may have brought a ticket that points
		// here.
		if err := unreferenced(s, t, false); err != nil {
			return err
		}
		if err := confirmHandle(t, confirm); err != nil {
			return err
		}
		return check(t)
	})
	return res, refWriteErr(ticket.Handle(cur.ID), "deleted", "press again", err)
}

// RestoreAnywhere is Restore for the web page: a filed copy made off a ref
// alone is removed instead of moved, so that undoing leaves no ticket file.
func RestoreAnywhere(s *ticket.Store, y *refsync.Syncer, id string) error {
	if t, path, err := s.LoadAnywhere(id); err == nil && path != "" && s.FiledAwayIDs()[t.ID] == path && t.Rejected.Kind == "" {
		if dropped, err := y.DropCopy(t.ID, path); err != nil || dropped {
			return err
		}
	}
	_, err := Restore(s, id)
	return err
}
