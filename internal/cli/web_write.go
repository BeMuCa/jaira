package cli

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/edit"
	"github.com/BeMuCa/jaira/core/gate"
	"github.com/BeMuCa/jaira/core/gitref"
	coreidentity "github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/milestone"
	"github.com/BeMuCa/jaira/core/move"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/tag"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// The ticket writes of the page. Every one is a call into core/edit, the same
// function the command and the terminal board call, so a rule lives once; what
// is here is who the write is made as, the lock that serialises the page's
// requests, and the status each refusal is answered with.

// webErr answers a core refusal as the status it deserves: a malformed request
// is 400, a ticket or milestone that is not there 404, a rule of the board 409,
// and a ticket the file layer says is behind its ref, on its ref only or named
// by an ambiguous prefix 409 as well.
func webErr(err error) error {
	var r *edit.Refusal
	var no *gate.NotCreated
	var fe *milestone.FiledError
	var amb *milestone.AmbiguousError
	switch {
	case err == nil:
		return nil
	case errors.As(err, &r):
		switch r.Kind {
		case edit.Usage:
			return fmt.Errorf("%w: %w", err, web.ErrInvalid)
		case edit.NotFound:
			return fmt.Errorf("%w: %w", err, web.ErrNotFound)
		case edit.Invalid:
			return fmt.Errorf("%w: %w", err, web.ErrConflict)
		}
		return err
	case errors.As(err, &no):
		return fmt.Errorf("%w: %w", err, web.ErrConflict)
	case errors.Is(err, move.ErrElsewhere):
		return fmt.Errorf("%w: %w", err, web.ErrConflict)
	case errors.Is(err, ticket.ErrNotFound):
		return fmt.Errorf("%w: %w", err, web.ErrNotFound)
	case errors.Is(err, gitref.ErrDenied), errors.Is(err, gitref.ErrRefused),
		errors.Is(err, ticket.ErrStale), errors.Is(err, ticket.ErrOnRefOnly), errors.Is(err, ticket.ErrAmbiguous),
		errors.Is(err, ticket.ErrLeftBehind),
		errors.As(err, &fe), errors.As(err, &amb):
		return fmt.Errorf("%w: %w", err, web.ErrConflict)
	}
	return err
}

func invalid(format string, args ...any) error {
	return fmt.Errorf("%s: %w", fmt.Sprintf(format, args...), web.ErrInvalid)
}

// begin takes the lock every write holds and settles who it is made as.
func (w *webSource) begin() func() {
	w.mu.Lock()
	w.actAsNow()
	w.late.wrote = nil
	return w.mu.Unlock
}

func (w *webSource) CreateTicket(in web.TicketInput) (string, web.Written, error) {
	defer w.begin()()
	c, err := edit.Create(w.s, coreidentity.People(w.root), edit.Spec{
		Title: in.Title, Goal: in.Goal, Context: in.Context, Assignee: in.Assignee, Creator: w.s.Actor,
		Lane: in.Lane, Board: in.Board, DoD: in.DoD, Tags: in.Tags, Follows: in.Follows,
	}, time.Now())
	// A ticket beside the error is in its file: it is answered as made, so that
	// nobody makes it a second time. The queueing is not among those errors,
	// lateRecorder keeps it.
	if c == nil {
		return "", nil, webErr(err)
	}
	if err != nil {
		w.late.warn(c.Ticket.ID, fmt.Sprintf("%s is created, but a later step failed: %v. Open it and check its fields and tags.", ticket.Handle(c.Ticket.ID), err))
	}
	return c.Ticket.ID, w.written(c.Ticket), w.saved(nil)
}

func (w *webSource) PatchTicket(id string, p web.TicketPatch) (web.Written, error) {
	defer w.begin()()
	var as []edit.Assignment
	for _, f := range []struct {
		field string
		v     *string
	}{
		{ticket.FieldTitle, p.Title}, {ticket.FieldGoal, p.Goal}, {ticket.FieldContext, p.Context},
		{ticket.FieldAssignee, p.Assignee}, {ticket.FieldModelTier, p.Tier}, {ticket.FieldQuestion, p.Question},
		{ticket.FieldMode, p.Mode}, {ticket.FieldBlockedReason, p.WaitingOn},
	} {
		if f.v != nil {
			as = append(as, edit.Assignment{Key: f.field, Value: *f.v})
		}
	}
	if len(as) == 0 && p.Body == nil {
		return nil, invalid("nothing to change")
	}
	// One write: a field or the body refused leaves the ticket as it was.
	change, err := edit.PatchChange(w.s, coreidentity.People(w.root), as, p.Body)
	if err != nil {
		return nil, webErr(err)
	}
	t, err := w.write(id, p.Version, "changed", change)
	if err != nil {
		return nil, err
	}
	return w.written(t), w.saved(nil)
}

