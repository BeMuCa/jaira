package cli

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/gitref"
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
	y := newRefSyncer(s, func(w string) string { return w })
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
	if _, err := (&gitref.Repo{Dir: ada}).SHA(id); err != nil {
		t.Fatal(err)
	}
	return y, ticket.Handle(id) + " was not taken off the board"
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

func TestEveryCLICallerReportsBeforeTheFlushError(t *testing.T) {
	t.Run("flushRefs", func(t *testing.T) {
		y, want := failingFlush(t)
		old := refs
		refs = y
		defer func() { refs = old }()
		if out := stderrOf(t, flushRefs); !strings.Contains(out, want) || !strings.Contains(out, "could not be sent") {
			t.Errorf("stderr:\n%s", out)
		}
	})
	t.Run("fileOnRefOnly", func(t *testing.T) {
		y, want := failingFlush(t)
		old := refs
		refs = y
		defer func() { refs = old }()
		var err error
		out := stderrOf(t, func() {
			_, err = fileOnRefOnly(&ticket.Ticket{ID: "01YYYYYYYYYYYYYYYYYYYYYYYY"})
		})
		if err == nil || !strings.Contains(out, want) {
			t.Errorf("err %v, stderr:\n%s", err, out)
		}
	})
	t.Run("webPush", func(t *testing.T) {
		y, want := failingFlush(t)
		if err := webPush(y); err == nil || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), ".lock") {
			t.Errorf("push_error: %v", err)
		}
	})
}

// The detached fetch has nowhere to say anything, so it sends nothing: a merge
// is reported once, and it would be reported to /dev/null.
func TestTheBackgroundFetchLeavesTheQueue(t *testing.T) {
	args := refsync.FetchTask(t.TempDir(), t.TempDir(), 0).Args
	cmd, rest, err := newRoot("test").Find(args)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { g.noSend, g.jsonOut = false, false }()
	if err := cmd.ParseFlags(rest); err != nil || !g.noSend {
		t.Fatalf("%v: %v, no-send %v", args, err, g.noSend)
	}
	y, _ := failingFlush(t)
	old := refs
	refs = y
	defer func() { refs = old }()
	g.noSend = true
	if out := stderrOf(t, flushRefs); out != "" {
		t.Errorf("it flushed:\n%s", out)
	}
	if queued, _ := y.Box.List(); len(queued) != 2 {
		t.Errorf("queued: %d, want 2", len(queued))
	}
}
