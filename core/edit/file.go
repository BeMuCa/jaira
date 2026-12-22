package edit

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/gitrepo"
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
	fileable := func(t *ticket.Ticket) error {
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
//
// A version, the Ticket.Version the caller last read, refuses the delete when
// the ticket was written since: under the ticket's lock, so no write can land
// between the look and the removal. "" does not look.
func Delete(s *ticket.Store, id, version string, force bool, ask func(*ticket.Ticket) string) (t *ticket.Ticket, path string, err error) {
	if t, err = s.Load(id); err != nil {
		return nil, "", err
	}
	handle := ticket.Handle(t.ID)
	refs, err := Referencing(s, t.ID)
	if err != nil {
		return nil, "", err
	}
	if len(refs) > 0 && !force {
		return nil, "", refuse(Invalid, "referenced",
			"%s is still referenced by %s; delete or repair those first, or pass --force", handle, strings.Join(refs, ", "))
	}
	if !force {
		if err := ConfirmHandle(t, ask(t)); err != nil {
			return nil, "", err
		}
	}
	var unchanged func(*ticket.Ticket) error
	if version != "" {
		unchanged = func(now *ticket.Ticket) error {
			if s.Newest(now).Version() != version {
				return refuse(Invalid, "changed", "%s was changed since; it is kept", handle)
			}
			return nil
		}
	}
	path, err = s.Delete(t.ID, unchanged)
	return t, path, err
}

// ConfirmHandle checks what was typed back against the ticket's handle.
func ConfirmHandle(t *ticket.Ticket, typed string) error {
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
	if s.FiledAwayIDs()[t.ID] != path {
		return nil, refuse(Invalid, "not_archived", "%s is not filed away", ticket.Handle(t.ID))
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
func Reject(s *ticket.Store, y *refsync.Syncer, t *ticket.Ticket, kind, why, duplicateOf string, now time.Time) (*RejectResult, error) {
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
		return rejectOnRef(y, t, kind, why, duplicateOf, now)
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
func rejectOnRef(y *refsync.Syncer, t *ticket.Ticket, kind, why, duplicateOf string, now time.Time) (*RejectResult, error) {
	h := ticket.Handle(t.ID)
	got, heldBy, err := y.Reject(t.ID, kind, why, duplicateOf, now)
	switch {
	case errors.Is(err, refsync.ErrAlreadyRejected):
		return nil, alreadyRejected(got)
	case errors.Is(err, gitref.ErrRaceLost):
		return nil, refuse(Invalid, "race", "%s changed on the remote while it was being rejected; nothing was written — run the same command again", h)
	case errors.Is(err, refsync.ErrUnsent):
		return nil, refuse(Invalid, "unsent", "%s: %v", h, err)
	case errors.Is(err, ticket.ErrNotFound):
		return nil, refuse(NotFound, "not_found", "%s: no longer on the remote; nothing was written", h)
	case errors.Is(err, gitref.ErrOffline), errors.Is(err, gitref.ErrNoRepo):
		return nil, refuse(Failed, "no_remote",
			"%s lives only on its ref, and the ref could not be reached: %v\n  nothing was written; try again when the remote is reachable", h, err)
	case err != nil:
		return nil, err
	}
	return &RejectResult{Ticket: got, Kind: got.Rejected.Kind, OnRef: true, HeldBy: heldBy}, nil
}

// Members adds ticket ids to a milestone, or takes them out, in one write of
// its file. Each id is resolved first — a line pointing at no ticket is a dead
// line that looks like a plan — and touched says which ids changed the file: a
// re-add of a ticket already there is not a write. rec records the milestone's
// ref (a *refsync.Syncer, or nil).
func Members(s *ticket.Store, rec milestone.Recorder, name string, refs []string, add bool) (ms *milestone.Milestone, touched []string, err error) {
	ids, err := ResolveAll(s, refs)
	if err != nil {
		return nil, nil, err
	}
	ms, err = milestone.Edit(s.Root, s, rec, name, func(ms *milestone.Milestone) error {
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
	return ms, touched, err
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
