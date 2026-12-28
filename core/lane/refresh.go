package lane

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/BeMuCa/jaira/core/shipped"
	"github.com/BeMuCa/jaira/core/ticket"
)

// Results of RefreshShipped, the same words 'jaira roles install' uses. A lane a
// person edited is skipped when this binary ships a newer version than the one
// it was made from, and unchanged when it does not: there is nothing to say.
const (
	RefreshUnchanged = "unchanged"
	RefreshUpdated   = "updated"
	RefreshSkipped   = "skipped"
)

// Refreshed is what RefreshShipped did, or would do, to one lane file on a board.
// Board is "" for today's board and the name of a named one otherwise.
type Refreshed struct {
	ID, Board, Path, Action string
}

// RefreshShipped brings every lane file at root — today's board and every named board under
// .jaira/boards — that is an older version of a lane this binary ships up to this binary's
// version, verbatim. A file equal to the shipped one is
// unchanged; one that is no version jaira ever shipped was edited by a person and is left
// untouched: skipped when Origin finds that a newer version ships, unchanged otherwise.
// Lanes jaira does not ship, and shipped lanes the board does not hold, are not visited: adding a lane is 'jaira lanes add'. dryRun reports and writes nothing.
// Load has its usual side effects (see Load), also in a dry run.
// The core that ticket 0S1A7M ('lanes use --all') can expose later with a force parameter.
func RefreshShipped(root string, dryRun bool) ([]Refreshed, error) {
	builtins, err := Builtins()
	if err != nil {
		return nil, err
	}
	byID := make(map[string]*Lane, len(builtins))
	for _, b := range builtins {
		byID[b.ID] = b
	}
	set, err := Load(root)
	if err != nil {
		return nil, err
	}
	type boardLane struct {
		board string
		lane  *Lane
	}
	var lanes []boardLane
	for _, l := range set.Lanes {
		lanes = append(lanes, boardLane{"", l})
	}
	for _, name := range Boards(root) {
		bs, err := LoadBoard(root, name)
		if err != nil {
			return nil, err
		}
		for _, l := range bs.Lanes {
			lanes = append(lanes, boardLane{name, l})
		}
	}
	var out []Refreshed
	for _, bl := range lanes {
		l := bl.lane
		base, ok := byID[l.ID]
		if !ok || l.Builtin {
			continue
		}
		have, err := os.ReadFile(l.Source)
		if err != nil {
			return out, err
		}
		want, err := Bytes(base)
		if err != nil {
			return out, err
		}
		r := Refreshed{ID: l.ID, Board: bl.board, Path: l.Source}
		switch {
		case string(have) == string(want):
			r.Action = RefreshUnchanged
		case shipped.Known(shippedKey(base), have):
			r.Action = RefreshUpdated
			if !dryRun {
				// Atomic: two jaira processes refreshing one board at once must
				// never leave a half-written lane file for a third to load.
				if err := ticket.WriteAtomic(l.Source, want); err != nil {
					return out, fmt.Errorf("lane %s: %w", l.ID, err)
				}
			}
		case bl.board != "" && isTypeLane(l.ID, have):
			// A board type's own version of a shipped lane — project-idea's
			// done, which asks for no commits — is jaira's, not a person's
			// edit, and the shipped lane must not replace it.
			r.Action = RefreshUnchanged
		default:
			from, err := Origin(l.ID, have, want)
			if err != nil {
				return out, err
			}
			r.Action = RefreshUnchanged
			if from != nil {
				r.Action = RefreshSkipped
			}
		}
		out = append(out, r)
	}
	return out, nil
}

