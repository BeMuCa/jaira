package cli

import (
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
)

// The kind is chosen with --kind and never typed into the text; without it the text is
// a question, also when it starts like a kind.
func TestTheKindOfAQuestionIsAFlag(t *testing.T) {
	t.Setenv("JAIRA_USER", "berk")
	dir := boardHere(t)
	for _, c := range []struct {
		args       []string
		kind, text string
	}{
		{[]string{"--question", "which way?"}, "question", "which way?"},
		{[]string{"--question", "test it", "--kind", "task"}, "task", "test it"},
		{[]string{"--question", "it is out", "--kind", "info"}, "info", "it is out"},
		{[]string{"--question", "task: which one?"}, "question", "task: which one?"},
	} {
		id := ticket.Handle(createTicket(t, dir, "A ticket", "--assignee", "berk"))
		if out, err := runCLI(t, dir, append([]string{"move", id, "--to", "human"}, c.args...)...); err != nil {
			t.Fatalf("%v: %v\n%s", c.args, err, out)
		}
		got := jsonOf(t, dir, "show", id)
		if got["question"] != c.text || got["question_kind"] != c.kind {
			t.Errorf("%v: %v %v", c.args, got["question_kind"], got["question"])
		}
		if out, err := runCLI(t, dir, "show", id); err != nil || !strings.Contains(out, "\n"+c.kind+" ") {
			t.Errorf("%v: show does not name the kind: %v\n%s", c.args, err, out)
		}
	}
}

func TestSetWritesAQuestionWithItsKind(t *testing.T) {
	t.Setenv("JAIRA_USER", "berk")
	dir := boardHere(t)
	id := ticket.Handle(createTicket(t, dir, "A ticket", "--assignee", "berk"))
	for _, c := range []struct {
		args       []string
		kind, text string
	}{
		{[]string{"question=test it", "--kind", "task"}, "task", "test it"},
		{[]string{"--append", "question=twice"}, "task", "test it\ntwice"},
		{[]string{"question=info: right?"}, "question", "info: right?"},
		{[]string{"question="}, "", ""},
	} {
		if out, err := runCLI(t, dir, append([]string{"set", id}, c.args...)...); err != nil {
			t.Fatalf("%v: %v\n%s", c.args, err, out)
		}
		if got := jsonOf(t, dir, "show", id); got["question"] != c.text || got["question_kind"] != c.kind {
			t.Errorf("%v: %v %q", c.args, got["question_kind"], got["question"])
		}
	}
	for _, args := range [][]string{
		{"set", id, "goal=g", "--kind", "task"}, {"set", id, "question=x", "--kind", "chore"},
		{"move", id, "--to", "human", "--kind", "task"}, {"move", id, "--to", "human", "--question", "x", "--kind", "chore"},
	} {
		if out, err := runCLI(t, dir, args...); err == nil {
			t.Errorf("%v went through:\n%s", args, out)
		}
	}
	if got := jsonOf(t, dir, "show", id); got["question"] != "" || got["status"] == "human" {
		t.Errorf("a refused call wrote %v in %v", got["question"], got["status"])
	}
}

// The output of a lane may name a kind; without a question it says nothing.
func TestALaneOutputCarriesTheKind(t *testing.T) {
	t.Setenv("JAIRA_USER", "berk")
	dir := boardHere(t)
	for _, c := range []struct{ out, to, kind, text string }{
		{`{"question":"test it","question_kind":"task"}`, "human", "task", "test it"},
		{`{"question":"","question_kind":"task"}`, "todo", "question", "an older one"},
	} {
		id := ticket.Handle(createTicket(t, dir, "A ticket", "--assignee", "berk"))
		if out, err := runCLI(t, dir, "set", id, "question=an older one"); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		if out, err := runCLIStdin(t, dir, c.out, "move", id, "--to", c.to, "--from-lane", "backlog"); err != nil {
			t.Fatalf("%s: %v\n%s", c.out, err, out)
		}
		if got := jsonOf(t, dir, "show", id); got["status"] != c.to || got["question"] != c.text || got["question_kind"] != c.kind {
			t.Errorf("%s: in %v, %v %v", c.out, got["status"], got["question_kind"], got["question"])
		}
	}
}
