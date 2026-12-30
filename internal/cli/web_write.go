package cli

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
	coreidentity "github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/tag"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// Form offers the tags 'jaira tags' lists and everybody the board knows: the
// people list, whoever wrote or holds one of its tickets, and the person at
// this computer, each under one name.
func (w *webSource) Form(board string) (web.Form, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	lanes, err := lane.Load(w.s.Root)
	if err != nil {
		return web.Form{}, err
	}
	all, err := w.s.List()
	var pe *ticket.PartialError
	if err != nil && !errors.As(err, &pe) {
		return web.Form{}, err
	}
	reg, err := tag.Load(w.s.Root)
	if err != nil {
		return web.Form{}, err
	}
	// Where makeTicket puts it: a template may name the board.
	if board == "" {
		_, tpl, _, _ := templateBody(w.s, "")
		board = tpl[ticket.FieldBoard]
	}
	target, err := boardLanes(w.s, board)
	if err != nil {
		return web.Form{}, webRefusal(err)
	}
	out := web.Form{Lane: target.NewTicketLane()}
	for _, r := range countTags(all, lanes, reg) {
		out.Tags = append(out.Tags, r.name)
	}
	who := coreidentity.People(w.s.Root)
	names := []string{coreidentity.Current(w.s.Root)}
	for _, p := range who.Sorted() {
		names = append(names, p.Name)
	}
	for _, t := range all {
		names = append(names, t.Creator, t.Assignee)
	}
	seen := map[string]bool{"": true}
	for _, n := range names {
		n = who.Canonical(n)
		if key := strings.ToLower(n); !seen[key] {
			seen[key] = true
			out.People = append(out.People, n)
		}
	}
	slices.SortFunc(out.People, func(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) })
	return out, nil
}

// CreateTicket makes the ticket with the call 'jaira create' makes, and sends
// it the way that does: taken by the remote it lives on its ref, refused it
// keeps its file and stays queued. It lands on the board the page shows, or,
// with all of them shown, on today's or the one a template names. It follows
// nothing: the branch this checkout is on says nothing about what somebody
// writes in a browser.
func (w *webSource) CreateTicket(in web.NewTicket) (web.Created, error) {
	c, warning, err := w.create(in)
	if err != nil {
		return web.Created{}, err
	}
	t := c.Ticket
	out := web.Created{ID: t.ID, Handle: ticket.Handle(t.ID), Warning: warning}
	// Outside w.mu, as every push: a slow remote must not hold up the page.
	w.pushing.Lock()
	defer w.pushing.Unlock()
	if w.refs.Usable() != nil {
		out.Local = true
	} else if onRef, why := newOnRef(w.refs, t); onRef && why == nil {
		out.Push = w.queued("")
	} else if errors.As(why, new(*fs.PathError)) { // sent, and its file here would not go
		out.Warning = why.Error()
	} else {
		out.Sending = unsent(why)
	}
	firePlugins("create", w.s, t, "", c.Lanes, coreidentity.People(w.s.Root).Canonical)
	return out, nil
}

func (w *webSource) create(in web.NewTicket) (c *madeTicket, warning string, err error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.actAsNow()
	c, err = makeTicket(w.s, coreidentity.People(w.s.Root), newTicket{
		Title: in.Title, Goal: in.Goal, Context: in.Context, DoD: in.DoD, Tags: in.Tags, Assignee: in.Assignee, Follows: followsNone,
		Board: in.Board, BoardGiven: in.Board != "",
	}, time.Now())
	if c == nil {
		return nil, "", webRefusal(err)
	}
	if err != nil {
		// Answered as made, or the person would make it a second time.
		warning = err.Error()
	}
	return c, warning, nil
}

// unsent is the answer for a write that is safe here and that the remote did
// not take, without the "the write is ..." around the reason.
func unsent(why error) web.Sending {
	why = cmp.Or(errors.Unwrap(why), why)
	return web.Sending{Unsent: forPage(why), Push: why}
}

// forPage is err without the name of the package it comes from.
func forPage(err error) string { return strings.TrimPrefix(err.Error(), "gitref: ") }

