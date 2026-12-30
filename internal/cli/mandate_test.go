package cli

import (
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/away"
	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/journal"
	"github.com/BeMuCa/jaira/core/project"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/ticket"
)

// Whoever calls: the person at a terminal, the cockpit for them, or an agent, whose
// harness may give it a terminal.
var callers = map[string]struct {
	terminal bool
	env      map[string]string
	isPerson bool
}{
	"a terminal":               {terminal: true, isPerson: true},
	"the cockpit":              {env: map[string]string{pressedEnv: "1"}, isPerson: true},
	"a pipe":                   {},
	"an agent":                 {env: map[string]string{"CLAUDECODE": "1"}},
	"an agent with a terminal": {terminal: true, env: map[string]string{"CLAUDECODE": "1"}},
	"an agent that says so":    {env: map[string]string{"CLAUDECODE": "1", pressedEnv: "1"}},
	"another agent":            {terminal: true, env: map[string]string{"JAIRA_SESSION_ID": "s"}},
}

func callAs(t *testing.T, name string) {
	t.Helper()
	for _, k := range []string{pressedEnv, "CLAUDECODE", "CLAUDE_SESSION_ID", "JAIRA_SESSION_ID"} {
		t.Setenv(k, callers[name].env[k])
	}
	was := atATerminal
	atATerminal = func() bool { return callers[name].terminal }
	t.Cleanup(func() { atATerminal = was })
}

// pressed makes the commands of this test the person's own, as the cockpit's are:
// only theirs takes a ticket out of or past a person's checkpoint.
func pressed(t *testing.T) {
	t.Helper()
	for _, k := range []string{"CLAUDECODE", "CLAUDE_SESSION_ID", "JAIRA_SESSION_ID"} {
		t.Setenv(k, "")
	}
	t.Setenv(pressedEnv, "1")
}

func TestOnlyThePersonTurnsTheMandateOn(t *testing.T) {
	for name, who := range callers {
		t.Run(name, func(t *testing.T) {
			dir := awayBoard(t)
			callAs(t, name)
			_, err := runCLI(t, dir, "mandate", "on")
			if _, reason := classify(err); who.isPerson != (err == nil) || err != nil && reason != "person_only" {
				t.Errorf("on: %v", err)
			}
			mustCLI(t, dir, "away")
			if got := readAway(t, dir); got.Mandate != who.isPerson || got.IsByPerson != who.isPerson || got.IsActing() != who.isPerson {
				t.Errorf("%+v", got)
			}
			if _, err := runCLI(t, dir, "mandate", "off"); err != nil || readAway(t, dir).Mandate {
				t.Errorf("off is anybody's: %v", err)
			}
		})
	}
	dir := awayBoard(t)
	if _, err := runCLI(t, dir, "mandate", "maybe"); exitCode(err) != ExitUsage {
		t.Errorf("maybe: %v", err)
	}
}

// leaves puts the person away in dir, with the mandate given.
func leaves(t *testing.T, dir string, isMandated, isAway, isByPerson bool) {
	t.Helper()
	if err := away.SetMandate(settings.Home(), project.Board(dir), isMandated); err != nil {
		t.Fatal(err)
	}
	to := away.Here
	if isAway {
		to = away.Away
	}
	if err := away.Set(settings.Home(), project.Board(dir), to, time.Time{}, isByPerson); err != nil {
		t.Fatal(err)
	}
}

func change(t *testing.T, dir, h string, do func(d interface{ SetScalar(k, v string) error }) error) {
	t.Helper()
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Mutate(h, func(tk *ticket.Ticket) error { return do(tk.Doc()) }); err != nil {
		t.Fatal(err)
	}
}

// inSignoff is a ticket of the person that passed its review and waits for them.
func inSignoff(t *testing.T) (dir, h string) {
	t.Helper()
	dir, _, commit := prGateFixture(t)
	h = fmt.Sprint(jsonCLI(t, dir, "create", "Export", "--goal", "g", "--context", "c", "--dod", "d", "--assignee", "Alexander Sacharov")["handle"])
	mustCLI(t, dir, "dod", h, "1", "--done", "--proof", "p")
	mustCLI(t, dir, "set", h, "outcome-what=w", "outcome-why=y", "outcome-resolves=r", "review-summary=s", "review-gaps=note: small", "review-check=c", "review-verdict=accept")
	mustCLI(t, dir, "move", h, "--to", "signoff", "--force")
	commit("feat(" + h + "): the work")
	return dir, h
}

