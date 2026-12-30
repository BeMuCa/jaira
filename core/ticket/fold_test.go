package ticket

import (
	"fmt"
	"strings"
	"testing"
)

func foldable(notes ...string) string {
	b := "# T\n\n## Definition of Done\n\n- [ ] one\n\n## Progress\n\n"
	for i, n := range notes {
		b += fmt.Sprintf("- **2026-10-%02d 10:00 · ada** — %s\n", i%28+1, n)
	}
	return b
}

func TestFoldNotesKeepsNewestDecisionsQuestionsAndFindings(t *testing.T) {
	held := []string{
		"decision (teamlead 2026-10-01): keep it", "Decision: no flag", "answer: option 2",
		"Given back from signoff: beheben: the table", "sent back to in-progress from signoff: no", "explain: why", "Accepted from signoff: fine", "question: which one?", "Frage zu 3: ja?",
		"needs you: start the service", "testing: note: edge: empty input", "testing: class: lost write", "review: done at 1a2b3c", "review: fix-now: x", "critique: split it", "optimize: not a cleanup", "note: an edge", "bughunt: change: lock missing",
		"round 2, gap 4 NOT FIXED", "review found fix-now: the message", "two points OPEN",
	}
	filler := strings.Repeat("a long round of work ", 80)
	var notes []string
	for _, h := range held {
		notes = append(notes, filler, h)
	}
	for i := range foldKeeps {
		notes = append(notes, fmt.Sprintf("newest %d", i), "worked: testing on x (executed)")
	}
	body := foldable(notes...) + "\n## After\n\ntail\n"

	short, n := FoldNotes(body, "jaira show X --full")
	if n < len(held) {
		t.Fatalf("folded %d notes, want at least the %d fillers", n, len(held))
	}
	for _, want := range append(held, "newest 0", fmt.Sprintf("newest %d", foldKeeps-1), "## After", "tail", "- [ ] one", "folded: jaira show X --full") {
		if !strings.Contains(short, want) {
			t.Errorf("the short view lost %q", want)
		}
	}
	if strings.Contains(short, filler) {
		t.Error("an older round was not folded")
	}
}

func TestFoldNotesLeavesAShortTicketAlone(t *testing.T) {
	body := foldable("a", "b", "c", "d", "e", "f", "g", "h")
	if got, n := FoldNotes(body, "x"); got != body || n != 0 {
		t.Errorf("a short ticket was folded: %d", n)
	}
}
