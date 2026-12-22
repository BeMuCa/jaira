package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
)

// bothHoldATicket is two clones that both have the same ticket as a file.
func bothHoldATicket(t *testing.T) (ada, grace, id string) {
	t.Helper()
	t.Setenv("JAIRA_USER", "ada")
	ada, grace = twoBoards(t)
	id = createTicket(t, ada, "Shared", "--assignee", "ada")
	jsonOf(t, ada, "pull", id)
	paths, err := filepath.Glob(filepath.Join(ada, ".jaira", "tickets", id+"*.md"))
	if err != nil || len(paths) != 1 {
		t.Fatalf("ada's file: %v %v", paths, err)
	}
	body, err := os.ReadFile(paths[0])
	if err != nil {
		t.Fatal(err)
	}
	if err := (&gitref.Repo{Dir: grace}).Fetch(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(grace, ".jaira", "tickets", filepath.Base(paths[0])), body, 0o644); err != nil {
		t.Fatal(err)
	}
	return ada, grace, id
}

func say(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := runAndSend(t, dir, args...)
	if err != nil {
		t.Fatalf("%v: %v\n%s", args, err, out)
	}
	return out
}

func TestASecondSetAfterARejectedPushKeepsTheTeammatesField(t *testing.T) {
	ada, grace, id := bothHoldATicket(t)
	say(t, grace, "set", id, "context=TEAM")
	say(t, ada, "set", id, "goal=X")
	say(t, ada, "set", id, "goal=Y")
	got := remoteTicket(t, grace, id)
	if got.Context != "TEAM" || got.Goal != "Y" {
		t.Errorf("remote has context %q goal %q", got.Context, got.Goal)
	}
}

func TestAHeldTicketGoesOutOnlyAfterResolve(t *testing.T) {
	for _, side := range []string{"ours", "theirs"} {
		t.Run(side, func(t *testing.T) {
			ada, grace, id := bothHoldATicket(t)
			say(t, grace, "set", id, "goal=TEAM")
			say(t, ada, "set", id, "goal=MINE")
			say(t, ada, "set", id, "context=more")
			if got := remoteTicket(t, grace, id); got.Goal != "TEAM" || got.Context == "more" {
				t.Fatalf("a held ticket was sent: goal %q context %q", got.Goal, got.Context)
			}
			say(t, ada, "resolve", id, "--take-"+side)
			// Resolving is a write of its own; if the ref moved meanwhile
			// it is merged and goes with the next one.
			want := map[string]string{"ours": "MINE", "theirs": "TEAM"}[side]
			if got := remoteTicket(t, grace, id); got.Goal != want || got.Context != "more" {
				t.Errorf("remote has goal %q context %q, want %q", got.Goal, got.Context, want)
			}
		})
	}
}

// The page's not-pushed notice stays while the teammate's change is in
// conflict with the local ticket, and goes with the push after resolve.
func TestWebKeepsPushErrorWhileATicketIsHeld(t *testing.T) {
	ada, grace, id := bothHoldATicket(t)
	b := hubOver(t, ada)
	say(t, grace, "set", id, "goal=TEAM")
	for _, body := range []string{`{"goal":"MINE"}`, `{"context":"more"}`} {
		ans := b.want(200, "PATCH", "/"+id, body)
		msg := fmt.Sprint(ans["push_error"])
		if !strings.Contains(msg, "held") || !strings.Contains(msg, "goal") {
			t.Fatalf("PATCH %s: push_error %q", body, msg)
		}
	}
	say(t, ada, "resolve", id, "--take-ours")
	if ans := b.want(200, "PATCH", "/"+id, `{"context":"after"}`); ans["push_error"] != nil {
		t.Errorf("push_error after resolve: %v", ans["push_error"])
	}
}

// Conflict marks taken out by hand, as 'resolve' itself suggests.
func TestAConflictSettledByHandIsReleasedByResolve(t *testing.T) {
	ada, grace, id := bothHoldATicket(t)
	say(t, grace, "set", id, "goal=TEAM")
	say(t, ada, "set", id, "goal=MINE")
	paths, _ := filepath.Glob(filepath.Join(ada, ".jaira", "tickets", id+"*.md"))
	body, err := os.ReadFile(paths[0])
	if err != nil {
		t.Fatal(err)
	}
	var keep []string
	drop := false
	for _, line := range strings.Split(string(body), "\n") {
		if drop && strings.HasPrefix(line, " ") || drop && strings.HasPrefix(line, "-") && line != "---" {
			continue
		}
		drop = strings.HasPrefix(line, "merge-conflicts:") || strings.HasPrefix(line, "conflict-theirs-")
		if !drop {
			keep = append(keep, line)
		}
	}
	if err := os.WriteFile(paths[0], []byte(strings.Join(keep, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	say(t, ada, "resolve", id)
	if got := remoteTicket(t, grace, id); got.Goal != "MINE" {
		t.Errorf("remote has goal %q", got.Goal)
	}
}

// The merged result is theirs, so nothing is sent: what was dropped is still
// said, also by the command that flushes it on the way to another ticket.
func TestADroppedValueIsNamedEvenWhenTheirsWins(t *testing.T) {
	ada, grace, id := bothHoldATicket(t)
	if out, err := runCLI(t, ada, "set", id, "review-verdict=ADA"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	time.Sleep(1100 * time.Millisecond)
	say(t, grace, "set", id, "review-verdict=GRACE")

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stderr
	os.Stderr = w
	createTicket(t, ada, "other", "--assignee", "ada")
	os.Stderr = old
	w.Close()
	out, _ := io.ReadAll(r)
	if !strings.Contains(string(out), "ADA") {
		t.Errorf("the dropped value is not named:\n%s", out)
	}
}

func TestResolveTakeTheirsKeepsExternalWellFormed(t *testing.T) {
	ada, grace, id := bothHoldATicket(t)
	say(t, grace, "set", id, "external=GH-1")
	say(t, ada, "set", id, "external=GH-2")
	say(t, ada, "resolve", id, "--take-theirs")
	got := remoteTicket(t, grace, id)
	raw, _, _ := got.Doc().Scalar("external")
	if raw != "GH-1" {
		t.Errorf("external is %q\n%s", raw, got.Doc().Bytes())
	}
}
