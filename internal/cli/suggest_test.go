package cli

import (
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
)

func TestSuggestMarkOrdersAndIsLimited(t *testing.T) {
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
	ok("set", ids[1], "suggest=true")
	if _, err := runCLI(t, dir, "set", ids[0], "suggest=yes"); err == nil {
		t.Error("suggest=yes was accepted")
	}
}
