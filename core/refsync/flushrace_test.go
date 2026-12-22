package refsync_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

// holdRefRead puts a git on PATH that, once armed, holds the next read of a
// ticket off its ref until release is called: what another jaira process does
// meanwhile lands between that read and what follows it.
func holdRefRead(t *testing.T) (arm func(), held func(), release func()) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the git wrapper is a shell script")
	}
	real, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git is not on PATH")
	}
	dir := t.TempDir()
	script := `#!/bin/sh
for a; do
	if [ "$a" = show ] && mv "$H/armed" "$H/holding" 2>/dev/null; then
		"$REAL" "$@" >"$H/out"; rc=$?
		: >"$H/held"
		i=0; while [ ! -e "$H/release" ] && [ $i -lt 3000 ]; do sleep 0.01; i=$((i+1)); done
		cat "$H/out"; exit $rc
	fi
done
exec "$REAL" "$@"
`
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("H", dir)
	t.Setenv("REAL", real)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	mark := func(name string) {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return func() { mark("armed") }, func() {
		for range 3000 {
			if _, err := os.Stat(filepath.Join(dir, "held")); err == nil {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("no ref read was held")
	}, func() { mark("release") }
}

// meetingAFlush runs act on a ticket with one unsent write and lets another
// process send it right after act has read the ref.
func meetingAFlush(t *testing.T, ada side, act func() error) error {
	t.Helper()
	other := side{store: ada.store, syncer: refsync.New(ada.store, "origin", "ada"), dir: ada.dir}
	arm, held, release := holdRefRead(t)
	arm()
	done := make(chan error, 1)
	go func() { done <- act() }()
	held()
	sent(t, other)
	release()
	return <-done
}

func setGoal(v string) func(*ticket.Ticket) error {
	return func(tk *ticket.Ticket) error { return tk.Doc().SetScalar("goal", v) }
}

// The last write restores the first one's value, and another process sends the
// one between while it checks the file: the file is not older than its ref.
func TestAWriteMeetingAnotherFlushIsNotStale(t *testing.T) {
	ada, _, id, remote := bothHold(t)
	setField(t, ada, id, "goal", "first")
	sent(t, ada)
	setField(t, ada, id, "goal", "second")
	err := meetingAFlush(t, ada, func() error {
		_, err := ada.store.Mutate(id, setGoal("first"))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	sent(t, ada)
	has(t, "the remote", remoteOf(t, remote, id), "goal: first")
}

func TestAPullMeetingAFlushKeepsTheSentWrite(t *testing.T) {
	ada, _, id, remote := bothHold(t)
	setField(t, ada, id, "goal", "queued")
	before := fileOf(t, ada, id)
	err := meetingAFlush(t, ada, func() error {
		_, err := ada.syncer.Pull(id, false)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := fileOf(t, ada, id); got != before {
		t.Errorf("pull changed the file:\n%s", got)
	}
	has(t, "the remote", remoteOf(t, remote, id), "goal: queued")
}
