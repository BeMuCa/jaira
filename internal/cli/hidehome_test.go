package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
)

// homeOf gives the test a home directory with a name to look for.
func homeOf(t *testing.T) string {
	t.Helper()
	home := filepath.Join(t.TempDir(), "annwhohasaname")
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	return home
}

func TestEveryWritingCommandHidesTheHomeDirectory(t *testing.T) {
	for _, c := range []struct {
		name string
		args func(id, path string) []string
	}{
		{"create", func(_, p string) []string {
			return []string{"create", p + " is broken", "--goal", "g " + p, "--context", "c " + p + "\nsecond " + p, "--dod", "d " + p}
		}},
		{"note", func(id, p string) []string { return []string{"note", id, "see " + p} }},
		{"set", func(id, p string) []string { return []string{"set", id, "goal=read " + p} }},
		{"set --append", func(id, p string) []string { return []string{"set", id, "--append", "review-gaps=note: " + p} }},
		{"dod --add", func(id, p string) []string { return []string{"dod", id, "--add", "read " + p} }},
		{"dod --proof", func(id, p string) []string { return []string{"dod", id, "1", "--done", "--proof", p + ":12"} }},
		{"dod --text", func(id, p string) []string { return []string{"dod", id, "1", "--text", "read " + p} }},
		{"move", func(id, p string) []string {
			return []string{"move", id, "--to", "blocked", "--reason", "b " + p, "--what", "w " + p, "--why", "y " + p, "--resolves", "r " + p, "--force"}
		}},
		{"reject", func(id, p string) []string { return []string{"reject", id, "--why", "lies in " + p, "--force"} }},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir, id := dodTestStore(t)
			home := homeOf(t)
			if out, err := runCLI(t, dir, c.args(id, filepath.Join(home, "p", "x.go"))...); err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			shown := false
			for _, f := range filesUnder(t, dir) {
				b, err := os.ReadFile(f)
				if err != nil {
					t.Fatal(err)
				}
				if strings.Contains(string(b), filepath.Base(home)) || strings.Contains(f, filepath.Base(home)) {
					t.Errorf("%s names the home directory:\n%s", f, b)
				}
				shown = shown || strings.Contains(string(b), "~")
			}
			if !shown {
				t.Error("no ticket carries the path as ~")
			}
		})
	}
}

// Rejecting a ticket that is only on its ref writes the ref without the store.
func TestARejectionOnTheRefHidesTheHomeDirectory(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	creator := cloneWithRemotes(t, "origin")
	h := ticketIn(t, creator, "nobody needs this")
	other := secondClone(t, creator)
	id := onlyRefID(t, creator)
	home := homeOf(t)
	if out, err := runCLI(t, other, "reject", h, "--why", "lies in "+filepath.Join(home, "p"), "--force"); err != nil {
		t.Fatalf("reject: %v\n%s", err, out)
	}
	if got, want := remoteTicket(t, creator, id).Rejected.Why, "lies in ~"+string(filepath.Separator)+"p"; got != want {
		t.Errorf("the ref says %q, want %q", got, want)
	}
}

// A task whose subject names a home path matches the ticket made from it, so
// the next sync does not write that ticket again.
func TestSyncTasksKnowsASubjectWithAHomePathAgain(t *testing.T) {
	dir, _ := dodTestStore(t)
	home := homeOf(t)
	payload := func(status string) string {
		f := filepath.Join(t.TempDir(), "tasks.json")
		subject := filepath.ToSlash(filepath.Join(home, "p")) + " is broken"
		if err := os.WriteFile(f, []byte(`{"tasks":[{"id":"1","subject":"`+subject+`","status":"`+status+`"}]}`), 0o644); err != nil {
			t.Fatal(err)
		}
		return f
	}
	if out, err := runCLI(t, dir, "sync-tasks", "--file", payload("pending")); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	out, err := runCLI(t, dir, "--json", "sync-tasks", "--file", payload("in_progress"))
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if !strings.Contains(out, `"updated": null`) {
		t.Errorf("the second sync wrote the ticket again:\n%s", out)
	}
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	all, _ := s.List()
	if len(all) != 2 {
		t.Errorf("%d tickets, want the fixture's and one from the task", len(all))
	}
}

