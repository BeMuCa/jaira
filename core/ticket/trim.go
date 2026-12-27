package ticket

import (
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"sort"
	"strings"
)

// errLeftLane keeps a ticket a sweep listed and somebody moved on since.
var errLeftLane = errors.New("ticket: left the lane")

// stillIn is the check a sweep files under: the lane it was listed in.
func stillIn(lane string) func(*Ticket) error {
	return func(t *Ticket) error {
		if t.Status != lane {
			return errLeftLane
		}
		return nil
	}
}

// Trimmed records one ticket a lane cap moved off the board, so the caller can
// say what happened — the cap is allowed to move files only because it never
// does so silently.
type Trimmed struct {
	ID    string
	Title string
	// Path is where the file now lives, under the logbook.
	Path string
}

// filesInLane is the set a cap or a cut may move: the tickets standing in the
// lane that this clone has a file for. A cap and a doorway pass over a file
// older than its ref too (current), which no write reaches. A ref-only ticket stands in the lane
// and is visible here, but its file lives on a ref and not on this disk, so it
// is not this clone's to file — and a lane full of other people's ref-only
// tickets must not count toward a cap that then trims your own off the board.
// Both callers ask the same question, so they ask it in one place.
func filesInLane(all []*Ticket, lane string) []*Ticket {
	var ts []*Ticket
	for _, t := range all {
		if t.Status == lane && !t.ReadOnly {
			ts = append(ts, t)
		}
	}
	return ts
}

// Overflow returns the tickets of a lane beyond the newest keep, oldest first.
// "Newest" is measured by updated-at: a ticket in a terminal lane is normally
// never touched again, so updated-at is its acceptance time. newest names the
// ticket whose arrival is being accounted for — it is pinned to the top
// regardless of its stamp, so the ticket that triggered a trim is never the
// one trimmed. Ties in updated-at are routine (the stamp has second
// resolution) and break toward the newer ULID: among tickets touched in the
// same second, the most recently created counts as newer. keep <= 0 means the
// lane has no cap, so nothing ever overflows. A board with unreadable tickets
// refuses to answer rather than guess at which ticket is oldest.
func (s *Store) Overflow(lane string, keep int, newest string) ([]*Ticket, error) {
	if keep <= 0 {
		return nil, nil
	}
	all, err := s.List()
	if err != nil {
		return nil, err
	}
	ts := current(filesInLane(all, lane))
	if len(ts) <= keep {
		return nil, nil
	}
	sort.Slice(ts, func(i, j int) bool {
		if ts[i].ID == newest {
			return true
		}
		if ts[j].ID == newest {
			return false
		}
		if ts[i].UpdatedAt.Equal(ts[j].UpdatedAt) {
			return ts[i].ID > ts[j].ID
		}
		return ts[i].UpdatedAt.After(ts[j].UpdatedAt)
	})
	over := ts[keep:]
	// Oldest first: the order they leave in.
	for i, j := 0, len(over)-1; i < j; i, j = i+1, j-1 {
		over[i], over[j] = over[j], over[i]
	}
	return over, nil
}

// TrimLane enforces a lane's cap after something new landed in it: the tickets
// beyond the newest keep leave for the given logbook folder, oldest first.
// newest is passed through to Overflow so the just-landed ticket is never
// trimmed. It returns what moved — including on error, so a caller can still
// report the tickets that had already left before the failure — and, apart
// from any error, what it kept on purpose: a ticket still owing an after-done
// step stays over the cap until the step is kept. That is a hold, not a
// failure, so it never rides the error channel every caller words as one.
func (s *Store) TrimLane(lane string, keep int, folder, newest string) (out []Trimmed, kept []string, err error) {
	over, err := s.Overflow(lane, keep, newest)
	if err != nil {
		return nil, nil, err
	}
	for _, t := range over {
		dst, err := s.Logbook(t.ID, folder, stillIn(lane))
		if errors.Is(err, errLeftLane) {
			continue
		}
		var owes *AfterDoneOpenError
		if errors.As(err, &owes) {
			kept = append(kept, owes.Error())
			continue
		}
		if err != nil {
			return out, kept, err
		}
		out = append(out, Trimmed{ID: t.ID, Title: t.Title, Path: dst})
	}
	return out, kept, nil
}