func TestSignoffOpensToTheMandateAlone(t *testing.T) {
	for _, tc := range []struct {
		name                       string
		mandate, isAway, isPersons bool
		isAccepted                 bool
	}{
		{"neither", false, false, true, false},
		{"away alone", false, true, true, false},
		{"the mandate alone", true, false, true, false},
		{"away set by an agent", true, true, false, false},
		{"both", true, true, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir, h := inSignoff(t)
			leaves(t, dir, tc.mandate, tc.isAway, tc.isPersons)
			callAs(t, "an agent")
			out, err := runCLI(t, dir, "move", h, "--to", "done")
			shown := jsonCLI(t, dir, "show", h)
			if (err == nil) != tc.isAccepted || (shown["status"] == "done") != tc.isAccepted || (shown["accepted_while_away"] != nil) != tc.isAccepted {
				t.Fatalf("%v\n%s\nstatus %v, accepted %v", err, out, shown["status"], shown["accepted_while_away"])
			}
			if !tc.isAccepted {
				if !strings.Contains(fmt.Sprint(err), "is a human checkpoint") {
					t.Errorf("refused otherwise than today: %v", err)
				}
				return
			}
			if !strings.Contains(fmt.Sprint(shown["body"]), ticket.AcceptedAwayText) {
				t.Errorf("no note on the ticket: %v", shown["body"])
			}
			back, err := runCLI(t, dir, "back")
			if err != nil || !strings.Contains(back, "Accepted for you by the teamlead:\n") || strings.Count(back, h) != 1 {
				t.Errorf("the return: %s", back)
			}
			mustCLI(t, dir, "move", h, "--to", "in-progress")
			if got := jsonCLI(t, dir, "show", h)["accepted_while_away"]; got != nil {
				t.Errorf("given back, and still accepted: %v", got)
			}
		})
	}
}

// An agent's --force takes a ticket out of signoff only while the person is away
// and has the mandate on; each alone leaves it there.
func TestForceOpensSignoffOnlyUnderTheMandate(t *testing.T) {
	for _, tc := range []struct {
		name                       string
		mandate, isAway, isPersons bool
		isOpen                     bool
	}{
		{"neither", false, false, true, false},
		{"away alone", false, true, true, false},
		{"the mandate alone", true, false, true, false},
		{"away set by an agent", true, true, false, false},
		{"both", true, true, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir, h := inSignoff(t)
			leaves(t, dir, tc.mandate, tc.isAway, tc.isPersons)
			callAs(t, "an agent")
			for _, args := range [][]string{{"--dry-run"}, nil} {
				out, err := runCLI(t, dir, append([]string{"move", h, "--to", "done", "--force"}, args...)...)
				if (err == nil) != tc.isOpen {
					t.Errorf("%v: %v\n%s", args, err, out)
				}
			}
			if got := jsonCLI(t, dir, "show", h); (got["status"] == "done") != tc.isOpen {
				t.Errorf("status %v", got["status"])
			}
		})
	}
	// Under the mandate it accepts and nothing else: parking it that way would
	// read as accepted.
	parked, ph := inSignoff(t)
	leaves(t, parked, true, true, true)
	callAs(t, "an agent")
	if _, err := runCLI(t, parked, "move", ph, "--to", "blocked", "--reason", "r", "--force"); err == nil {
		t.Error("forced out of signoff into a lane that accepts nothing")
	}
	if got := jsonCLI(t, parked, "show", ph); got["status"] != "signoff" || got["accepted_while_away"] != nil {
		t.Errorf("status %v, accepted %v", got["status"], got["accepted_while_away"])
	}

	// Somebody else's ticket stays closed under the mandate too.
	dir, h := inSignoff(t)
	change(t, dir, h, func(d interface{ SetScalar(k, v string) error }) error {
		return d.SetScalar(ticket.FieldAssignee, "somebody else")
	})
	leaves(t, dir, true, true, true)
	callAs(t, "an agent")
	if _, err := runCLI(t, dir, "move", h, "--to", "done", "--force"); err == nil {
		t.Error("forced somebody else's ticket out of signoff")
	}
}

