package cli

import (
	"fmt"
	"strings"
	"testing"
)

// The panel takes notes out before the checklists: an item's proof and a proof:
// line inside a note must each be shown, once.
func TestWebPanelShowsAProofAndANotesProofOnce(t *testing.T) {
	b := newWriteBoard(t)
	id := b.create("Proof in a note")
	editTicketFile(t, webSrc(t, b.dir), id, "", "",
		"### Plan\n\n- [x] step\n  proof: real\n\n- **2026-01-01 10:00 · Ada** — note\nproof: from the note\n")
	var d map[string]any
	webGet(t, b.h, b.base+"/"+id, &d)
	p := d["panel"].(map[string]any)
	shown := fmt.Sprint(p["rest"], p["notes"], d["plan_items"])
	for _, w := range []string{"real", "from the note"} {
		if n := strings.Count(shown, w); n != 1 {
			t.Errorf("%q shown %d times, want once: %q", w, n, shown)
		}
	}
}
