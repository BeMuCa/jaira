package gate

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/ticket"
)

func TestCheckNew(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".jaira"), 0o755); err != nil {
		t.Fatal(err)
	}
	set, err := lane.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	err = lane.UpdateNewTickets(root, "", func(_ *lane.Set, rule map[string][]string) bool {
		clear(rule)
		rule["backlog"], rule["todo"] = nil, lane.NewTicketFields
		return true
	})
	if err != nil {
		t.Fatal(err)
	}
	if set, err = lane.Load(root); err != nil {
		t.Fatal(err)
	}
	check := func(status, body string, extra map[string]string) *NotCreated {
		fields := map[string]string{
			ticket.FieldID: "01KZTT3XZ2YQBX93TTSR7BVRCX", ticket.FieldTitle: "x", ticket.FieldStatus: status,
			ticket.FieldCreatedAt: "2026-01-01T00:00:00Z", ticket.FieldUpdatedAt: "2026-01-01T00:00:00Z",
		}
		for k, v := range extra {
			fields[k] = v
		}
		err := CheckNew(set, fields, nil, body)
		var no *NotCreated
		if err != nil && !errors.As(err, &no) {
			t.Fatal(err)
		}
		return no
	}
	if no := check("backlog", "", nil); no != nil {
		t.Errorf("backlog refused a title: %v", no)
	}
	if no := check("done", "", nil); no == nil || !slices.Equal(no.Allowed, []string{"backlog", "todo"}) || no.Missing != nil {
		t.Errorf("done: %+v, want a refusal naming backlog and todo", no)
	}
	// A blank value is no value.
	no := check("todo", "", map[string]string{ticket.FieldGoal: "g", ticket.FieldContext: "  "})
	if no == nil || !slices.Equal(no.Missing, []string{ticket.FieldContext, ticket.FieldAssignee}) {
		t.Errorf("todo: %+v, want context and assignee missing", no)
	}
}

// Store.Create knows no lanes, so a caller that reaches for it directly
// creates tickets past the rule.
func TestOnlyCreateReachesTheStore(t *testing.T) {
	call := regexp.MustCompile(`\b(s|w\.s|store|m\.store|ls\.store)\.Create\(`)
	for _, dir := range []string{"../../core", "../../internal", "../../cmd"} {
		err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
				return err
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			if call.Match(b) && !strings.HasSuffix(filepath.ToSlash(p), "core/gate/create.go") {
				t.Errorf("%s calls Store.Create; use gate.Create", p)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
