package tui

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/ticket"
)

// sharedModel is a board with a remote, a people list of ada (who reads), bob and grace, and
// one ticket held by holder.
func sharedModel(t *testing.T, holder string) (*Model, string) {
	t.Helper()
	root := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(root, "home"))
	t.Setenv("JAIRA_LANES_DIR", filepath.Join(root, "no-lanes"))
	t.Setenv("JAIRA_USER", "ada")
	bare, dir := filepath.Join(root, "board.git"), filepath.Join(root, "ada")
	run(t, root, "git", "init", "--bare", "--quiet", bare)
	run(t, root, "git", "clone", "--quiet", bare, dir)
	run(t, dir, "git", "config", "user.name", "ada")
	run(t, dir, "git", "config", "user.email", "ada@example.test")
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	const id = "01MAWXXZJE43GEMB8F5XBDA5BZ"
	if _, err := s.Create(map[string]string{ticket.FieldID: id, ticket.FieldTitle: "Rate limit", ticket.FieldStatus: "backlog", ticket.FieldAssignee: holder}, nil, "# x\n"); err != nil {
		t.Fatal(err)
	}
	m, err := New(s)
	if err != nil {
		t.Fatal(err)
	}
	was := boardPeople.Load()
	t.Cleanup(func() { boardPeople.Store(was) })
	boardPeople.Store(&people.List{People: []people.Person{{Name: "ada"}, {Name: "grace"}, {Name: "bob"}}})
	m.width, m.height = 120, 34
	m.selectByID(id)
	return m, id
}

func typeKeys(m *Model, text string) {
	for _, r := range text {
		press(m, string(r))
	}
}

func TestHandingATicketOverOnTheBoard(t *testing.T) {
	for _, open := range []bool{false, true} { // on the card, in the ticket
		m, id := sharedModel(t, "ada")
		if open {
			press(m, "enter")
		}
		press(m, "H")
		if out := stripANSI(m.render()); !strings.Contains(out, "bob") || !strings.Contains(out, "grace") || strings.Contains(out, "▌ ada") {
			t.Fatalf("the window does not list the others:\n%s", out)
		}
		press(m, "down")
		press(m, "enter")
		typeKeys(m, "jHT is no key here")
		if got, _ := m.store.Load(id); got.Assignee != "ada" {
			t.Fatal("handed over before the last enter")
		}
		press(m, "enter")
		got, err := m.store.Load(id)
		if err != nil || got.Assignee != "grace" || got.AssignedBy != "ada" || got.HandoverMessage != "jHT is no key here" || got.HandoverBranch != "" {
			t.Fatalf("%+v, %v: %s", got, err, m.message)
		}
		if note := newestNote(t, got); note != "ada handed this ticket to grace: jHT is no key here" {
			t.Errorf("note %q", note)
		}
		if want := map[bool]mode{false: modeBoard, true: modeDetail}[open]; m.mode != want || m.handing != nil {
			t.Errorf("mode %v, want %v", m.mode, want)
		}
		if out := stripANSI(m.detailBody(got, 100)); !strings.Contains(out, "ada: jHT is no key here") {
			t.Errorf("the ticket does not show the message:\n%s", out)
		}
	}
}

func TestTakingATicketOverOnTheBoard(t *testing.T) {
	for holder, want := range map[string]struct{ message, note string }{
		"grace": {"why not", "ada took this ticket over from grace: why not"},
		"":      {"", "ada took this ticket"}, // nobody to tell
	} {
		m, id := sharedModel(t, holder)
		press(m, "T")
		typeKeys(m, "why not")
		press(m, "enter")
		got, err := m.store.Load(id)
		if err != nil || got.Assignee != "ada" || got.HandoverMessage != want.message || newestNote(t, got) != want.note {
			t.Errorf("from %q: %q with %q, note %q, %v", holder, got.Assignee, got.HandoverMessage, newestNote(t, got), err)
		}
	}
	m, _ := sharedModel(t, "ada")
	press(m, "T")
	if m.mode != modeMessage || !strings.Contains(m.message, "yours already") {
		t.Errorf("mode %v: %q", m.mode, m.message)
	}
}

// esc writes nothing at either step, and backspace on an empty message goes back to the people.
func TestHandingOverCanBeCancelled(t *testing.T) {
	m, id := sharedModel(t, "ada")
	press(m, "H")
	press(m, "enter")
	press(m, "backspace")
	if m.handing == nil || m.handing.writing {
		t.Fatal("backspace did not go back to the people")
	}
	press(m, "enter")
	typeKeys(m, "x")
	press(m, "esc")
	if got, _ := m.store.Load(id); got.Assignee != "ada" || m.mode != modeBoard || m.input != "" {
		t.Errorf("held by %q in mode %v with %q", got.Assignee, m.mode, m.input)
	}
}

// A ticket somebody else got meanwhile is not taken off them unseen; what was typed stays.
func TestATicketThatChangedHandsIsLeftAlone(t *testing.T) {
	m, id := sharedModel(t, "grace")
	press(m, "T")
	typeKeys(m, "mine")
	if _, err := m.store.Mutate(id, func(x *ticket.Ticket) error { return x.Doc().SetScalar(ticket.FieldAssignee, "bob") }); err != nil {
		t.Fatal(err)
	}
	press(m, "enter")
	if got, _ := m.store.Load(id); got.Assignee != "bob" || m.mode != modeMessage || !strings.Contains(m.message, "bob") {
		t.Fatalf("held by %q: %q", got.Assignee, m.message)
	}
	press(m, "esc")
	if m.mode != modeHand || m.input != "mine" {
		t.Fatalf("mode %v with %q", m.mode, m.input)
	}
	press(m, "enter")
	if got, _ := m.store.Load(id); got.Assignee != "ada" || newestNote(t, got) != "ada took this ticket over from bob: mine" {
		t.Errorf("held by %q: %q", got.Assignee, newestNote(t, got))
	}
}

// Without a remote the other person would never hear of it, so nothing is opened.
func TestHandingOverNeedsARemote(t *testing.T) {
	m := newTestModel(t, 120, 34)
	for _, k := range []string{"H", "T"} {
		press(m, k)
		if m.mode != modeMessage || m.handing != nil {
			t.Errorf("%s: mode %v", k, m.mode)
		}
		press(m, "esc")
	}
}

func TestTheHandWindowFits(t *testing.T) {
	m, _ := sharedModel(t, "ada")
	list := &people.List{}
	for _, n := range "abcdefghijklmnopqrstuvwxyz" {
		list.People = append(list.People, people.Person{Name: "person-" + string(n)})
	}
	boardPeople.Store(list)
	press(m, "H")
	for range 20 {
		press(m, "down")
	}
	for _, size := range [][2]int{{120, 34}, {40, 16}, {80, 12}} {
		m.width, m.height = size[0], size[1]
		if out := stripANSI(m.render()); !strings.Contains(out, "▌ "+m.handing.people[20]) || !strings.Contains(out, "esc cancel") {
			t.Errorf("%v: the chosen person or the keys are out of view:\n%s", size, out)
		}
	}
}
