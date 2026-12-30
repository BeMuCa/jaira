package gate

import (
	"slices"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
)

// shortTicket is a ticket on the short path with these further fields filled.
func shortTicket(t *testing.T, status string, fields map[string]string) *ticket.Ticket {
	t.Helper()
	all := map[string]string{
		ticket.FieldID: "01MAY8X26VZYCYV52FXF52P4MZ", ticket.FieldTitle: "t", ticket.FieldStatus: status,
		ticket.FieldGoal: "g", ticket.FieldContext: "c", ticket.FieldDoD: "d", ticket.FieldAssignee: "me",
		ticket.FieldShortPath: "bugfix", ticket.FieldShortPathWhy: "one word",
	}
	for k, v := range fields {
		all[k] = v
	}
	tk, err := ticket.Decode(ticket.NewDoc(all, nil, ""), "")
	if err != nil {
		t.Fatal(err)
	}
	return tk
}

func codesOf(vs Violations) []string {
	var out []string
	for _, v := range vs {
		out = append(out, v.Code)
	}
	return out
}

func TestTheShortPathIsWalkedInFull(t *testing.T) {
	worked := map[string]string{
		"outcome-what": "w", "outcome-why": "y", "outcome-resolves": "r", "test-verdict": "pass: x", "red-test": "TestX: got 1",
	}
	reviewed := map[string]string{"review-summary": "s", "review-gaps": "none", "review-verdict": "accept: x", "review-check": "1. x"}
	with := func(drop string, more ...map[string]string) map[string]string {
		out := map[string]string{}
		for _, m := range append(more, worked) {
			for k, v := range m {
				if k != drop {
					out[k] = v
				}
			}
		}
		return out
	}
	for _, c := range []struct {
		name, from, to string
		fields         map[string]string
		want           string // "" means the move passes
	}{
		{"work to testing", "in-progress", "testing", with("red-test"), ""},
		{"work to a lane left out", "in-progress", "critique", with(""), CodeStepNotChosen},
		{"testing owes no hunt-verdict", "testing", "review", with(""), ""},
		{"no red test", "testing", "review", with("red-test"), CodeNeedsRedTest},
		{"testing jumped", "in-progress", "review", with("test-verdict"), CodeShortPathJump},
		{"review to the person", "review", "signoff", with("", reviewed), ""},
		{"review jumped", "testing", "signoff", with(""), CodeShortPathJump},
		{"review jumped on an old verdict", "testing", "signoff", with("", reviewed), CodeShortPathJump},
		{"review jumped out of blocked", "blocked", "signoff", with("", reviewed, map[string]string{"parked-from": "testing"}), CodeShortPathJump},
		{"a question goes to the person", "in-progress", "human", with("red-test"), ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			env := testEnv(t)
			env.Hunt = func(*ticket.Ticket) HuntReport { return HuntReport{CodeChanged: true} }
			vs := CheckAdvance(env, shortTicket(t, c.from, c.fields), Request{To: c.to, Actor: "me", Question: "q"})
			if c.want == "" && len(vs) > 0 {
				t.Fatalf("refused: %v", vs)
			}
			if c.want != "" && !slices.Contains(codesOf(vs), c.want) {
				t.Fatalf("got %v, want %s", vs, c.want)
			}
		})
	}
}

// Without the path the same ticket owes the hunt, and no red test.
func TestTheFullPathIsAsItWas(t *testing.T) {
	env := testEnv(t)
	env.Hunt = func(*ticket.Ticket) HuntReport { return HuntReport{CodeChanged: true} }
	tk := shortTicket(t, "testing", map[string]string{"test-verdict": "pass", "short-path": ""})
	got := codesOf(CheckAdvance(env, tk, Request{To: "signoff", Actor: "me"}))
	if !slices.Contains(got, CodeMissingProduces) || !slices.Contains(got, CodeNeedsBughunt) {
		t.Errorf("got %v, want the hunt-verdict and the hunt owed", got)
	}
	if slices.Contains(got, CodeNeedsRedTest) || slices.Contains(got, CodeShortPathJump) {
		t.Errorf("a ticket on the full path was held to the short one: %v", got)
	}
}

// A board that keeps the hunt on its short path is held to it.
func TestABoardMayKeepTheHunt(t *testing.T) {
	env := testEnv(t)
	for _, l := range env.Lanes.Lanes {
		if l.ID == "testing" {
			l.BugfixSkips = nil
		}
	}
	env.Hunt = func(*ticket.Ticket) HuntReport { return HuntReport{CodeChanged: true} }
	tk := shortTicket(t, "review", nil)
	if got := codesOf(CheckAdvance(env, tk, Request{To: "signoff", Actor: "me"})); !slices.Contains(got, CodeNeedsBughunt) {
		t.Errorf("got %v, want %s", got, CodeNeedsBughunt)
	}
	if n := strings.Join(env.Lanes.NotChecked(tk), " "); n != "critique optimize" {
		t.Errorf("not checked: %s", n)
	}
}
