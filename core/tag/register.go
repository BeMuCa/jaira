package tag

import (
	"fmt"

	"github.com/BeMuCa/jaira/core/ticket"
)

// NormalizeAll puts written names into the one stored form, dropping repeats,
// and returns a line per name it had to change — because a tag filed under a
// different name than the one typed is exactly the kind of silent difference
// that ends up as two tags for one topic.
func NormalizeAll(raw []string) (names []string, notes []string, err error) {
	seen := map[string]bool{}
	for _, r := range raw {
		name, changed, err := Normalize(r)
		if err != nil {
			return nil, nil, err
		}
		if changed {
			notes = append(notes, fmt.Sprintf("Filed %q as %q.", r, name))
		}
		if seen[name] {
			continue
		}
		seen[name] = true
		names = append(names, name)
	}
	return names, notes, nil
}

// LockName keys the store lock this registry is written under. One name for
// the whole file, because the write is a read-modify-write of every line in it.
const LockName = "tags"

// Register gives every name a colour line in .jaira/tags, and reports which
// names the board had never seen. colour is the one explicitly asked for, or -1
// to let the registry pick a free palette colour.
//
// An explicit colour is applied whether or not the name is new: "jaira tag <id>
// ui --color 40" reads as "ui is colour 40", and refusing to recolour an
// existing tag would leave hand-editing the file as the only way to do it.
//
// The whole Load→Set→Save runs under the store's lock. Two sessions tagging at
// the same moment both read the file, both add their own line to what they read,
// and the second save then writes a file assembled before the first one's line
// existed — one tag lost, silently. An atomic write does not fix that: it makes
// each write whole, not the pair of them ordered. The lock is what orders them.
func Register(s *ticket.Store, names []string, colour int) (added, reused []string, err error) {
	if len(names) == 0 {
		return nil, nil, nil
	}
	unlock, err := s.Lock(LockName)
	if err != nil {
		return nil, nil, err
	}
	defer unlock()

	root := s.Root
	reg, err := Load(root)
	if err != nil {
		return nil, nil, err
	}
	dirty := false
	for _, name := range names {
		_, known := reg.Colour(name)
		switch {
		case !known:
			c := colour
			if c < 0 {
				c = reg.Assign(name)
			}
			reg.Set(name, c)
			added = append(added, name)
			dirty = true
		case colour >= 0:
			reg.Set(name, colour)
			reused = append(reused, name)
			dirty = true
		default:
			reused = append(reused, name)
		}
	}
	if !dirty {
		return added, reused, nil
	}
	if err := reg.Save(root); err != nil {
		return nil, nil, err
	}
	return added, reused, nil
}
