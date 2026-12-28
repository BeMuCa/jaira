package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/edit"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

// writesWithoutAFile runs one command on a ticket this checkout has no file of.
// The ref has to hold the change, and git has to have nothing new to report.
func writesWithoutAFile(t *testing.T, holds func(*ticket.Ticket) bool, args ...string) {
	t.Helper()
	t.Setenv("JAIRA_USER", "ada")
	clone := cloneWithRemotes(t, "origin")
	h := ticketIn(t, clone, "on the ref alone")
	id := onlyRefID(t, clone)
	before := gitOut(t, clone, "status", "--porcelain", "--ignored")

	mustCLI(t, clone, append([]string{args[0], h}, args[1:]...)...)
	flushRefs()
	if r := remoteTicket(t, clone, id); !holds(r) {
		t.Errorf("the change is not on the ref: %+v", r)
	}
	if after := gitOut(t, clone, "status", "--porcelain", "--ignored"); after != before {
		t.Errorf("git status changed:\n%s\nwas:\n%s", after, before)
	}
	if files := ticketFiles(t, clone); len(files) != 0 {
		t.Errorf("a ticket file was made: %v", files)
	}
}

func TestNoteNeedsNoTicketFile(t *testing.T) {
	writesWithoutAFile(t, func(r *ticket.Ticket) bool { return strings.Contains(r.Body, "found it") }, "note", "found it")
}

func TestMoveNeedsNoTicketFile(t *testing.T) {
	writesWithoutAFile(t, func(r *ticket.Ticket) bool { return r.Status == "todo" }, "move", "--to", "todo", "--force")
}

func TestDodNeedsNoTicketFile(t *testing.T) {
	writesWithoutAFile(t, func(r *ticket.Ticket) bool {
		return r.DoDItems[0].State == ticket.StateDone
	}, "dod", "1", "--done", "--proof", "p")
}

func TestSetNeedsNoTicketFile(t *testing.T) {
	writesWithoutAFile(t, func(r *ticket.Ticket) bool { return r.Goal == "a goal" }, "set", "goal=a goal")
}

func TestClaimNeedsNoTicketFile(t *testing.T) {
	writesWithoutAFile(t, func(r *ticket.Ticket) bool { return r.ClaimedBy != "" }, "claim")
}

// Without git, and without a remote, there is no ref: the file is the ticket.
func TestABoardWithoutARefKeepsWritingTheFile(t *testing.T) {
	for name, prepare := range map[string]func(t *testing.T) string{
		"no remote": repoWithCommit,
		"no git": func(t *testing.T) string {
			t.Setenv("JAIRA_HOME", filepath.Join(t.TempDir(), "home"))
			return t.TempDir()
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("JAIRA_USER", "ada")
			dir := prepare(t)
			mustCLI(t, dir, "init")
			h := ticket.Handle(createTicket(t, dir, "a file"))
			for _, args := range [][]string{
				{"note", h, "found it"}, {"set", h, "goal=a goal"}, {"dod", h, "1", "--done", "--proof", "p"},
				{"claim", h}, {"move", h, "--to", "todo", "--force"},
			} {
				mustCLI(t, dir, args...)
			}
			files := ticketFiles(t, dir)
			if len(files) != 1 {
				t.Fatalf("ticket files: %v", files)
			}
			b, err := os.ReadFile(files[0])
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{"found it", "goal: a goal", "- [x] d", "claimed-by: ", "status: todo"} {
				if !strings.Contains(string(b), want) {
					t.Errorf("the file does not hold %q:\n%s", want, b)
				}
			}
		})
	}
}

