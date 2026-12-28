package lane

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
)

// everyLane is a board of all shipped lanes in shipped order.
func everyLane(t *testing.T, edit func(id string, b []byte) []byte) *Set {
	t.Helper()
	all, err := Builtins()
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	dir := ProjectLanesDir(root)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, l := range all {
		b, err := Bytes(l)
		if err != nil {
			t.Fatal(err)
		}
		if edit != nil {
			b = edit(l.ID, b)
		}
		if err := os.WriteFile(filepath.Join(dir, l.ID+".md"), b, 0o644); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, l.ID)
	}
	if err := SaveOrder(root, ids); err != nil {
		t.Fatal(err)
	}
	set, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	return set
}

func bugfix(status string) *ticket.Ticket {
	return &ticket.Ticket{Status: status, ShortPath: "bugfix", ShortPathWhy: "one word in a help text",
		Options: []ticket.DoDItem{{Text: "planning", State: ticket.StateDone}, {Text: "brainstorm", State: ticket.StateDone}}}
}

func ids(ls []*Lane) string {
	var out []string
	for _, l := range ls {
		out = append(out, l.ID)
	}
	return strings.Join(out, " ")
}

func TestTheShortPathFollowsTheLaneFiles(t *testing.T) {
	set := everyLane(t, nil)
	if got, want := ids(set.Ahead(bugfix("backlog"))), "todo in-progress testing review signoff done"; got != want {
		t.Errorf("ahead: %s, want %s", got, want)
	}
	if got := set.NotChecked(bugfix("todo")); !slices.Equal(got, []string{"critique", "optimize", "bug hunt"}) {
		t.Errorf("not checked: %v", got)
	}
	testing_, _ := set.Get("testing")
	if got := testing_.Owes(bugfix("testing")); !slices.Equal(got, []string{"test-verdict"}) {
		t.Errorf("testing owes %v", got)
	}

	// A path without its reason, or with a word nobody knows, is no path.
	for _, tk := range []*ticket.Ticket{
		{Status: "in-progress"},
		{Status: "in-progress", ShortPath: "bugfix"},
		{Status: "in-progress", ShortPath: "hotfix", ShortPathWhy: "x"},
	} {
		if got := set.Next(tk).ID; got != "critique" {
			t.Errorf("%+v goes to %s, want critique", tk.ShortPath, got)
		}
		if got := testing_.Owes(tk); !slices.Contains(got, "hunt-verdict") {
			t.Errorf("%q: testing owes %v", tk.ShortPath, got)
		}
		if n := set.NotChecked(tk); n == nil || len(n) != 0 {
			t.Errorf("%q: not checked %v, want empty and not nil", tk.ShortPath, n)
		}
	}
}

// A board whose files were written before the key runs as it always did.
func TestABoardWithoutTheKeyHasNoShortPath(t *testing.T) {
	set := everyLane(t, func(_ string, b []byte) []byte {
		var kept []string
		for _, line := range strings.Split(string(b), "\n") {
			if !strings.HasPrefix(line, "bugfix-skips:") {
				kept = append(kept, line)
			}
		}
		return []byte(strings.Join(kept, "\n"))
	})
	if set.HasShortPath() || set.FullPathFrom(bugfix("todo")) != nil {
		t.Error("a board without bugfix-skips claims a short path")
	}
	if got := set.Next(bugfix("in-progress")).ID; got != "critique" {
		t.Errorf("next is %s, want critique", got)
	}
	if !set.RunsHunts(bugfix("testing")) {
		t.Error("the hunt was left out")
	}
}

// A lane whose option the ticket leaves unticked is on neither path.
func TestAnUnchosenLaneIsNoPlaceToLand(t *testing.T) {
	set := everyLane(t, func(id string, b []byte) []byte {
		if id == "critique" {
			return []byte(strings.Replace(string(b), "\nid: critique\n", "\nid: critique\nrequires-option: critique\n", 1))
		}
		return b
	})
	tk := bugfix("in-progress")
	if got := set.FullPathFrom(tk).ID; got != "optimize" {
		t.Errorf("lands in %s, want optimize", got)
	}
	if got := set.NotChecked(tk); slices.Contains(got, "critique") {
		t.Errorf("not checked: %v", got)
	}
}

// The work, the fresh review, a person's lane and the terminal lane stay,
// whatever their files say.
func TestTheShortPathCannotLeaveOutTheReview(t *testing.T) {
	kept := []string{"in-progress", "review", "signoff", "done"}
	set := everyLane(t, func(id string, b []byte) []byte {
		if slices.Contains(kept, id) {
			return []byte(strings.Replace(string(b), "\nid: "+id+"\n", "\nid: "+id+"\nbugfix-skips: lane\n", 1))
		}
		return b
	})
	path := " " + ids(set.Ahead(bugfix("todo"))) + " "
	for _, id := range kept {
		if !strings.Contains(path, " "+id+" ") {
			t.Errorf("%s was left out: %s", id, path)
		}
		if !slices.ContainsFunc(set.Warnings, func(w string) bool { return strings.HasPrefix(w, "lane "+id+": bugfix-skips") }) {
			t.Errorf("no warning for %s: %v", id, set.Warnings)
		}
	}
}

func TestBugfixSkipsNamesALaneOrAnOutput(t *testing.T) {
	const head = "---\nid: x\nagentic: true\nmodel-tier: cheap\noutput-produces: [a, b]\nbugfix-skips: "
	for value, ok := range map[string]bool{"lane": true, "a": true, "[a, b]": true, "[]": true, "c": false, "[a, Lane]": false} {
		_, err := Parse([]byte(head+value+"\n---\nprompt\n"), "x.md")
		if (err == nil) != ok {
			t.Errorf("%s: %v, want ok=%v", value, err, ok)
		}
	}
}