// current drops the files that are older than their ref.
func current(ts []*Ticket) []*Ticket {
	return slices.DeleteFunc(ts, func(t *Ticket) bool { return t.BehindRef })
}

// EnterDoorway is FileLane for a doorway lane (logbook-on-entry), run by the
// move that landed there: it leaves a ticket whose file is older than its ref
// where it is, without a word, as it leaves one with no file.
func (s *Store) EnterDoorway(lane, folder string, prepare func(*Ticket) error) ([]Trimmed, []string, error) {
	return s.fileLane(lane, folder, prepare, nil, true)
}

// StampCommits writes the MergeCommits union onto the ticket and returns what
// was written. derive may be nil, the same "no derivation on offer" convention
// core/gate uses.
func (s *Store) StampCommits(t *Ticket, derive func(*Ticket) []string) ([]string, error) {
	var derived []string
	if derive != nil {
		derived = derive(t)
	}
	merged := MergeCommits(derived, t.Commits)
	if _, err := s.Mutate(t.ID, func(t *Ticket) error {
		return t.Doc().SetList(FieldCommits, merged)
	}); err != nil {
		return nil, err
	}
	return merged, nil
}

// MergeCommits unions a derived commit list with a recorded one. Derived shas
// come first, in git order; a recorded sha the derivation did not find is
// appended rather than dropped — a sha somebody wrote down deliberately, or one
// whose commit a rebase moved off the branch, is evidence this tool has no
// business discarding. Four callers share it and must not drift apart:
// StampCommits, which writes the union onto the ticket; 'move --out
// --commits' (internal/cli/flow.go), which folds the shas a lane hands back
// into the field; the lane payload (same file), which reads it to build the
// diff a review lane judges; and the signoff screen (internal/tui/signoff.go),
// the screen a person accepts work on, where drift costs most.
func MergeCommits(derived, recorded []string) []string {
	merged := append([]string{}, derived...)
	for _, c := range recorded {
		c = strings.TrimSpace(c)
		if c != "" && !slices.Contains(merged, c) {
			merged = append(merged, c)
		}
	}
	return merged
}

// FileLane empties a lane into the given logbook folder, oldest first. Two
// callers reach it: a doorway lane (logbook-on-entry), where the just-landed
// ticket goes along with anything still sitting there from before, and
// 'jaira logbook --all', the cut somebody makes by hand. Both take what
// filesInLane hands them, so ref-only tickets stay where they are. prepare runs
// on each ticket before its file moves (the callers stamp commits there); nil
// skips it. only narrows the set to the tickets it takes, asked again under
// each ticket's lock; nil takes the whole lane. A ticket that cannot be filed —
// unreadable, a stamp failure, a name collision in the folder — is skipped and
// named rather than allowed to jam the doorway: a sweep aborts on nothing, because the same failure would
// repeat on every later landing and the lane would block for good. What moved
// and what was skipped are both always reported. A ticket still owing an
// after-done step is kept, not skipped: it comes back in kept, beside the
// error rather than in it, as TrimLane does.
func (s *Store) FileLane(lane, folder string, prepare func(*Ticket) error, only func(*Ticket) bool) (out []Trimmed, kept []string, err error) {
	return s.fileLane(lane, folder, prepare, only, false)
}

