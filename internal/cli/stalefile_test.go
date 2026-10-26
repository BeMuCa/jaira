package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/ticket"
)

// staleOnDisk sets up the K1W2JR accident: a ticket pulled here, moved on
// since on its ref, and a file on disk that still holds the earlier state — as
// a branch does that missed the lanes which commit nothing. It returns the
// handle, the file's path and the ref's SHA once the ref is ahead.
func staleOnDisk(t *testing.T) (clone, h, path, sha string) {
	t.Helper()
	t.Setenv("JAIRA_USER", "ada")
	clone = cloneWithRemotes(t, "origin")
	h = ticketIn(t, clone, "stale file")
	if out, err := runCLI(t, clone, "pull", h); err != nil {
		t.Fatalf("pull: %v\n%s", err, out)
	}
	s, err := ticket.At(clone)
	if err != nil {
		t.Fatal(err)
	}
	tk, err := s.Load(h)
	if err != nil {
		t.Fatal(err)
	}
	path = tk.Path
	old, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if out, err := runCLI(t, clone, "move", h, "--to", "todo", "--force"); err != nil {
		t.Fatalf("move: %v\n%s", err, out)
	}
	if out, err := runCLI(t, clone, "note", h, "the review found nothing"); err != nil {
		t.Fatalf("note: %v\n%s", err, out)
	}
	// What runs after every command in production; runCLI stops short of it.
	flushRefs()
	// The earlier bytes go back, stamped well before the ref's last write so
	// the test does not hinge on two writes landing in different seconds.
	var lines []string
	for _, line := range strings.Split(string(old), "\n") {
		if strings.HasPrefix(line, "updated-at:") {
			line = "updated-at: 2026-09-10T08:00:00Z"
		}
		lines = append(lines, line)
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	sha, err = (&gitref.Repo{Dir: clone}).SHA(tk.ID)
	if err != nil {
		t.Fatal(err)
	}
	return clone, h, path, sha
}

// The accident itself: move read the stale file, --force overrode the gate's
// refusals that were all symptoms of it, and the old state went onto the ref.
// Now the file is brought up to the ref before the gate reads it, the move
// lands on top of the ref's state, and the old state never reaches the ref.
func TestMoveOnAFileOlderThanItsRefBringsItUpFirstEvenWithForce(t *testing.T) {
	clone, h, path, _ := staleOnDisk(t)

	var out string
	var err error
	stdout, stderr := captureStdio(t, func() {
		out, err = runCLI(t, clone, "move", h, "--to", "done", "--force")
	})
	if err != nil {
		t.Fatalf("move --force on a stale file: %v\n%s", err, out)
	}
	for _, want := range []string{h + " was behind its ref and was brought up before writing", "was: backlog", "now: todo"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("the notice on stderr does not say %q:\n%s", want, stderr)
		}
	}
	if strings.Contains(stdout, "brought up") {
		t.Errorf("the notice is on stdout:\n%s", stdout)
	}
	// What runs after every command in production; runCLI stops short of it.
	flushRefs()
	id := ticket.IDFromFilename(filepath.Base(path))
	raw, _, err := (&gitref.Repo{Dir: clone}).Read(id)
	if err != nil {
		t.Fatal(err)
	}
	// The ref's own state survived the write: the note it carried is still
	// there, which the old file never had.
	if !strings.Contains(string(raw), "the review found nothing") {
		t.Errorf("the old state landed on the ref over the current one:\n%s", raw)
	}
	if !strings.Contains(string(raw), "status: done") {
		t.Errorf("the move did not land on the ref:\n%s", raw)
	}
}

// Every write reads the file and puts it on the ref, so a note brings the file
// up the same way — the move is only where it was noticed.
func TestANoteOnAStaleFileBringsItUpAndSaysSo(t *testing.T) {
	clone, h, path, _ := staleOnDisk(t)
	var out string
	var err error
	_, stderr := captureStdio(t, func() { out, err = runCLI(t, clone, "note", h, "kept") })
	if err != nil {
		t.Fatalf("a note on a stale file: %v\n%s", err, out)
	}
	if !strings.Contains(stderr, "was behind its ref and was brought up before writing") {
		t.Errorf("no notice on stderr:\n%s", stderr)
	}
	got, _ := os.ReadFile(path)
	if !strings.Contains(string(got), "the review found nothing") || !strings.Contains(string(got), "kept") {
		t.Errorf("the file lost the ref's state or the new note:\n%s", got)
	}
	id := ticket.IDFromFilename(filepath.Base(path))
	ref, _, err := (&gitref.Repo{Dir: clone}).Read(id)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(ref), "updated-at: 2026-09-10") {
		t.Error("the old state landed on the ref")
	}
}

// 'jaira fetch <id>' is what agents guess; it is refused in one line that names
// the command meant.
func TestFetchWithATicketIdPointsAtPull(t *testing.T) {
	clone, h, _, _ := staleOnDisk(t)
	out, err := runCLI(t, clone, "fetch", h)
	if err == nil {
		t.Fatalf("fetch <id> was accepted:\n%s", out)
	}
	if !strings.Contains(err.Error(), "jaira pull "+h) || strings.Contains(err.Error(), "\n") {
		t.Errorf("not one line naming pull: %q", err.Error())
	}
}

// pull was a no-op as soon as any file existed, so it could not repair the
// state the refusal points at. It brings the file up to the ref now, and the
// move that was refused goes through afterwards.
func TestPullBringsAStaleFileUpToItsRef(t *testing.T) {
	clone, h, path, sha := staleOnDisk(t)

	out, err := runCLI(t, clone, "pull", h)
	if err != nil {
		t.Fatalf("pull: %v\n%s", err, out)
	}
	for _, want := range []string{"was behind its ref", "was: backlog", "now: todo"} {
		if !strings.Contains(out, want) {
			t.Errorf("pull does not say %q:\n%s", want, out)
		}
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	ref, _, err := (&gitref.Repo{Dir: clone}).Read(ticket.IDFromFilename(filepath.Base(path)))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(ref) {
		t.Errorf("the file is not the ref's bytes after pull:\n%s\n--- ref ---\n%s", got, ref)
	}
	if now, _ := (&gitref.Repo{Dir: clone}).SHA(ticket.IDFromFilename(filepath.Base(path))); now != sha {
		t.Error("bringing a file up to its ref wrote the ref")
	}
	if out, err := runCLI(t, clone, "note", h, "after the pull"); err != nil {
		t.Fatalf("a note after the pull was refused: %v\n%s", err, out)
	}
}