// SetAssignee is PatchTicket's assignee write for a phone: was is who its page
// showed, and somebody else by now is refused. It holds w.mu over the network
// trip of a ref-only ticket, as Reject does.
func (w *webSource) SetAssignee(id, assignee, was string) error {
	defer w.begin()()
	_, _, err := edit.Assign(w.s, w.y, coreidentity.People(w.root), id, assignee, &was, "")
	if t, lerr := w.s.Load(id); lerr == nil && err != nil {
		err = pageErr(t, err)
	}
	return w.saved(webErr(err))
}

func (w *webSource) AddNote(id string, n web.NoteInput) (*web.Noted, error) {
	defer w.begin()()
	change, err := edit.NoteChange(n.Text, w.s.Actor, time.Now(), func(t *ticket.Ticket) error {
		if err := move.CheckFrom(t, n.From); err != nil {
			return err
		}
		// An answer is a decision. Path is "" only on a ticket read off its
		// ref to be written there.
		if n.Answers != "" && n.Version == "" && t.Path == "" {
			return unread(t)
		}
		if err := edit.CheckVersion(t, n.Version); err != nil {
			return err
		}
		return move.Answered(t, n.Answers)
	})
	if err != nil {
		return nil, w.saved(webErr(err))
	}
	if n.Answers != "" {
		if t, err := w.s.Load(id); err == nil {
			if err := w.unseen(t); err != nil {
				return nil, w.saved(err)
			}
		}
	}
	return w.noted(id, "noted", change)
}

// write is a write on the file or, where that is missing or old, on the ref,
// answering the ticket it left. ifVersion is Write's; a refusal is worded for
// the page.
func (w *webSource) write(id, ifVersion, doing string, change func(*ticket.Ticket) error) (*ticket.Ticket, error) {
	t, _, err := edit.Write(w.s, w.y, id, ifVersion, doing, "press again", change)
	if err != nil {
		if was, lerr := w.s.Load(id); lerr == nil {
			err = pageErr(was, err)
		}
		return nil, w.saved(webErr(err))
	}
	return t, nil
}

// noted is write answered with the version it was applied to and the one it
// left: a write on a ref fetches first, so it may be applied to a state the
// page never read.
func (w *webSource) noted(id, doing string, change func(*ticket.Ticket) error) (*web.Noted, error) {
	var n web.Noted
	t, err := w.write(id, "", doing, func(t *ticket.Ticket) error {
		// Read inside the write, off the ticket that is written, and before
		// change touches it.
		n.From = t.Version()
		return change(t)
	})
	if err != nil {
		return nil, err
	}
	n.To = t.Version()
	return &n, w.saved(nil)
}

func (w *webSource) SetItem(id string, n int, e web.ItemEdit) (web.Written, error) {
	defer w.begin()()
	sec, ok := edit.Section(e.Section)
	if !ok {
		return nil, invalid("section is dod, plan or after-done, not %q", e.Section)
	}
	ie := edit.ItemEdit{Text: e.Text, Proof: e.Proof}
	if e.State != nil {
		st, ok := map[string]ticket.State{
			"todo": ticket.StateTodo, "doing": ticket.StateDoing, "done": ticket.StateDone, "superseded": ticket.StateSuperseded,
		}[*e.State]
		if !ok {
			return nil, invalid("state is todo, doing, done or superseded, not %q", *e.State)
		}
		ie.State = &st
	}
	if ie.State == nil && e.Text == "" && e.Proof == "" {
		return nil, invalid("nothing to change: give a state, a text or a proof")
	}
	change, err := edit.ChecklistChange(w.s, sec, n, ie)
	if err != nil {
		return nil, webErr(err)
	}
	t, err := w.write(id, e.Version, "changed", change)
	if err != nil {
		return nil, err
	}
	return w.written(t), w.saved(nil)
}

