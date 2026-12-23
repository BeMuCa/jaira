package lane

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// newTicketsBoard writes a board with the given lanes and new-tickets file
// ("-" for none) as today's board, or as board name.
func newTicketsBoard(t *testing.T, name, rule string, ids ...string) *Set {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Dir(NewTicketsPath(root, name))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, id := range ids {
		if err := os.WriteFile(filepath.Join(dir, id+".md"), []byte("---\nid: "+id+"\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "order"), []byte(strings.Join(ids, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if rule != "-" {
		if err := os.WriteFile(NewTicketsPath(root, name), []byte(rule), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	set, err := LoadBoard(root, name)
	if err != nil {
		t.Fatal(err)
	}
	return set
}

func TestNewTicketLanes(t *testing.T) {
	std := []string{"ideas", "backlog", "todo", "done"}
	for _, c := range []struct {
		name, rule string
		lanes      []string
		want       string // lane or lane:need+need, in board order
		entry      string
		warns      string
	}{
		{"no file", "-", std, "ideas:context backlog", "backlog", ""},
		{"no file, no ideas", "-", []string{"backlog", "todo"}, "backlog", "backlog", ""},
		{"no file, no backlog", "-", []string{"todo", "ideas"}, "ideas:context", "ideas", ""},
		{"no file, neither", "-", []string{"script", "render"}, "script", "script", ""},
		{"empty", "", std, "ideas:context backlog", "backlog", ""},
		{"only comments", "# todo\n\n", std, "ideas:context backlog", "backlog", ""},
		{"written", "todo: goal, context\nideas\n", std, "ideas todo:goal+context", "ideas", ""},
		{"crlf, bom, spaces, comment", "\ufeff todo : goal ,context # why\r\n\r\n", std, "todo:goal+context", "todo", ""},
		{"unknown lane", "nope\ntodo\n", std, "todo", "todo", `"nope"`},
		{"only unknown lanes", "nope\n", std, "ideas:context backlog", "backlog", `"nope"`},
		{"unknown field", "todo: gaol, context\n", std, "todo:context", "todo", `"gaol"`},
	} {
		for _, board := range []string{"", "video"} {
			t.Run(c.name+"/"+board, func(t *testing.T) {
				set := newTicketsBoard(t, board, c.rule, c.lanes...)
				var got []string
				for _, id := range set.NewTicketLanes() {
					if needs, _ := set.TakesNew(id); len(needs) > 0 {
						id += ":" + strings.Join(needs, "+")
					}
					got = append(got, id)
				}
				if s := strings.Join(got, " "); s != c.want {
					t.Errorf("lanes = %q, want %q", s, c.want)
				}
				if set.NewTicketLane() != c.entry {
					t.Errorf("NewTicketLane = %q, want %q", set.NewTicketLane(), c.entry)
				}
				warned := slices.ContainsFunc(set.Warnings, func(w string) bool {
					return strings.HasPrefix(w, "new-tickets") && strings.Contains(w, c.warns)
				})
				if warned != (c.warns != "") {
					t.Errorf("warnings = %q, want one naming %q", set.Warnings, c.warns)
				}
			})
		}
	}
}

func TestSaveNewTicketsReadsBack(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".jaira"), 0o755); err != nil {
		t.Fatal(err)
	}
	set, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := SaveNewTickets(root, "", set, nil); err == nil {
		t.Error("a rule with no lane was saved")
	}
	if err := SaveNewTickets(root, "", set, map[string][]string{"todo": {"goal"}}); err != nil {
		t.Fatal(err)
	}
	if set, err = Load(root); err != nil {
		t.Fatal(err)
	}
	needs, ok := set.TakesNew("todo")
	if !ok || !slices.Equal(needs, []string{"goal"}) || !slices.Equal(set.NewTicketLanes(), []string{"todo"}) {
		t.Errorf("read back %v, todo needs %v", set.NewTicketLanes(), needs)
	}
}