// Whatever a person would still have to look at keeps the ticket where it is.
// peopleSay puts lines on the board's people list, as anybody who may push can.
func peopleSay(t *testing.T, dir, lines string) {
	t.Helper()
	// Everything goes in on stdin and only stdout comes back: a path would be
	// filtered by core.autocrlf, and git's warning about it would end up in the id.
	git := func(stdin string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.Stdin = strings.NewReader(stdin)
		var errOut strings.Builder
		cmd.Stderr = &errOut
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, errOut.String())
		}
		return strings.TrimSpace(string(out))
	}
	blob := git(lines, "hash-object", "-w", "--stdin")
	tree := git("100644 blob "+blob+"\t"+gitref.PeopleFile+"\n", "mktree")
	gitRun(t, dir, "update-ref", gitref.PeopleRef, git("", "commit-tree", tree, "-m", "people"))
}

// Both make Berk's tickets the person's for every other command: Berk as another
// name of the person, and the person as another name of Berk.
var widened = map[string]string{
	"berk is an alias of the person": "Alexander Sacharov: berk\n",
	"the person is an alias of berk": "berk: Alexander Sacharov\n",
}

func TestThePeopleListNeverWidensTheMandate(t *testing.T) {
	for name, lines := range widened {
		t.Run(name, func(t *testing.T) {
			dir, h := inSignoff(t)
			change(t, dir, h, func(d interface{ SetScalar(k, v string) error }) error {
				return d.SetScalar(ticket.FieldAssignee, "berk")
			})
			peopleSay(t, dir, lines)
			leaves(t, dir, true, true, true)
			callAs(t, "an agent")
			for _, args := range [][]string{{"--dry-run"}, {}} {
				if _, err := runCLI(t, dir, append([]string{"move", h, "--to", "done"}, args...)...); err == nil || !strings.Contains(err.Error(), "the mandate covers only") {
					t.Errorf("%v: %v", args, err)
				}
			}
			if got := jsonCLI(t, dir, "show", h); got["status"] != "signoff" || got["accepted_while_away"] != nil {
				t.Errorf("status %v, accepted %v", got["status"], got["accepted_while_away"])
			}
		})
	}
}

func TestTheMandateLetsNothingUnfinishedThrough(t *testing.T) {
	set := func(k, v string) func(*testing.T, string, string) {
		return func(t *testing.T, dir, h string) {
			change(t, dir, h, func(d interface{ SetScalar(k, v string) error }) error { return d.SetScalar(k, v) })
		}
	}
	for _, tc := range []struct {
		name string
		do   func(t *testing.T, dir, h string)
		want string
	}{
		{"somebody else's", set(ticket.FieldAssignee, "berk"), "belongs to berk"},
		{"nobody's", set(ticket.FieldAssignee, ""), "belongs to nobody"},
		{"nobody's, after other moves", func(t *testing.T, dir, h string) {
			set(ticket.FieldAssignee, "")(t, dir, h)
			callAs(t, "an agent")
			for _, args := range [][]string{{"--to", "done"}, {"--to", "blocked", "--reason", "r"}, {"--to", "signoff", "--question", "q"}, {"--to", "signoff", "--note", "n"}} {
				_, _ = runCLI(t, dir, append([]string{"move", h}, args...)...)
				if got := jsonCLI(t, dir, "show", h)["assignee"]; got != nil && got != "" {
					t.Errorf("claimed by %v: %v", args, got)
				}
			}
			set(ticket.FieldQuestion, "")(t, dir, h)
		}, "belongs to nobody"},
		{"an open question", set(ticket.FieldQuestion, "which?"), "open question"},
		{"a blocker", set(ticket.FieldReviewGaps, "note: a\n- blocker: b"), "names a blocker"},
		{"sent back", set(ticket.FieldReviewVerdict, "send-back"), "send-back"},
		{"never reviewed", set(ticket.FieldReviewVerdict, ""), "still owes review-verdict"},
		{"reviewed in an earlier round", set(ticket.FieldRound, "2"), "not from round 2"},
		{"an open criterion", func(t *testing.T, dir, h string) { mustCLI(t, dir, "dod", h, "--add", "more") }, "definition of done"},
		{"into a lane that is not the last", nil, "is a human checkpoint"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir, h := inSignoff(t)
			to := "done"
			if tc.do == nil {
				to = "blocked"
			} else {
				tc.do(t, dir, h)
			}
			leaves(t, dir, true, true, true)
			callAs(t, "an agent")
			_, err := runCLI(t, dir, "move", h, "--to", to, "--reason", "r")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("got %v, want %q", err, tc.want)
			}
			if got := jsonCLI(t, dir, "show", h)["accepted_while_away"]; got != nil {
				t.Errorf("marked: %v", got)
			}
			if got := jsonCLI(t, dir, "show", h)["assignee"]; strings.HasPrefix(tc.name, "nobody's") && got != "" && got != nil {
				t.Errorf("claimed by the refused move: %v", got)
			}
		})
	}
}