func (w *webSource) AddItems(id string, a web.ItemsAdd) (*web.Noted, error) {
	defer w.begin()()
	sec, ok := edit.Section(a.Section)
	if !ok {
		return nil, invalid("section is dod, plan or after-done, not %q", a.Section)
	}
	if len(a.Items) == 0 {
		return nil, invalid("no items to add")
	}
	change, err := edit.AddItemsChange(w.s, sec, a.Items)
	if err != nil {
		return nil, webErr(err)
	}
	return w.noted(id, "changed", change)
}

func (w *webSource) SetTags(id string, add, remove []string) (*web.Noted, error) {
	defer w.begin()()
	if len(add)+len(remove) == 0 {
		return nil, invalid("nothing to change: name tags to add or remove")
	}
	names, _, change, err := edit.TagChange(w.s, add, remove)
	if err != nil {
		return nil, webErr(err)
	}
	// The ticket takes the tag first: a refused one puts no name in the list.
	var tagged string
	n, err := w.noted(id, "tagged", func(t *ticket.Ticket) error {
		tagged = t.ID
		return change(t)
	})
	if n == nil {
		return nil, err
	}
	// The tags are on the ticket, so this is no failure (as CreateTicket).
	if _, _, terr := tag.Register(w.s, names, -1); terr != nil {
		w.late.warn(tagged, fmt.Sprintf("%s has its tags, but a later step failed: %v. Fix that, then take the added tag off and put it on again: that puts it into the tag list.", ticket.Handle(tagged), terr))
		err = w.saved(nil)
	}
	return n, err
}

// SetMilestones is 'jaira milestone add' and 'rm' for one ticket: a ticket may
// sit in several milestones, so naming one never drops the others.
func (w *webSource) SetMilestones(id string, add, remove []string) error {
	defer w.begin()()
	if len(add)+len(remove) == 0 {
		return invalid("nothing to change: name milestones to add or remove")
	}
	t, _, err := w.s.LoadAnywhere(id)
	if err != nil {
		return webErr(err)
	}
	trim := func(names []string) ([]string, error) {
		out := make([]string, len(names))
		for i, name := range names {
			out[i] = strings.TrimSpace(name)
			if _, _, err := milestone.NormalizeName(out[i]); err != nil {
				return nil, invalid("%v", err)
			}
		}
		return out, nil
	}
	add, err = trim(add)
	if err != nil {
		return err
	}
	if remove, err = trim(remove); err != nil {
		return err
	}
	// The names are looked up and written under one milestone lock, so a
	// request naming one that does not exist (or was filed meanwhile) changes
	// nothing. A ref that could not be queued is no refusal (msDone).
	return w.msDone(edit.MembersAll(w.s, w.late, t.ID, add, remove))
}

// session is who a claim from the page is made as: the page has no shell, so
// the person's name stands for it.
func (w *webSource) session() string { return "web:" + w.s.Actor }

// Claim and Release judge inside the write, of the ticket that is written. Like
// Reject they hold w.mu over the network trip of a ticket on its ref.
func (w *webSource) Claim(id string) (*web.Noted, error) {
	defer w.begin()()
	return w.noted(id, "claimed", edit.ClaimChange(w.session(), false, time.Now()))
}

func (w *webSource) Release(id string) (*web.Noted, error) {
	defer w.begin()()
	return w.noted(id, "released", edit.ReleaseChange(w.session()))
}

