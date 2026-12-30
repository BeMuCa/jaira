package lane

import (
	"fmt"
	"os"
	"slices"

	"github.com/BeMuCa/jaira/core/shipped"
)

// Shadowed says, one line per file, which catalogue lanes a person wrote are
// passed over by 'jaira lanes add': Installable offers the built-in of an id
// before it looks into the catalogue. With ids, only those lanes. A file that
// is the built-in, or an older version of it jaira shipped, is nobody's own
// text and is not named.
func Shadowed(ids ...string) []string {
	builtins, err := Builtins()
	if err != nil {
		return nil
	}
	byID := indexByID(builtins)
	offer, err := Load("")
	if err != nil {
		return nil
	}
	var out []string
	for _, l := range offer.Lanes {
		base := byID[l.Overrides]
		if base == nil || len(ids) > 0 && !slices.Contains(ids, l.ID) {
			continue
		}
		have, err := os.ReadFile(l.Source)
		if err != nil || shipped.Known(shippedKey(base), have) {
			continue
		}
		out = append(out, fmt.Sprintf(
			"your lane %s differs from the built-in %q, and 'jaira lanes add %s' takes the built-in: 'jaira lanes use %s' copies yours onto a board (--force over a copy already there), or give it an id of its own",
			l.Source, l.ID, l.ID, l.ID))
	}
	return out
}
