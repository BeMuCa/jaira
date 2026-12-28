package edit

import (
	"strings"

	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/tag"
	"github.com/BeMuCa/jaira/core/ticket"
)

// NormalizeTags puts written tag names into the one stored form, and returns a
// line per name it had to change. A name outside the form is refused.
func NormalizeTags(raw []string) (names, notes []string, err error) {
	names, notes, err = tag.NormalizeAll(raw)
	if err != nil {
		return nil, nil, refuse(Usage, "bad_tag", "%v", err)
	}
	return names, notes, nil
}

// TagResult is a tag write that landed: the ticket, the lanes of its board, and
// which of the added names the board had never seen and which it reused.
type TagResult struct {
	Ticket *ticket.Ticket
	Lanes  *lane.Set
	Notes  []string
	Added  []string
	Reused []string
}

// Tag adds and removes tags on a ticket. Existing entries are kept exactly as
// the file has them: this was asked to change some tags, not to rewrite the
// ones already there, and a name that only differs by case is caught by the
// duplicate check without touching the line it came from. Added names are
// registered with a colour in .jaira/tags — colour is the one asked for, or -1
// for a free palette colour; a removed name keeps its registry line, because
// the vocabulary outlives the last ticket wearing it. A TagResult beside an
// error means the tags are on the ticket and only the tag list failed.
func Tag(s *ticket.Store, id string, add, remove []string, colour int) (*TagResult, error) {
	names, notes, change, err := TagChange(s, add, remove)
	if err != nil {
		return nil, err
	}
	cur, err := s.Load(id)
	if err != nil {
		return nil, err
	}
	lanes, err := Writable(s, cur)
	if err != nil {
		return nil, err
	}
	t, err := s.Mutate(cur.ID, change)
	if err != nil {
		return nil, err
	}
	added, reused, err := tag.Register(s, names, colour)
	if err != nil {
		return &TagResult{Ticket: t, Lanes: lanes, Notes: notes}, err
	}
	return &TagResult{Ticket: t, Lanes: lanes, Notes: notes, Added: added, Reused: reused}, nil
}

// TagChange is Tag's write (as PatchChange): names are the tags it adds, for
// the caller to register with tag.Register once the write stands, and notes the
// lines about names it had to change.
func TagChange(s *ticket.Store, add, remove []string) (names, notes []string, change func(*ticket.Ticket) error, err error) {
	names, notes, err = NormalizeTags(add)
	if err != nil {
		return nil, nil, nil, err
	}
	// A name to remove is matched as typed as well as normalised: a tag stored
	// outside the name form ('jaira set tags=' keeps what was typed, a hand
	// edit too) must stay removable.
	var drop []string
	for _, r := range remove {
		drop = append(drop, strings.TrimSpace(r))
		if n, _, err := tag.Normalize(r); err == nil {
			drop = append(drop, n)
		}
	}
	change = func(t *ticket.Ticket) error {
		if _, err := Writable(s, t); err != nil {
			return err
		}
		have := map[string]bool{}
		merged := make([]string, 0, len(t.Tags)+len(names))
		for _, raw := range t.Tags {
			n, _, err := tag.Normalize(raw)
			if contains(drop, strings.TrimSpace(raw)) || err == nil && contains(drop, n) {
				continue
			}
			merged = append(merged, raw)
			if err == nil {
				have[n] = true
			}
		}
		for _, name := range names {
			if have[name] {
				continue
			}
			have[name] = true
			merged = append(merged, name)
		}
		return t.Doc().SetList(ticket.FieldTags, merged)
	}
	return names, notes, change, nil
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}
