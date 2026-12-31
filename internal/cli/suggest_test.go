package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
)

func TestSuggestMarkOrdersAndIsLimited(t *testing.T) {
	pressed(t)
	t.Setenv("JAIRA_USER", "berk")
	dir := t.TempDir()
	st, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Init(); err != nil {
		t.Fatal(err)
	}
	var ids []string
	for i, title := range []string{"a", "b", "c", "d", "e", "f", "g"} {
		tk, err := st.Create(map[string]string{
			ticket.FieldID:    ticket.NewID(time.Date(2026, 9, 16, 8, i, 0, 0, time.UTC)),
			ticket.FieldTitle: title, ticket.FieldStatus: "todo",
			ticket.FieldGoal: "g", ticket.FieldContext: "c", ticket.FieldDoD: "d",
			ticket.FieldAssignee: "berk",
		}, nil, "")
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, ticket.Handle(tk.ID))
	}
	ok := func(args ...string) string {
		out, err := runCLI(t, dir, args...)
		if err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
		return out
	}
	next := func() string { return ok("next", "--json") }
	if out := next(); !strings.Contains(out, `"title": "a"`) {
		t.Fatalf("unmarked, the oldest comes first: %s", out)
	}
	for _, id := range ids[1:6] {
		ok("set", id, "suggest=true")
	}
	if out := next(); !strings.Contains(out, `"title": "b"`) {
		t.Errorf("next does not prefer the marked ticket: %s", out)
	}
	out := ok("list")
	if strings.Index(out, "[suggest]") > strings.Index(out, ids[0]) {
		t.Errorf("list does not put marked tickets first:\n%s", out)
	}

	_, err = runCLI(t, dir, "set", ids[6], "suggest=true")
	if err == nil {
		t.Fatal("a sixth mark was accepted")
	}
	for _, id := range ids[1:6] {
		if !strings.Contains(err.Error(), id) {
			t.Errorf("refusal does not name %s: %v", id, err)
		}
	}
	// Marking a marked one again is no sixth mark; taking one off frees a place.
	ok("set", ids[1], "suggest=true")
	ok("set", ids[1], "suggest=")
	ok("set", ids[6], "suggest=true")
	// A rejected ticket frees its place too.
	ok("reject", ids[6], "--why", "no", "--force")
	if m := jsonCLI(t, dir, "show", ids[6]); m["suggest"] != false {
		t.Errorf("a rejected ticket kept the mark: %v", m["suggest"])
	}
	ok("set", ids[1], "suggest=true")
	if _, err := runCLI(t, dir, "set", ids[0], "suggest=yes"); err == nil {
		t.Error("suggest=yes was accepted")
	}
	// --append appends nothing to a switch.
	ok("set", ids[1], "suggest=true", "--append")
	ok("set", ids[1], "suggest=", "--append")
	if m := jsonCLI(t, dir, "show", ids[1]); m["suggest"] != false {
		t.Errorf("suggest= --append left the mark: %v", m["suggest"])
	}
	// A finished ticket gives the mark up, so bringing it back adds none, and
	// takes no new one.
	ok("set", ids[1], "suggest=true")
	ok("move", ids[1], "--to", "done", "--force")
	if m := jsonCLI(t, dir, "show", ids[1]); m["suggest"] != false {
		t.Errorf("a finished ticket kept the mark: %v", m["suggest"])
	}
	if _, err := runCLI(t, dir, "set", ids[1], "suggest=true"); err == nil || !strings.Contains(err.Error(), "finished") {
		t.Errorf("marking a finished ticket: %v", err)
	}
	// One call that changes board and mark is judged on what it has written so
	// far: a finished ticket takes no mark that way either.
	if _, err := runCLI(t, dir, "set", ids[1], "board=", "suggest=true"); err == nil {
		t.Error("marking a finished ticket beside a board change was accepted")
	}

	// A ticket put away keeps no mark when it comes back.
	ok("set", ids[2], "suggest=true")
	ok("archive", ids[2])
	files, err := filepath.Glob(filepath.Join(dir, ".jaira", "archive", "*"+ids[2]+"-*.md"))
	if err != nil || len(files) != 1 {
		t.Fatalf("archived file: %v %v", files, err)
	}
	// Under any file name: the file says which ticket it is.
	renamed := filepath.Join(filepath.Dir(files[0]), "note.md")
	if err := os.Rename(files[0], renamed); err != nil {
		t.Fatal(err)
	}
	ok("restore", "note.md")
	if m := jsonCLI(t, dir, "show", ids[2]); m["suggest"] != false {
		t.Errorf("a restored ticket kept the mark: %v", m["suggest"])
	}

	// The mark ranks within a lane and moves nothing across lanes: the done
	// ticket keeps its place between the rows of the todo lane.
	var rows []string
	for _, r := range jsonCLI(t, dir, "list")["tickets"].([]any) {
		m := r.(map[string]any)
		rows = append(rows, m["handle"].(string))
		if m["handle"] == ids[1] && len(rows) != 2 {
			t.Errorf("the finished ticket moved to row %d: %v", len(rows), rows)
		}
	}
	if rows[0] == ids[0] {
		t.Errorf("a marked todo ticket does not come before the older unmarked one: %v", rows)
	}
}