// SetAssignee makes the change 'jaira set <id> assignee=<name>' makes. For a
// ticket with no file here it goes straight to the remote, so the page can answer
// with what the remote said instead of a write that waits.
func (w *webSource) SetAssignee(id, assignee, was string, isByPerson bool) (web.Sending, error) {
	w.mu.Lock()
	w.actAsNow()
	who := coreidentity.People(w.s.Root)
	var lanes *lane.Set
	var landed string
	set := fieldChange(w.s, who, []string{ticket.FieldAssignee + "=" + assignee}, false, "", &landed)
	mayTake := keepsOwner(w.s, func() bool { return isByPerson })
	// Every check is in here, because the ticket this runs on is the one that
	// is written: what the page loaded may be from before the last fetch.
	change := func(t *ticket.Ticket) (err error) {
		if t.Rejected.Kind != "" {
			return fmt.Errorf("%s is rejected: %w", ticket.Handle(t.ID), web.ErrConflict)
		}
		if lanes, err = writableLanes(w.s, t); err != nil {
			return err
		}
		if now := who.Canonical(t.Assignee); !strings.EqualFold(now, who.Canonical(was)) {
			return fmt.Errorf("%s belongs to %s since you opened it; open it again: %w", ticket.Handle(t.ID), cmp.Or(now, "nobody"), web.ErrConflict)
		}
		if err := mayTake(t.Assignee, who.Canonical(assignee)); err != nil {
			return err
		}
		return set(t)
	}
	t, err := w.s.Load(id)
	onRef := err == nil && t.RefOnly
	if err == nil && !onRef {
		if t, err = w.s.Mutate(t.ID, change); err == nil {
			t, err = w.s.Mutate(t.ID, refreshReady)
		}
	}
	w.mu.Unlock()
	if err != nil {
		return web.Sending{}, webRefusal(err)
	}
	// Outside w.mu, as every push: a slow remote must not hold up the page.
	w.pushing.Lock()
	defer w.pushing.Unlock()
	var out web.Sending
	switch {
	case onRef:
		t, err = w.refs.Rewrite(t.ID, func(t *ticket.Ticket) error {
			if err := change(t); err != nil {
				return err
			}
			now, err := ticket.Decode(t.Doc(), "")
			if err != nil {
				return err
			}
			return refreshReady(now)
		})
		if err != nil {
			return web.Sending{}, webRefusal(err)
		}
		out.Push = w.flush() // of other writes: this one is there
	case w.refs.Usable() != nil:
		out.Local = true
	default:
		if err := sendFile(w.refs, t); errors.Is(err, gitref.ErrRaceLost) {
			return web.Sending{}, webRefusal(err)
		} else if err != nil {
			out = unsent(err)
		} else {
			out.Push = w.queued("")
		}
	}
	firePlugins("set", w.s, t, "", lanes, who.Canonical)
	return out, nil
}

// webRefusal gives a refusal of the calls above the status the page answers
// it with; any other error passes through.
func webRefusal(err error) error {
	var coded *codedError
	switch {
	case errors.As(err, &coded) && coded.code == ExitUsage:
		return fmt.Errorf("%w: %w", err, web.ErrInvalid)
	case errors.As(err, &coded), errors.Is(err, ticket.ErrStale), errors.Is(err, refsync.ErrUnsent),
		errors.Is(err, ticket.ErrRejected), errors.Is(err, ticket.ErrMoved), errors.Is(err, ticket.ErrChanged):
		return fmt.Errorf("%w: %w", err, web.ErrConflict)
	case errors.Is(err, gitref.ErrRaceLost):
		return fmt.Errorf("somebody else changed the ticket at the same moment; open it again: %w", web.ErrConflict)
	case errors.Is(err, ticket.ErrNotFound):
		return fmt.Errorf("%w: %w", err, web.ErrNotFound)
	case errors.Is(err, gitref.ErrDenied), errors.Is(err, gitref.ErrOffline), errors.Is(err, gitref.ErrRefused):
		return fmt.Errorf("%s: %w", forPage(err), web.ErrRemote)
	}
	return err
}
