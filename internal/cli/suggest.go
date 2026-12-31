package cli

import (
	"errors"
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
// Two clones can each mark a fifth one before they sync; jaira has no server to
// stop that, and the next mark is refused until the count is below the limit.
func checkSuggestRoom(s *ticket.Store, t *ticket.Ticket) error {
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
		// A board that cannot be read counts: the ticket may well be open.
		if lanes, err := boardLanes(s, o.Board); err == nil {
			if l, ok := lanes.Get(o.Status); ok && l.Terminal {
				continue
			}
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