// A ticket that belongs to somebody else stays theirs: claim says so, pull refuses.
func TestClaimAndPullLeaveSomebodyElsesTicketTheirs(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	clone := cloneWithRemotes(t, "origin")
	h := ticketIn(t, clone, "grace's")
	id := onlyRefID(t, clone)
	mustCLI(t, clone, "set", h, "assignee=grace")
	flushRefs()

	out, err := runCLI(t, clone, "claim", h)
	if err != nil {
		t.Fatalf("claim: %v\n%s", err, out)
	}
	if !strings.Contains(out, "assigned to grace") || !strings.Contains(out, "jaira take "+h) {
		t.Errorf("claim does not say whose ticket it is:\n%s", out)
	}
	if got := jsonOf(t, clone, "claim", h); got["assigned_to"] != "grace" {
		t.Errorf("claim --json: %v", got)
	}
	flushRefs()
	if r := remoteTicket(t, clone, id); r.Assignee != "grace" || r.ClaimedBy == "" {
		t.Errorf("after the claim: assignee %q, claimed by %q", r.Assignee, r.ClaimedBy)
	}
	var coded *codedError
	if out, err := runCLI(t, clone, "pull", h); !errors.As(err, &coded) {
		t.Errorf("the pull was not refused: %v\n%s", err, out)
	}
	if r := remoteTicket(t, clone, id); r.Assignee != "grace" {
		t.Errorf("after the pull: assignee %q", r.Assignee)
	}
}

// A handover commits and pushes the branch, so a ticket that takes no write is
// refused before that.
func TestAHandoverOfARejectedTicketPushesNothing(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	clone := cloneWithRemotes(t, "origin")
	h := ticketIn(t, clone, "rejected")
	gitRun(t, clone, "commit", "--quiet", "--allow-empty", "-m", "start")
	gitRun(t, clone, "checkout", "--quiet", "-b", "feat/x")
	mustCLI(t, clone, "reject", h, "--why", "no", "--force")
	if out, err := runCLI(t, clone, "handover", h, "grace"); !errors.Is(err, ticket.ErrRejected) {
		t.Errorf("the handover was not refused as rejected: %v\n%s", err, out)
	}
	if out := gitOut(t, clone, "ls-remote", "--heads", "origin", "feat/x"); out != "" {
		t.Errorf("the branch was pushed: %s", out)
	}
}

// Two sessions in two worktrees claim one ticket at once: one gets it.
func TestOfTwoClaimsAtOnceOneIsRefused(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	clone := cloneWithRemotes(t, "origin")
	ticketIn(t, clone, "wanted twice")
	id := onlyRefID(t, clone)
	gitRun(t, clone, "commit", "--quiet", "--allow-empty", "-m", "start")
	gitRun(t, clone, "worktree", "add", "--quiet", "-b", "x", clone+"-wt")
	mustCLI(t, clone+"-wt", "init")
	var wg sync.WaitGroup
	errs := make([]error, 6)
	for i := range errs {
		// A store of its own for each, as each command has one.
		s, err := ticket.At([]string{clone, clone + "-wt"}[i%2])
		if err != nil {
			t.Fatal(err)
		}
		y := refsync.New(s, "origin", "ada")
		s.Recorder, s.Source = y, y
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = edit.Claim(s, id, fmt.Sprintf("session-%d", i), false, time.Now())
		}()
	}
	wg.Wait()
	won := 0
	for _, err := range errs {
		var no *edit.Refusal
		switch {
		case err == nil:
			won++
		case !errors.As(err, &no) || no.Reason != "claimed":
			t.Error(err)
		}
	}
	if won != 1 {
		t.Errorf("%d sessions hold the ticket", won)
	}
}

// typing answers a prompt and lets somebody else write while it is typed.
type typing struct {
	meanwhile func()
	text      *strings.Reader
}

func (r *typing) Read(p []byte) (int, error) {
	if r.meanwhile != nil {
		r.meanwhile()
		r.meanwhile = nil
	}
	return r.text.Read(p)
}

// The handle is typed for the ticket as it was shown. A note that came in
// meanwhile is not deleted with it.
func TestADeleteConfirmedForAnOlderStateIsRefused(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	clone := cloneWithRemotes(t, "origin")
	h := ticketIn(t, clone, "a probe")
	root := newRoot("test")
	root.SetOut(io.Discard)
	root.SetErr(io.Discard)
	root.SetIn(&typing{text: strings.NewReader(h + "\n"), meanwhile: func() { mustCLI(t, clone, "note", h, "meanwhile") }})
	root.SetArgs([]string{"-C", clone, "delete", h})
	if err := root.Execute(); !errors.Is(err, ticket.ErrChanged) {
		t.Errorf("the delete was not refused as changed: %v", err)
	}
	if out, err := runCLI(t, clone, "show", h); err != nil || !strings.Contains(out, "meanwhile") {
		t.Errorf("the note is gone: %v\n%s", err, out)
	}
}
