package inbox

import (
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
)

// me is the reader in every test; a ticket assigned to anybody else is not theirs.
func me(name string) bool { return name == "berk" }

func doneLane(t *ticket.Ticket) bool { return t.Status == "done" }

var t0 = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

func mineTicketWith(id, status string) *ticket.Ticket {
	return &ticket.Ticket{
		ID: id, Title: "title of " + id, Status: status,
		Assignee: "berk", Creator: "berk", UpdatedBy: "ada", UpdatedAt: t0,
	}
}

func derive(tickets []*ticket.Ticket, milestones []MilestoneState) []Entry {
	return Derive(DeriveInput{Tickets: tickets, Milestones: milestones, Mine: me, Terminal: doneLane, Now: t0})
}

func kindsOf(es []Entry) []Kind {
	var ks []Kind
	for _, e := range es {
		ks = append(ks, e.Kind)
	}
	return ks
}

func TestAQuestionOnMyHumanTicketIsDerived(t *testing.T) {
	tk := mineTicketWith("AAAAAA", "human")
	tk.Question = "which branch should this land on?"
	got := derive([]*ticket.Ticket{tk}, nil)
	if len(got) != 1 {
		t.Fatalf("derived %v, want one question", kindsOf(got))
	}
	e := got[0]
	if e.Kind != Question || e.Text != tk.Question || e.ID != "AAAAAA" || e.From != "ada" || !e.At.Equal(t0) {
		t.Errorf("question entry %+v", e)
	}
	if !strings.HasPrefix(e.Key, "question:AAAAAA:") {
		t.Errorf("key %q, want question:AAAAAA:<hash>", e.Key)
	}
}

func TestAQuestionStartingWithRejectIsARejectRequest(t *testing.T) {
	tk := mineTicketWith("AAAAAA", "human")
	tk.Question = "  Reject? reason: superseded by BBBBBB"
	got := derive([]*ticket.Ticket{tk}, nil)
	if len(got) != 1 || got[0].Kind != RejectRequest {
		t.Fatalf("derived %v, want one reject_request", kindsOf(got))
	}
}

func TestAnAcceptanceWaitsInSignoffAndReturnsWhenTheRoundChanges(t *testing.T) {
	tk := mineTicketWith("AAAAAA", "signoff")
	tk.Outcome.What = "first round"
	first := derive([]*ticket.Ticket{tk}, nil)
	if len(first) != 1 || first[0].Kind != Acceptance || first[0].From != "ada" {
		t.Fatalf("derived %v, want one acceptance from ada", kindsOf(first))
	}
	tk.Outcome.What = "second round"
	second := derive([]*ticket.Ticket{tk}, nil)
	if len(second) != 1 || second[0].Key == first[0].Key {
		t.Errorf("a new round kept key %q; want a new key", second[0].Key)
	}
}

func TestAPRReadyIsDerivedForATerminalTicketInNoOpenMilestone(t *testing.T) {
	tk := mineTicketWith("AAAAAA", "done")
	got := derive([]*ticket.Ticket{tk}, nil)
	if len(got) != 1 || got[0].Kind != PRReady || got[0].Key != "pr_ready:AAAAAA" {
		t.Fatalf("derived %v (keys %v), want one pr_ready", kindsOf(got), got)
	}
}

// A ticket the poll record knows a pull request for (open, merged or closed) is
// not waiting for one: pr_ready is not derived for it.
func TestAPRReadyIsNotDerivedWhenAPullRequestIsKnown(t *testing.T) {
	tk := mineTicketWith("AAAAAA", "done")
	in := DeriveInput{Tickets: []*ticket.Ticket{tk}, Mine: me, Terminal: doneLane, Now: t0}
	in.HasPR = func(id string) bool { return id == "AAAAAA" }
	if got := Derive(in); hasKind(got, PRReady) {
		t.Errorf("pr_ready for a ticket with a known pull request: %v", kindsOf(got))
	}
	in.HasPR = func(string) bool { return false }
	if got := Derive(in); !hasKind(got, PRReady) {
		t.Errorf("no pull request known, but no pr_ready: %v", kindsOf(got))
	}
}

func TestAPRReadyWaitsWhileTheTicketIsInAnOpenMilestone(t *testing.T) {
	tk := mineTicketWith("AAAAAA", "done")
	open := []MilestoneState{{ID: "m1", Name: "wave", Tickets: []string{"AAAAAA", "ZZZZZZ"}}}
	if got := derive([]*ticket.Ticket{tk, mineTicketWith("ZZZZZZ", "in-progress")}, open); hasKind(got, PRReady) {
		t.Errorf("pr_ready for a ticket still in an open milestone: %v", kindsOf(got))
	}
	filed := []MilestoneState{{ID: "m1", Name: "wave", Tickets: []string{"AAAAAA"}, Filed: true}}
	if got := derive([]*ticket.Ticket{tk}, filed); !hasKind(got, PRReady) {
		t.Errorf("a ticket in only a filed milestone gives no pr_ready: %v", kindsOf(got))
	}
}

