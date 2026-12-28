package lane

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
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
	if err := saveNewTickets(root, "", set, nil); err == nil {
		t.Error("a rule with no lane was saved")
	}
	if err := saveNewTickets(root, "", set, map[string][]string{"todo": {"goal"}}); err != nil {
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

// One switch changes one line: what a person wrote around it stays.
func TestSaveNewTicketsKeepsOtherLines(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".jaira"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(root); err != nil { // writes the board's lanes
		t.Fatal(err)
	}
	path := NewTicketsPath(root, "")
	if err := os.WriteFile(path, []byte("# team rule\r\nbacklog: goal # because of X\r\nfuture: context\r\ntodo\r\nbacklog\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	set, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := saveNewTickets(root, "", set, map[string][]string{"backlog": {"goal", "context"}, "review": nil}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(path)
	if want := "# team rule\nbacklog: goal, context # because of X\nfuture: context\nreview\n"; string(b) != want {
		t.Errorf("file = %q, want %q", b, want)
	}
}

// A lane taken off the board takes its line along, and the last lane that
// takes new tickets does not leave.
func TestRemoveALaneNamedInNewTickets(t *testing.T) {
	root := t.TempDir()
	store := &ticket.Store{Root: root}
	if err := os.MkdirAll(store.TicketsDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	set, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := saveNewTickets(root, "", set, map[string][]string{"backlog": nil, "todo": nil}); err != nil {
		t.Fatal(err)
	}
	if set, err = Load(root); err != nil {
		t.Fatal(err)
	}
	// Somebody else's change after set was loaded has to survive the removal.
	if err := saveNewTickets(root, "", set, map[string][]string{"backlog": {"goal"}, "todo": nil}); err != nil {
		t.Fatal(err)
	}
	if _, err := Remove(root, set, store, "todo"); err != nil {
		t.Errorf("remove todo: %v", err)
	}
	if set, err = Load(root); err != nil {
		t.Fatal(err)
	}
	if needs, _ := set.TakesNew("backlog"); !slices.Equal(needs, []string{"goal"}) {
		t.Errorf("backlog needs %v after the removal, want goal", needs)
	}
	if _, err := Remove(root, set, store, "backlog"); !errors.Is(err, ErrNoNewTicketLane) {
		t.Errorf("remove backlog: %v, want ErrNoNewTicketLane", err)
	}
	if set, err = Load(root); err != nil {
		t.Fatal(err)
	}
	if _, ok := set.Get("backlog"); !ok || !slices.Equal(set.NewTicketLanes(), []string{"backlog"}) {
		t.Errorf("new tickets go to %v, want backlog", set.NewTicketLanes())
	}
	for _, w := range set.Warnings {
		if strings.Contains(w, "new-tickets") {
			t.Errorf("warning left behind: %s", w)
		}
	}
}

// Changes made at the same moment all arrive: each reads the rule the one
// before it saved.
func TestUpdateNewTicketsAtOnce(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".jaira"), 0o755); err != nil {
		t.Fatal(err)
	}
	set, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for _, l := range set.Lanes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := UpdateNewTickets(root, "", func(_ *Set, rule map[string][]string) bool {
				rule[l.ID] = []string{ticket.FieldGoal}
				return true
			})
			if err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if set, err = Load(root); err != nil {
		t.Fatal(err)
	}
	for _, l := range set.Lanes {
		if needs, _ := set.TakesNew(l.ID); !slices.Equal(needs, []string{ticket.FieldGoal}) {
			t.Errorf("%s needs %v, want goal", l.ID, needs)
		}
	}
}