// Origin is the older shipped version of lane id that have, a lane file on a
// board, was made from, or nil when nothing newer ships for it: it comes from
// current, this binary's version, or from no shipped version at all.
//
// Nothing records what an edited file was made from, so it is the version that
// differs from it in the fewest words. A notice that is wrong comes back on
// every update, so in doubt there is none: an older version counts only when it
// is nearer than current in lines and in words, and at least half its lines are
// left in the file. Lines alone take an edit of a line that only current has
// for a version without that line; words alone take a deleted section for one
// from before it. Taking the newer text over by hand brings the file closer to
// current, which ends the notice.
func Origin(id string, have, current []byte) ([]byte, error) {
	versions, err := shipped.LaneVersions(id)
	if err != nil {
		return nil, err
	}
	words, lines := strings.Fields(string(have)), laneLines(have)
	nearest := distance(words, strings.Fields(string(current)))
	currentLines := distance(lines, laneLines(current))
	var origin []byte
	for _, v := range versions {
		theirs := laneLines(v)
		if distance(lines, theirs) >= currentLines || 2*shared(lines, theirs) < len(theirs) {
			continue
		}
		if d := distance(words, strings.Fields(string(v))); d < nearest {
			nearest, origin = d, v
		}
	}
	return origin, nil
}

// ShippedVersion is this binary's version of the built-in lane id, nil when
// jaira ships no such lane.
func ShippedVersion(id string) ([]byte, error) {
	builtins, err := Builtins()
	if err != nil {
		return nil, err
	}
	for _, b := range builtins {
		if b.ID == id {
			return Bytes(b)
		}
	}
	return nil, nil
}

// laneLines are b's lines without the blank ones, which every lane shares.
func laneLines(b []byte) []string {
	return slices.DeleteFunc(strings.Split(normaliseLaneFile(b), "\n"), func(l string) bool { return l == "" })
}

// distance is the number of entries only one of a and b has. Order does not
// count: a moved paragraph is no other version.
func distance(a, b []string) int { return len(a) + len(b) - 2*shared(a, b) }

// shared is the number of entries a and b have in common.
func shared(a, b []string) int {
	left := map[string]int{}
	for _, e := range a {
		left[e]++
	}
	n := 0
	for _, e := range b {
		if left[e] > 0 {
			left[e]--
			n++
		}
	}
	return n
}

// shippedKey is the path of a built-in lane in the jaira repository, the key its
// versions are listed under in core/shipped/shipped.sha256.
func shippedKey(l *Lane) string {
	return "core/lane/builtin/" + strings.TrimPrefix(l.Source, "builtin:")
}

// PreviewRefresh is the set Load(root) returns once the refresh rs reports has
// been written: every lane reported updated reads as this binary's version of
// it, at its own path. A dry run renders the agent note from it, so that what
// it says it would write is what the real run, which reloads after writing,
// does write — previewed from the lanes still on disk, a lane whose outputs
// the refresh changes made the note look changed when it would not be, or
// unchanged when it would.
func PreviewRefresh(root string, rs []Refreshed) (*Set, error) {
	set, err := Load(root)
	if err != nil {
		return nil, err
	}
	// By path, not by lane id: a named board's lane of the same id is
	// another file, and its refresh says nothing about today's board.
	updated := map[string]bool{}
	for _, r := range rs {
		if r.Action == RefreshUpdated && r.Board == "" {
			updated[r.Path] = true
		}
	}
	if len(updated) == 0 {
		return set, nil
	}
	builtins, err := Builtins()
	if err != nil {
		return nil, err
	}
	lanes := make([]*Lane, 0, len(set.Lanes))
	for _, l := range set.Lanes {
		if path := l.Source; updated[path] {
			for _, b := range builtins {
				if b.ID != l.ID {
					continue
				}
				want, err := Bytes(b)
				if err != nil {
					return nil, err
				}
				if l, err = parse(want, path, false); err != nil {
					return nil, fmt.Errorf("lane %s: %w", b.ID, err)
				}
			}
		}
		lanes = append(lanes, l)
	}
	orderIDs, _ := LoadOrder(root)
	return assemble(lanes, orderIDs, nil), nil
}
