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

// onRef is what the ticket's ref holds here, sent or not.
func onRef(t *testing.T, clone, path string) string {
	t.Helper()
	flushRefs()
	b, _, err := (&gitref.Repo{Dir: clone}).Read(ticket.IDFromFilename(filepath.Base(path)))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// The accident itself: a write read the old file, and the old state went onto
// the ref, over the lanes and notes made since. Every write starts from the
// ref's state now, brings the file up to it, and keeps what only the file had.
func TestAWriteOnAnOldFileStartsFromItsRef(t *testing.T) {
	pressed(t)
	for name, c := range map[string]struct {
		args []string
		want string
	}{
		"move":  {[]string{"move", "ID", "--to", "done", "--force"}, "\nstatus: done\n"},
		"note":  {[]string{"note", "ID", "after it"}, "after it"},
		"set":   {[]string{"set", "ID", "goal=after it"}, "\ngoal: after it\n"},
		"dod":   {[]string{"dod", "ID", "--add", "after it"}, "- [ ] after it"},
		"claim": {[]string{"claim", "ID"}, "\nclaimed-by: "},
	} {
		t.Run(name, func(t *testing.T) {
			clone, h, path, _ := staleOnDisk(t)
			c.args[1] = h
			told := stderrOf(t, func() { mustCLI(t, clone, c.args...) })
			ref := onRef(t, clone, path)
			for _, want := range []string{c.want, "the review found nothing"} {
				if !strings.Contains(ref, want) {
					t.Errorf("the ref does not hold %q:\n%s", want, ref)
				}
			}
			if strings.Contains(ref, "\nstatus: backlog\n") {
				t.Errorf("the old lane is back on the ref:\n%s", ref)
			}
			// A command that writes twice leaves the file at its first write.
			if file, err := os.ReadFile(path); err != nil || !strings.Contains(string(file), "the review found nothing") ||
				!(&gitref.Repo{Dir: clone}).Had(ticket.IDFromFilename(filepath.Base(path)), file) {
				t.Errorf("the file was not brought up to the ref: %v\n%s", err, file)
			}
			if !strings.Contains(told, "your file is kept in ") {
				t.Errorf("the replaced file is not named: %q", told)
			}
		})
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

// K6BGB0: a file older than its ref used to show the file's lane everywhere a
// person looks, so a ticket moved on in another worktree sat in its old lane
// here. list and show give the ref's state, and ask nobody to pull it.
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
	if out, _ := runCLI(t, clone, "list"); strings.Contains(out, "pull") || strings.Contains(out, "behind") {
		t.Errorf("list still marks the row:\n%s", out)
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
	if out, _ := runCLI(t, clone, "show", h); strings.Contains(out, "jaira pull") || strings.Contains(out, "behind") {
		t.Errorf("show still asks for a pull:\n%s", out)
	}

	// Pulled up, the file is the newest state and the mark goes.
	if out, err := runCLI(t, clone, "pull", h); err != nil {
		t.Fatalf("pull: %v\n%s", err, out)
	}
	if out, _ := runCLI(t, clone, "show", h, "--json"); !strings.Contains(out, `"behind-ref": false`) {
		t.Errorf("still marked behind after the pull:\n%s", out)
	}
}

// K6BGB0: the stamp has second resolution, so a pull here and a move in
// another worktree within one second carry the same updated-at. That tie read
// as current: the board kept the old lane and the next note here put the old
// state back on the ref. On a tie the ref's history decides — the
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
	mustCLI(t, clone, "note", h, "on top")
	if ref := onRef(t, clone, tk.Path); !strings.Contains(ref, "\nstatus: todo\n") || !strings.Contains(ref, "on top") {
		t.Errorf("the note was not made on the ref's state:\n%s", ref)
	}
}
