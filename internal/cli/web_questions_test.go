package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/question"
	"github.com/BeMuCa/jaira/core/web"
)

// openEverywhere is the first line of each open question, as the page Messages, the
// one Waiting, the Summary and 'jaira inbox' have it; Comms reads what Messages
// does (inbox.Look). They must agree.
func openEverywhere(t *testing.T, dir string, src *webSource) []string {
	t.Helper()
	var notices, inboxed, waiting, summary []string
	for _, n := range messagesOf(t, src, "").Notices {
		if n.Kind == string(inbox.ChatQuestion) {
			notices = append(notices, n.Title)
		}
		if n.Kind == string(inbox.Question) {
			notices = append(notices, "ticket: "+n.Text)
		}
	}
	for _, r := range jsonCLI(t, dir, "inbox")["entries"].([]any) {
		switch r := r.(map[string]any); r["kind"] {
		case "chat_question":
			inboxed = append(inboxed, r["question"].(string))
		case "question":
			inboxed = append(inboxed, "ticket")
		}
	}
	qs, err := src.Questions()
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range qs {
		waiting = append(waiting, q.Question)
	}
	s, err := src.Summary()
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range s.Questions {
		summary = append(summary, q.Question)
	}
	for _, l := range [][]string{notices, inboxed, waiting, summary} {
		slices.Sort(l)
	}
	if len(notices) != len(inboxed) || !slices.Equal(waiting, summary) || !slices.Equal(notices, waiting) && !strings.Contains(fmt.Sprint(notices), "ticket: ") {
		t.Errorf("Messages %q, inbox %q, Waiting %q, Summary %q", notices, inboxed, waiting, summary)
	}
	return notices
}

func seenOf(t *testing.T, src *webSource, heads ...string) (seen []web.SeenQuestion) {
	t.Helper()
	qs, err := src.Questions()
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range qs {
		if slices.Contains(heads, q.Question) {
			seen = append(seen, q.SeenQuestion)
		}
	}
	if len(seen) != len(heads) {
		t.Fatalf("%q are not all in %+v", heads, qs)
	}
	return seen
}

