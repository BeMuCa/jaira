package cli

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/ticket"
)

// A ticket whose code lives in a second repository — one without a remote,
// as on 06.12. — reaches done through --commits-from, with no sha typed by
// hand: the commits there that name the ticket are recorded as
// "<repo>@<sha>", and the directory is written nowhere on the ticket.
func TestMoveToDoneWithCommitsFromASecondRepository(t *testing.T) {
	if !gitrepo.Available() {
		t.Skip("git is not on PATH")
	}
	root := t.TempDir()
	board := filepath.Join(root, "board")
	code := filepath.Join(root, "my code")
	t.Setenv("JAIRA_USER", "Alexander Sacharov")
	t.Setenv("JAIRA_HOME", filepath.Join(root, "home"))

	git := func(dir string, args ...string) string {
		t.Helper()
		out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
		}
		return strings.TrimSpace(string(out))
	}
	for _, dir := range []string{board, code} {
		if out, err := exec.Command("git", "init", "-q", "-b", "master", dir).CombinedOutput(); err != nil {
			t.Fatalf("git init: %v\n%s", err, out)
		}
		git(dir, "config", "user.email", "fixture@example.com")
		git(dir, "config", "user.name", "Fixture")
	}

	s, err := ticket.At(board)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	// Without a lane only a person leaves, so an agent's move reaches done.
	if out, err := runCLI(t, board, "lanes", "remove", "signoff"); err != nil {
		t.Fatalf("lanes remove signoff: %v\n%s", err, out)
	}
	id := ticket.NewID(time.Now())
	if _, err := s.Create(map[string]string{
		ticket.FieldID: id, ticket.FieldTitle: "t", ticket.FieldStatus: "todo",
		ticket.FieldAssignee: "Alexander Sacharov", ticket.FieldGoal: "g", ticket.FieldContext: "c",
		ticket.FieldOutcomeWhat: "w", ticket.FieldOutcomeWhy: "y", ticket.FieldOutcomeResolves: "r",
	}, nil, "\n## Definition of Done\n\n- [x] the criterion\n"); err != nil {
		t.Fatal(err)
	}
	h := ticket.Handle(id)

	git(code, "commit", "-q", "--allow-empty", "-m", "chore: unrelated")
	git(code, "commit", "-q", "--allow-empty", "-m", "fix("+h+"): the change")
	want := "my-code@" + git(code, "rev-parse", "HEAD")

	// Without it the move is refused, and the refusal names the way.
	out, err := runCLI(t, board, "move", h, "--to", "done")
	if err == nil {
		t.Fatalf("move without commits was accepted:\n%s", out)
	}
	if !strings.Contains(out+err.Error(), "--commits-from") {
		t.Errorf("the refusal does not name --commits-from:\n%s", out)
	}

	if out, err := runCLI(t, board, "move", h, "--to", "done", "--commits-from", code); err != nil {
		t.Fatalf("move --commits-from: %v\n%s", err, out)
	}
	got, err := s.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "done" {
		t.Errorf("status %q, want done", got.Status)
	}
	if len(got.Commits) != 1 || got.Commits[0] != want {
		t.Errorf("commits %q, want [%s]", got.Commits, want)
	}
	raw := string(readTicketFile(t, board))
	if strings.Contains(raw, root) {
		t.Errorf("the ticket records a machine-local path:\n%s", raw)
	}
}

// What --commits-from refuses: the board's own repository, a directory
// outside any repository, and a repository with no commit naming the ticket.
// Each refusal says what is wrong and writes nothing.
func TestCommitsFromRefusals(t *testing.T) {
	if !gitrepo.Available() {
		t.Skip("git is not on PATH")
	}
	root := t.TempDir()
	board := filepath.Join(root, "board")
	empty := filepath.Join(root, "empty")
	plain := t.TempDir()
	t.Setenv("JAIRA_USER", "Alexander Sacharov")
	t.Setenv("JAIRA_HOME", filepath.Join(root, "home"))
	for _, dir := range []string{board, empty} {
		if out, err := exec.Command("git", "init", "-q", "-b", "master", dir).CombinedOutput(); err != nil {
			t.Fatalf("git init: %v\n%s", err, out)
		}
	}
	s, err := ticket.At(board)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	id := ticket.NewID(time.Now())
	if _, err := s.Create(map[string]string{ticket.FieldID: id, ticket.FieldTitle: "t", ticket.FieldStatus: "todo"}, nil, ""); err != nil {
		t.Fatal(err)
	}
	h := ticket.Handle(id)
	before := string(readTicketFile(t, board))
	for _, c := range []struct{ dir, says string }{
		{board, "board's own repository"},
		{filepath.Join(board, ".jaira"), "board's own repository"},
		{plain, "not inside a git repository"},
		{empty, "no commit there names " + h},
	} {
		out, err := runCLI(t, board, "move", h, "--to", "todo", "--commits-from", c.dir)
		if err == nil {
			t.Errorf("--commits-from %s was accepted:\n%s", c.dir, out)
			continue
		}
		if !strings.Contains(out+err.Error(), c.says) {
			t.Errorf("--commits-from %s: output does not say %q:\n%s", c.dir, c.says, out)
		}
	}
	if after := string(readTicketFile(t, board)); after != before {
		t.Errorf("a refused --commits-from wrote the ticket")
	}
}
