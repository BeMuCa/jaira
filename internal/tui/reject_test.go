package tui

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/BeMuCa/jaira/core/ticket"
)

func TestRejectOnTheBoardWritesTheReason(t *testing.T) {
	m := newTestModel(t, 150, 32)
	m.laneIdx, m.cardIdx = 0, 0
	sel := m.selected()

	m.Update(tea.KeyPressMsg{Code: 'R', Text: "R"})
	if m.mode != modeReject {
		t.Fatalf("R on the board opened mode %v, want modeReject", m.mode)
	}
	typeInto(m, "nicht mehr nötig")
	press(m, "enter")
	press(m, "enter")
	if _, err := m.store.Load(sel.ID); err != nil || m.mode != modeReject {
		t.Fatalf("enter alone rejected the ticket: mode %v, %v", m.mode, err)
	}
	press(m, "y")

	if _, err := m.store.Load(sel.ID); err == nil {
		t.Fatal("the rejected ticket is still on the board")
	}
	raw, err := os.ReadFile(filepath.Join(m.store.ArchiveDir(), filepath.Base(sel.Path)))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"rejected-kind: wontfix", "rejected-why: nicht mehr nötig", "rejected-at: "} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("archived file lacks %q:\n%s", want, raw)
		}
	}
}

// esc leaves the ticket where it was, open if it was open.
func TestRejectCanBeCancelledFromAnOpenTicket(t *testing.T) {
	m := newTestModel(t, 150, 32)
	tk := openFirstTicket(t, m)

	m.Update(tea.KeyPressMsg{Code: 'R', Text: "R"})
	typeInto(m, "egal")
	m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	if m.mode != modeDetail {
		t.Errorf("esc left mode %v, want the ticket still open", m.mode)
	}
	got, err := m.store.Load(tk.ID)
	if err != nil {
		t.Fatalf("esc took the ticket off the board: %v", err)
	}
	if got.Rejected.Kind != "" {
		t.Errorf("esc left a rejection behind: %+v", got.Rejected)
	}
}

// R stamps the commits git knows for the ticket before it leaves the board,
// as 'jaira reject' does, so a rejected ticket keeps its commit list.
func TestRejectOnTheBoardStampsCommits(t *testing.T) {
	m := newTestModel(t, 150, 32)
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	run := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-C", m.store.Root}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-q")
	run("config", "user.email", "t@example.com")
	run("config", "user.name", "t")
	m.laneIdx, m.cardIdx = 0, 0
	sel := m.selected()
	run("commit", "--allow-empty", "-q", "-m", "fix("+ticket.Handle(sel.ID)+"): tried it")

	m.Update(tea.KeyPressMsg{Code: 'R', Text: "R"})
	typeInto(m, "doch nicht")
	press(m, "enter")
	press(m, "y")

	tk, err := ticket.LoadHeader(filepath.Join(m.store.ArchiveDir(), filepath.Base(sel.Path)))
	if err != nil {
		t.Fatal(err)
	}
	if len(tk.Commits) != 1 {
		t.Errorf("commits = %v, want the one commit naming %s", tk.Commits, ticket.Handle(sel.ID))
	}
}

// The window says which ticket goes where and how it comes back, has the field
// and both buttons, and keeps the buttons in view at 60 columns with a long
// reason and in a low window.
func TestTheRejectWindowSaysWhatHappens(t *testing.T) {
	for _, size := range [][2]int{{150, 32}, {60, 24}, {60, 14}, {40, 12}, {30, 24}} {
		for _, refOnly := range []bool{false, true} {
			m := newTestModel(t, size[0], size[1])
			m.laneIdx, m.cardIdx = 0, 0
			sel := *m.selected()
			sel.RefOnly = refOnly
			m.startReject(&sel)
			typeInto(m, strings.Repeat("a long reason ", 30)+"at its END")
			press(m, "enter")
			screen := stripANSI(m.View().Content)
			// Read off the window, where no card behind it stands between two
			// lines; the buttons off the screen, which could have cut them.
			out := strings.Join(strings.Fields(stripANSI(m.rejectWindow())), " ")
			if !strings.Contains(screen, "[ y reject ]") || !strings.Contains(screen, "[ x cancel ]") {
				t.Errorf("%dx%d: the buttons are cut off:\n%s", size[0], size[1], screen)
			}
			want := []string{"Reject " + ticket.Handle(sel.ID) + "?", "END"}
			if size[1] >= 24 {
				want = append(want, sel.Title[:10], "Nothing is deleted")
			}
			if size[0] > 60 && refOnly {
				want = append(want, "marked as rejected on its ref", "'jaira pull "+ticket.Handle(sel.ID)+"' brings it back")
			} else if size[0] > 60 {
				want = append(want, "moves to .jaira/archive/", "'jaira restore <file>' brings it back")
			}
			for _, s := range want {
				if !strings.Contains(out, s) {
					t.Errorf("%dx%d ref only %v: no %q in\n%s", size[0], size[1], refOnly, s, screen)
				}
			}
		}
	}
}

// y and x are letters while the reason is typed, and buttons after enter; esc
// cancels in both steps, and so does x on the buttons. None of it writes.
func TestRejectKeysBeforeAndOnTheButtons(t *testing.T) {
	for _, c := range []struct {
		name string
		keys []string
		open bool   // the window is still there
		text string // the reason then
	}{
		{"letters", []string{"x", "y", "x"}, true, "xyx"},
		{"esc while typing", []string{"y", "esc"}, false, ""},
		{"esc on the buttons", []string{"y", "enter", "esc"}, false, ""},
		{"x on the buttons", []string{"y", "enter", "x"}, false, ""},
		{"other keys on the buttons", []string{"y", "enter", "q", "enter", "R"}, true, "y"},
		{"back to the reason", []string{"y", "enter", "backspace", "x"}, true, "yx"},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := newTestModel(t, 150, 32)
			m.laneIdx, m.cardIdx = 0, 0
			sel := m.selected()
			before, err := os.ReadFile(sel.Path)
			if err != nil {
				t.Fatal(err)
			}
			press(m, "R")
			for _, k := range c.keys {
				if k == "backspace" {
					pressKey(m, k)
				} else {
					press(m, k)
				}
			}
			if open := m.mode == modeReject; open != c.open || m.input != c.text {
				t.Errorf("window open %v with reason %q, want %v with %q", open, m.input, c.open, c.text)
			}
			if after, err := os.ReadFile(sel.Path); err != nil || string(after) != string(before) {
				t.Errorf("the ticket was written: %v", err)
			}
		})
	}
	m := newTestModel(t, 150, 32)
	press(m, "R")
	press(m, "enter")
	m.Update(tea.PasteMsg{Content: "y"})
	if m.mode != modeReject || m.input != "" {
		t.Errorf("a paste on the buttons did something: mode %v, reason %q", m.mode, m.input)
	}
}

func TestRejectWithoutAReasonSaysSo(t *testing.T) {
	m := newTestModel(t, 150, 32)
	m.laneIdx, m.cardIdx = 0, 0
	sel := m.selected()
	press(m, "R")
	typeInto(m, "  ")
	press(m, "enter")
	press(m, "y")
	raw, err := os.ReadFile(filepath.Join(m.store.ArchiveDir(), filepath.Base(sel.Path)))
	if err != nil || !strings.Contains(string(raw), "rejected-why: "+noRejectReason) {
		t.Errorf("the archive does not say that no reason was given: %v\n%s", err, raw)
	}
}
