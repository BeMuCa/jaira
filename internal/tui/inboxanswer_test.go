package tui

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/ticket"
)

// askInChat files question n for this board's project as the cockpit does, and
// reloads.
func askInChat(t *testing.T, m *Model, n string, fields map[string]any) {
	t.Helper()
	fileInChat(t, m, n, fields)
	if err := m.reload(); err != nil {
		t.Fatal(err)
	}
}

func fileInChat(t *testing.T, m *Model, n string, fields map[string]any) {
	t.Helper()
	rec := map[string]any{"asked": "2026-12-26T10:00:00.000Z", "project": m.store.Root, "ticket": nil, "question": "Which way?",
		"options": []string{"Left (Recommended)", "Right"}, "recommended": "Left (Recommended)", "answered": nil, "settled": nil}
	for k, v := range fields {
		rec[k] = v
	}
	b, err := json.Marshal(rec)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(os.Getenv("JAIRA_HOME"), "questions", "2026-12", "20261226T100000000Z-"+filepath.Base(m.store.Root)+"-"+n+".json")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
}

// given are the answers kept for the cockpit.
func given(t *testing.T) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(os.Getenv("JAIRA_HOME"), "questions", "answers.json"))
	if os.IsNotExist(err) {
		return nil
	}
	var all []struct{ Answer string }
	if err != nil || json.Unmarshal(b, &all) != nil {
		t.Fatalf("answers: %s, %v", b, err)
	}
	var out []string
	for _, a := range all {
		out = append(out, a.Answer)
	}
	return out
}

func chatQuestions(m *Model) int {
	n := 0
	for _, e := range m.inboxEntries {
		if e.Kind == inbox.ChatQuestion {
			n++
		}
	}
	return n
}

func TestAChatsQuestionIsShownWholeAndAnsweredInComms(t *testing.T) {
	for _, c := range []struct {
		name string
		keys []string
		want string
	}{
		{"the arrows", []string{"down", "down"}, "Right"},
		{"a number", []string{"1"}, "Left (Recommended)"},
		{"own words, with a digit and letters that are keys elsewhere", []string{"q", "x", "2"}, "qx2"},
		{"own words after an option was picked", []string{"up", "o", "k"}, "ok"},
		{"own words that begin with an option's number", []string{"2", " ", "d", "a", "y", "s"}, "2 days"},
		{"a number that is no option", []string{"1", "5"}, "15"},
		{"own words that begin with two options' numbers", []string{"1", "2", "h"}, "12h"},
		{"another number after the first", []string{"1", "2"}, "Right"},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := newInboxModel(t, 120, 35)
			tk := focusBacklog(t, m, "Rate limit the login endpoint")
			askInChat(t, m, "1", map[string]any{"ticket": ticket.Handle(tk.ID), "question": "Which way?\nLeft is short."})
			press(m, "i")
			out := stripANSI(m.render())
			for _, w := range []string{"QUESTIONS FROM CHATS  1", "? " + ticket.Handle(tk.ID) + "  Which way?", "Left is short.", "1. Left (Recommended)", "2. Right"} {
				if !strings.Contains(out, w) {
					t.Errorf("no %q in\n%s", w, out)
				}
			}
			// A second enter answers nothing by itself.
			press(m, "enter")
			press(m, "enter")
			if got := given(t); got != nil || !strings.Contains(stripANSI(m.render()), "pick an option first") {
				t.Fatalf("answered %v without a choice:\n%s", got, stripANSI(m.render()))
			}
			for _, k := range c.keys {
				if k == "down" || k == "up" {
					pressKey(m, k)
				} else {
					press(m, k)
				}
			}
			press(m, "enter")
			if got := given(t); len(got) != 1 || got[0] != c.want {
				t.Errorf("answers = %q, want %q", got, c.want)
			}
			if chatQuestions(m) != 0 || m.answering != nil || !strings.Contains(stripANSI(m.render()), "answered; an open cockpit") {
				t.Errorf("after the answer:\n%s", stripANSI(m.render()))
			}
		})
	}
}

// Looked at is not answered: the question is counted here and on the page of
// 'jaira web', which reads the same marks, until it is.
func TestAChatsQuestionStaysUnreadUntilItIsAnswered(t *testing.T) {
	m := newInboxModel(t, 120, 35)
	askInChat(t, m, "1", map[string]any{"question": "Which way?"})
	press(m, "i")
	press(m, "enter")
	pressKey(m, "esc")
	m.loadInbox()
	e, ok := m.selectedEntry()
	if !ok || e.Kind != inbox.ChatQuestion || m.inboxRead[e.Key] {
		t.Errorf("selected %+v, read %v", e, m.inboxRead)
	}
}

