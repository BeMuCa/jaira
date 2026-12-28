package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// 'jaira hunt' is all a bug hunter sees of a ticket (PX0WQ0): the files and
// commits of its change and the blocker rule, and nothing the ticket says
// about itself. Its closing line, written back, is what ends the hunt.
func TestHuntShowsTheChangeAndNotTheTicket(t *testing.T) {
	dir, _, _ := prGateFixture(t)
	run := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	out, err := runCLI(t, dir, "create", "SECRETTITLE", "--goal", "SECRETGOAL", "--context", "SECRETCONTEXT", "--dod", "SECRETDOD", "--json")
	if err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	var made struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(out), &made); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	h := made.ID[len(made.ID)-6:]
	run("add", ".jaira/lanes") // the lanes the first create wrote
	run("commit", "-q", "-m", "chore: board")
	if out, err := runCLI(t, dir, "note", h, "SECRETNOTE"); err != nil {
		t.Fatalf("note: %v\n%s", err, out)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", "a.go")
	run("commit", "-q", "-m", "feat("+h+"): SECRETSUBJECT")

	text, err := runCLI(t, dir, "hunt", h)
	if err != nil {
		t.Fatalf("hunt: %v\n%s", err, text)
	}
	raw, err := runCLI(t, dir, "hunt", h, "--json")
	if err != nil {
		t.Fatalf("hunt --json: %v\n%s", err, raw)
	}
	if i := strings.Index(text+raw, "SECRET"); i >= 0 {
		t.Errorf("the hunter sees the ticket:\n%s\n%s", text, raw)
	}
	var b struct {
		Read        string   `json:"read"`
		Whole       []string `json:"whole"`
		Commits     []string `json:"commits"`
		BlockerRule string   `json:"blocker_rule"`
		ClosingLine string   `json:"closing_line"`
	}
	if err := json.Unmarshal([]byte(raw), &b); err != nil {
		t.Fatalf("%v\n%s", err, raw)
	}
	if b.Read != "first" || strings.Join(b.Whole, " ") != "a.go" || len(b.Commits) != 1 || b.BlockerRule == "" {
		t.Errorf("brief is %+v, want a first hunt of a.go with one commit and a blocker rule", b)
	}
	for _, s := range []string{"read: first", "a.go", b.ClosingLine} {
		if !strings.Contains(text, s) {
			t.Errorf("the text does not say %q:\n%s", s, text)
		}
	}

	if out, err := runCLI(t, dir, "note", h, b.ClosingLine); err != nil {
		t.Fatalf("note: %v\n%s", err, out)
	}
	if out, err := runCLI(t, dir, "hunt", h); err != nil || !strings.Contains(out, "read: nothing") {
		t.Errorf("after the closing line: %v\n%s", err, out)
	}
}
