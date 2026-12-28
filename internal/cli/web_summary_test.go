package cli

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/journal"
	"github.com/BeMuCa/jaira/core/phone"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

func (b *phoneBoard) summary() web.Summary {
	b.t.Helper()
	w := b.post("/api/summary", b.device.Look(b.open, phone.Look{At: time.Now().Unix()}))
	if w.Code != 200 {
		b.t.Fatalf("summary: %d %s", w.Code, w.Body)
	}
	var got web.Summary
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		b.t.Fatal(err)
	}
	return got
}

// ask files a question as the cockpit does.
func (b *phoneBoard) ask(name, text string) {
	b.t.Helper()
	dir := filepath.Join(os.Getenv("JAIRA_HOME"), "questions", "2026-12")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		b.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
		b.t.Fatal(err)
	}
}

func questionRecord(asked, project, text, answered string) string {
	b, _ := json.Marshal(map[string]any{"asked": asked, "project": project, "ticket": "A3K9QP", "question": text})
	if answered == "" {
		return strings.TrimSuffix(string(b), "}") + `,"answered":null,"settled":null}`
	}
	return strings.TrimSuffix(string(b), "}") + `,"answered":"` + answered + `","settled":"answered"}`
}

// No cockpit and no session runs here: all of it comes from files.
func TestTheSummaryNeedsNoSession(t *testing.T) {
	b := newPhoneBoard(t)
	if got := b.summary(); got.Written != nil || got.Now != nil || got.Next != nil || len(got.Working)+len(got.Questions)+len(got.Problems) != 0 {
		t.Fatalf("before anything was written: %+v", got)
	}

	mine := ticket.Handle(b.id)
	held := createTicket(t, b.dir, "Held", "--mine")
	b.cli("pull", held)
	b.cli("move", held, "--to", "in-progress", "--force")
	b.cli("claim", held)
	b.cli("journal", "add", "decided", "--ticket", mine, "Alex takes the short form")
	b.cli("journal", "add", "now", "Invoices")
	b.cli("journal", "add", "next", "Taxes")
	b.cli("journal", "summary", "write", "--seen", "0.0", "--state", "working", "--line", "Exports are ready.", "--next", "Invoices")
	b.ask("20261226T100000000Z-ada-1.json", questionRecord("2026-12-26T10:00:00Z", b.dir, "Older?", ""))
	b.ask("20261226T110000000Z-ada-2.json", questionRecord("2026-12-26T11:00:00Z", b.dir, "Newer?\nWhat stands under it.", ""))
	b.ask("20261226T120000000Z-ada-3.json", questionRecord("2026-12-26T12:00:00Z", b.dir, "Answered?", "2026-12-26T12:01:00Z"))
	b.ask("20261226T120000000Z-ada-4.json", questionRecord("2026-12-26T12:00:00Z", filepath.Join(filepath.Dir(b.dir), "x", "ada"), "Another project?", ""))

	got := b.summary()
	if got.Written == nil || got.Written.Line != "Exports are ready." || got.Now == nil || got.Now.Text != "Invoices" || got.Next == nil || got.Next.Text != "Taxes" {
		t.Errorf("written %+v, now %+v, next %+v", got.Written, got.Now, got.Next)
	}
	if len(got.Working) != 1 || got.Working[0] != (web.SummaryTicket{Handle: ticket.Handle(held), Title: "Held", Lane: "in-progress"}) {
		t.Errorf("working = %+v", got.Working)
	}
	var texts []string
	for _, e := range got.Events {
		if e.Line < 1 || e.Line > *got.Lines {
			t.Errorf("line %d of %d", e.Line, *got.Lines)
		}
		texts = append(texts, e.Text)
	}
	if !strings.Contains(strings.Join(texts, "|"), "Alex takes the short form") || strings.Contains(strings.Join(texts, "|"), "Invoices") {
		t.Errorf("events = %q", texts)
	}
	if q := got.Questions; len(q) != 2 || q[0].Question != "Newer?" || q[1].Question != "Older?" || q[0].Ticket != "A3K9QP" || q[0].Asked.IsZero() {
		t.Errorf("questions = %+v", q)
	}
	if len(got.Problems) != 0 {
		t.Errorf("problems = %q", got.Problems)
	}
}

