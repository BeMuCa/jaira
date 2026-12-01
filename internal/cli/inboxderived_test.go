package cli

import "testing"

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
