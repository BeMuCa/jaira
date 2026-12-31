package cli

import (
	"errors"
	"os"
	"sort"
	"strings"

	"github.com/BeMuCa/jaira/core/ticket"
)

// maxSuggested is how many open tickets may carry the suggest mark at once. A
// mark every ticket has says nothing, so the next one is refused until one is
// taken off (the person's decision, 2026-12-30).
const maxSuggested = 5

// suggestLock holds the lock the count and the write of a suggest mark are made
// under: one for the clone, so two sessions, in one working tree or in two,
// cannot both pass the check at four. A change of anything else takes none.
func suggestLock(s *ticket.Store, assignments []string) (func(), error) {
	for _, a := range assignments {
		if k, _, _ := strings.Cut(a, "="); strings.TrimSpace(k) == ticket.FieldSuggest {
			return ticket.LockIn(s.RepoStateDir(), ticket.FieldSuggest)
		}
	}
	return func() {}, nil
}

// checkSuggestRoom refuses a mark on t when maxSuggested other open tickets of
// the repository, over all its boards, carry one, and names them. A finished or
// rejected ticket frees its place by itself.
//
// A finished ticket takes no mark: there is nothing left to work on.
//
// Two clones can each mark a fifth one before they sync; jaira has no server to
// stop that, and the next mark is refused until the count is below the limit.
func checkSuggestRoom(s *ticket.Store, t *ticket.Ticket) error {
	if suggestClosed(s, t) {
		return fail(ExitValidation, "suggest_finished",
			"%s is finished; only an open ticket can be suggested next", ticket.Handle(t.ID))
	}
	// A ticket file that cannot be read stops no other write, here as on the
	// board; rejected tickets are not listed at all.
	all, err := s.List()
	var partial *ticket.PartialError
	if err != nil && !errors.As(err, &partial) {
		return err
	}
	var held []string
	for _, o := range all {
		if o.ID == t.ID || !o.Suggest {
			continue
		}
		if suggestClosed(s, o) {
			continue
		}
		held = append(held, ticket.Handle(o.ID)+"  "+o.Title)
	}
	if len(held) < maxSuggested {
		return nil
	}
	return fail(ExitValidation, "suggest_limit",
		"at most %d open tickets can be suggested next, and %d are:\n  %s\ntake one off first: jaira set <id> %s=",
		maxSuggested, len(held), strings.Join(held, "\n  "), ticket.FieldSuggest)
}

// suggestClosed reports whether t sits in a terminal lane of its board. A board that
// cannot be read says no: the ticket may well be open.
func suggestClosed(s *ticket.Store, t *ticket.Ticket) bool {
	lanes, err := boardLanes(s, t.Board)
	if err != nil {
		return false
	}
	l, ok := lanes.Get(t.Status)
	return ok && l.Terminal
}

// markedFirst puts the marked tickets ahead of the unmarked ones of the same
// lane and moves nothing across lanes: the mark ranks only tickets equally far
// along.
func markedFirst(ts []*ticket.Ticket) {
	slots := map[string][]int{}
	for i, t := range ts {
		slots[t.Status] = append(slots[t.Status], i)
	}
	for _, idx := range slots {
		group := make([]*ticket.Ticket, len(idx))
		for i, at := range idx {
			group[i] = ts[at]
		}
		sort.SliceStable(group, func(i, j int) bool { return group[i].Suggest && !group[j].Suggest })
		for i, at := range idx {
			ts[at] = group[i]
		}
	}
}

// dropSuggest takes the mark off the ticket restored to path. It was not
// counted while it was away, so keeping it could exceed the limit. The ticket
// is the one the file says it is, whatever the file is named; a file that
// cannot be read is restored as it is.
func dropSuggest(s *ticket.Store, path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	doc, err := ticket.ParseDoc(raw)
	if err != nil {
		return nil
	}
	t, err := ticket.Decode(doc, path)
	if err != nil || !t.Suggest {
		return nil
	}
	_, err = s.Mutate(t.ID, func(t *ticket.Ticket) error { return t.Doc().Remove(ticket.FieldSuggest) })
	return err
}
