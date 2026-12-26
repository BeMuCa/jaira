package journal

import (
	"errors"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/pr"
)

var t0 = time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)

func all(t *testing.T, j *Journal) []Entry {
	t.Helper()
	es, err := j.All()
	if err != nil {
		t.Fatal(err)
	}
	return es
}

func TestAddOnlyAppends(t *testing.T) {
	j := &Journal{Dir: t.TempDir()}
	var before string
	for _, text := range []string{"first", "two\nlines \x1b[31mred\u202e", "third"} {
		if err := j.Add(Entry{At: t0, Kind: Done, Text: text}); err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile(j.file("journal.jsonl"))
		if !strings.HasPrefix(string(b), before) {
			t.Fatalf("an earlier line changed:\n%s", b)
		}
		before = string(b)
	}
	if got := all(t, j)[1].Text; got != "two lines [31mred" {
		t.Errorf("text = %q, want one line without control characters", got)
	}
}

// A line cut off by a crash costs itself, not the next one.
func TestALineCutOffIsClosed(t *testing.T) {
	j := &Journal{Dir: t.TempDir()}
	if err := os.WriteFile(j.file("journal.jsonl"), []byte(`{"at":"2026-`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := j.Add(Entry{At: t0, Kind: Now, Text: "after"}); err != nil {
		t.Fatal(err)
	}
	if es := all(t, j); len(es) != 1 || es[0].Text != "after" {
		t.Errorf("entries = %+v", es)
	}
}

func TestLine(t *testing.T) {
	for want, e := range map[string]Entry{
		"release  v1.0.0":                                {Kind: Release, Ref: "v1.0.0", Text: "v1.0.0"},
		"merged   A3K9QP #12 Export":                     {Kind: Merged, Tickets: []string{"A3K9QP"}, Ref: "#12", Text: "Export"},
		"lane     A3K9QP todo -> done (3 moves): Export": {Kind: Lane, Tickets: []string{"A3K9QP"}, From: "todo", To: "done", Moves: 3, Text: "Export"},
	} {
		if got := e.Line(); got != want {
			t.Errorf("%q, want %q", got, want)
		}
	}
}

// Whatever a pushed ticket says, it neither stops the journal nor steers the
// terminal.
func TestHostileFactsAreCleaned(t *testing.T) {
	j := &Journal{Dir: t.TempDir()}
	far, err := time.Parse(time.RFC3339, "9999-12-31T23:59:59-12:00")
	if err != nil {
		t.Fatal(err)
	}
	esc := "\x1b]0;x\x07"
	for _, at := range []time.Time{far, {}, t0.AddDate(-3000, 0, 0)} {
		bad := Entry{At: at, Kind: Lane, Tickets: []string{esc}, Text: esc, By: esc, From: esc, To: esc, Ref: esc}
		if err := j.Add(bad); err != nil {
			t.Errorf("%v: %v", at, err)
		}
	}
	for _, e := range all(t, j) {
		if strings.ContainsAny(e.Line()+e.By, "\x1b\x07") || time.Since(e.At) > time.Minute {
			t.Errorf("stored as it came: %+v", e)
		}
	}
	if n := len(all(t, j)); n != 3 {
		t.Errorf("%d lines, want 3", n)
	}
}

func TestParseMark(t *testing.T) {
	if m, err := ParseMark(Mark{57, 3}.String()); err != nil || m != (Mark{57, 3}) {
		t.Errorf("%v, %v", m, err)
	}
	for _, bad := range []string{"", "57", "57.", ".3", "-1.0", "a.b", "1.2.3"} {
		if _, err := ParseMark(bad); err == nil {
			t.Errorf("%q was taken", bad)
		}
	}
}

func TestTwentyWritersAtOnce(t *testing.T) {
	j := &Journal{Dir: t.TempDir()}
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			if err := j.Add(Entry{At: t0, Kind: Now, Text: strconv.Itoa(i)}); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if n := len(all(t, j)); n != 20 {
		t.Errorf("%d lines, want 20", n)
	}
}

func TestSinceSortsByWhenItHappened(t *testing.T) {
	j := &Journal{Dir: t.TempDir()}
	for _, h := range []int{0, 5, 3} {
		if err := j.Add(Entry{At: t0.Add(time.Duration(h) * time.Hour), Kind: Done, Text: strconv.Itoa(h)}); err != nil {
			t.Fatal(err)
		}
	}
	es, err := j.Since(t0.Add(3 * time.Hour))
	if err != nil || len(es) != 2 || es[0].Text != "3" || es[1].Text != "5" {
		t.Errorf("since: %+v, %v", es, err)
	}
}

// Merges and releases since the journal began are in it once each, and a
// forge that does not answer is recorded, not taken for "nothing merged".
func TestReadForge(t *testing.T) {
	j := &Journal{Dir: t.TempDir()}
	if err := os.WriteFile(j.file("state.json"), []byte(`{"since":"`+t0.Format(time.RFC3339)+`"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	h := &pr.History{Merged: []pr.MergedPR{{Number: 1, Title: "old", At: t0.Add(-time.Hour)}}}
	ask := func() (*pr.History, error) { return h, nil }
	if err := j.ReadForge(ask, t0); err != nil {
		t.Fatal(err)
	}
	h.Merged = append(h.Merged, pr.MergedPR{Number: 2, Title: "new", At: t0.Add(time.Hour), Tickets: []string{"A3K9QP"}})
	h.Released = []pr.Released{{Tag: "v1.0.0", Name: "One", At: t0.Add(2 * time.Hour)}}
	for range 2 {
		if err := j.ReadForge(ask, t0.Add(3*time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	h.Merged[1].Title = "edited later"
	if err := j.ReadForge(ask, t0.Add(4*time.Hour)); err != nil {
		t.Fatal(err)
	}
	es := all(t, j)
	if len(es) != 2 || es[0].Kind != Merged || es[0].Ref != "#2" || es[0].Tickets[0] != "A3K9QP" || es[1].Kind != Release || es[1].Ref != "v1.0.0" {
		t.Fatalf("entries = %+v", es)
	}
	err := j.ReadForge(func() (*pr.History, error) { return nil, errors.New("offline") }, t0.Add(5*time.Hour))
	if f := j.Forge(); err == nil || f.Problem != "offline" || !f.ReadAt.Equal(t0.Add(4*time.Hour)) {
		t.Errorf("after a failure: %v, %+v", err, f)
	}
}

func good() Summary {
	return Summary{
		State: Waiting, Line: "The export waits for you.", Done: []string{"11:45 Large files work"},
		Needed: []string{"Try it"}, Next: "It goes out", IfYes: "today", IfNo: "I fix it first",
	}
}

func TestSummaryForm(t *testing.T) {
	j := &Journal{Dir: t.TempDir()}
	if err := j.WriteSummary(good(), Mark{}, "Deutsch", t0); err != nil {
		t.Fatal(err)
	}
	s, err := j.Summary()
	if err != nil {
		t.Fatal(err)
	}
	want := `Wartet auf dich: The export waits for you.

Fertig:
- 11:45 Large files work

Von dir gebraucht:
- Try it

Als Nächstes: It goes out
- wenn ja, dann today
- wenn nein, dann I fix it first
`
	if got := s.Text("Deutsch"); got != want {
		t.Errorf("text:\n%s\nwant:\n%s", got, want)
	}
	if got := s.Text("Klingon"); !strings.HasPrefix(got, "Waiting for you: ") {
		t.Errorf("an unknown language is not English: %s", got)
	}

	version := Mark{0, 1}
	for name, change := range map[string]func(*Summary){
		"use working, waiting or stuck": func(s *Summary) { s.State = "fine" },
		"one sentence":                  func(s *Summary) { s.Line = " \n" },
		"at most 5":                     func(s *Summary) { s.Done = slices.Repeat([]string{"11:45 x"}, 6) },
		"starts with its time":          func(s *Summary) { s.Done = []string{"Large files work"} },
		"what is needed":                func(s *Summary) { s.Needed = nil },
		"comes next is missing":         func(s *Summary) { s.Next = "" },
		"both what happens":             func(s *Summary) { s.IfNo = "" },
		"on a yes and what on a no":     func(s *Summary) { s.IfYes, s.IfNo = "", "" },
	} {
		s := good()
		change(&s)
		var bad *BadSummary
		if err := j.WriteSummary(s, version, "Deutsch", t0); !errors.As(err, &bad) || !strings.Contains(err.Error(), strings.TrimPrefix(name, "use working, waiting or ")) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for _, read := range []Mark{{3, 1}, {0, 2}} {
		if err := j.WriteSummary(good(), read, "Deutsch", t0); err == nil || !strings.Contains(err.Error(), "stands at 0.1") {
			t.Errorf("a mark nobody printed, %s: %v", read, err)
		}
	}
	if now, _ := j.Summary(); now.Text("Deutsch") != want {
		t.Error("a refused summary replaced the old one")
	}
}

// Exactly 120 words pass, 121 do not, headings counted.
func TestSummaryWordLimit(t *testing.T) {
	j := &Journal{Dir: t.TempDir()}
	s := good()
	s.Line = "x"
	s.Line += strings.Repeat(" x", MaxWords-Words(s.Text("Deutsch")))
	if err := j.WriteSummary(s, Mark{}, "Deutsch", t0); err != nil {
		t.Errorf("%d words: %v", MaxWords, err)
	}
	s.Line += " x"
	if err := j.WriteSummary(s, Mark{}, "Deutsch", t0); err == nil || !strings.Contains(err.Error(), "121 words") {
		t.Errorf("121 words: %v", err)
	}
}

// The next writer reads the old summary and only what came after it, a
// ticket's many lane changes as one line; a line that arrives while the
// summary is written stays new; the journal is not touched by any of it.
func TestUnreadIsOnlyWhatIsNew(t *testing.T) {
	j := &Journal{Dir: t.TempDir()}
	add := func(e Entry) {
		t.Helper()
		e.At = t0
		if err := j.Add(e); err != nil {
			t.Fatal(err)
		}
	}
	add(Entry{Kind: Done, Text: "one"})
	_, news, first, err := j.Unread()
	if err != nil || len(news) != 1 || first != (Mark{1, 0}) {
		t.Fatalf("first read: %v %v %v", news, first, err)
	}
	add(Entry{Kind: Now, Text: "arrived meanwhile"})
	before, _ := os.ReadFile(j.file("journal.jsonl"))
	if err := j.WriteSummary(good(), first, "", t0); err != nil {
		t.Fatal(err)
	}
	if after, _ := os.ReadFile(j.file("journal.jsonl")); string(after) != string(before) {
		t.Error("writing the summary changed the journal")
	}
	old, news, second, _ := j.Unread()
	if old == nil || len(news) != 1 || news[0].Text != "arrived meanwhile" {
		t.Fatalf("second read: %+v", news)
	}
	if err := j.WriteSummary(good(), second, "", t0); err != nil {
		t.Fatal(err)
	}
	if _, news, _, _ := j.Unread(); len(news) != 0 {
		t.Errorf("nothing happened, and yet: %+v", news)
	}
	// Two writers from one read: the second is refused, though no line was
	// added in between; so is one from an older read.
	for _, read := range []Mark{second, first} {
		if err := j.WriteSummary(good(), read, "", t0); !errors.Is(err, ErrOldRead) {
			t.Errorf("a summary written from %s: %v", read, err)
		}
	}
	for _, m := range [][2]string{{"todo", "work"}, {"work", "review"}, {"review", "signoff"}} {
		add(Entry{Kind: Lane, Tickets: []string{"A3K9QP"}, From: m[0], To: m[1]})
	}
	if _, news, _, _ := j.Unread(); len(news) != 1 || news[0].From != "todo" || news[0].To != "signoff" || news[0].Moves != 3 {
		t.Errorf("folded: %+v", news)
	}
}
