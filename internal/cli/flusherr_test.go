package cli

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

// failingFlush leaves ada with a delete the remote refuses, then a write the
// remote takes while ada's outbox stops being lockable: the flush has one
// report and an error.
func failingFlush(t *testing.T) (*refsync.Syncer, string) {
	t.Helper()
	ada, grace, id := bothHoldATicket(t)
	s, err := ticket.At(ada)
	if err != nil {
		t.Fatal(err)
	}
	s.Actor = "ada"
	y := newSyncer(s, nil, func(w string) string { return w })
	lease, err := y.Repo.SHA(id)
	if err != nil {
		t.Fatal(err)
	}
	say(t, grace, "set", id, "context=TEAM")
	if err := y.Box.Queue(id, outbox.OpDelete, nil, lease, "ada"); err != nil {
		t.Fatal(err)
	}
	other := "01ZZZZZZZZZZZZZZZZZZZZZZZZ"
	if err := y.Record(other, []byte("---\nid: "+other+"\ntitle: other\n---\n")); err != nil {
		t.Fatal(err)
	}
	remote := strings.TrimSpace(gitOut(t, ada, "config", "remote.origin.url"))
	lock := filepath.Join(y.Box.Dir, ".lock")
	hook := "#!/bin/sh\nrm -f '" + lock + "'\nmkdir '" + lock + "'\n"
	if err := os.WriteFile(filepath.Join(remote, "hooks", "pre-receive"), []byte(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	return y, "to delete it all the same, take it first: 'jaira pull " + ticket.Handle(id)
}

func stderrOf(t *testing.T, f func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stderr
	os.Stderr = w
	defer func() { os.Stderr = old }()
	f()
	w.Close()
	b, _ := io.ReadAll(r)
	return string(b)
}

// The refusal is on file before the error is met, so whatever the caller does
// with the error, the command still says it, and the page shows it.
func TestEveryCLICallerReportsBeforeTheFlushError(t *testing.T) {
	t.Run("flushRefs", func(t *testing.T) {
		y, want := failingFlush(t)
		old := refs
		refs, openedStore = y, y.Store
		defer func() { refs, openedStore = old, nil }()
		if out := stderrOf(t, func() { flushRefs(); tellLostRaces(false) }); !strings.Contains(out, want) || !strings.Contains(out, "could not be sent") {
			t.Errorf("stderr:\n%s", out)
		}
	})
	t.Run("fileOnRefOnly", func(t *testing.T) {
		y, want := failingFlush(t)
		old := refs
		refs, openedStore = y, y.Store
		defer func() { refs, openedStore = old, nil }()
		var err error
		out := stderrOf(t, func() {
			_, err = fileOnRefOnly(refs, &ticket.Ticket{ID: "01YYYYYYYYYYYYYYYYYYYYYYYY"})
			tellLostRaces(false)
		})
		if err == nil || !strings.Contains(out, want) {
			t.Errorf("err %v, stderr:\n%s", err, out)
		}
	})
	t.Run("webPush", func(t *testing.T) {
		y, want := failingFlush(t)
		if _, err := webPush(y); err == nil || !strings.Contains(err.Error(), ".lock") {
			t.Errorf("push_error: %v", err)
		}
		if got := strings.Join(webRefused(y, nil), "\n"); !strings.Contains(got, want) {
			t.Errorf("the page does not show the refusal: %q", got)
		}
	})
}

// unsentMilestone puts a milestone file into dir that has no ref anywhere and
// no queued write: the one a fetch queues itself.
func unsentMilestone(t *testing.T, dir, other string) {
	t.Helper()
	if out, err := runCLI(t, other, "milestone", "create", "by-hand"); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	files, err := filepath.Glob(filepath.Join(other, ".jaira", "milestones", "by-hand-*.md"))
	if err != nil || len(files) != 1 {
		t.Fatalf("milestone file: %v %v", files, err)
	}
	content, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	to := filepath.Join(dir, ".jaira", "milestones")
	if err := os.MkdirAll(to, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(to, filepath.Base(files[0])), content, 0o644); err != nil {
		t.Fatal(err)
	}
}

// backgroundFetch runs what the detached fetch runs, flush included.
func backgroundFetch(t *testing.T, dir string) {
	t.Helper()
	if out, err := runAndSend(t, dir, refsync.FetchTask(t.TempDir(), dir, 0).Args...); err != nil {
		t.Fatalf("fetch: %v\n%s", err, out)
	}
}

func TestTheBackgroundFetchSendsAMilestone(t *testing.T) {
	ada, grace := twoBoards(t)
	unsentMilestone(t, ada, grace)
	backgroundFetch(t, ada)
	if out := gitOut(t, ada, "ls-remote", "origin", "refs/jaira/milestones/*"); out == "" {
		t.Error("the milestone did not reach the remote")
	}
}

// The detached fetch has nowhere to say anything: a ticket it could not merge
// stays queued, holds nothing else up, and the next command tells it.
func TestTheBackgroundFetchHoldsATicketAndFilesIt(t *testing.T) {
	ada, grace, id := bothHoldATicket(t)
	say(t, grace, "set", id, "context=TEAM")
	if out, err := runCLI(t, ada, "set", id, "context=MINE"); err != nil {
		t.Fatalf("set: %v\n%s", err, out)
	}
	unsentMilestone(t, ada, grace)
	backgroundFetch(t, ada)
	if out := gitOut(t, ada, "ls-remote", "origin", "refs/jaira/milestones/*"); out == "" {
		t.Error("the milestone did not reach the remote")
	}
	if got := remoteTicket(t, ada, id).Context; got != "TEAM" {
		t.Errorf("context on the remote: %q, want TEAM", got)
	}
	s, err := ticket.At(ada)
	if err != nil {
		t.Fatal(err)
	}
	queued, err := outbox.At(s).List()
	if err != nil {
		t.Fatal(err)
	}
	var tickets int
	for _, e := range queued {
		if e.Kind == outbox.KindTicket && e.ID == id {
			tickets++
		}
	}
	if tickets != 1 {
		t.Errorf("queued ticket writes: %d, want 1", tickets)
	}
	if got := nextCommand(t, ada); !strings.Contains(got, ticket.Handle(id)+" is held, not sent: context changed on both sides") {
		t.Errorf("the next command does not tell it: %q", got)
	}
}
