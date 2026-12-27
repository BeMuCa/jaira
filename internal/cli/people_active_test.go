package cli

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestPeopleActiveNamesWhoIsWorkingHere(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	ada, _ := twoBoards(t)
	if out, err := runAndSend(t, ada, "create", "for grace", "--assignee", "grace"); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	// One commit from long ago that must not count, then one this week by someone
	// with no ticket here. The old one goes first: git log --since stops at the
	// first commit past the cutoff, so it must not sit on top of the recent one.
	old := exec.Command("git", "-c", "user.name=old-timer", "-c", "user.email=old@example.test", "commit", "--allow-empty", "-q", "-m", "long ago")
	old.Dir = ada
	old.Env = append(os.Environ(), "GIT_AUTHOR_DATE=2020-01-01T00:00:00Z", "GIT_COMMITTER_DATE=2020-01-01T00:00:00Z")
	if out, err := old.CombinedOutput(); err != nil {
		t.Fatalf("old commit: %v\n%s", err, out)
	}
	gitRun(t, ada, "-c", "user.name=zoe", "-c", "user.email=zoe@example.test", "commit", "--allow-empty", "-q", "-m", "this week")
	gitRun(t, ada, "-c", "user.name=github-actions", "-c", "user.email=1+github-actions[bot]@users.noreply.github.com", "commit", "--allow-empty", "-q", "-m", "a workflow")

	got := jsonCLI(t, ada, "people")
	active, _ := got["active"].([]any)
	names := map[string]bool{}
	for _, n := range active {
		s, _ := n.(string)
		names[s] = true
	}
	for _, want := range []string{"ada", "grace", "zoe"} {
		if !names[want] {
			t.Errorf("active %v, want %s in it", active, want)
		}
	}
	if names["github-actions"] {
		t.Errorf("active %v, a bot is nobody to work with", active)
	}
	if names["old-timer"] {
		t.Errorf("active %v, a commit from 2020 must not count", active)
	}

	text, err := runCLI(t, ada, "people")
	if err != nil {
		t.Fatalf("people: %v\n%s", err, text)
	}
	if !strings.Contains(text, "active (") || !strings.Contains(text, "zoe") || strings.Contains(text, "old-timer") {
		t.Errorf("people text %q, want an active section with zoe and without old-timer", text)
	}
}
