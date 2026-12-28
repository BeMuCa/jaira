package inbox

import (
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/question"
	"github.com/BeMuCa/jaira/core/ticket"
)

func TestAQuestionInTheChatAndOnItsTicketIsListedOnce(t *testing.T) {
	const id = "01MAWXXZJE43GEMB8F5XBDA5BZ"
	for _, c := range []struct {
		name, ticket, chat, field string
		want                      int
	}{
		{"the same words", "BDA5BZ", "Which way?", "Which way?", 1},
		{"the field with body and options on one line", "BDA5BZ", "Which **way**?\nLeft is short.", "which way? Left is short. 1) left 2) right", 1},
		{"a reject request", "BDA5BZ", "reject? It is a duplicate", "reject? It is a duplicate", 1},
		{"other words", "BDA5BZ", "Which way?", "Which colour?", 2},
		{"only the start of a longer question", "BDA5BZ", "Merge", "Merge or rebase?", 2},
		{"the same words about another ticket", "A3K9QP", "Which way?", "Which way?", 2},
		{"about no ticket", "", "Which way?", "Which way?", 2},
	} {
		for _, isAnswered := range []bool{false, true} {
			tk := &ticket.Ticket{ID: id, Assignee: "me", Status: laneHuman, Question: c.field}
			derived := Derive(DeriveInput{Tickets: []*ticket.Ticket{tk}, Mine: func(string) bool { return true }, Terminal: func(*ticket.Ticket) bool { return false }})
			got := WithChat(derived, []question.Question{{File: "f.json", Ticket: c.ticket, Text: c.chat, IsAnswered: isAnswered}}, []*ticket.Ticket{tk})
			want := c.want
			if isAnswered {
				want--
			}
			if len(got) != want {
				t.Errorf("%s, answered %v: %+v, want %d", c.name, isAnswered, got, want)
			}
		}
	}
}

func TestAnAnsweredQuestionIsListedAgainOnceItsTicketChanges(t *testing.T) {
	const id = "01MAWXXZJE43GEMB8F5XBDA5BZ"
	answered := time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		name    string
		changed time.Duration
		want    int
	}{{"asked before the answer", -time.Hour, 0}, {"the answer's own note", 5 * time.Second, 0}, {"asked again", 2 * time.Minute, 1}} {
		derived := []Entry{{Key: "question:" + id, Kind: Question, ID: id, Text: "Merge?", At: answered.Add(c.changed)}}
		if got := WithChat(derived, []question.Question{{File: "f.json", Ticket: "BDA5BZ", Text: "Merge?", IsAnswered: true, Answered: answered}}, nil); len(got) != c.want {
			t.Errorf("%s: %+v, want %d", c.name, got, c.want)
		}
	}
}

func TestAChatQuestionKeepsItsKeyUntilItReadsDifferently(t *testing.T) {
	key := func(q question.Question) string { return WithChat(nil, []question.Question{q}, nil)[0].Key }
	q := question.Question{File: "2026-12/a.json", Text: "Secret plan?", Options: []string{"a", "b"}}
	was := key(q)
	if key(q) != was || !isDerivedKey(was) || strings.Contains(was, "Secret") {
		t.Errorf("key %q", was)
	}
	q.Options = []string{"a", "c"}
	if key(q) == was {
		t.Error("other options, same key")
	}
}

func TestAReadMarkOfAQuestionThatIsGoneIsForgotten(t *testing.T) {
	s := &ticket.Store{Root: t.TempDir()}
	open := WithChat(nil, []question.Question{{File: "open.json", Text: "Open?"}}, nil)
	read := map[string]time.Time{open[0].Key: time.Now(), chatPrefix + "over.json:1234": time.Now()}
	if gone := ReadGone(s, read, open, nil, nil); len(gone) != 1 || gone[open[0].Key] != (time.Time{}) {
		t.Errorf("gone = %v", gone)
	}
}

func TestStepsOwedAfterDoneAreListed(t *testing.T) {
	owing := func(assignee, status string, states ...ticket.State) *ticket.Ticket {
		tk := &ticket.Ticket{ID: "01MAWXXZJE43GEMB8F5XBDA5BZ", Assignee: assignee, Status: status}
		for i, st := range states {
			tk.AfterDoneItems = append(tk.AfterDoneItems, ticket.DoDItem{Text: string(rune('a' + i)), State: st})
		}
		return tk
	}
	for _, c := range []struct {
		name string
		t    *ticket.Ticket
		want string
	}{
		{"open steps, the kept left out", owing("me", "done", ticket.StateTodo, ticket.StateDone, ticket.StateDoing, ticket.StateSuperseded), "a; c"},
		{"all kept", owing("me", "done", ticket.StateDone), ""},
		{"none", owing("me", "done"), ""},
		{"not accepted yet", owing("me", "signoff", ticket.StateTodo), ""},
		{"somebody else's", owing("grace", "done", ticket.StateTodo), ""},
	} {
		got := ""
		for _, e := range Derive(DeriveInput{Tickets: []*ticket.Ticket{c.t}, Mine: func(n string) bool { return n == "me" }, Terminal: func(t *ticket.Ticket) bool { return t.Status == "done" }}) {
			if e.Kind == AfterDone {
				got += e.Text
			}
		}
		if got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}
