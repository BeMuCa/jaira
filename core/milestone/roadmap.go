package milestone

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/link"
)

// The compositions the roadmap — the terminal's layer and the web page's —
// writes with. Each is one rule that both read from here, so what a person
// does at a [+] is the same whichever screen it is done on. Every one goes
// through Create, Edit and Rename, the path 'jaira milestone' writes through.

// Slot is where on the roadmap a [+] stands, which says what it puts a new or
// connected milestone after.
type Slot string

const (
	// SlotRight is beside a bubble: a sibling, with the bubble's first predecessor.
	SlotRight Slot = "right"
	// SlotBelow is under a bubble: a successor of it.
	SlotBelow Slot = "below"
	// SlotFar is after the last swimlane: a swimlane of its own.
	SlotFar Slot = "far"
)

// Placement is where a [+] puts what is chosen on it: the predecessor list a
// new milestone is written with. A sibling shares the bubble's first
// predecessor, a successor comes after the bubble itself, and the far [+]
// starts a swimlane of its own — no predecessor at all.
func Placement(all []*Milestone, kind Slot, id string) []string {
	switch kind {
	case SlotRight:
		for _, ms := range all {
			if ms.ID == id && len(ms.After) > 0 {
				return []string{SpellAsID(all, ms.After[0])}
			}
		}
	case SlotBelow:
		return []string{id}
	}
	return []string{}
}

// Connectable lists what c on a [+] may connect there, by ID: every milestone
// but the bubble itself, without one that already comes after the same
// predecessor or that the write's own check (CheckAfter) would refuse — a
// loop. The far [+] starts a swimlane, so it offers only the milestones not in
// the layer yet — a placed one there would gain no arrow.
func Connectable(all []*Milestone, kind Slot, id string) []string {
	after := Placement(all, kind, id)
	var out []string
	for _, ms := range all {
		if ms.ID == id {
			continue
		}
		if len(after) == 0 {
			if !ms.Placed {
				out = append(out, ms.ID)
			}
			continue
		}
		p := after[0]
		pid := Resolve(all, p)
		if ms.Placed && slices.ContainsFunc(ms.After, func(tok string) bool { return Resolve(all, tok) == pid }) {
			continue
		}
		if CheckAfter(all, ms.ID, []string{p}) != nil {
			continue
		}
		out = append(out, ms.ID)
	}
	return out
}

// existsHint is CreatePlaced's refusal of a taken name: an *ExistsError that
// also says what to do on the roadmap instead.
type existsHint struct{ *ExistsError }

func (e existsHint) Error() string {
	return fmt.Sprintf("milestone %q already exists — c on a [+] connects it", e.Name)
}
func (e existsHint) Unwrap() error { return e.ExistsError }

// CreatePlaced writes a new milestone placed after the given names, as
// 'jaira milestone create --goal --after' does: under the lock, with a colour
// no other milestone uses, refusing a name a milestone on the board has.
func CreatePlaced(root string, lock Locker, rec Recorder, name, goal string, after []string) (*Milestone, error) {
	return Create(root, lock, rec, func(existing []*Milestone) (*Milestone, error) {
		var ee *ExistsError
		if err := CheckFree(root, name); errors.As(err, &ee) {
			return nil, existsHint{ee}
		} else if err != nil {
			return nil, err
		}
		ms := New(name, AssignColour(existing, name), time.Now())
		ids, err := ResolveRefs(existing, ms.ID, after)
		if err != nil {
			return nil, err
		}
		ms.SetGoal(goal)
		ms.SetAfter(ids)
		return ms, nil
	})
}

// EditFields is the form behind e on a milestone: name, goal and predecessors
// in one go. A name that differs from the milestone's own is normalized the way
// 'jaira milestone create' does; one left as it stood is the file's own, kept
// as it is, because normalizing it would rename a hand-named Q4.md to q4 on
// every save of its goal.
//
// Name, goal and predecessors are checked before anything is written, so a
// form those checks refuse has written nothing. Then the rename goes the way
// 'jaira milestone rename' goes and the rest is written under the new name; if
// that is refused the rename stands, and renamed says so. The milestone comes
// back as it was last known, and a *RecordError (the file written, only its ref
// not queued) is the last thing that can come back with it.
func EditFields(root string, lock Locker, rec Recorder, id, name, goal string, preds []string) (ms *Milestone, renamed bool, err error) {
	cur, err := Load(root, id)
	if err != nil {
		return nil, false, err
	}
	id = cur.ID
	name = strings.TrimSpace(name)
	if name != cur.Name {
		if name, err = TypedName(name); err != nil {
			return cur, false, err
		}
	}
	if preds, err = checkNames(preds); err != nil {
		return cur, false, &InputError{Err: err}
	}
	all, err := LoadAll(root)
	if err == nil {
		_, err = ResolveRefs(all, id, preds)
	}
	if err != nil {
		return cur, false, err
	}
	var recErr error
	if name != cur.Name {
		r, err := Rename(root, lock, rec, id, name)
		var re *RecordError
		if errors.As(err, &re) {
			recErr, err = err, nil
		}
		if err != nil {
			return cur, false, err
		}
		cur, renamed = r, true
	}
	ms, err = Edit(root, lock, rec, id, func(ms *Milestone) error {
		all, err := LoadAll(root)
		if err != nil {
			return err
		}
		ids, err := ResolveRefs(all, id, preds)
		if err != nil {
			return err
		}
		ms.SetGoal(goal)
		ms.SetAfter(ids)
		return nil
	})
	var re *RecordError
	switch {
	case errors.As(err, &re):
		if recErr == nil {
			recErr = err
		}
	case err != nil:
		return cur, renamed, err
	default:
		cur = ms
	}
	return cur, renamed, recErr
}