// The same outcome typed again is no replacement, though the store holds ~.
func TestMoveTakesAnOutcomeWithAHomePathTwice(t *testing.T) {
	dir, id := dodTestStore(t)
	home := homeOf(t)
	what := "wrote " + filepath.Join(home, "x")
	if out, err := runCLI(t, dir, "set", id, "outcome-what="+what); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if out, err := runCLI(t, dir, "move", id, "--to", "todo", "--force", "--what", what); err != nil {
		t.Errorf("%v\n%s", err, out)
	}
	if out, err := runCLI(t, dir, "move", id, "--to", "backlog", "--force", "--what", what+"2"); err == nil {
		t.Errorf("another outcome was let through:\n%s", out)
	}
}

// review-verdict-gaps is a copy of review-gaps; a path from before this rule
// that stays in the one stays in the other, or they read as two rounds.
func TestTheCopyOfReviewGapsStaysTheSame(t *testing.T) {
	dir, id := dodTestStore(t)
	home := homeOf(t)
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	old := "note: edge: " + filepath.Join(home, "old")
	tk, err := s.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	if err := tk.Doc().SetScalar(ticket.FieldReviewGaps, old); err != nil {
		t.Fatal(err)
	}
	if err := s.Save(tk); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"set", id, "review-verdict=accept: fine"},
		{"set", id, "--append", "review-gaps=note: edge: " + filepath.Join(home, "new")},
	} {
		if out, err := runCLI(t, dir, args...); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		if tk, err = s.Load(id); err != nil {
			t.Fatal(err)
		}
		gaps, _, _ := tk.Doc().Scalar(ticket.FieldReviewGaps)
		kept, _, _ := tk.Doc().Scalar(ticket.FieldReviewVerdictGaps)
		if gaps != kept || !strings.HasPrefix(gaps, old) {
			t.Errorf("after %v: review-gaps %q, copy %q", args, gaps, kept)
		}
	}
}

// Pulling a rejected ticket back copies the reason into a note on the ref.
func TestPullingARejectedTicketHidesTheHomeDirectory(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	creator := cloneWithRemotes(t, "origin")
	h := ticketIn(t, creator, "nobody needs this")
	other := secondClone(t, creator)
	id := onlyRefID(t, creator)
	path := filepath.Join(homeOf(t), "p")
	// Rejected before jaira hid it: under another home the path is not ours.
	mine := os.Getenv("HOME")
	homeOf(t)
	if out, err := runCLI(t, other, "reject", h, "--why", "lies in "+path, "--force"); err != nil {
		t.Fatalf("reject: %v\n%s", err, out)
	}
	t.Setenv("HOME", mine)
	t.Setenv("USERPROFILE", mine)
	if out, err := runCLI(t, other, "pull", h); err != nil {
		t.Fatalf("pull: %v\n%s", err, out)
	}
	if body := remoteTicket(t, creator, id).Doc().Body(); strings.Contains(body, path) || !strings.Contains(body, "lies in ~") {
		t.Errorf("the note on the ref:\n%s", body)
	}
}

func TestSetRefusesAHomePathInReviewCheck(t *testing.T) {
	dir, id := dodTestStore(t)
	home := homeOf(t)
	out, err := runCLI(t, dir, "set", id, "goal=other", "review-check=cat "+filepath.Join(home, "x"))
	if err == nil {
		t.Fatalf("a home path in review-check was taken:\n%s", out)
	}
	if code, reason := classify(err); code != ExitValidation || reason != "home_in_review_check" {
		t.Errorf("exit %d, reason %q (%v)", code, reason, err)
	}
	if !strings.Contains(err.Error(), "~/...") {
		t.Errorf("the refusal does not say what to write: %v", err)
	}
	s, serr := ticket.At(dir)
	if serr != nil {
		t.Fatal(serr)
	}
	if tk, lerr := s.Load(id); lerr != nil || tk.Goal != "" || tk.ReviewCheck != "" {
		t.Errorf("the refused command wrote something: %+v (%v)", tk, lerr)
	}
}
