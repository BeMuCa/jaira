package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
)

// A question on a ticket of mine is listed by jaira inbox without anything being
// recorded: it comes from the board state, so an agent of this clone moving the
// ticket to the human lane is enough.
func TestInboxListsAQuestionOnMyTicketFromTheBoardState(t *testing.T) {
	t.Setenv("JAIRA_USER", "berk")
	dir, id := dodTestStore(t)
	if out, err := runCLI(t, dir, "set", id, "goal=a goal", "context=a context"); err != nil {
		t.Fatalf("set goal and context: %v\n%s", err, out)
	}
	if out, err := runCLI(t, dir, "move", id, "--to", "human", "--question", "which way?"); err != nil {
		t.Fatalf("move to human: %v\n%s", err, out)
	}
	var questions int
	for _, r := range inboxRows(t, dir) {
		if r.Kind == "question" {
			questions++
		}
	}
	if questions != 1 {
		t.Fatalf("inbox rows %+v, want one question row for the ticket on the human lane", inboxRows(t, dir))
	}
}

// Derived entries read every board: a question on my ticket on another board is
// listed, and a milestone whose only ticket is still waiting on that board is
// not done, even though the default board holds none of its tickets.
func TestInboxDerivesOverEveryBoard(t *testing.T) {
	dir := newTwoBoards(t)
	lanes := filepath.Join(dir, ticket.DirName, "boards", "video", "lanes")
	if err := os.WriteFile(filepath.Join(lanes, "human.md"), []byte("---\nid: human\nname: Human\nafter: render\nprecedence: 30\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(lanes, "order"), []byte("script\nrender\nhuman\ndone\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	v := jsonCLI(t, dir, "create", "intro", "--board", "video", "--goal", "g", "--context", "c", "--dod", "d", "--assignee", "berk")
	vh := v["handle"].(string)
	if out, err := runCLI(t, dir, "milestone", "create", "pm-video", vh); err != nil {
		t.Fatalf("milestone create: %v\n%s", err, out)
	}
	if out, err := runCLI(t, dir, "move", vh, "--to", "human", "--question", "which way?"); err != nil {
		t.Fatalf("move to human on video: %v\n%s", err, out)
	}
	var questions, milestoneDone int
	for _, r := range inboxRows(t, dir) {
		switch r.Kind {
		case "question":
			questions++
		case "milestone_done":
			milestoneDone++
		}
	}
	if questions != 1 || milestoneDone != 0 {
		t.Fatalf("inbox rows %+v, want the question on the video ticket and no milestone_done", inboxRows(t, dir))
	}
}
