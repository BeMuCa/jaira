package edit

import (
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
)

func TestOneLineFieldsStayOneLine(t *testing.T) {
	s := &ticket.Store{Root: t.TempDir()}
	made, err := Create(s, nil, Spec{Title: "t", Assignee: "a\nb", Tier: "c\r\nd"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if got := made.Ticket; got.Assignee != "a b" || got.ModelTier != "c d" {
		t.Errorf("create: assignee %q, tier %q", got.Assignee, got.ModelTier)
	}
	id := made.Ticket.ID
	set := func(args ...string) *ticket.Ticket {
		t.Helper()
		res, err := Set(s, nil, id, ParseAssignments(args), false)
		if err != nil {
			t.Fatalf("set %q: %v", args, err)
		}
		return res.Ticket
	}
	for _, f := range []string{ticket.FieldTitle, ticket.FieldAssignee, ticket.FieldCreator, ticket.FieldModelTier, ticket.FieldExecutedBy, ticket.FieldExternal} {
		if v, _, _ := set(f + "= one \r\n\n two\n").Doc().Scalar(f); v != "one two" {
			t.Errorf("%s = %q, want one line", f, v)
		}
	}
	if got := set("tags=a\nb,c").Tags; strings.Join(got, "|") != "a b|c" {
		t.Errorf("tags = %q", got)
	}
	res, err := Set(s, nil, id, ParseAssignments([]string{"title=three\nfour"}), true)
	if err != nil || res.Ticket.Title != "one two three four" {
		t.Errorf("appended title = %q, %v", res.Ticket.Title, err)
	}
	// Prose keeps its lines.
	for _, f := range []string{ticket.FieldGoal, ticket.FieldContext, ticket.FieldQuestion, ticket.FieldBlockedReason, ticket.FieldDoD} {
		if v, _, _ := set(f + "=one\ntwo").Doc().Scalar(f); v != "one\ntwo" {
			t.Errorf("%s = %q, lost its lines", f, v)
		}
	}
	for _, empty := range []string{"", "  ", "\n"} {
		if _, err := Set(s, nil, id, ParseAssignments([]string{"goal=no", "title=" + empty}), false); err == nil {
			t.Errorf("title %q was taken", empty)
		}
	}
	if got, _ := s.Load(id); got.Title != "one two three four" || got.Goal != "one\ntwo" {
		t.Errorf("a refused write changed the ticket: title %q, goal %q", got.Title, got.Goal)
	}
}
