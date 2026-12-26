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
func (w *webSource) Form() (web.Form, error) {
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
	out := web.Form{Lane: lanes.NewTicketLane()}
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
// keeps its file and stays queued. It lands on today's board and follows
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
	} else if onRef, why := fileOnRefOnly(w.refs, t); !onRef {
		if errors.As(why, new(*fs.PathError)) { // sent, and its file here would not go
			out.Warning = why.Error()
		} else {
			out.Push = cmp.Or(errors.Unwrap(why), why) // without "the write is ..."
			out.Unsent = out.Push.Error()
		}
	} else {
		out.Push = w.queued("")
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

// SetAssignee makes the change 'jaira set <id> assignee=<name>' makes. That
// command wants the ticket as a file here; most open tickets are on their ref
// only, and somebody without a terminal cannot pull one, so there the same
// change is written to the ref.
func (w *webSource) SetAssignee(id, assignee, was string) error {
	w.mu.Lock()
	w.actAsNow()
	t, lanes, err := w.assignable(id)
	who := coreidentity.People(w.s.Root)
	var landed string
	set := fieldChange(w.s, who, []string{ticket.FieldAssignee + "=" + assignee}, false, &landed)
	change := func(t *ticket.Ticket) error {
		if now := who.Canonical(t.Assignee); !strings.EqualFold(now, who.Canonical(was)) {
			return fmt.Errorf("%s belongs to %s since you opened it; open it again: %w", ticket.Handle(t.ID), cmp.Or(now, "nobody"), web.ErrConflict)
		}
		return set(t)
	}
	if err == nil && !t.ReadOnly {
		if t, err = w.s.Mutate(t.ID, change); err == nil {
			t, err = w.s.Mutate(t.ID, refreshReady)
		}
	}
	w.mu.Unlock()
	if err != nil {
		return webRefusal(err)
	}
	// Outside w.mu, as every push: a slow remote must not hold up the page.
	w.pushing.Lock()
	defer w.pushing.Unlock()
	if t.ReadOnly {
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
			return webRefusal(err)
		}
	}
	firePlugins("set", w.s, t, "", lanes, who.Canonical)
	return nil
}

// assignable is the ticket id names and its lanes, or why it cannot be given to
// anybody.
func (w *webSource) assignable(id string) (*ticket.Ticket, *lane.Set, error) {
	t, err := w.s.Load(id)
	if err != nil {
		return nil, nil, err
	}
	if t.Rejected.Kind != "" {
		return nil, nil, fmt.Errorf("%s is rejected: %w", ticket.Handle(t.ID), web.ErrConflict)
	}
	lanes, err := writableLanes(w.s, t)
	return t, lanes, err
}

// webRefusal gives a refusal of the calls above the status the page answers
// it with; any other error passes through.
func webRefusal(err error) error {
	var coded *codedError
	switch {
	case errors.As(err, &coded) && coded.code == ExitUsage:
		return fmt.Errorf("%w: %w", err, web.ErrInvalid)
	case errors.As(err, &coded), errors.Is(err, ticket.ErrStale), errors.Is(err, refsync.ErrUnsent):
		return fmt.Errorf("%w: %w", err, web.ErrConflict)
	case errors.Is(err, gitref.ErrRaceLost):
		return fmt.Errorf("somebody else changed the ticket at the same moment; open it again: %w", web.ErrConflict)
	case errors.Is(err, ticket.ErrNotFound):
		return fmt.Errorf("%w: %w", err, web.ErrNotFound)
	case errors.Is(err, gitref.ErrDenied), errors.Is(err, gitref.ErrOffline), errors.Is(err, refsync.ErrRefused):
		return fmt.Errorf("%w: %w", err, web.ErrRemote)
	}
	return err
}
