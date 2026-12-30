package inbox

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/milestone"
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
	return Derive(DeriveInput{Tickets: tickets, Milestones: milestones, Mine: me, Terminal: doneLane})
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
	in := DeriveInput{Tickets: []*ticket.Ticket{tk}, Mine: me, Terminal: doneLane}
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
	filed := func(id string) (time.Time, bool) { return t0.Add(-time.Hour), id == "GONEGO" }
	got := Derive(DeriveInput{Tickets: []*ticket.Ticket{a, b}, Milestones: ms, Mine: func(string) bool { return false }, Terminal: doneLane, Filed: filed})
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

// With all of its tickets filed away a milestone has the time the last of them
// changed, not the one of the read, which would move it up a list on every reload,
// and not an older one, under which ReadGone takes a ticket's last change for news.
func TestAMilestoneOfFiledTicketsHasAStableTime(t *testing.T) {
	ms := []MilestoneState{{ID: "m1", Name: "wave", Tickets: []string{"GONEGO", "GONETO"}, Created: t0}}
	at := map[string]time.Time{"GONEGO": t0.Add(2 * time.Hour), "GONETO": t0.Add(time.Hour)}
	in := DeriveInput{Milestones: ms, Mine: me, Terminal: doneLane, Filed: func(id string) (time.Time, bool) { return at[id], true }}
	if got := Derive(in); len(got) != 1 || !got[0].At.Equal(t0.Add(2*time.Hour)) {
		t.Errorf("entries %+v, want one from two hours later", got)
	}
	at = nil
	if got := Derive(in); len(got) != 1 || !got[0].At.Equal(t0) {
		t.Errorf("entries %+v, want the time it was made where no ticket says one", got)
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
	in := DeriveInput{Tickets: []*ticket.Ticket{a}, Milestones: ms, Mine: me, Terminal: doneLane}
	if got := Derive(in); hasKind(got, MilestoneDone) {
		t.Errorf("absent member BBBBBB counts as finished: %v", kindsOf(got))
	}
	in.Filed = func(id string) (time.Time, bool) { return t0, id == "BBBBBB" }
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
	t.Parallel()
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

// A read mark of a derived entry goes only when the board says the entry is gone:
// its ticket changed since and implies it no more, or was filed away. An entry
// that is merely missing (a partial read, an older copy in another worktree, a
// board whose lanes cannot be read, another reader) keeps its mark.
func TestReadGoneNeedsTheBoardToSaySo(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(dir, "home"))
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	const id = "01M8MATJVWTNTWS8075FVX6N7V"
	asked := func(status, question string, at time.Time) *ticket.Ticket {
		tk := mineTicketWith(id, status)
		tk.Question, tk.UpdatedAt = question, at
		return tk
	}
	otherBoard := func(tk *ticket.Ticket) *ticket.Ticket { tk.Board = "no-such-board"; return tk }
	handedOn := func(tk *ticket.Ticket) *ticket.Ticket { tk.Assignee = "ada"; return tk }
	question := "question:" + id + ":" + shortHash("which one?")
	ready := "pr_ready:" + id
	done := "milestone_done:ABC234"
	later := t0.Add(time.Hour)
	ms := func() []*milestone.Milestone {
		m := milestone.New("q4", 1, t0)
		m.ID = "ABC234"
		m.Add(id)
		return []*milestone.Milestone{m}
	}
	for _, c := range []struct {
		name  string
		key   string
		on    *ticket.Ticket
		ms    []*milestone.Milestone
		filed bool
		gone  bool
	}{
		{"answered", question, asked("in-progress", "", later), nil, false, true},
		{"another question", question, asked("human", "and now?", later), nil, false, true},
		{"still asked, noted on since", question, asked("human", "which one?", later), nil, false, false},
		{"still asked, of somebody else", question, handedOn(asked("human", "which one?", later)), nil, false, false},
		{"an older copy of the ticket", question, asked("todo", "", t0.Add(-time.Hour)), nil, false, false},
		{"the ticket was not read", question, nil, nil, false, false},
		{"the ticket is filed away", question, nil, nil, true, true},
		{"done, then sent back", ready, asked("in-progress", "", later), nil, false, true},
		{"done, a pull request is known", ready, asked("done", "", later), nil, false, false},
		{"done, its lanes cannot be read", ready, otherBoard(asked("done", "", later)), nil, false, false},
		{"a ticket of the milestone is open again", done, asked("in-progress", "", later), ms(), false, true},
		{"the milestone was read with an older ticket", done, asked("in-progress", "", t0.Add(-time.Hour)), ms(), false, false},
		{"the milestone's ticket was not read", done, nil, ms(), false, false},
		{"the milestone was not read", done, nil, nil, false, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			if c.filed {
				if err := os.MkdirAll(s.ArchiveDir(), 0o755); err != nil {
					t.Fatal(err)
				}
				path := filepath.Join(s.ArchiveDir(), id+"-x.md")
				if err := os.WriteFile(path, []byte("---\nid: "+id+"\n---\n"), 0o644); err != nil {
					t.Fatal(err)
				}
				defer os.Remove(path)
			}
			var tickets []*ticket.Ticket
			if c.on != nil {
				tickets = append(tickets, c.on)
			}
			gone := ReadGone(s, map[string]time.Time{c.key: t0, "msg:1": t0}, nil, tickets, c.ms)
			if _, ok := gone[c.key]; ok != c.gone || len(gone) > 1 {
				t.Errorf("gone %v, want %v", gone, c.gone)
			}
			if gone := ReadGone(s, map[string]time.Time{c.key: t0}, []Entry{{Key: c.key}}, tickets, c.ms); len(gone) != 0 {
				t.Errorf("an entry that waits is gone: %v", gone)
			}
		})
	}
}

