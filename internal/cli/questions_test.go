package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/question"
	"github.com/BeMuCa/jaira/core/ticket"
)

// Of two answers to one question one is kept and the other refused, also while
// the first still waits for a cockpit.
func TestAQuestionIsAnsweredOnce(t *testing.T) {
	home, root := t.TempDir(), t.TempDir()
	t.Setenv("JAIRA_HOME", home)
	chatQuestion(t, "20261226T100000000Z-"+filepath.Base(root)+"-1.json", root, map[string]any{"question": "Merge?"})
	open, err := question.NewReader(home, root).Open()
	if err != nil || len(open) != 1 {
		t.Fatal(open, err)
	}
	if err := question.Record(home, open[0], "first"); err != nil {
		t.Fatal(err)
	}
	if err := question.Record(home, open[0], "second"); err == nil {
		t.Error("a second answer was taken")
	}
}

// A question the person answered in their own words is closed with them: it
// leaves the list, the ticket says who entered it, and the cockpit is told to
// drop it, not to pass an answer on.
func TestAQuestionIsClosedWithWhatThePersonSaid(t *testing.T) {
	t.Setenv("JAIRA_USER", "berk")
	dir, _ := dodTestStore(t)
	id := createTicket(t, dir, "Login form")
	handle := ticket.Handle(id)
	name := "20261226T100000000Z-" + filepath.Base(dir) + "-1.json"
	chatQuestion(t, name, dir, map[string]any{"ticket": handle, "question": "Merge today?", "options": []string{"yes", "no"}})

	out, err := runCLI(t, dir, "questions", "--json")
	if err != nil {
		t.Fatalf("questions: %v\n%s", err, out)
	}
	var got struct {
		Questions []struct{ Key, Ticket, Question string }
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil || len(got.Questions) != 1 || got.Questions[0].Ticket != handle || got.Questions[0].Question != "Merge today?" {
		t.Fatalf("questions: %v %+v\n%s", err, got, out)
	}
	if out, err := runCLI(t, dir, "questions", "answer", got.Questions[0].Key, "  "); exitCode(err) != ExitUsage {
		t.Errorf("no words: %v\n%s", err, out)
	}
	if out, err := runCLI(t, dir, "questions", "answer", handle, "tomorrow,", "not today"); err != nil {
		t.Fatalf("answer: %v\n%s", err, out)
	}
	if out, err := runCLI(t, dir, "questions"); err != nil || !strings.Contains(out, "No open questions") {
		t.Errorf("still listed: %v\n%s", err, out)
	}
	if out, _ := runCLI(t, dir, "show", handle); !strings.Contains(out, "answer: Merge today? -> tomorrow, not today (entered by the teamlead, not by the person themselves)") {
		t.Errorf("no note:\n%s", out)
	}
	b, err := os.ReadFile(filepath.Join(os.Getenv("JAIRA_HOME"), "questions", "answers.json"))
	var left []question.Answer
	if err == nil {
		err = json.Unmarshal(b, &left)
	}
	if err != nil || len(left) != 1 || !left[0].Closed || left[0].Answer != "tomorrow, not today (entered by the teamlead)" {
		t.Errorf("for the cockpit: %v %+v", err, left)
	}
	if out, err := runCLI(t, dir, "questions", "answer", handle, "again"); exitCode(err) != ExitNotFound {
		t.Errorf("answered twice: %v\n%s", err, out)
	}
}

// The note command that is named when the note is lost holds somebody else's words:
// no shell may run a part of them.
func TestTheNamedNoteCommandQuotesTheQuestion(t *testing.T) {
	home := t.TempDir()
	t.Setenv("JAIRA_HOME", home)
	dir, _ := dodTestStore(t)
	chatQuestion(t, "20261226T100000000Z-"+filepath.Base(dir)+"-1.json", dir, map[string]any{"question": "Delete `touch PWNED`?", "ticket": "ZZZZZZ"})
	_, err := runCLI(t, dir, "questions", "answer", "ZZZZZZ", "$(touch PWNED)")
	if err == nil || !strings.Contains(err.Error(), "jaira note ZZZZZZ 'answer: Delete `touch PWNED`? -> $(touch PWNED) ") {
		t.Errorf("%v", err)
	}
}