// InputError is a name EditFields refused: empty, or one that cannot be a
// milestone's. A request for it is malformed rather than in conflict with
// anything on the board.
type InputError struct{ Err error }

func (e *InputError) Error() string { return e.Err.Error() }
func (e *InputError) Unwrap() error { return e.Err }

// TypedName is a milestone name as a person typed it, filed the way 'jaira
// milestone create' files it; empty or unusable is an *InputError.
func TypedName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return "", &InputError{Err: errors.New("a milestone needs a name")}
	}
	n, _, err := NormalizeName(name)
	if err != nil {
		return "", &InputError{Err: err}
	}
	return n, nil
}

// The writes below take the milestone as Load reads it: an ID, a name or a
// <name>-<ID>. The loop and colour checks work on IDs, so each one resolves its
// own milestone first and never hands them the key it was given.

// Connect puts an existing milestone where the [+] was. One that is not in the
// layer yet is placed there; one that is keeps its place and only gains the
// arrow, because moving a bubble somebody arranged is not what "connect" says.
func Connect(root string, lock Locker, rec Recorder, id string, after []string) (*Milestone, error) {
	return Edit(root, lock, rec, id, func(ms *Milestone) error {
		all, err := LoadAll(root)
		if err != nil {
			return err
		}
		ids, err := ResolveRefs(all, ms.ID, after)
		if err != nil {
			return err
		}
		next := ids
		if ms.Placed {
			next = append(slices.Clone(ms.After), ids...)
		}
		ms.SetAfter(next)
		return nil
	})
}

// NextColour gives the milestone the next colour of the palette that no other
// milestone wears, so two neighbours that came out alike can be told apart in a
// keypress or two. Once every colour is taken it is simply the next.
func NextColour(root string, lock Locker, rec Recorder, id string) (*Milestone, error) {
	return Edit(root, lock, rec, id, func(ms *Milestone) error {
		all, err := LoadAll(root)
		if err != nil {
			return err
		}
		used := map[int]bool{}
		for _, other := range all {
			if other.ID != ms.ID {
				used[other.Colour] = true
			}
		}
		n := len(Palette)
		i := slices.Index(Palette, ms.Colour)
		next := Palette[(i+1)%n]
		for k := 1; k < n; k++ {
			if c := Palette[(i+k)%n]; !used[c] {
				next = c
				break
			}
		}
		ms.SetColour(next)
		return nil
	})
}

// Unplace takes a milestone out of the layer — its after line goes, its
// tickets stay — and Edit closes the chain behind it under the same lock,
// exactly as 'jaira milestone set --no-roadmap' does. moved are the IDs of the
// milestones that came after it, ordered by label then ID, so a caller can put
// its cursor on the first of them.
func Unplace(root string, lock Locker, rec Recorder, id string) (moved []string, err error) {
	cur, err := Load(root, id)
	if err != nil {
		return nil, err
	}
	all, err := LoadAll(root)
	if err != nil {
		return nil, err
	}
	labels := Labels(all)
	moved = slices.SortedFunc(maps.Keys(ReattachSuccessors(all, cur.ID)), func(a, b string) int {
		if c := strings.Compare(labels[a], labels[b]); c != 0 {
			return c
		}
		return strings.Compare(a, b)
	})
	_, err = Edit(root, lock, rec, id, func(ms *Milestone) error {
		ms.Unplace()
		return nil
	})
	return moved, err
}

// Member is one ticket of a milestone, where it is now: the lane's name,
// "logbook", "archived", "rejected" or "not on this board".
type Member struct {
	ID    string
	Title string
	Place link.Place
	Where string
}

// Progress counts a milestone's tickets and how many are done, and lists them
// where they are now, as the relation index the link window and the gate ask
// finds them: a ticket in a terminal lane, one filed into the logbook on any
// day, or one archived from a terminal lane counts as done, and a filed
// ticket's title is read from its header and nothing more. The terminal's
// layer and the page's roadmap both read a milestone through this.
func Progress(ms *Milestone, ix *link.Index, set *lane.Set) (done, total int, members []Member) {
	for _, id := range ms.Members() {
		total++
		if ix.Satisfied(id) {
			done++
		}
		ref, _ := ix.Lookup(id)
		m := Member{ID: id, Title: ref.Title, Place: ref.Place}
		switch ref.Place {
		case link.PlaceBoard, link.PlaceRef:
			m.Where = ref.Lane
			if ln, ok := set.Get(ref.Lane); ok {
				m.Where = ln.Name
			}
		case link.PlaceLogbook:
			m.Where = "logbook"
		case link.PlaceArchive:
			m.Where = "archived"
		case link.PlaceRejected:
			m.Where = "rejected"
		default:
			m.Where = "not on this board"
		}
		members = append(members, m)
	}
	return done, total, members
}
