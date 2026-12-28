package tui

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/lane"
)

// B on the lane settings screen opens the new-board form; a name, a
// description and the ticked lanes create the board and save it into the
// catalogue. Keys go through the real dispatch, so q typed into the name is
// text, not a way out.
func TestLaneScreenCreatesABoardFromTheForm(t *testing.T) {
	t.Setenv("JAIRA_HOME", t.TempDir())
	m := newTestModel(t, 150, 40)
	m.mode, m.laneScreen = modeLanes, newLaneScreen(m.store, m.lanes)

	press(m, "B")
	ls := m.laneScreen
	if ls == nil || ls.form == nil {
		t.Fatal("B did not open the new-board form")
	}
	for _, r := range "quick" {
		press(m, string(r))
	}
	press(m, "enter")

	// Without a description the board is refused and the form stays open.
	press(m, "tab")
	press(m, "enter")
	if ls.form == nil || !strings.Contains(ls.form.err, "description") {
		t.Fatalf("a board without a description was not refused: form %v", ls.form)
	}
	press(m, "tab") // round to the name, then on to the description
	press(m, "tab")
	pasteInto(m, "Quick fixes\n")
	press(m, "tab")
	if out := stripANSI(m.render()); !strings.Contains(out, "New board") || !strings.Contains(out, "Quick fixes") {
		t.Errorf("the form is not on screen:\n%s", out)
	}

	// Today's lanes start ticked; untick the first.
	want := m.lanes.IDs()[1:]
	press(m, " ")
	press(m, "enter")
	if ls.form != nil {
		t.Fatalf("the form stayed open: %s", ls.form.err)
	}
	set, err := lane.LoadBoard(m.store.Root, "quick")
	if err != nil {
		t.Fatal(err)
	}
	if got := set.IDs(); !slices.Equal(got, want) {
		t.Errorf("board lanes = %v, want %v", got, want)
	}
	if d := lane.Description(m.store.Root, "quick"); d != "Quick fixes" {
		t.Errorf("description = %q", d)
	}
	if _, err := os.Stat(filepath.Join(lane.UserBoardsDir(), "quick", "order")); err != nil {
		t.Errorf("the board was not saved to the catalogue: %v", err)
	}
	if !strings.Contains(ls.msg, "catalogue") || ls.isErr {
		t.Errorf("message = %q (err %v)", ls.msg, ls.isErr)
	}
}

// On a window of any size the form shows the lane under the cursor, what
// stopped the board and the key hints, and never more lines than there are.
func TestBoardFormFitsItsWindow(t *testing.T) {
	t.Setenv("JAIRA_HOME", t.TempDir())
	for _, size := range [][2]int{{150, 40}, {80, 24}, {60, 14}, {40, 10}, {30, 8}} {
		m := newTestModel(t, size[0], size[1])
		m.mode, m.laneScreen = modeLanes, newLaneScreen(m.store, m.lanes)
		press(m, "B")
		f := m.laneScreen.form
		screen := func() string { return stripANSI(m.laneScreen.render(size[0], size[1])) }
		stopped := func(says string) {
			t.Helper()
			out := screen()
			if !strings.Contains(strings.Join(strings.Fields(out), " "), says) || !strings.Contains(out, "esc cancel") {
				t.Errorf("%v: refusal or hints are off screen:\n%s", size, out)
			}
			if n := strings.Count(out, "\n") + 1; n > size[1] {
				t.Errorf("%v: %d lines:\n%s", size, n, out)
			}
		}
		press(m, "tab")
		pasteInto(m, strings.Repeat("long words ", 30)+"THE END")
		if out := screen(); !strings.Contains(out, "THE END") {
			t.Errorf("%v: the end of a long description is off screen:\n%s", size, out)
		}
		for _, tail := range []string{"漢", "字x"} {
			pasteInto(m, strings.Repeat("漢字", 40)+tail)
			if out := screen(); !strings.Contains(out, tail+"▏") {
				t.Errorf("%v: the cursor behind %q is off screen:\n%s", size, tail, out)
			}
		}
		press(m, "tab")
		for i := range f.lanes {
			if out := screen(); !strings.Contains(out, f.lanes[i].Name+" (") {
				t.Errorf("%v: lane %d under the cursor is off screen:\n%s", size, i, out)
			}
			press(m, "j")
		}
		press(m, "enter") // no name yet
		stopped("today's board")
		press(m, "tab")
		pasteInto(m, "Bad Name!")
		press(m, "tab")
		press(m, "tab")
		press(m, "enter")
		stopped("dashes")
		press(m, "tab")
		if !strings.Contains(screen(), "Bad Name!") {
			t.Errorf("%v: the name being typed is off screen:\n%s", size, screen())
		}
		f.err = "this board " + strings.Repeat("has lanes already ", 30)
		stopped("this board has lanes")
	}
}
