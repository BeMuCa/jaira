package ticket

import (
	"fmt"
	"regexp"
	"strings"
)

const (
	// foldOver is the body size above which the short view folds: about 2000
	// words, the median ticket here. A shorter one is read whole.
	foldOver = 12000
	// foldKeeps is how many of the newest notes the short view always shows.
	foldKeeps = 5
)

// heldNote is a note the short view never folds: what a person decided or
// sent back, a question, and a finding still open. A note says which it is in
// its first words, or with fix-now:, OPEN or NOT FIXED anywhere.
var heldNote = regexp.MustCompile(`^(?i:decision\b|entscheidung\b|answer:|antwort:|given back from |sent back to |explain:|accepted from |abnahme\b|question\b|frage\b|needs you:|note:|bughunt\b|(?:testing|review|critique|optimize):)|fix-now:|\bOPEN\b|\bOFFEN\b|NOT FIXED`)

// FoldNotes is body with the older notes of a long ticket folded: each run of
// them becomes one line naming full, the command that shows everything. The
// newest notes, what heldNote keeps and every other section stay as they are.
// folded is how many notes are out of sight; 0 gives body back untouched.
func FoldNotes(body, full string) (short string, folded int) {
	if len(body) <= foldOver {
		return body, 0
	}
	start, end, ok := NoteSpan(body)
	if !ok {
		return body, 0
	}
	section := body[start:end]
	notes := Notes(body)
	if len(notes) == 0 {
		return body, 0
	}
	// What moves noted about the model says nothing about the work, and takes
	// no place among the newest.
	newest := map[int]bool{}
	for i := len(notes) - 1; i >= 0 && len(newest) < foldKeeps; i-- {
		if !strings.HasPrefix(notes[i].Text, "worked: ") {
			newest[i] = true
		}
	}
	var b strings.Builder
	b.WriteString(section[:noteStart.FindStringIndex(section)[0]])
	var run []Note
	flush := func() {
		if len(run) == 0 {
			return
		}
		folded += len(run)
		span := run[0].At.Format("2006-01-02")
		if last := run[len(run)-1].At.Format("2006-01-02"); last != span {
			span += " to " + last
		}
		fmt.Fprintf(&b, "- … %d note(s) of %s folded: %s\n", len(run), span, full)
		run = nil
	}
	for i, n := range notes {
		if newest[i] || heldNote.MatchString(n.Text) {
			flush()
			b.WriteString(n.Raw + "\n")
		} else {
			run = append(run, n)
		}
	}
	flush()
	if folded == 0 {
		return body, 0
	}
	return body[:start] + b.String() + "\n" + body[end:], folded
}