func TestAQuestionClosedOnThePageIsGoneEverywhere(t *testing.T) {
	ada, _ := writers(t)
	id := createTicket(t, on(t, ada), "Hers", "--assignee", "ada")
	if out, err := runAndSend(t, ada, "set", id, "question=Which one?"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	src, _ := pageOn(t, ada)
	project := question.Project(src.s.Root)
	fileQuestion(t, project, "one", "Which one?\nLeft is short.", map[string]any{"ticket": id[len(id)-6:]})
	fileQuestion(t, project, "two", "Second?", nil)
	fileQuestion(t, project, "three", "Third?", nil)
	fileQuestion(t, project, "four", "Fourth?", nil)
	if got := openEverywhere(t, ada, src); len(got) != 4 {
		t.Fatalf("before: %q", got)
	}
	// The ticket asks the same in its question field, and does not begin again.
	one := seenOf(t, src, "Which one?")
	if out := src.CloseQuestions(one); out.Closed != 1 || len(out.Problems) != 0 {
		t.Errorf("%+v", out)
	}
	if got := openEverywhere(t, ada, src); !slices.Equal(got, []string{"Fourth?", "Second?", "Third?"}) {
		t.Errorf("after one: %q", got)
	}
	// Several at once, one of them closed before and one that reads differently.
	several := append(seenOf(t, src, "Second?", "Third?", "Fourth?"), one...)
	i := slices.IndexFunc(several, func(q web.SeenQuestion) bool { return q.Text == "Third?" })
	several[i].Text = "Third, as it was?"
	if out := src.CloseQuestions(several); out.Closed != 3 || len(out.Problems) != 1 || !strings.Contains(out.Problems[0], "reads differently") {
		t.Errorf("%+v", out)
	}
	if got := openEverywhere(t, ada, src); !slices.Equal(got, []string{"Third?"}) {
		t.Errorf("after several: %q", got)
	}
}

// A name from outside that is on no list of the project is not written to.
func TestOnlyAQuestionOfTheProjectIsClosed(t *testing.T) {
	ada, _ := writers(t)
	src, _ := pageOn(t, on(t, ada))
	fileQuestion(t, "/elsewhere/other", "one", "Another project?", nil)
	home := os.Getenv("JAIRA_HOME")
	outside := filepath.Join(home, "outside.json")
	if err := os.WriteFile(outside, []byte(`{"question":"Q?"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	src.CloseQuestions([]web.SeenQuestion{{File: "../outside.json", Text: "Q?"}, {File: "2026-12/20261227T100000000Z-other-one.json", Text: "Another project?"}})
	for _, path := range []string{outside, filepath.Join(home, "questions", "2026-12", "20261227T100000000Z-other-one.json")} {
		if b, err := os.ReadFile(path); err != nil || strings.Contains(string(b), "dismissed") {
			t.Errorf("%s: %s %v", path, b, err)
		}
	}
}

func TestAQuestionWhoseTicketLeftItsLaneIsSettled(t *testing.T) {
	ada, _ := writers(t)
	id := createTicket(t, on(t, ada), "Hers", "--assignee", "ada")
	other := createTicket(t, ada, "Stays", "--assignee", "ada")
	src, _ := pageOn(t, ada)
	project := question.Project(src.s.Root)
	lane := func(id string) string {
		t.Helper()
		return jsonCLI(t, ada, "show", id)["status"].(string)
	}
	ask := func(thread, text, id, lane string) {
		fileQuestion(t, project, thread, text, map[string]any{"asked": time.Now().UTC(), "ticket": id[len(id)-6:], "lane": lane})
	}
	ask("one", "Moves?", id, lane(id))
	ask("two", "Stays?", other, lane(other))
	ask("three", "No lane written?", id, "")
	ask("four", "Of a ticket nobody knows?", "ZZZZZZ", "todo")
	if got := openEverywhere(t, ada, src); len(got) != 4 {
		t.Fatalf("before: %q", got)
	}
	if out, err := runAndSend(t, ada, "move", id, "--to", "todo"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if got := openEverywhere(t, ada, src); !slices.Equal(got, []string{"No lane written?", "Of a ticket nobody knows?", "Stays?"}) {
		t.Errorf("after the move: %q", got)
	}
	// Back in the lane it waited in, it still has its answer.
	if out, err := runAndSend(t, ada, "move", id, "--to", "backlog"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if got := openEverywhere(t, ada, src); !slices.Equal(got, []string{"No lane written?", "Of a ticket nobody knows?", "Stays?"}) {
		t.Errorf("back in its lane: %q", got)
	}
	// Off the board is out of its lane too.
	if out, err := runAndSend(t, ada, "reject", other, "--why", "no", "--force"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if got := openEverywhere(t, ada, src); !slices.Equal(got, []string{"No lane written?", "Of a ticket nobody knows?"}) {
		t.Errorf("after the reject: %q", got)
	}
}

func TestThePageSaysWhetherAnybodyWaitsForTheAnswer(t *testing.T) {
	ada, _ := writers(t)
	src, _ := pageOn(t, on(t, ada))
	claude := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", claude)
	if err := os.MkdirAll(filepath.Join(claude, "sessions"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(claude, "sessions", "1.json"), []byte(fmt.Sprintf(`{"sessionId":"runs","pid":%d}`, os.Getpid())), 0o600); err != nil {
		t.Fatal(err)
	}
	ended := filepath.Join(claude, "projects", "-here", "ended.jsonl")
	if err := os.MkdirAll(filepath.Dir(ended), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ended, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	project := question.Project(src.s.Root)
	want := map[string]string{"Runs?": "", "Ended?": web.AskerGone, "Old record?": web.AskerUnknown}
	fileQuestion(t, project, "one", "Runs?", map[string]any{"asked_by": "runs"})
	fileQuestion(t, project, "two", "Ended?", map[string]any{"asked_by": "ended"})
	fileQuestion(t, project, "three", "Old record?", nil)
	n := 0
	for _, x := range messagesOf(t, src, "").Notices {
		if x.Chat != nil {
			n++
			if x.Chat.Asker != want[x.Title] {
				t.Errorf("Messages: %s: %q", x.Title, x.Chat.Asker)
			}
		}
	}
	qs, err := src.Questions()
	if err != nil || len(qs) != 3 || n != 3 {
		t.Fatal(n, qs, err)
	}
	for _, q := range qs {
		if q.Asker != want[q.Question] {
			t.Errorf("Waiting: %s: %q", q.Question, q.Asker)
		}
	}
}

// Without a remote each checkout has a copy of the ticket of its own, and only a
// move says that its lane was left.
func TestABehindCopyOfATicketSettlesNoQuestion(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	main := repoWithCommit(t)
	if out, err := runCLI(t, main, "init"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	id := createTicket(t, main, "Goes on elsewhere", "--assignee", "ada")
	gitRun(t, main, "add", "-A", "-f", ".jaira")
	gitRun(t, main, "commit", "--quiet", "-m", "board")
	tree := filepath.Join(t.TempDir(), "tree")
	gitRun(t, main, "worktree", "add", "--quiet", "-b", "x", tree)
	run := func(dir string, args ...string) {
		t.Helper()
		if out, err := runCLI(t, dir, args...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	run(tree, "move", id, "--to", "todo", "--force")
	fileQuestion(t, question.Project(main), "one", "Open?", map[string]any{"asked": time.Now().UTC(), "ticket": id[len(id)-6:], "lane": "todo"})
	src, _ := pageOn(t, main)
	is := func(when string, want ...string) {
		t.Helper()
		if got := openEverywhere(t, main, src); !slices.Equal(got, want) {
			t.Errorf("%s: %q, want %q", when, got, want)
		}
	}
	is("behind", "Open?")
	run(main, "note", id, "a write that is no move")
	is("written since", "Open?")
	run(tree, "move", id, "--to", "backlog", "--force")
	is("left there")
	run(tree, "move", id, "--to", "todo", "--force")
	is("back in its lane")
}
