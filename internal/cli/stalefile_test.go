package cli

import (
	"encoding/json"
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
	clone, h, path, putBack := staleBoard(t)
	if out, err := runCLI(t, clone, "move", h, "--to", "todo", "--force"); err != nil {
		t.Fatalf("move: %v\n%s", err, out)
	}
	if out, err := runCLI(t, clone, "note", h, "the review found nothing"); err != nil {
		t.Fatalf("note: %v\n%s", err, out)
	}
	// What runs after every command in production; runCLI stops short of it.
	flushRefs()
	putBack(func(line string) string { return line })
	sha, err := (&gitref.Repo{Dir: clone}).SHA(ticket.IDFromFilename(filepath.Base(path)))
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

// pull fetches and then brings a file behind its ref up to it, which is what a
// write does on its own without the fetch; a write after the pull finds the
// file current and says nothing.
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

// K6BGB0: a file older than its ref used to show the file's lane everywhere a
// person looks, so a ticket moved on in another worktree sat in its old lane
// here. list and show now give the ref's state and say the file is behind;
// a write brings the file up to the ref first and lands on top of it.
func TestListAndShowGiveTheRefStateOfAFileBehindIt(t *testing.T) {
	clone, h, path, _ := staleOnDisk(t)
	id := ticket.IDFromFilename(filepath.Base(path))

	out, err := runCLI(t, clone, "list", "--json")
	if err != nil {
		t.Fatalf("list --json: %v\n%s", err, out)
	}
	var listed struct{ Tickets []map[string]any }
	if err := json.Unmarshal([]byte(out), &listed); err != nil {
		t.Fatalf("list --json: %v\n%s", err, out)
	}
	var row map[string]any
	for _, r := range listed.Tickets {
		if r["id"] == id {
			row = r
		}
	}
	if row == nil || row["status"] != "todo" || row["behind-ref"] != true {
		t.Errorf("list --json does not give the ref's lane, marked behind: %v", row)
	}
	if out, _ := runCLI(t, clone, "list"); !strings.Contains(out, "[behind ref: pull it]") {
		t.Errorf("list does not mark the row:\n%s", out)
	}

	out, err = runCLI(t, clone, "show", h, "--json")
	if err != nil {
		t.Fatalf("show --json: %v\n%s", err, out)
	}
	var shown map[string]any
	if err := json.Unmarshal([]byte(out), &shown); err != nil {
		t.Fatalf("show --json: %v\n%s", err, out)
	}
	if shown["status"] != "todo" || shown["behind-ref"] != true || shown["path"] != path {
		t.Errorf("show --json: status %v, behind-ref %v, path %v", shown["status"], shown["behind-ref"], shown["path"])
	}
	if out, _ := runCLI(t, clone, "show", h); !strings.Contains(out, "jaira pull "+h) {
		t.Errorf("show does not say the file is behind:\n%s", out)
	}

	// The write side (1K3RA8): a write brings the file up to the ref first and
	// lands on top of the ref's state, never on what the file held.
	var stderr string
	_, stderr = captureStdio(t, func() { out, err = runCLI(t, clone, "note", h, "on top of the ref") })
	if err != nil {
		t.Fatalf("a note on a file behind its ref: %v\n%s", err, out)
	}
	if !strings.Contains(stderr, h+" was behind its ref and was brought up before writing") {
		t.Errorf("no notice on stderr:\n%s", stderr)
	}
	if got, _ := os.ReadFile(path); !strings.Contains(string(got), "status: todo") || !strings.Contains(string(got), "on top of the ref") {
		t.Errorf("the note did not land on the ref's state:\n%s", got)
	}

	// Brought up, the file is the newest state and the mark goes.
	if out, _ := runCLI(t, clone, "show", h, "--json"); !strings.Contains(out, `"behind-ref": false`) {
		t.Errorf("still marked behind after the write:\n%s", out)
	}
}

// K6BGB0: the stamp has second resolution, so a pull here and a move in
// another worktree within one second carry the same updated-at. That tie read
// as current: the board kept the old lane and the next note here put the old
// state back on the ref, silently. On a tie the ref's history decides — the
// file holds a state the ref has carried before, so it is behind.
func TestAFileBehindItsRefWithinTheSameSecondIsStillBehind(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	clone := cloneWithRemotes(t, "origin")
	h := ticketIn(t, clone, "same second")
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
	// What another worktree's move writes within the same second: the lane
	// changes, the stamp does not.
	repo := &gitref.Repo{Dir: clone}
	old, lease, err := repo.Read(tk.ID)
	if err != nil {
		t.Fatal(err)
	}
	moved := strings.Replace(string(old), "\nstatus: backlog\n", "\nstatus: todo\n", 1)
	if moved == string(old) {
		t.Fatalf("no status line to move:\n%s", old)
	}
	if _, err := repo.Write(tk.ID, []byte(moved), lease); err != nil {
		t.Fatal(err)
	}

	if out, _ := runCLI(t, clone, "show", h, "--json"); !strings.Contains(out, `"behind-ref": true`) || !strings.Contains(out, `"status": "todo"`) {
		t.Errorf("show does not give the ref's state of a file behind it in the same second:\n%s", out)
	}
	// The tie is behind for a write as well (1K3RA8): the note brings the file
	// up first, so the ref's lane survives and the note lands on top of it.
	var out string
	_, stderr := captureStdio(t, func() { out, err = runCLI(t, clone, "note", h, "kept") })
	if err != nil {
		t.Fatalf("a note on a file behind its ref in the same second: %v\n%s", err, out)
	}
	if !strings.Contains(stderr, "was behind its ref and was brought up before writing") {
		t.Errorf("no notice on stderr:\n%s", stderr)
	}
	if got, _ := os.ReadFile(tk.Path); !strings.Contains(string(got), "status: todo") || !strings.Contains(string(got), "kept") {
		t.Errorf("the note did not land on the ref's state:\n%s", got)
	}
}
