package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/BeMuCa/jaira/core/ticket"
)

// waiting opens the fixture's ticket in the human lane with this question. from is the
// lane it asked from, "" for a ticket an older jaira moved there.
func waiting(t *testing.T, kind ticket.QuestionKind, text, from string) (*Model, string) {
	t.Helper()
	m := newTestModel(t, 120, 34)
	tk := parkIn(t, m, "human")
	if _, err := m.store.Mutate(tk.ID, func(x *ticket.Ticket) error {
		if err := x.Doc().SetScalar(ticket.FieldAskedFrom, from); err != nil {
			return err
		}
		return ticket.SetQuestion(x.Doc(), kind, text)
	}); err != nil {
		t.Fatal(err)
	}
	if err := m.reload(); err != nil {
		t.Fatal(err)
	}
	m.openDetail()
	return m, tk.ID
}

// runAll runs what an update handed back, as the program would.
func runAll(cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	if all, ok := cmd().(tea.BatchMsg); ok {
		for _, c := range all {
			runAll(c)
		}
	}
}

func newestNote(t *testing.T, tk *ticket.Ticket) string {
	t.Helper()
	notes := ticket.Notes(tk.Body)
	if len(notes) == 0 {
		t.Fatal("no note on the ticket")
	}
	return notes[len(notes)-1].Text
}

func TestTheBoardSaysWhatIsAskedOfYou(t *testing.T) {
	for kind, want := range map[ticket.QuestionKind][3]string{
		ticket.KindQuestion: {"▲ asks", "waiting on your answer", "a answer"},
		ticket.KindTask:     {"▲ to do", "waiting for you to do it", "a done"},
		ticket.KindInfo:     {"▲ to note", "for your information", "a confirm"},
	} {
		m, _ := waiting(t, kind, "look at the page", "in-progress")
		tk := m.selected()
		if out := stripANSI(m.renderCard(tk, 40, true)); !strings.Contains(out, want[0]) {
			t.Errorf("%s: the card does not say %q:\n%s", kind, want[0], out)
		}
		if out := stripANSI(m.renderLaneCard(tk, 70, true)); !strings.Contains(out, want[0]) {
			t.Errorf("%s: the lane card does not say %q:\n%s", kind, want[0], out)
		}
		out := stripANSI(m.render())
		if !strings.Contains(out, want[1]) || !strings.Contains(out, want[2]) || !strings.Contains(out, "look at the page") || strings.Contains(out, string(kind)+": look") {
			t.Errorf("%s: the ticket does not say %q and %q:\n%s", kind, want[1], want[2], out)
		}
	}
}

// What the person did is a note, the question is gone, and the ticket is back in the
// lane it asked from.
func TestAnAnswerSendsTheTicketOn(t *testing.T) {
	for _, c := range []struct {
		name       string
		kind       ticket.QuestionKind
		keys       []string
		typed      string
		wantInNote string
	}{
		{"question", ticket.KindQuestion, []string{"a", "enter"}, "the left one", "answer: the left one (question: look at the page)"},
		{"task", ticket.KindTask, []string{"a", "enter"}, "", "done (task: look at the page)"},
		{"task with a text", ticket.KindTask, []string{"a", "enter"}, "all quiet", "done: all quiet (task: look at the page)"},
		{"information", ticket.KindInfo, []string{"a"}, "", "read and confirmed (information: look at the page)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			m, id := waiting(t, c.kind, "look at the page", "in-progress")
			var continued string
			m.GoOn = func(_, id string) string { continued = id; return "" }
			for i, k := range c.keys {
				_, cmd := m.Update(key(k))
				if i == 0 {
					for _, r := range c.typed {
						m.Update(key(string(r)))
					}
				}
				runAll(cmd)
			}
			got, err := m.store.Load(id)
			if err != nil {
				t.Fatal(err)
			}
			if got.Status != "in-progress" || got.Question != "" || got.AskedFrom != "" || m.settling != nil {
				t.Fatalf("in %s, asks %q from %q, window %v: %q", got.Status, got.Question, got.AskedFrom, m.settling, m.message)
			}
			if note := newestNote(t, got); note != c.wantInNote {
				t.Errorf("note %q, want %q", note, c.wantInNote)
			}
			if continued != id {
				t.Errorf("the worker of %q goes on, want %q", continued, id)
			}
			if m.mode != modeDetail || m.detail.Status != "in-progress" {
				t.Errorf("mode %v shows the ticket in %s", m.mode, m.detail.Status)
			}
		})
	}
}

