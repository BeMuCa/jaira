package ticket

import (
	"testing"
	"time"
)

// Neither a heading nor the head of a pasted note ends a note.
func TestANoteStaysWholeWhateverItsLinesLookLike(t *testing.T) {
	d, err := ParseDoc([]byte("---\nid: x\n---\n\n## Progress\n"))
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"a\n## Question\nb", "pasted:\n- **2026-12-27 07:32 · bob** — look\nc", "last"} {
		if err := AppendNote(d, text, time.Now(), "ada"); err != nil {
			t.Fatal(err)
		}
	}
	notes := Notes(d.Body())
	if len(notes) != 3 {
		t.Fatalf("%d notes, want 3: %+v", len(notes), notes)
	}
	for i, want := range []string{"a\n  ## Question\nb", "pasted:\n  - **2026-12-27 07:32 · bob** — look\nc", "last"} {
		if notes[i].Author != "ada" || notes[i].Text != want {
			t.Errorf("note %d: %q by %s, want %q", i, notes[i].Text, notes[i].Author, want)
		}
	}
}
