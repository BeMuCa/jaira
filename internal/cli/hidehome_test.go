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
		{"set", func(id, p string) []string { return []string{"set", id, "goal=read " + p, "review-check=1. cat " + p} }},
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