// An empty answer is none, esc writes nothing, and without a lane to go back to the
// person picks one first, for an information too.
func TestAnAnswerIsNotWrittenByAccident(t *testing.T) {
	m, id := waiting(t, ticket.KindQuestion, "which?", "in-progress")
	press(m, "a")
	press(m, "enter")
	if m.mode != modeSettle {
		t.Fatalf("an empty answer closed the window: mode %v", m.mode)
	}
	press(m, "x")
	press(m, "esc")
	if got, _ := m.store.Load(id); got.Status != "human" || got.Question != "which?" || m.mode != modeDetail {
		t.Errorf("esc left %s %q in mode %v", got.Status, got.Question, m.mode)
	}

	m, id = waiting(t, ticket.KindInfo, "it is out", "")
	press(m, "a")
	press(m, "enter")
	if got, _ := m.store.Load(id); m.mode != modeSettle || got.Status != "human" {
		t.Fatalf("no lane was chosen: mode %v, in %s", m.mode, got.Status)
	}
	if out := stripANSI(m.render()); !strings.Contains(out, "choose the lane") {
		t.Errorf("the window does not ask for the lane:\n%s", out)
	}
	press(m, "down")
	press(m, "enter")
	if got, _ := m.store.Load(id); got.Status != m.lanes.Lanes[0].ID || got.Question != "" {
		t.Errorf("in %s, asks %q: %q", got.Status, got.Question, m.message)
	}
}

// The answer is for the question it was typed under.
func TestAnAnswerToAnotherQuestionIsNotWritten(t *testing.T) {
	m, id := waiting(t, ticket.KindQuestion, "which?", "in-progress")
	press(m, "a")
	for _, r := range "left" {
		press(m, string(r))
	}
	if _, err := m.store.Mutate(id, func(x *ticket.Ticket) error {
		return ticket.SetQuestion(x.Doc(), ticket.KindQuestion, "how many?")
	}); err != nil {
		t.Fatal(err)
	}
	press(m, "enter")
	if got, _ := m.store.Load(id); got.Status != "human" || got.Question != "how many?" {
		t.Errorf("in %s, asks %q", got.Status, got.Question)
	}
	if m.mode != modeMessage || !strings.Contains(m.message, "left") {
		t.Errorf("what was typed is lost: %q", m.message)
	}
}

// A refused move keeps what was typed in the window under the refusal.
func TestARefusedAnswerCanBeSentElsewhere(t *testing.T) {
	m, id := waiting(t, ticket.KindTask, "test it", "done")
	press(m, "a")
	for _, r := range "fine" {
		press(m, string(r))
	}
	press(m, "enter")
	if got, _ := m.store.Load(id); m.mode != modeMessage || got.Status != "human" || got.Question != "test it" {
		t.Fatalf("mode %v, in %s, asks %q", m.mode, got.Status, got.Question)
	}
	press(m, "esc")
	if m.mode != modeSettle || m.input != "fine" {
		t.Fatalf("mode %v with %q typed", m.mode, m.input)
	}
	press(m, "enter")
	press(m, "f")
	press(m, "y")
	if got, _ := m.store.Load(id); got.Status != "done" || got.Question != "" || newestNote(t, got) != "done: fine (task: test it)" {
		t.Errorf("forced: in %s, asks %q", got.Status, got.Question)
	}
}

// The window keeps the lane and its keys in view whatever is asked and typed.
func TestTheAnswerWindowFits(t *testing.T) {
	m, _ := waiting(t, ticket.KindQuestion, strings.Repeat("a long question ", 200), "in-progress")
	press(m, "a")
	m.input = strings.Repeat("a long answer ", 200) + "END"
	for _, size := range [][2]int{{120, 34}, {40, 16}, {80, 12}} {
		m.width, m.height = size[0], size[1]
		out := stripANSI(m.render())
		for _, want := range []string{"goes on in", "enter answer", "END"} {
			if !strings.Contains(out, want) {
				t.Errorf("%v: %q is out of view:\n%s", size, want, out)
			}
		}
	}
}