func (s *Store) fileLane(lane, folder string, prepare func(*Ticket) error, only func(*Ticket) bool, skipBehind bool) (out []Trimmed, kept []string, err error) {
	all, err := s.List()
	var problems []string
	if err != nil {
		var perr *PartialError
		if !errors.As(err, &perr) {
			return nil, nil, err
		}
		// Unlike a cap, a doorway makes no ordering decision an unreadable
		// ticket could corrupt — the readable ones still leave.
		// A caller that chose its tickets hears of those only.
		if only == nil {
			problems = append(problems, perr.Problems...)
		}
	}
	ts := filesInLane(all, lane)
	if skipBehind {
		ts = current(ts)
	}
	check := stillIn(lane)
	if only != nil {
		ts = slices.DeleteFunc(ts, func(t *Ticket) bool { return !only(t) })
		check = func(t *Ticket) error {
			if !only(t) {
				return errLeftLane
			}
			return stillIn(lane)(t)
		}
	}
	sort.Slice(ts, func(i, j int) bool {
		if ts[i].UpdatedAt.Equal(ts[j].UpdatedAt) {
			return ts[i].ID < ts[j].ID
		}
		return ts[i].UpdatedAt.Before(ts[j].UpdatedAt)
	})
	// A chosen ticket is never passed over in silence: gone or moved on since
	// the listing, it is named too. The whole lane just leaves it.
	fail := func(t *Ticket, err error) {
		switch {
		case only != nil && (errors.Is(err, errLeftLane) || errors.Is(err, ErrNotFound) || errors.Is(err, fs.ErrNotExist)):
			problems = append(problems, fmt.Sprintf("%s is no longer in %s", Handle(t.ID), lane))
		case !errors.Is(err, errLeftLane):
			problems = append(problems, fmt.Sprintf("%s: %v", Handle(t.ID), err))
		}
	}
	for _, t := range ts {
		// Asked before prepare, which stamps commits: a ticket that stays on
		// the board must not be written to on the way past.
		if owes := t.AfterDoneRefusal(); owes != nil {
			kept = append(kept, owes.Error())
			continue
		}
		if prepare != nil {
			if err := prepare(t); err != nil {
				fail(t, err)
				continue
			}
		}
		dst, err := s.Logbook(t.ID, folder, check)
		// Logbook asks again on the file as it is now: a step added since
		// List read the lane is a keep as well, not a failure.
		var owes *AfterDoneOpenError
		if errors.As(err, &owes) {
			kept = append(kept, owes.Error())
			continue
		}
		if err != nil {
			fail(t, err)
			continue
		}
		out = append(out, Trimmed{ID: t.ID, Title: t.Title, Path: dst})
	}
	if len(problems) > 0 {
		// Not "could not be read": a stamp failure or a name collision is not
		// a reading problem, and each of them stays on the board.
		return out, kept, &PartialError{Problems: problems, What: "left on the board, not filed"}
	}
	return out, kept, nil
}

// CommitsSource names where a merged commit list came from: "git" when the
// derivation accounts for all of it, "ticket" when the derivation found
// nothing and the recorded field carries it, and "git+ticket" when the field
// contributed a sha git could not find — a rebase or a cherry-pick. Every
// screen that labels such a list shares this so two screens built on the same
// data cannot end up holding themselves to two standards of honesty.
func CommitsSource(derived, merged []string) string {
	switch {
	case len(merged) == 0:
		return ""
	case len(derived) > 0 && len(merged) > len(derived):
		return "git+ticket"
	case len(derived) > 0:
		return "git"
	default:
		return "ticket"
	}
}

// SourceWorktree is the token CommitsSource cannot produce, because it names
// something that is not a commit: work sitting in the working tree, judged
// alongside the commits. It joins a commit source with a "+", so a list built
// from git with uncommitted work beside it reads "git+worktree".
const SourceWorktree = "worktree"

// WithWorktree appends SourceWorktree to a source token. The vocabulary lives
// here, beside CommitsSource, for the reason CommitsSource itself does: two
// screens inventing their own spelling of the same fact is how one of them
// ends up quietly telling a different truth.
func WithWorktree(source string) string {
	if source == "" {
		return SourceWorktree
	}
	return source + "+" + SourceWorktree
}