func TestAMilestoneIsDoneWhenEveryTicketIsTerminalOrFiled(t *testing.T) {
	a := mineTicketWith("AAAAAA", "done")
	b := mineTicketWith("BBBBBB", "done")
	b.UpdatedAt = t0.Add(time.Hour)
	ms := []MilestoneState{{ID: "m1", Name: "wave", Tickets: []string{"AAAAAA", "BBBBBB", "GONEGO"}}}
	filed := func(id string) bool { return id == "GONEGO" }
	got := Derive(DeriveInput{Tickets: []*ticket.Ticket{a, b}, Milestones: ms, Mine: func(string) bool { return false }, Terminal: doneLane, Filed: filed, Now: t0})
	var md *Entry
	for i := range got {
		if got[i].Kind == MilestoneDone {
			md = &got[i]
		}
	}
	if md == nil {
		t.Fatalf("no milestone_done for everybody (reader holds none of the tickets): %v", kindsOf(got))
	}
	if md.Key != "milestone_done:m1" || md.Title != "wave" || !md.At.Equal(t0.Add(time.Hour)) {
		t.Errorf("milestone entry %+v", *md)
	}
}

func TestAMilestoneWithAnUnfinishedTicketOrAFiledMilestoneIsNotDone(t *testing.T) {
	a := mineTicketWith("AAAAAA", "done")
	b := mineTicketWith("BBBBBB", "in-progress")
	open := []MilestoneState{{ID: "m1", Name: "wave", Tickets: []string{"AAAAAA", "BBBBBB"}}}
	if got := derive([]*ticket.Ticket{a, b}, open); hasKind(got, MilestoneDone) {
		t.Errorf("milestone with an unfinished ticket is done: %v", kindsOf(got))
	}
	filed := []MilestoneState{{ID: "m1", Name: "wave", Tickets: []string{"AAAAAA"}, Filed: true}}
	if got := derive([]*ticket.Ticket{a}, filed); hasKind(got, MilestoneDone) {
		t.Errorf("a filed milestone is reported done: %v", kindsOf(got))
	}
}

// A member that is not in the input (it sits on a board that was not read, or
// nowhere) is finished only when it is filed away; being absent is not enough.
func TestAMemberAbsentFromTheInputIsFinishedOnlyWhenFiled(t *testing.T) {
	a := mineTicketWith("AAAAAA", "done")
	ms := []MilestoneState{{ID: "m1", Name: "wave", Tickets: []string{"AAAAAA", "BBBBBB"}}}
	in := DeriveInput{Tickets: []*ticket.Ticket{a}, Milestones: ms, Mine: me, Terminal: doneLane, Now: t0}
	if got := Derive(in); hasKind(got, MilestoneDone) {
		t.Errorf("absent member BBBBBB counts as finished: %v", kindsOf(got))
	}
	in.Filed = func(id string) bool { return id == "BBBBBB" }
	if got := Derive(in); !hasKind(got, MilestoneDone) {
		t.Errorf("filed member BBBBBB does not finish the milestone: %v", kindsOf(got))
	}
}

func TestANonMineTicketGivesNothing(t *testing.T) {
	tk := mineTicketWith("AAAAAA", "human")
	tk.Assignee = "carol"
	tk.Question = "is this for you?"
	tk.Creator = "carol"
	if got := derive([]*ticket.Ticket{tk}, nil); len(got) != 0 {
		t.Errorf("a ticket of somebody else derived %v", kindsOf(got))
	}
}

func TestAnUnassignedTicketIsMineWhenICreatedIt(t *testing.T) {
	tk := mineTicketWith("AAAAAA", "signoff")
	tk.Assignee = ""
	if got := derive([]*ticket.Ticket{tk}, nil); !hasKind(got, Acceptance) {
		t.Errorf("unassigned ticket of mine: %v, want acceptance", kindsOf(got))
	}
	tk.Creator = "carol"
	if got := derive([]*ticket.Ticket{tk}, nil); len(got) != 0 {
		t.Errorf("unassigned ticket of carol's: %v", kindsOf(got))
	}
}

func TestAnAckedQuestionStaysHiddenUntilItsTextChanges(t *testing.T) {
	dir := t.TempDir()
	tk := mineTicketWith("AAAAAA", "human")
	tk.Question = "which branch?"
	key := derive([]*ticket.Ticket{tk}, nil)[0].Key
	if err := Ack(dir, key); err != nil {
		t.Fatal(err)
	}
	st, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := Visible(*st, derive([]*ticket.Ticket{tk}, nil)); len(got) != 0 {
		t.Errorf("acked question still visible: %v", kindsOf(got))
	}
	tk.Question = "which branch, and why?"
	got := Visible(*st, derive([]*ticket.Ticket{tk}, nil))
	if len(got) != 1 || got[0].Kind != Question || got[0].Text != tk.Question {
		t.Errorf("changed question did not show again: %v", kindsOf(got))
	}
}

func TestVisibleListsRecordedAndDerivedNewestFirst(t *testing.T) {
	st := State{Entries: []Entry{{Key: "msg:1", Kind: Message, At: t0.Add(-time.Hour)}}}
	derived := []Entry{
		{Key: "pr_ready:AAAAAA", Kind: PRReady, At: t0.Add(time.Hour)},
		{Key: "question:BBBBBB:1", Kind: Question, At: t0},
	}
	got := Visible(st, derived)
	want := []Kind{PRReady, Question, Message}
	if len(got) != len(want) {
		t.Fatalf("visible %v, want %v", kindsOf(got), want)
	}
	for i := range want {
		if got[i].Kind != want[i] {
			t.Errorf("visible %v, want %v", kindsOf(got), want)
			break
		}
	}
}

func hasKind(es []Entry, k Kind) bool {
	for _, e := range es {
		if e.Kind == k {
			return true
		}
	}
	return false
}
