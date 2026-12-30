package worker

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestScreenShowsWhatTheTerminalShows(t *testing.T) {
	for _, c := range []struct {
		name, in string
		want     []string
	}{
		{"plain text", "one\ntwo\n", []string{"one", "two"}},
		{"nothing", "", nil},
		{"colours and trailing blanks", "\x1b[31mred\x1b[m   \n", []string{"red"}},
		{"placed by row and column", "\x1b[2J\x1b[H\x1b[2;3Hb\x1b[1Ha", []string{"a", "  b"}},
		{"a word overwritten in place", "Working\x1b[1GDone\x1b[K", []string{"Done"}},
		{"a redraw drops the old screen", "old\nold\x1b[2J\x1b[Hnew", []string{"new"}},
		{"erase below", "a\r\nb\r\nc\x1b[2;1H\x1b[J", []string{"a"}},
		{"a wide character takes two columns", "\x1b[1G日x\x1b[3Gy", []string{"日y"}},
		{"a sequence it does not know", "a\x1b[?25l\x1b]0;title\x07b", []string{"ab"}},
		{"a position beyond reason", "\x1b[99999999;99999999Hx\x1b[1;1Ha\x1b[J", []string{"a"}},
		{"cut in the middle of a sequence", "a\x1b[3", []string{"a"}},
	} {
		if got := Screen([]byte(c.in)); !slices.Equal(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

func TestRecordsReadsWhatSpawnWroteDown(t *testing.T) {
	common := t.TempDir()
	if recs, err := Records(common); err != nil || len(recs) != 0 {
		t.Fatalf("no record at all: %v, %v", recs, err)
	}
	dir := filepath.Join(common, "jaira", "panes")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	old := time.Unix(1000, 0)
	for name, body := range map[string]string{
		"bg-1":          "pane=bg-1\nticket=AB12CD\nlane=worker\nworktree=/w=1\nherdr=claude-bg\nsince=2000\n",
		"p1":            "pane=p1\nticket=ab12cd\nlane=review\r\nworktree=/w\n", // before since= and herdr=
		"half":          "pane=p2\n",
		"server-AB12CD": "pane=server-AB12CD\nticket=AB12CD\nlane=worker\nworktree=/w\n",
	} {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, old, old); err != nil {
			t.Fatal(err)
		}
	}
	recs, err := Records(common)
	if err != nil {
		t.Fatal(err)
	}
	want := []Record{
		{Pane: "bg-1", Ticket: "AB12CD", Lane: "worker", Worktree: "/w=1", Herdr: "claude-bg", Since: time.Unix(2000, 0)},
		{Pane: "p1", Ticket: "ab12cd", Lane: "review", Worktree: "/w", Since: old},
	}
	if !slices.Equal(recs, want) {
		t.Errorf("got %+v\nwant %+v", recs, want)
	}
	if recs[0].Starter() != "claude-bg" || recs[1].Starter() != "herdr" {
		t.Errorf("starters %s, %s", recs[0].Starter(), recs[1].Starter())
	}
}

// Every ticket an agent carries finds it: one record per ticket, the one it was
// started on first, each naming the others.
func TestAWorkerOfSeveralTicketsIsFoundUnderEach(t *testing.T) {
	got := perTicket(Record{Pane: "p1", Ticket: "AB12CD", Also: "EF34GH,JK56LM"})
	want := []Record{
		{Pane: "p1", Ticket: "AB12CD", Also: "EF34GH,JK56LM"},
		{Pane: "p1", Ticket: "EF34GH", Also: "AB12CD,JK56LM", Started: "AB12CD"},
		{Pane: "p1", Ticket: "JK56LM", Also: "AB12CD,EF34GH", Started: "AB12CD"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
}
