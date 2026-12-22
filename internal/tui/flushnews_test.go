package tui

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

// Every report of a flush is readable on the real footer, whatever else the
// same fetch brought.
func TestTheFooterShowsEveryFlushReport(t *testing.T) {
	const merged, held = "01AAAAAAAAAAAAAAAAAAMERGED", "01BBBBBBBBBBBBBBBBBBBHELDXX"
	mr := refsync.Report{Result: outbox.Result{ID: merged, Kind: outbox.KindTicket, Outcome: outbox.Rejected}, Merged: true}
	hr := refsync.Report{Result: outbox.Result{ID: held, Kind: outbox.KindTicket, Outcome: outbox.Held, Fields: []string{"goal", "context"}}}
	arrival := []refsync.Arrival{{ID: merged, Title: "shared", Mine: true, Changed: true}}

	for _, width := range []int{80, 120} {
		for name, reports := range map[string][]refsync.Report{"merged first": {mr, hr}, "held first": {hr, mr}} {
			for _, with := range []string{"alone", "arrival", "error"} {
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
				m.width, m.height = width, 40
				bare := strings.Count(m.statusBar(), "\n")

				msg := refFetchedMsg{}
				msg.held, msg.tickets = ticketNews(reports)
				switch with {
				case "arrival":
					msg.arrivals = arrival
				case "error":
					msg.err = errors.New("remote is not a repository")
				}
				m.Update(msg)
				if with == "error" {
					m.mode = modeBoard // the message is read and closed
				}

				footer := ansi.Strip(m.statusBar())
				if width == 80 && with == "arrival" && name == "merged first" {
					t.Log("\n" + footer)
				}
				flat := strings.Join(strings.Fields(footer), " ")
				h := ticket.Handle(held)
				for _, want := range []string{h + " is held", "goal, context", "'jaira resolve " + h + "'", ticket.Handle(merged) + ": someone else"} {
					if !strings.Contains(flat, want) {
						t.Errorf("%d, %s, %s: no %q in:\n%s", width, name, with, want, footer)
					}
				}
				if strings.Index(flat, h+" is held") > strings.Index(flat, ticket.Handle(merged)+": someone") {
					t.Errorf("%d, %s, %s: the held report is not first:\n%s", width, name, with, footer)
				}
				if with == "arrival" && !strings.Contains(flat, "is yours") {
					t.Errorf("%d, %s: the arrival is gone:\n%s", width, name, footer)
				}
				for _, l := range strings.Split(footer, "\n") {
					if ansi.StringWidth(l) > width {
						t.Errorf("%d: line too wide: %q", width, l)
					}
				}
				hints := footer[strings.Index(footer, "enter open"):]
				if strings.Count(hints, "\n") != bare {
					t.Errorf("%d, %s, %s: the key hints are squeezed:\n%s", width, name, with, footer)
				}
			}
		}
	}
}

// A report nobody has had on screen neither ages out nor is replaced by the
// next fetch's news.
func TestAFlushReportWaitsUntilTheBoardShowedIt(t *testing.T) {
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
	m.width, m.height = 80, 40
	m.Update(refFetchedMsg{tickets: []string{"AAAAAA: merged"}})
	m.flashAt = m.flashAt.Add(-2 * flashFor) // the person was on another screen
	m.Update(refFetchedMsg{arrivals: []refsync.Arrival{{ID: "01BBBBBBBBBBBBBBBBBBBBBBBB", Mine: true, Changed: true}}})
	if footer := ansi.Strip(m.statusBar()); !strings.Contains(footer, "AAAAAA: merged") || !strings.Contains(footer, "is yours") {
		t.Errorf("lost:\n%s", footer)
	}
	m.flashAt = m.flashAt.Add(-2 * flashFor)
	if line := m.flashLine(); line != "" {
		t.Errorf("seen news stays for ever: %q", line)
	}
}