func TestAnOptionIsPickedByItsNumberAndTheNumberTakenBack(t *testing.T) {
	const back = "backspace"
	for _, c := range []struct {
		keys []string
		want string
	}{
		{[]string{"1", "0"}, "j"},
		{[]string{"1", back, "2"}, "b"},
		{[]string{"1", "2", back}, "a"},
		{[]string{"1", back, "3", " ", "d"}, "3 d"},
		{[]string{"1", "3", back, back, "7"}, "g"},
		{[]string{"2", "3", "4", back}, "c"},
		{[]string{"2", "3", "4", back, back, back, "5"}, "e"},
		{[]string{"2", "3", "4", back, " ", "d"}, "23 d"},
	} {
		m := newInboxModel(t, 120, 35)
		askInChat(t, m, "1", map[string]any{"options": []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l"}})
		press(m, "i")
		press(m, "enter")
		for _, k := range c.keys {
			if k == back {
				pressKey(m, k)
			} else {
				press(m, k)
			}
		}
		press(m, "enter")
		if got := given(t); len(got) != 1 || got[0] != c.want {
			t.Errorf("%q: answers = %q, want %q", c.keys, got, c.want)
		}
	}
}

func TestEscSendsNoAnswerAndAnEmptyOneIsNotSent(t *testing.T) {
	m := newInboxModel(t, 120, 35)
	askInChat(t, m, "1", map[string]any{"options": []string{}})
	press(m, "i")
	press(m, "enter")
	press(m, "enter")
	if !strings.Contains(stripANSI(m.render()), "type an answer first") {
		t.Errorf("an empty answer:\n%s", stripANSI(m.render()))
	}
	press(m, "y")
	press(m, "esc")
	if given(t) != nil || chatQuestions(m) != 1 || m.mode != modeComms {
		t.Errorf("esc: %v, %d left, mode %v", given(t), chatQuestions(m), m.mode)
	}
}

// Settled in the cockpit, a question leaves the list, and the screen it is being
// answered on. One settled since the last reload is refused by its record.
func TestAQuestionSettledInTheCockpitLeavesComms(t *testing.T) {
	over := map[string]any{"answered": "2026-12-26T12:01:00.000Z", "answer": "Right", "settled": "answered"}
	m := newInboxModel(t, 120, 35)
	askInChat(t, m, "1", nil)
	press(m, "i")
	press(m, "enter")
	askInChat(t, m, "1", over)
	if chatQuestions(m) != 0 || m.answering != nil || !strings.Contains(stripANSI(m.render()), "settled or changed elsewhere") {
		t.Errorf("after the reload:\n%s", stripANSI(m.render()))
	}

	m = newInboxModel(t, 120, 35)
	askInChat(t, m, "1", nil)
	press(m, "i")
	press(m, "enter")
	press(m, "1")
	fileInChat(t, m, "1", over)
	press(m, "enter")
	if given(t) != nil || !strings.Contains(stripANSI(m.render()), "already has an answer: Right") {
		t.Errorf("answered %v:\n%s", given(t), stripANSI(m.render()))
	}
}

// In a small window every option comes into view, and the box keeps its size.
func TestALongQuestionScrollsToTheOptionPicked(t *testing.T) {
	m := newInboxModel(t, 60, 20)
	body := strings.Repeat("A line of what the person has to know.\n", 40)
	askInChat(t, m, "1", map[string]any{"question": "Which way?\n" + body, "options": []string{strings.Repeat("long ", 30) + "one", "two", "three"}})
	press(m, "i")
	press(m, "enter")
	if out := stripANSI(m.render()); !strings.Contains(out, "Which way?") {
		t.Errorf("it does not start at the question:\n%s", out)
	}
	for _, want := range []string{"1. long", "2. two", "3. three", "your own words: _"} {
		pressKey(m, "down")
		out := stripANSI(m.render())
		if !strings.Contains(out, "▌ "+want) {
			t.Errorf("%q is not in view:\n%s", want, out)
		}
		if h := lipgloss.Height(m.render()); h > 20 {
			t.Errorf("%d lines in a window of 20", h)
		}
	}
	typeText(m, strings.Repeat("own words ", 30)+"end")
	if out := stripANSI(m.render()); !strings.Contains(out, "end_") {
		t.Errorf("the end of what is typed is not in view:\n%s", out)
	}
}

func TestWhatIsPastedGoesIntoTheAnswer(t *testing.T) {
	m := newInboxModel(t, 120, 35)
	askInChat(t, m, "1", nil)
	press(m, "i")
	press(m, "enter")
	m.insertText("two\r\nlines")
	press(m, "enter")
	if got := given(t); len(got) != 1 || got[0] != "two lines" {
		t.Errorf("answers = %q", got)
	}
}

// After an answer the cursor is on the row next to the one that left, however many
// headings and messages there are.
func TestTheCursorStaysNextToTheAnsweredQuestion(t *testing.T) {
	m := newInboxModel(t, 120, 35)
	for _, n := range []string{"1", "2", "3", "4"} {
		askInChat(t, m, n, map[string]any{"question": "Question " + n + "?", "asked": "2026-12-26T10:00:0" + n + ".000Z"})
	}
	var waiting []inbox.Entry
	for i := range 5 {
		waiting = append(waiting, inbox.Entry{Key: fmt.Sprint("mail", i), Kind: inbox.Message, Ask: inbox.AskInfo, From: "grace", Text: "hello", At: time.Now()})
	}
	recordInbox(t, m, waiting...)
	press(m, "i")
	m.commsIdx = len(m.noteRows) - 1
	last := m.noteRows[len(m.noteRows)-2].id()
	press(m, "enter")
	press(m, "1")
	press(m, "enter")
	if r, ok := m.selectedNote(); !ok || r.id() != last || chatQuestions(m) != 3 {
		t.Errorf("selected %q (%v), want %q of %d questions", r.id(), ok, last, chatQuestions(m))
	}
}