// Overruled by hand it is that hand's acceptance, not the mandate's; and nobody
// writes the mark by hand.
func TestOnlyTheMandateMarksATicket(t *testing.T) {
	for name := range callers {
		t.Run(name, func(t *testing.T) {
			dir, h := inSignoff(t)
			leaves(t, dir, true, true, true)
			if _, err := runCLI(t, dir, "set", h, ticket.FieldAcceptedAway+"=2026-12-29T10:00:00Z"); exitCode(err) != ExitUsage {
				t.Errorf("set by hand: %v", err)
			}
			callAs(t, name)
			// Under the mandate an agent's --force accepts for the person, and
			// the ticket says so; the person's own does not.
			mustCLI(t, dir, "move", h, "--to", "done", "--force")
			isForPerson := !callers[name].isPerson
			if got := jsonCLI(t, dir, "show", h); got["status"] != "done" || (got["accepted_while_away"] != nil) != isForPerson {
				t.Errorf("status %v, accepted %v", got["status"], got["accepted_while_away"])
			}
			if out, err := runCLI(t, dir, "back"); err != nil || strings.Contains(out, "Accepted for you") != isForPerson {
				t.Errorf("the return: %v\n%s", err, out)
			}
		})
	}
}

// Every one is named, past the few lines a return shows of anything else.
func TestTheReturnNamesAllThatWereAccepted(t *testing.T) {
	dir := awayBoard(t)
	mustCLI(t, dir, "away")
	begunEarlier(t, time.Hour)
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	j, err := journal.Of(s)
	if err != nil {
		t.Fatal(err)
	}
	const n = 3 * awayShown
	for i := range n {
		if err := j.Add(journal.Entry{At: time.Now().Add(-time.Minute), Kind: journal.Accepted, Tickets: []string{fmt.Sprintf("AAAA%02d", i)}, Text: "t"}); err != nil {
			t.Fatal(err)
		}
	}
	if out, err := runCLI(t, dir, "back"); err != nil || strings.Count(out, "AAAA") != n {
		t.Errorf("%v\n%s", err, out)
	}
}