// A filed milestone is not among those the board reads, so its mark goes by the
// file: in the logbook, where filing puts it, or marked beside the board's, where
// a fetch leaves it.
func TestTheReadMarkOfAFiledMilestoneGoes(t *testing.T) {
	for _, dir := range []string{"logbook", "milestones"} {
		t.Run(dir, func(t *testing.T) {
			root := t.TempDir()
			t.Setenv("JAIRA_HOME", filepath.Join(root, "home"))
			s, err := ticket.At(root)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.Init(); err != nil {
				t.Fatal(err)
			}
			m := milestone.New("q4", 1, t0)
			m.ID = "ABC234"
			read := map[string]time.Time{"milestone_done:ABC234": t0}
			if gone := ReadGone(s, read, nil, nil, nil); len(gone) != 0 {
				t.Fatalf("gone %v while nothing is filed", gone)
			}
			m.SetStatus(milestone.StatusFiled)
			if err := m.Save(root); err != nil {
				t.Fatal(err)
			}
			if dir == "logbook" {
				if _, err := s.LogbookMilestone(m.FileName(), "berk-20261201"); err != nil {
					t.Fatal(err)
				}
			}
			all, err := milestone.LoadAll(root)
			if err != nil || len(all) != 0 {
				t.Fatalf("the board reads %d milestones, %v; want none", len(all), err)
			}
			if gone := ReadGone(s, read, nil, nil, all); len(gone) != 1 {
				t.Errorf("gone %v, want the milestone's mark", gone)
			}
		})
	}
}

// A task and an information are entries of their own kind, each under its own
// heading, and the same text as another kind is news.
func TestATaskAndAnInformationAreNoQuestions(t *testing.T) {
	keys := map[string]bool{}
	for kind, want := range map[ticket.QuestionKind]struct {
		kind           Kind
		label, section string
	}{
		ticket.KindQuestion: {Question, "question for you", "QUESTIONS"},
		ticket.KindTask:     {Task, "task for you", "TASKS FOR YOU"},
		ticket.KindInfo:     {Info, "for your information", "FOR YOUR INFORMATION"},
	} {
		tk := mineTicketWith("AAAAAA", "human")
		tk.Question, tk.QuestionKind = "test it", kind
		got := derive([]*ticket.Ticket{tk}, nil)
		if len(got) != 1 || got[0].Kind != want.kind || got[0].Text != "test it" || keys[got[0].Key] {
			t.Fatalf("%s: derived %+v", kind, got)
		}
		keys[got[0].Key] = true
		if _, section := Section(got[0].Kind); section != want.section || Label(got[0].Kind) != want.label || !YourMove(got[0].Kind) {
			t.Errorf("%s: under %q as %q", kind, section, Label(got[0].Kind))
		}
	}
}
