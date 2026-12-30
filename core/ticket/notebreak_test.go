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

// A checklist pasted into a note is text of the note, whatever heading stands
// over it; the ticket's own sections above and below the notes still count.
func TestANoteAddsNoItemToTheTicket(t *testing.T) {
	d, err := ParseDoc([]byte("---\nid: x\n---\n\n## Plan\n\n- [x] step\n\n## Progress\n\n## Definition of Done\n\n- [ ] mine\n"))
	if err != nil {
		t.Fatal(err)
	}
	for _, head := range []string{"## Plan", "# Definition of Done", "### After done", "    ## Definition of Done", "#Definition of Done", "#plan", "##Plan", "## Options"} {
		if err := AppendNote(d, "seen:\n"+head+"\n- [ ] theirs\n- [x] theirs too", time.Now(), "ada"); err != nil {
			t.Fatal(err)
		}
	}
	for _, sec := range []Section{SectionPlan, SectionDoD, SectionOptions, SectionAfterDone} {
		want := map[Section]string{SectionPlan: "step", SectionDoD: "mine"}[sec]
		got := checklistUnder(d.Body(), sec)
		if want == "" && len(got) != 0 || want != "" && (len(got) != 1 || got[0].Text != want) {
			t.Errorf("%s: %+v, want only %q", sec, got, want)
		}
	}
	if n := len(Notes(d.Body())); n != 8 {
		t.Errorf("%d notes, want 8", n)
	}
}
