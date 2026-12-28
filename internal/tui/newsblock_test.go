package tui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

func newsBoard(t *testing.T, width, height int) *Model {
	t.Helper()
	t.Setenv("JAIRA_HOME", filepath.Join(t.TempDir(), "home"))
	s, err := ticket.At(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	m, err := New(s)
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = width, height
	m.mode = modeBoard
	return m
}

// age lets the news that is on screen run out.
func age(m *Model) {
	for i := range m.news {
		if !m.news[i].at.IsZero() {
			m.news[i].at = m.news[i].at.Add(-2 * flashFor)
		}
	}
}

func shown(m *Model) string { return ansi.Strip(m.View().Content) }

func words(s string) string { return strings.Join(strings.Fields(s), " ") }

// The news never takes the board or the key hints away, and every report is
// drawn in full once before it goes.
func TestTheNewsBlockPagesThroughEveryReport(t *testing.T) {
	long := "LONG: someone else wrote it first (" + strings.Repeat("dropped words ", 150) + "the end)"
	for _, n := range []int{1, 10, 20} {
		m := newsBoard(t, 80, 24)
		var want []string
		for i := range n {
			want = append(want, fmt.Sprintf("R%02d: someone else wrote it first; your change was merged into theirs and goes out with the next send", i))
		}
		if n == 10 {
			want = append(want, long)
		}
		m.Update(refFetchedMsg{tickets: want})
		var seen []string
		pages := 0
		for ; pages < 60 && m.flashLine() != ""; pages++ {
			v := shown(m)
			if !strings.Contains(v, "q quit") || !strings.Contains(v, "Backlog") {
				t.Fatalf("%d reports: the board is gone:\n%s", n, v)
			}
			if pages == 0 && n > 1 && !strings.Contains(v, "more follow") {
				t.Errorf("%d reports: nothing says more follow:\n%s", n, v)
			}
			if again := shown(m); again != v {
				t.Errorf("%d reports: the page changes while it is up:\n%s\n%s", n, v, again)
			}
			for _, l := range strings.Split(v, "\n") {
				if strings.HasPrefix(l, "● ") || strings.HasPrefix(l, "  ") {
					seen = append(seen, strings.TrimPrefix(l, "● "))
				}
			}
			age(m)
		}
		all := words(strings.Join(seen, " "))
		all = strings.ReplaceAll(all, "… ", "")
		for _, w := range want {
			if w == long {
				if got := strings.Count(all, "dropped"); got < 150 || !strings.Contains(all, "the end)") {
					t.Errorf("the long report was not drawn in full: %d of 150 in %d pages", got, pages)
				}
			} else if !strings.Contains(all, w) {
				t.Errorf("%d reports: never on screen: %q", n, w)
			}
		}
		if m.flashLine() != "" || len(m.Unseen()) != 0 {
			t.Errorf("%d reports: left after %d pages: %q", n, pages, m.Unseen())
		}
	}
}

// A report that arrives while the board is not on screen waits for it.
func TestAReportWaitsUnderEveryOtherView(t *testing.T) {
	const line = "AAAAAA: merged"
	for name, md := range map[string]mode{
		"message": modeMessage, "release notes": modeReleaseNotes, "legend": modeLegend,
		"milestones": modeMilestones, "users": modeUsers, "links": modeLinks, "help": modeHelp,
		"detail": modeDetail, "pipeline": modePipeline, "lane": modeLaneFocus, "projects": modeProjects,
		"move": modeMove, "filter": modeFilter, "new": modeCreate, "reject": modeReject, "send back": modeSendBack,
		"delete": modeDelete, "edit": modeEdit, "layer": modeLayer,
	} {
		m := newsBoard(t, 80, 24)
		m.notes = &notesView{}
		m.moving, m.moveLanes = &ticket.Ticket{}, m.lanes
		m.mode = md
		m.Update(refFetchedMsg{tickets: []string{line}})
		shown(m)
		age(m)
		if got := m.Unseen(); len(got) != 1 {
			t.Errorf("%s: counted as seen", name)
			continue
		}
		m.mode = modeBoard
		if v := shown(m); !strings.Contains(v, line) {
			t.Errorf("%s: not drawn after:\n%s", name, v)
		}
		if got := m.Unseen(); len(got) != 0 {
			t.Errorf("%s: still unseen after the board drew it: %q", name, got)
		}
	}
}

// The message of a failed fetch holds the error alone, and says how to close it
// however long the error is.
func TestAFetchErrorKeepsItsDismissHint(t *testing.T) {
	m := newsBoard(t, 80, 24)
	m.Update(refFetchedMsg{err: errors.New(strings.Repeat("fatal: the remote said no. ", 80) + "END"), tickets: []string{"AAAAAA: merged"}})
	v := shown(m)
	if !strings.Contains(v, "esc dismiss") {
		t.Errorf("no dismiss hint:\n%s", v)
	}
	if strings.Contains(m.message, "AAAAAA") {
		t.Errorf("the report is repeated in the error: %q", m.message)
	}
	m.message = "short: " + strings.Repeat("word ", 40) + "END"
	if v := shown(m); !strings.Contains(v, "END") {
		t.Errorf("the message is cut at the right edge:\n%s", v)
	}
}

// Every write that did not simply go out has a line on the board.
func TestTheBoardWordsEveryOutcome(t *testing.T) {
	const id = "01AAAAAAAAAAAAAAAAAAFAILED"
	boom := errors.New("pre-receive hook declined")
	var reports []refsync.Report
	for _, k := range []outbox.Kind{outbox.KindTicket, outbox.KindMilestone, outbox.KindEpic} {
		for _, o := range []outbox.Outcome{outbox.Failed, outbox.Rejected} {
			reports = append(reports, refsync.Report{Result: outbox.Result{ID: id, Kind: k, Outcome: o, Op: outbox.OpWrite, Err: boom}})
		}
	}
	held, other := ticketNews(reports)
	if got := len(held) + len(other); got != len(reports) {
		t.Errorf("%d of %d reports have a line: %q %q", got, len(reports), held, other)
	}
}

// The board's own flush words what it collected before it failed.
func TestTheBoardFetchReportsBeforeTheFlushError(t *testing.T) {
	t.Setenv("JAIRA_HOME", filepath.Join(t.TempDir(), "home"))
	root := t.TempDir()
	bare := filepath.Join(root, "board.git")
	run(t, root, "git", "init", "--bare", "--quiet", bare)
	open := func(who string) (*ticket.Store, *refsync.Syncer) {
		dir := filepath.Join(root, who)
		run(t, root, "git", "clone", "--quiet", bare, dir)
		run(t, dir, "git", "config", "user.name", who)
		run(t, dir, "git", "config", "user.email", who+"@example.test")
		s, err := ticket.At(dir)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.Init(); err != nil {
			t.Fatal(err)
		}
		s.Actor = who
		return s, refsync.New(s, "origin", who)
	}
	_, ada := open("ada")
	_, grace := open("grace")
	id, other := ticket.NewID(time.Now()), "01ZZZZZZZZZZZZZZZZZZZZZZZZ"
	doc := func(id, title string) []byte { return []byte("---\nid: " + id + "\ntitle: " + title + "\n---\n") }
	send := func(y *refsync.Syncer, id, title string) {
		t.Helper()
		if err := y.Record(id, doc(id, title)); err != nil {
			t.Fatal(err)
		}
		if _, err := y.Flush(); err != nil {
			t.Fatal(err)
		}
	}
	send(ada, id, "one")
	lease, err := ada.Repo.SHA(id)
	if err != nil {
		t.Fatal(err)
	}
	if err := grace.Repo.Fetch(); err != nil {
		t.Fatal(err)
	}
	send(grace, id, "two")
	if err := ada.Box.Queue(id, outbox.OpDelete, nil, lease, "ada"); err != nil {
		t.Fatal(err)
	}
	if err := ada.Record(other, doc(other, "other")); err != nil {
		t.Fatal(err)
	}
	lock := filepath.Join(ada.Box.Dir, ".lock")
	hook := "#!/bin/sh\nrm -f '" + lock + "'\nmkdir '" + lock + "'\n"
	if err := os.WriteFile(filepath.Join(bare, "hooks", "pre-receive"), []byte(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	msg := fetchRefs(ada)().(refFetchedMsg)
	if msg.err == nil || len(msg.tickets) != 1 || !strings.Contains(msg.tickets[0], "not taken off the board") {
		t.Errorf("err %v, tickets %q", msg.err, msg.tickets)
	}
}