// Reject holds w.mu across its network round trip (the fetch for a ticket that
// is only on a ref, the push of its ref) on purpose: w.mu is also what keeps
// actAsNow from renaming the actor under a write in flight, and one rejection
// of a ref-only ticket is rare enough that a slow remote stalling the board for
// its length is the lesser harm. Only that case reaches the network.
func (w *webSource) Reject(id string, r web.Reject) error {
	defer w.begin()()
	why, err := edit.RejectWhy(r.Why)
	if err != nil {
		return webErr(err)
	}
	kind, err := edit.RejectKind(r.Kind, r.Kind != "", r.DuplicateOf)
	if err != nil {
		return webErr(err)
	}
	t, err := edit.LoadForReject(w.s, w.y, id)
	if err != nil {
		return webErr(err)
	}
	if err := w.unseen(t); err != nil {
		return w.saved(err)
	}
	// A file older than its ref is judged as the page shows it and rejected on
	// the ref, like a ticket with no file here.
	if n := w.s.Newest(t); n.BehindRef {
		n.ReadOnly = true
		t = n
	}
	// shortcut: a file is checked before the write, not inside it, so a command
	// run in the milliseconds between still wins; give Store.Reject a check if
	// that bites.
	check := func(t *ticket.Ticket) error {
		if err := move.CheckFrom(t, r.From); err != nil {
			return err
		}
		return edit.CheckVersion(t, r.Version)
	}
	if err := check(t); err != nil {
		return webErr(err)
	}
	// On a ref it is asked again of the ticket that is written, after the fetch,
	// and the commits go into that same write: the store stamps them on a file.
	_, err = edit.Reject(w.s, w.y, t, kind, why, r.DuplicateOf, time.Now(), func(cur *ticket.Ticket) error {
		if r.Version == "" {
			return unread(cur)
		}
		if err := check(cur); err != nil {
			return err
		}
		commits := w.inOwnTree(gate.Env{}, nil).DeriveCommits(cur)
		return cur.Doc().SetList(ticket.FieldCommits, ticket.MergeCommits(commits, cur.Commits))
	})
	return w.saved(webErr(pageErr(t, err)))
}

// filing judges the ticket an Archive, File away or Delete takes: it has to be
// the one the person was shown. Path is "" only on a ticket read off its ref,
// where a version has to be named.
func (w *webSource) filing(f web.Filing) func(*ticket.Ticket) error {
	return func(t *ticket.Ticket) error {
		if err := move.CheckFrom(t, f.From); err != nil {
			return err
		}
		if t.Path == "" {
			if f.Version == "" {
				return unread(t)
			}
		} else if err := w.unseen(t); err != nil {
			return err
		}
		return edit.CheckVersion(t, f.Version)
	}
}

// leftOld says where the copy of an old file is that held more than its ref
// ever did.
func (w *webSource) leftOld(id string, old refsync.OldFile) {
	if old.Unsent {
		w.late.warn(id, fmt.Sprintf("%s: its file here held changes the ticket on the remote never had; a copy is in %s.", ticket.Handle(id), old.Kept))
	}
}

func (w *webSource) Archive(id string, f web.Filing) error {
	defer w.begin()()
	res, err := edit.ArchiveAnywhere(w.s, w.y, id, w.inOwnTree(gate.Env{}, nil).DeriveCommits, w.filing(f))
	return w.filed(id, res, err)
}

// filed is what an Archive or File away answers.
func (w *webSource) filed(id string, res *edit.FiledRef, err error) error {
	if res != nil && res.Ticket != nil {
		w.leftOld(res.Ticket.ID, res.Old)
		// Filed all the same: a warning on a write that stands, not a refusal.
		if err != nil {
			w.late.warn(res.Ticket.ID, err.Error())
			err = nil
		}
	}
	if err != nil {
		if t, lerr := w.s.Load(id); lerr == nil {
			err = pageErr(t, err)
		}
		return w.saved(webErr(err))
	}
	return w.saved(nil)
}

func (w *webSource) Restore(id string) error {
	defer w.begin()()
	return webErr(edit.RestoreAnywhere(w.s, w.y, id))
}

func (w *webSource) Logbook(id string, f web.Filing) error {
	defer w.begin()()
	res, err := edit.LogbookAnywhere(w.s, w.y, id, coreidentity.LogbookFolder(w.s.Actor, time.Now()), w.inOwnTree(gate.Env{}, nil).DeriveCommits, w.filing(f))
	return w.filed(id, res, err)
}

func (w *webSource) Delete(id, confirm string, f web.Filing) error {
	defer w.begin()()
	// Loaded first: after the delete there is nothing left to word it from.
	t, lerr := w.s.Load(id)
	res, err := edit.DeleteAnywhere(w.s, w.y, id, confirm, w.filing(f))
	if res != nil && res.Ticket != nil {
		w.leftOld(res.Ticket.ID, res.Old)
	}
	if err != nil && lerr == nil {
		err = pageErr(t, err)
	}
	return w.saved(webErr(err))
}