// What cannot be read is named, and hides nothing else.
func TestABrokenFileLeavesTheRestOfTheSummary(t *testing.T) {
	b := newPhoneBoard(t)
	b.cli("journal", "add", "done", "Exports work")
	b.ask("20261226T100000000Z-ada-1.json", questionRecord("2026-12-26T10:00:00Z", b.dir, "Go?", ""))
	b.ask("20261226T110000000Z-ada-2.json", "{")
	b.ask("20261226T110000000Z-other-2.json", "{")
	s, err := openStore()
	if err != nil {
		t.Fatal(err)
	}
	j, err := journal.Of(s)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(j.Dir, "summary.json"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	got := b.summary()
	if len(got.Questions) != 1 || got.Lines == nil || *got.Lines == 0 || len(got.Events) == 0 || got.Written != nil {
		t.Errorf("the rest is gone: %+v", got)
	}
	if p := strings.Join(got.Problems, "\n"); len(got.Problems) != 2 || !strings.Contains(p, "summary") || !strings.Contains(p, "ada-2") || strings.Contains(p, "other-2") {
		t.Errorf("problems = %q", got.Problems)
	}

	// The journal itself: a directory in its place cannot be read.
	file := filepath.Join(j.Dir, "journal.jsonl")
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(file, 0o700); err != nil {
		t.Fatal(err)
	}
	if got := b.summary(); len(got.Questions) != 1 || got.Lines != nil || !strings.Contains(strings.Join(got.Problems, "\n"), "the journal could not be read") {
		t.Errorf("without a journal: %+v", got)
	}
}

// The journal and the questions are the person's: whoever cannot sign gets
// neither, on this machine too.
func TestTheSummaryIsAnsweredOnlyToASignedLook(t *testing.T) {
	b := newPhoneBoard(t)
	b.cli("journal", "add", "done", "a secret")
	look := phone.Look{At: time.Now().Unix()}
	late := phone.Look{At: time.Now().Add(-time.Hour).Unix()}
	for name, body := range map[string]any{
		"unsigned":         map[string]any{},
		"signed as an ask": b.device.Ask(b.open, phone.Ask{ID: strings.Repeat("a", 32), Kind: "x", At: look.At}),
		"signed long ago":  b.device.Look(b.open, late),
		"an old session":   b.device.Look(b.device.Open(time.Now().Add(-time.Minute)), look),
	} {
		if w := b.post("/api/summary", body); w.Code != 409 || strings.Contains(w.Body.String(), "secret") {
			t.Errorf("%s: %d %s", name, w.Code, w.Body)
		}
	}
	for _, method := range []string{"GET", "POST"} {
		r := httptest.NewRequest(method, "/api/summary", strings.NewReader("{}"))
		r.Host = "127.0.0.1:7420"
		w := httptest.NewRecorder()
		b.page.ServeHTTP(w, r)
		if w.Code < 400 || strings.Contains(w.Body.String(), "secret") {
			t.Errorf("%s on 127.0.0.1: %d %s", method, w.Code, w.Body)
		}
	}
}

// A lane file nobody can read hides no ticket in work, and is named.
func TestADamagedLaneIsNamedInTheSummary(t *testing.T) {
	b := newPhoneBoard(t)
	held := createTicket(t, b.dir, "Held", "--mine")
	b.cli("pull", held)
	b.cli("move", held, "--to", "in-progress", "--force")
	b.cli("claim", held)
	files, err := filepath.Glob(filepath.Join(b.dir, ticket.DirName, "lanes", "*.md"))
	if err != nil || len(files) == 0 {
		t.Fatalf("lanes: %v %v", files, err)
	}
	for _, f := range files {
		if err := os.WriteFile(f, []byte("---\n: [\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got := b.summary()
	if len(got.Working) != 1 || !strings.Contains(strings.Join(got.Problems, "\n"), "the lanes of a board have a problem") {
		t.Errorf("working %+v, problems %q", got.Working, got.Problems)
	}
}

func TestEventsAreWhatAPersonAsksAbout(t *testing.T) {
	at := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	n := 0
	line := func(kind journal.Kind, id, to string) journal.Entry {
		n++
		return journal.Entry{At: at.Add(time.Duration(n) * time.Minute), Kind: kind, Tickets: []string{id}, Text: string(kind) + " " + id, To: to}
	}
	kinds := map[string]string{"in-progress": web.LaneWork, "signoff": web.LaneHuman, "blocked": web.LaneParking, "done": web.LaneTerminal}
	all := []journal.Entry{
		line(journal.Lane, "BACK", "signoff"), line(journal.Lane, "BACK", "in-progress"), // given back: nothing waits
		line(journal.Lane, "WAIT", "signoff"),
		line(journal.Lane, "STOP", "blocked"),
		line(journal.Merged, "OVER", ""), line(journal.Lane, "OVER", "done"), // said by the merge
		line(journal.Lane, "ALONE", "done"),
		line(journal.Lane, "GONE", journal.OffBoard),
		line(journal.Now, "X", ""), line(journal.Next, "X", ""),
		line(journal.Stuck, "X", ""),
	}
	// Written last, happened first.
	late := line(journal.Release, "", "")
	late.At = at
	got, isCut := eventsOf(append(all, late), kinds)
	var texts []string
	for _, e := range got {
		texts = append(texts, e.Text+":"+e.LaneKind)
	}
	if want := "stuck X:|lane GONE:|lane ALONE:terminal|merged OVER:|lane STOP:parking|lane WAIT:human|release :"; strings.Join(texts, "|") != want || isCut {
		t.Errorf("got  %s\nwant %s", strings.Join(texts, "|"), want)
	}
	if got[len(got)-1].Line != len(all)+1 {
		t.Errorf("the late line is number %d", got[len(got)-1].Line)
	}
	var many []journal.Entry
	for range summaryEvents + 1 {
		many = append(many, line(journal.Done, "X", ""))
	}
	late.At = at.Add(-time.Hour)
	many = append(many, late)
	if got, isCut := eventsOf(many, kinds); len(got) != summaryEvents || !isCut || got[len(got)-1].Line != len(many) {
		t.Errorf("%d events, cut %v, and the line written last must stay", len(got), isCut)
	}
}
