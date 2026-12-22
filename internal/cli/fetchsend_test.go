package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/ticket"
)

// waitingNote leaves one pulled ticket with a note that was written and never
// sent, the state 'jaira fetch' is asked to settle.
func waitingNote(t *testing.T) (clone, h, id string) {
	t.Helper()
	t.Setenv("JAIRA_USER", "ada")
	clone = cloneWithRemotes(t, "origin")
	h = ticketIn(t, clone, "waiting write")
	if out, err := runCLI(t, clone, "pull", h); err != nil {
		t.Fatalf("pull: %v\n%s", err, out)
	}
	id = onlyRefID(t, clone)
	offline(t, clone, func() {
		if out, err := runCLI(t, clone, "note", h, "written offline"); err != nil {
			t.Fatalf("note: %v\n%s", err, out)
		}
	})
	return clone, h, id
}

func waiting(t *testing.T) []outbox.Entry {
	t.Helper()
	queued, err := refs.Box.List()
	if err != nil {
		t.Fatal(err)
	}
	return queued
}

func refSHA(t *testing.T, clone, id string) string {
	t.Helper()
	r := &gitref.Repo{Dir: clone}
	if err := r.Fetch(); err != nil {
		t.Fatal(err)
	}
	sha, err := r.SHA(id)
	if err != nil {
		t.Fatal(err)
	}
	return sha
}

func typedFetch(t *testing.T, clone string, args ...string) (stderr string) {
	t.Helper()
	return stderrOf(t, func() {
		if out, err := runAndSend(t, clone, append([]string{"fetch"}, args...)...); err != nil {
			t.Fatalf("fetch: %v\n%s", err, out)
		}
	})
}

func TestTypedFetchSendsWhatWaits(t *testing.T) {
	clone, _, id := waitingNote(t)
	typedFetch(t, clone)
	if q := waiting(t); len(q) != 0 {
		t.Errorf("still queued after a typed fetch: %d", len(q))
	}
	if got := remoteTicket(t, clone, id).Body; !strings.Contains(got, "written offline") {
		t.Errorf("the note did not reach the remote:\n%s", got)
	}
}

func TestRejectRefusalNamesACommandThatSends(t *testing.T) {
	clone, h, id := waitingNote(t)
	files, err := filepath.Glob(filepath.Join(clone, ".jaira", "tickets", id+"*.md"))
	if err != nil || len(files) != 1 {
		t.Fatalf("ticket file: %v %v", files, err)
	}
	if err := os.Remove(files[0]); err != nil {
		t.Fatal(err)
	}
	reject := []string{"reject", h, "--why", "no", "--force"}
	out, err := runCLI(t, clone, reject...)
	if err == nil || !strings.Contains(err.Error(), "'jaira fetch'") {
		t.Fatalf("reject of a ticket with a waiting write: %v\n%s", err, out)
	}
	typedFetch(t, clone)
	if out, err := runCLI(t, clone, reject...); err != nil {
		t.Fatalf("still refused after the command the refusal names: %v\n%s", err, out)
	}
}

func TestTypedFetchReportsAMergeAndAHeldTicket(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	ada, grace := twoBoards(t)
	for _, title := range []string{"merged one", "held one"} {
		if out, err := runAndSend(t, ada, "create", title); err != nil {
			t.Fatalf("create: %v\n%s", err, out)
		}
	}
	ids, err := (&gitref.Repo{Dir: ada}).List()
	if err != nil || len(ids) != 2 {
		t.Fatalf("ticket refs: %v (%v)", ids, err)
	}
	for _, dir := range []string{ada, grace} {
		if out, err := runCLI(t, dir, "fetch"); err != nil {
			t.Fatalf("fetch: %v\n%s", err, out)
		}
		for _, id := range ids {
			if out, err := runCLI(t, dir, "pull", ticket.Handle(id)); err != nil {
				t.Fatalf("pull: %v\n%s", err, out)
			}
		}
	}
	merged, held := ticket.Handle(ids[0]), ticket.Handle(ids[1])
	offline(t, ada, func() {
		for _, h := range []string{merged, held} {
			if out, err := runCLI(t, ada, "set", h, "goal=ada's goal"); err != nil {
				t.Fatalf("set: %v\n%s", err, out)
			}
		}
	})
	for _, args := range [][]string{{"set", merged, "title=grace's title"}, {"set", held, "goal=grace's goal"}} {
		if out, err := runAndSend(t, grace, args...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}

	stderr := typedFetch(t, ada)
	for _, want := range []string{
		merged + ": someone else wrote it first; your change was merged into theirs",
		held + " is held, not sent: goal changed on both sides",
	} {
		if n := strings.Count(stderr, want); n != 1 {
			t.Errorf("%q said %d times:\n%s", want, n, stderr)
		}
	}
}

// Only a typed fetch sends a ticket: nobody reads the detached one.
func TestBackgroundFetchSendsNoTicket(t *testing.T) {
	clone, _, id := waitingNote(t)
	before := refSHA(t, clone, id)
	stderr := stderrOf(t, func() { backgroundFetch(t, clone) })
	if stderr != "" {
		t.Errorf("the background fetch said something:\n%s", stderr)
	}
	if after := refSHA(t, clone, id); after != before {
		t.Error("the background fetch sent the ticket")
	}
	if q := waiting(t); len(q) != 1 {
		t.Errorf("queued: %d", len(q))
	}
	typedFetch(t, clone)
	if q := waiting(t); len(q) != 0 {
		t.Errorf("the next typed fetch did not send it: %d", len(q))
	}
}

func TestTypedFetchSaysTheRemoteWasNotReached(t *testing.T) {
	const want = "the remote was not reached; 1 change(s) wait to be sent"
	clone, _, _ := waitingNote(t)
	// Port 1 refuses at once: unreachable, not merely no repository.
	gitRun(t, clone, "remote", "set-url", "origin", "https://127.0.0.1:1/board.git")

	if stderr := typedFetch(t, clone); strings.Count(stderr, want) != 1 {
		t.Errorf("a typed fetch that did not arrive said:\n%q", stderr)
	}
	if stderr := typedFetch(t, clone, "--json"); !strings.Contains(stderr, `"waiting":1`) {
		t.Errorf("--json:\n%q", stderr)
	}
	if stderr := stderrOf(t, func() { backgroundFetch(t, clone) }); stderr != "" {
		t.Errorf("the background fetch said:\n%s", stderr)
	}
	if q := waiting(t); len(q) != 1 {
		t.Errorf("queued: %d", len(q))
	}
}