func TestPRGateOpensAndMergesUnderTheMandate(t *testing.T) {
	dir, ticketIn, commit := prGateFixture(t)
	if out, err := exec.Command("git", "-C", dir, "remote", "add", "origin", "https://github.com/me/jaira.git").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	mine, theirs := ticketIn("done"), ticketIn("done")
	mustCLI(t, dir, "set", mine, "assignee=Alexander Sacharov")
	mustCLI(t, dir, "set", theirs, "assignee=berk")
	commit("feat(" + mine + "): the work")
	head, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}

	state := "SUCCESS"
	oldRun, oldLook := prRun, prLook
	t.Cleanup(func() { prRun, prLook = oldRun, oldLook })
	prLook = func(string) (string, error) { return "/usr/bin/gh", nil }
	prRun = func(d, name string, args ...string) ([]byte, error) {
		line := name + " " + strings.Join(args, " ")
		switch {
		case strings.HasPrefix(line, "git config"):
			return nil, prExit{1, ""}
		case name == "git":
			return oldRun(d, name, args...)
		case strings.HasPrefix(line, "gh repo view"):
			return []byte(`{"nameWithOwner":"me/jaira"}`), nil
		case strings.HasPrefix(line, "gh api graphql"):
			rollup := "null"
			if state != "" {
				rollup = `{"state":"` + state + `"}`
			}
			return []byte(listAnswer(fmt.Sprintf(`{"number":7,"url":"https://x/7","state":"OPEN","headRepository":{"nameWithOwner":"me/jaira"},"head":{"nodes":[{"commit":{"oid":%q,"statusCheckRollup":%s}}]}}`, strings.TrimSpace(string(head)), rollup))), nil
		}
		return nil, errors.New("unexpected: " + line)
	}
	reasons := func() []string {
		t.Helper()
		var out []string
		for _, args := range [][]string{{"master"}, {"--merge", "master"}, {"--land", "master"}} {
			_, err := runCLI(t, dir, append([]string{"roles", "pr-gate"}, args...)...)
			_, reason := classify(err)
			if err == nil {
				reason = "ok"
			}
			out = append(out, reason)
		}
		return out
	}
	is := func(what string, want ...string) {
		t.Helper()
		if got := reasons(); !slices.Equal(got, want) {
			t.Errorf("%s: open, merge, land = %v, want %v", what, got, want)
		}
	}
	callAs(t, "an agent")
	is("without it", "pr_person", "not_agent", "not_none")
	leaves(t, dir, true, true, false)
	is("away by an agent", "pr_person", "not_agent", "not_none")
	leaves(t, dir, true, true, true)
	is("with it", "ok", "ok", "not_none")
	if got := jsonCLI(t, dir, "roles", "pr-gate", "--merge", "master"); got["by_mandate"] != true {
		t.Errorf("--json: %v", got)
	}
	// Green is asked on every board, one without a CI included.
	for s, want := range map[string]string{"FAILURE": "ci_red", "PENDING": "ci_running", "": "ci_none"} {
		state = s
		is("CI "+s, "ok", want, "not_none")
	}
	state = "SUCCESS"

	commit("fix(" + theirs + "): of somebody else")
	if head, err = exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output(); err != nil {
		t.Fatal(err)
	}
	is("a ticket of somebody else", "not_owner", "not_owner", "not_none")
	for name, lines := range widened {
		peopleSay(t, dir, lines)
		is(name, "not_owner", "not_owner", "not_none")
	}
	gitRun(t, dir, "update-ref", "-d", gitref.PeopleRef)

	// Back again, and the board lets agents merge: the CI is still asked for what
	// nobody but the teamlead accepted.
	onBase(t, dir, settings.BoardLandPath(dir), "agent")
	leaves(t, dir, false, false, true)
	is("a person accepted it", "pr_person", "ok", "not_none")
	change(t, dir, mine, func(d interface{ SetScalar(k, v string) error }) error {
		return d.SetScalar(ticket.FieldAcceptedAway, "2026-12-29T10:00:00Z")
	})
	state = "FAILURE"
	is("the teamlead accepted it", "pr_person", "ci_red", "not_none")

	// Without a pull request no CI looks either.
	setPR(t, dir, "none")
	is("a board without pull requests", "no_pull_requests", "ci_red", "accepted_away")
	callAs(t, "a terminal")
	is("and the person lands it", "no_pull_requests", "ci_red", "ok")
}

