package move

import (
	"errors"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/gate"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/ticket"
)

func shortPathFixture(t *testing.T, status string, fields map[string]string) (*ticket.Store, gate.Env, *ticket.Ticket) {
	t.Helper()
	s, env := fixture(t)
	all, err := lane.Builtins()
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range all {
		if _, err := lane.Export(l, lane.ProjectLanesDir(s.Root), true); err != nil {
			t.Fatal(err)
		}
	}
	var ids []string
	for _, l := range all {
		ids = append(ids, l.ID)
	}
	if err := lane.SaveOrder(s.Root, ids); err != nil {
		t.Fatal(err)
	}
	if env.Lanes, err = lane.Load(s.Root); err != nil {
		t.Fatal(err)
	}
	f := map[string]string{
		"status": status, "goal": "g", "context": "c", "definition-of-done": "d", "assignee": "me",
		"outcome-what": "w", "outcome-why": "y", "outcome-resolves": "r", "test-verdict": "pass", "red-test": "TestX: got 1",
		"short-path": "bugfix", "short-path-why": "one word",
	}
	for k, v := range fields {
		f[k] = v
	}
	return s, env, mk(t, s, f)
}

func TestAnOutgrownChangeLandsOnTheFullPath(t *testing.T) {
	big := func(*ticket.Ticket) (string, error) { return "it changes 140 lines", nil }
	small := func(*ticket.Ticket) (string, error) { return "", nil }
	for _, c := range []struct {
		name, from, to string
		check          func(*ticket.Ticket) (string, error)
		lands          string
		leaves         bool
	}{
		{"small stays", "in-progress", "testing", small, "testing", false},
		{"found leaving the work", "in-progress", "testing", big, "critique", true},
		{"found leaving testing", "testing", "review", big, "critique", true},
		{"not asked before the work", "todo", "in-progress", big, "in-progress", false},
		{"not asked when parked", "in-progress", "blocked", big, "blocked", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, env, tk := shortPathFixture(t, c.from, nil)
			env.Outgrown = c.check
			res, err := Move(s, env, tk.ID, Request{To: c.to, Actor: "me", Reason: "r"})
			if err != nil || len(res.Refused) > 0 {
				t.Fatal(err, res)
			}
			got, err := s.Load(tk.ID)
			if err != nil {
				t.Fatal(err)
			}
			if got.Status != c.lands || got.Bugfix() == c.leaves || (res.LeftShortPath != "") != c.leaves {
				t.Errorf("in %s, short path %v, said %q", got.Status, got.Bugfix(), res.LeftShortPath)
			}
			if got.Round > 1 || got.BackCount != 0 {
				t.Errorf("counted as a send-back: round %d, back %d", got.Round, got.BackCount)
			}
			if said := strings.Contains(got.Body, "full path: it changes 140 lines"); said != c.leaves {
				t.Errorf("note on the ticket: %v, want %v\n%s", said, c.leaves, got.Body)
			}
		})
	}
}

// Three returns from testing are no reason to keep a change on the short path.
func TestTheLandingIsNotHeldToMaxRounds(t *testing.T) {
	s, env, tk := shortPathFixture(t, "testing", map[string]string{"back-from": "testing", "back-by": "lane", "back-count": "3"})
	env.Outgrown = func(*ticket.Ticket) (string, error) { return "it changes 140 lines", nil }
	res, err := Move(s, env, tk.ID, Request{To: "review", Actor: "me"})
	if err != nil || len(res.Refused) > 0 {
		t.Fatal(err, res)
	}
	if got, _ := s.Load(tk.ID); got.Status != "critique" {
		t.Errorf("in %s, want critique", got.Status)
	}
}

func TestAnUnmeasuredChangeIsNotMoved(t *testing.T) {
	s, env, tk := shortPathFixture(t, "in-progress", nil)
	env.Outgrown = func(*ticket.Ticket) (string, error) { return "", errors.New("git is gone") }
	if _, err := Move(s, env, tk.ID, Request{To: "testing", Actor: "me"}); err == nil || !strings.Contains(err.Error(), "git is gone") {
		t.Fatalf("got %v", err)
	}
	if got, _ := s.Load(tk.ID); got.Status != "in-progress" || !got.Bugfix() {
		t.Errorf("the refused move wrote: %s, %v", got.Status, got.Bugfix())
	}
}

func TestABlockerEndsTheShortPath(t *testing.T) {
	for _, c := range []struct {
		name, verdict, gaps string
		stays               bool
	}{
		{"send-back verdict", "send-back: DoD 2", "note: edge: x", false},
		{"blocker line", "", "note: edge: x\n- Blocker: wrong total", false},
		{"fix-now only", "accept: fine", "note: edge: fix-now: a guard", true},
	} {
		for _, way := range [][]string{{"in-progress"}, {"blocked", "in-progress"}, {"blocked", "review", "in-progress"}, {"blocked", "todo", "in-progress"}} {
			t.Run(c.name+" "+strings.Join(way, " "), func(t *testing.T) {
				s, env, tk := shortPathFixture(t, "review", map[string]string{"review-verdict": c.verdict, "review-gaps": c.gaps})
				for _, to := range way {
					res, err := Move(s, env, tk.ID, Request{To: to, Actor: "me", Reason: "r"})
					if err != nil || len(res.Refused) > 0 {
						t.Fatal(to, err, res)
					}
				}
				got, _ := s.Load(tk.ID)
				if got.Status != "in-progress" || got.Bugfix() != c.stays {
					t.Errorf("in %s, short path %v, want %v", got.Status, got.Bugfix(), c.stays)
				}
				if said := strings.Contains(got.Body, "full path: the review found a blocker"); said == c.stays {
					t.Errorf("note on the ticket: %v", said)
				}
				if !c.stays && env.Lanes.Next(got).ID != "critique" {
					t.Errorf("next is %s, want critique", env.Lanes.Next(got).ID)
				}
			})
		}
	}
}

// A ticket parked by a jaira that did not write parked-from yet, or from a lane
// the board lacks now, is held to everything: it does not say what it went
// through.
func TestAParkedTicketThatDoesNotSayFromWhereIsHeldToEverything(t *testing.T) {
	for _, from := range []string{"", "gone"} {
		for _, to := range []string{"review", "signoff"} {
			s, env, tk := shortPathFixture(t, "blocked", map[string]string{"parked-from": from, "red-test": "", "test-verdict": ""})
			res, err := Move(s, env, tk.ID, Request{To: to, Actor: "me"})
			if err != nil || len(res.Refused) == 0 {
				t.Errorf("parked from %q, to %s: not refused (%v)", from, to, err)
			}
		}
		s, env, tk := shortPathFixture(t, "blocked", map[string]string{"parked-from": from, "review-gaps": "blocker: x"})
		if _, err := Move(s, env, tk.ID, Request{To: "in-progress", Actor: "me"}); err != nil {
			t.Fatal(err)
		}
		if got, _ := s.Load(tk.ID); got.Status != "in-progress" || got.Bugfix() {
			t.Errorf("parked from %q with a blocker: in %s, short path %v", from, got.Status, got.Bugfix())
		}
	}
}
