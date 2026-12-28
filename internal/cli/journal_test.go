package cli

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/journal"
	"github.com/BeMuCa/jaira/core/ticket"
)

func TestJournalCommands(t *testing.T) {
	clone := cloneWithRemotes(t, "")
	h := ticketIn(t, clone, "export")
	gitRun(t, clone, "commit", "--quiet", "--allow-empty", "-m", "x")
	tree := filepath.Join(filepath.Dir(clone), "tree")
	gitRun(t, clone, "worktree", "add", "--quiet", tree)
	// The board is not committed; the worktree gets one of its own.
	mustCLI(t, tree, "init")

	mustCLI(t, clone, "journal", "add", "done", "--ticket", h, "Large files", "work")
	mustCLI(t, tree, "journal", "add", "next", "Invoices")

	out, err := runCLI(t, tree, "--json", "journal", "--since", "1h")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	var got struct{ Entries []journal.Entry }
	if err := json.Unmarshal([]byte(out[strings.Index(out, "{"):]), &got); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if es := got.Entries; len(es) != 2 || es[0].Kind != journal.Done || es[0].Tickets[0] != h || es[0].Text != "Large files work" || time.Since(es[0].At) > time.Minute || es[1].Kind != journal.Next {
		t.Errorf("both worktrees share one journal: %+v", es)
	}
	out, _ = runCLI(t, clone, "journal")
	if !strings.Contains(out, "done     "+h+" Large files work") {
		t.Errorf("text:\n%s", out)
	}
	if out, _ = runCLI(t, clone, "journal", "--since", "2099-01-01"); !strings.Contains(out, "Nothing since 2099-01-01") {
		t.Errorf("nothing since:\n%s", out)
	}

	for _, args := range [][]string{
		{"journal", "add", "lane", "x"}, {"journal", "add", "done", " "}, {"journal", "--since", "soon"},
		{"journal", "summary", "write", "--state", "working", "--line", "a", "--next", "b"},
	} {
		if _, err := runCLI(t, clone, args...); err == nil {
			t.Errorf("%v: accepted", args)
		} else if code, _ := classify(err); code != ExitUsage {
			t.Errorf("%v: exit %d, want 2", args, code)
		}
	}
	if _, err := runCLI(t, clone, "journal", "add", "done", "--ticket", "ZZZZZZ", "x"); err == nil {
		t.Error("an unknown ticket was accepted")
	}

	write := []string{"journal", "summary", "write", "--seen", "2.0", "--state", "working", "--line", "Exports are ready.", "--done", "11:45 Large files", "--next", "Invoices"}
	mustCLI(t, clone, write...)
	if out, _ = runCLI(t, tree, "journal", "summary"); !strings.Contains(out, "Working: Exports are ready.") || !strings.Contains(out, "Nothing new since") || !strings.Contains(out, "--seen 2.1 ") {
		t.Errorf("summary:\n%s", out)
	}
	_, err = runCLI(t, clone, append(write, "--line", strings.Repeat("word ", 120))...)
	if code, reason := classify(err); code != ExitValidation || reason != "bad_summary" {
		t.Errorf("too long: exit %d %s", code, reason)
	}
	_, err = runCLI(t, clone, write...)
	if code, reason := classify(err); code != ExitValidation || reason != "newer_summary" {
		t.Errorf("a second writer from the same read: exit %d %s", code, reason)
	}
	_, err = runCLI(t, clone, append(write, "--seen", "x")...)
	if code, _ := classify(err); code != ExitUsage {
		t.Errorf("a mark that is none: exit %d", code)
	}
}

// 'journal sync' writes merges and releases without anybody typing them.
func TestJournalSyncReadsTheForge(t *testing.T) {
	dir, h, branch := prBoard(t)
	at := time.Now().UTC().Add(time.Minute).Format(time.RFC3339)
	fakeForge(t, branch, `{"data":{"repository":{"pullRequests":{"nodes":[{"number":7,"title":"Export","mergedAt":"`+at+`","headRefName":"`+branch+`"}]},"releases":{"nodes":[{"tagName":"v1.2.3","name":"One","publishedAt":"`+at+`"}]}}}}`)
	mustCLI(t, dir, "journal", "sync")
	out, _ := runCLI(t, dir, "journal")
	for _, want := range []string{"merged   " + h + " #7 Export", "release  v1.2.3 One", "releases as of"} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in:\n%s", want, out)
		}
	}
	fakeForge(t, branch, "!gone")
	mustCLI(t, dir, "journal", "sync")
	if out, _ = runCLI(t, dir, "journal"); !strings.Contains(out, "not read: gh: gone") {
		t.Errorf("a forge that fails is not named:\n%s", out)
	}
}

// A rejected ticket is off the board and still a ticket of it: a pull request
// that names it is labelled with it.
func TestKnownHandlesHoldRejectedOnes(t *testing.T) {
	clone := cloneWithRemotes(t, "")
	h := ticketIn(t, clone, "unwanted")
	mustCLI(t, clone, "reject", h, "--why", "not needed", "--force")
	s, err := ticket.At(clone)
	if err != nil {
		t.Fatal(err)
	}
	newSyncer(s, nil, nil)
	if known := handlesOf(s); !known(h) || known("ZZZZZZ") {
		t.Errorf("known: %v, a made-up one: %v", known(h), known("ZZZZZZ"))
	}
}

func TestParseTimeSince(t *testing.T) {
	now := time.Date(2026, 12, 26, 15, 0, 0, 0, time.Local)
	for in, want := range map[string]time.Time{
		"90m":                  now.Add(-90 * time.Minute),
		"3d":                   now.AddDate(0, 0, -3),
		"14:30":                time.Date(2026, 12, 26, 14, 30, 0, 0, time.Local),
		"2026-12-25":           time.Date(2026, 12, 25, 0, 0, 0, 0, time.Local),
		"2026-12-25 08:15":     time.Date(2026, 12, 25, 8, 15, 0, 0, time.Local),
		"2026-12-25T08:15:00Z": time.Date(2026, 12, 25, 8, 15, 0, 0, time.UTC),
	} {
		if got, err := parseTimeSince(in, now); err != nil || !got.Equal(want) {
			t.Errorf("%q = %v, %v; want %v", in, got, err, want)
		}
	}
	for _, in := range []string{"", "-3d", "-1h", "yesterday"} {
		if _, err := parseTimeSince(in, now); err == nil {
			t.Errorf("%q was taken", in)
		}
	}
}