// Whatever command writes the assignee: with the mandate on an agent takes nothing
// off somebody else, or the mandate would accept it next.
func TestNoAgentTakesATicketOffSomebodyUnderTheMandate(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	_, grace, h, _ := handOverSetup(t)
	send := func(args ...string) {
		t.Helper()
		if out, err := runAndSend(t, grace, args...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	send("fetch")
	send("milestone", "create", "m1", h)
	ways := [][]string{
		{"set", h, "assignee=grace"}, {"set", h, "assignee="}, {"take", h},
		{"pull", h, "--steal"}, {"release", h, "--force"}, {"milestone", "assign", "m1", "grace"},
		{"reject", h, "--why", "no", "--force"},
	}
	refused := func(what string) {
		t.Helper()
		for _, args := range ways {
			_, err := runAndSend(t, grace, args...)
			if exitCode(err) != ExitValidation || !strings.Contains(err.Error(), "belongs to ada") {
				t.Errorf("%s, %v: %v", what, args, err)
			}
			if got := jsonCLI(t, grace, "show", h)["assignee"]; got != "ada" {
				t.Fatalf("%s, %v: the ticket is %v's", what, args, got)
			}
		}
	}
	leaves(t, grace, true, false, true)
	callAs(t, "an agent")
	refused("only on its ref")
	// The page asks per request, not who started its server.
	page := func(what string) {
		t.Helper()
		for _, who := range []string{"an agent", "a terminal"} {
			callAs(t, who)
			src, h1 := pageOn(t, grace)
			full := jsonCLI(t, grace, "show", h)["id"].(string)
			if w := webDo(t, h1, "PATCH", "/api/tickets/"+full, `{"assignee":"grace","was":"ada"}`); w.Code != 409 || !strings.Contains(w.Body.String(), "belongs to ada") {
				t.Errorf("%s, server of %s, unsigned: %d %s", what, who, w.Code, w.Body)
			}
			if _, err := src.SetAssignee(full, "grace", "ada", true); err != nil {
				t.Errorf("%s, server of %s, signed: %v", what, who, err)
			}
			if _, err := src.SetAssignee(full, "ada", "grace", false); err != nil {
				t.Errorf("%s: one's own given away: %v", what, err)
			}
		}
		callAs(t, "an agent")
	}
	page("only on its ref")
	callAs(t, "a terminal")
	leaves(t, grace, false, false, true)
	send("pull", h, "--steal")
	send("set", h, "assignee=ada")
	leaves(t, grace, true, true, true)
	callAs(t, "an agent")
	ways = slices.DeleteFunc(ways, func(w []string) bool { return w[0] == "pull" }) // takes nothing where the file is
	refused("a file here")
	page("a file here")

	// Refused before anything is written: no branch pushed, no ticket given away.
	send("create", "of nobody")
	free := handleFromList(t, grace, "of nobody")
	send("milestone", "create", "m2", free, h)
	if _, err := runAndSend(t, grace, "milestone", "assign", "m2", "grace"); exitCode(err) != ExitValidation {
		t.Errorf("m2: %v", err)
	}
	if got := jsonCLI(t, grace, "show", free)["assignee"]; got != nil && got != "" {
		t.Errorf("refused, and %s is %v's", free, got)
	}
	gitRun(t, grace, "checkout", "-q", "-b", "feat/refused")
	if _, err := runAndSend(t, grace, "handover", h, "grace"); exitCode(err) != ExitValidation {
		t.Errorf("handover: %v", err)
	}
	if got := gitOut(t, grace, "ls-remote", "origin", "refs/heads/feat/refused"); got != "" {
		t.Errorf("refused, and the branch is pushed: %s", got)
	}

	// To a third one it may go, and the person themselves takes what they want.
	send("set", h, "assignee=carol")
	callAs(t, "a terminal")
	send("take", h)
	// One's own is one's own, and without the mandate all is as ever.
	callAs(t, "an agent")
	send("set", h, "assignee=")
	leaves(t, grace, false, false, true)
	send("set", h, "assignee=ada")
	send("take", h)

	// Archiving and deleting take a ticket off the board just as well.
	for _, args := range [][]string{{"archive"}, {"delete", "--force"}} {
		for _, c := range []struct {
			who                string
			isMandate, refused bool
		}{{"an agent", true, true}, {"an agent", false, false}, {"a terminal", true, false}} {
			callAs(t, "a terminal")
			title := args[0] + " by " + c.who + fmt.Sprint(c.isMandate)
			send("create", title)
			other := handleFromList(t, grace, title)
			send("set", other, "assignee=ada")
			leaves(t, grace, c.isMandate, true, true)
			callAs(t, c.who)
			_, err := runAndSend(t, grace, append([]string{args[0], other}, args[1:]...)...)
			if refused := exitCode(err) == ExitValidation; refused != c.refused || !c.refused && err != nil {
				t.Errorf("%s by %s, mandate %v: %v", args[0], c.who, c.isMandate, err)
			}
			if c.refused {
				if got := jsonCLI(t, grace, "show", other)["assignee"]; got != "ada" {
					t.Errorf("refused, and %s is %v's", other, got)
				}
			}
		}
	}

	// Rejecting another's ticket: the person always, an agent only without the mandate.
	for _, c := range []struct {
		who       string
		isMandate bool
	}{{"a terminal", true}, {"an agent", false}} {
		send("create", c.who)
		other := handleFromList(t, grace, c.who)
		send("set", other, "assignee=ada")
		leaves(t, grace, c.isMandate, true, true)
		callAs(t, c.who)
		send("reject", other, "--why", "no", "--force")
	}
}

// Where a parked ticket came from decides which checkpoints are ahead of it.
func TestParkedFromCannotBeSet(t *testing.T) {
	dir, h := inSignoff(t)
	if _, err := runCLI(t, dir, "set", h, ticket.FieldParkedFrom+"=done"); exitCode(err) != ExitUsage {
		t.Errorf("set parked-from: %v", err)
	}
	// Nor under a name that writes a line of its own.
	for _, a := range []string{"approved: [signoff by x]\nzz=1", "parked-from: done\nzz=1", `"approved"=[signoff by x]`} {
		if _, err := runCLI(t, dir, "set", h, a); err == nil {
			t.Errorf("set %q went through", a)
		}
	}
	if got := jsonCLI(t, dir, "show", h); got["status"] != "signoff" || len(got["approved"].([]any)) != 0 {
		t.Errorf("status %v approved %v", got["status"], got["approved"])
	}
}
