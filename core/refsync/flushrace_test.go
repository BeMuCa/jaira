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

// wrapGit puts script on PATH as git: $REAL is the git it stands before, $H
// the directory it lies in, which is returned.
func wrapGit(t *testing.T, script string) (dir string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the git wrapper is a shell script")
	}
	real, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git is not on PATH")
	}
	dir = t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("H", dir)
	t.Setenv("REAL", real)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return dir
}

// holdGit puts a git on PATH that, once armed, holds the next call carrying arg
// after it has answered, until release is called: what another jaira process
// does meanwhile lands between that call and what follows it. "show" is the
// read of a ticket off its ref.
func holdGit(t *testing.T, arg string) (arm func(), held func(), release func()) {
	t.Helper()
	t.Setenv("HOLD", arg)
	dir := wrapGit(t, `#!/bin/sh
for a; do
	if [ "$a" = "$HOLD" ] && mv "$H/armed" "$H/holding" 2>/dev/null; then
		"$REAL" "$@" >"$H/out"; rc=$?
		: >"$H/held"
		i=0; while [ ! -e "$H/release" ] && [ $i -lt 3000 ]; do sleep 0.01; i=$((i+1)); done
		cat "$H/out"; exit $rc
	fi
done
exec "$REAL" "$@"
`)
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
	arm, held, release := holdGit(t, "show")
	arm()
	done := make(chan error, 1)
	go func() { done <- act() }()
	held()
	sent(t, other)
	release()
	return <-done
}

func setting(key, val string) func(*ticket.Ticket) error {
	return func(tk *ticket.Ticket) error { return tk.Doc().SetScalar(key, val) }
}

// The last write restores the first one's value, and another process sends the
// one between while it checks the file: the file is not older than its ref.
func TestAWriteMeetingAnotherFlushIsNotStale(t *testing.T) {
	ada, _, id, remote := bothHold(t)
	setField(t, ada, id, "goal", "first")
	sent(t, ada)
	setField(t, ada, id, "goal", "second")
	err := meetingAFlush(t, ada, func() error {
		_, err := ada.store.Mutate(id, setting("goal", "first"))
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
	before := newestText(t, ada, id)
	put(t, ticketPath(t, ada, id), before)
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

// A hand edit on a waiting write that is sent while the next write checks the
// file: nobody else wrote, so nothing is held.
func TestAHandEditOnAWriteBeingSentIsNotHeld(t *testing.T) {
	ada, _, id, remote := bothHold(t)
	setField(t, ada, id, "goal", "queued")
	put(t, ticketPath(t, ada, id), newestText(t, ada, id)+"- MINE\n")
	err := meetingAFlush(t, ada, func() error {
		_, err := ada.store.Mutate(id, setting("external", "ADA"))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if settle(t, ada, id) {
		t.Fatal("held against the person's own write")
	}
	has(t, "the remote", remoteOf(t, remote, id), "MINE", "goal: queued", "ADA")
}

// A pull that has read the ref must not write it over what another process
// pulls, writes and sends meanwhile.
func TestAPullDoesNotWriteAnEarlierStateOverALaterWrite(t *testing.T) {
	ada, grace, id, remote := bothHold(t)
	setField(t, grace, id, "context", "TEAM")
	sent(t, grace)
	fetch(t, ada)

	st, err := ticket.At(ada.dir)
	if err != nil {
		t.Fatal(err)
	}
	st.Actor = "ada"
	other := side{store: st, syncer: refsync.New(st, "origin", "ada"), dir: ada.dir}
	st.Recorder = other.syncer

	arm, held, release := holdGit(t, "show")
	arm()
	first, second := make(chan error, 1), make(chan error, 1)
	go func() { _, err := ada.syncer.Pull(id, false); first <- err }()
	held()
	go func() {
		err := func() error {
			if _, err := other.syncer.Pull(id, false); err != nil {
				return err
			}
			if _, err := other.store.Mutate(id, setting("goal", "LATER")); err != nil {
				return err
			}
			_, err := other.syncer.Flush()
			return err
		}()
		second <- err
	}()
	// With the lock the second waits for the first; without, it is done by now.
	select {
	case err := <-second:
		second <- err
	case <-time.After(2 * time.Second):
	}
	release()
	for _, ch := range []chan error{first, second} {
		if err := <-ch; err != nil {
			t.Fatal(err)
		}
	}
	has(t, "the newest state here", newestText(t, ada, id), "goal: LATER")
	has(t, "the remote", remoteOf(t, remote, id), "goal: LATER", "TEAM")
}

// The answer to "has the ref carried this file" is cached per ref state: the
// same file is asked again once the ref has moved past it.
func TestAFileIsJudgedAgainWhenTheRefMovesPastIt(t *testing.T) {
	ada, _, _ := twoSides(t)
	id, sentFile := sentTicket(t, ada, "cached")
	file := fileOf(t, ada, id) + "- LATER\n"
	put(t, sentFile.Path, file)
	edited, err := ticket.LoadFile(sentFile.Path)
	if err != nil {
		t.Fatal(err)
	}
	if got := ada.syncer.Ahead([]*ticket.Ticket{edited}); got[id] != nil {
		t.Fatalf("a hand edit is behind its ref: %v", got)
	}
	onRef(t, ada, id, func(string) string { return file })
	onRef(t, ada, id, func(c string) string { return c + "- PAST\n" })
	if got := ada.syncer.Ahead([]*ticket.Ticket{edited}); got[id] == nil {
		t.Fatal("the ref carried the file and moved past it, and the old answer stood")
	}
}

// The clone has no ref yet and a fetch brings it while a write checks its
// file: a teammate's change in it is not put over.
func TestARefArrivingDuringAWriteIsNotOverwritten(t *testing.T) {
	ada, grace, id, remote := bothHold(t)
	put(t, ticketPath(t, ada, id), fileOf(t, ada, id)+"- MINE\n")
	ref := "refs/jaira/tickets/" + id
	run(t, ada.dir, "git", "update-ref", "-d", ref)
	onRef(t, grace, id, func(c string) string {
		return fm(t, fm(t, c, "context", "TEAM"), ticket.FieldUpdatedBy, "grace")
	})
	arm, held, release := holdGit(t, ref)
	arm()
	done := make(chan error, 1)
	go func() { _, err := ada.store.Mutate(id, setting("goal", "ADA")); done <- err }()
	held()
	fetch(t, ada)
	release()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	settle(t, ada, id)
	has(t, "the remote", remoteOf(t, remote, id), "TEAM")
}
