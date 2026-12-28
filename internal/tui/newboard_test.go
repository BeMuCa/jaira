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
	press(m, "tab")
	press(m, "enter")
	if ls.form == nil || !strings.Contains(ls.form.err, "description") {
		t.Fatalf("a board without a description was not refused: form %v", ls.form)
	}
	press(m, "tab") // round to the name, then on to the description
	press(m, "tab")
	pasteInto(m, "Quick fixes\n")
	press(m, "tab")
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

// Switched to "my catalogue only", the form writes the board there and no file
// in the repository, and a name the catalogue has is refused in the open form.
func TestBoardFormCreatesInTheCatalogueOnly(t *testing.T) {
	t.Setenv("JAIRA_HOME", t.TempDir())
	m := newTestModel(t, 150, 40)
	m.mode, m.laneScreen = modeLanes, newLaneScreen(m.store, m.lanes)
	ls := m.laneScreen
	fill := func() {
		press(m, "B")
		pasteInto(m, "quick")
		press(m, "enter")
		pasteInto(m, "Quick fixes")
		press(m, "enter")
		press(m, "a") // no text field: typing and pasting change nothing
		pasteInto(m, "b")
		press(m, "backspace")
		press(m, " ")
		press(m, "enter")
		press(m, "enter")
	}
	fill()
	if ls.form != nil {
		t.Fatalf("the form stayed open: %s", ls.form.err)
	}
	if !strings.Contains(ls.msg, "in your catalogue only") || ls.isErr {
		t.Errorf("message = %q (err %v)", ls.msg, ls.isErr)
	}
	if b, err := os.ReadFile(filepath.Join(lane.UserBoardsDir(), "quick", "description")); err != nil || string(b) != "Quick fixes\n" {
		t.Errorf("description in the catalogue = %q, %v", b, err)
	}
	if _, err := os.Stat(filepath.Join(m.store.Root, ".jaira", "boards")); !os.IsNotExist(err) {
		t.Errorf("the repository got a boards directory: %v", err)
	}
	fill()
	if ls.form == nil || !strings.Contains(ls.form.err, "already exists") {
		t.Errorf("a second board quick was not refused: %q", ls.msg)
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
		for _, where := range []string{"this repository", "my catalogue only"} {
			if out := screen(); !strings.Contains(out, "save in: "+where) || !strings.Contains(out, "space switch") || strings.Count(out, "\n")+1 > size[1] {
				t.Errorf("%v: where the board goes is off screen:\n%s", size, out)
			}
			press(m, " ")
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

// A refused lane file repaired while the form stands open is the lane the
// board gets, not the built-in one the screen had loaded in its place.
func TestBoardFormTakesARepairedLane(t *testing.T) {
	t.Setenv("JAIRA_HOME", t.TempDir())
	m := newTestModel(t, 120, 40)
	file := filepath.Join(lane.ProjectLanesDir(m.store.Root), "review.md")
	write := func(text string) {
		t.Helper()
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("---\nid: review\nname: Mine\nmax-rounds: zero\n---\n")
	set, err := lane.Load(m.store.Root)
	if err != nil {
		t.Fatal(err)
	}
	m.mode, m.laneScreen = modeLanes, newLaneScreen(m.store, set)
	press(m, "B")
	f := m.laneScreen.form
	f.name, f.desc, f.field = "x", "d", formLanes
	f.picked = map[string]bool{"backlog": true, "review": true, "done": true}
	press(m, "enter")
	if m.laneScreen.form == nil || !strings.Contains(f.err, "review.md") {
		t.Fatalf("the broken lane was not refused: %q", f.err)
	}
	write("---\nid: review\nname: Mine\n---\n")
	press(m, "enter")
	b, err := os.ReadFile(filepath.Join(m.store.Root, ".jaira", "boards", "x", "lanes", "review.md"))
	if err != nil || !strings.Contains(string(b), "name: Mine") {
		t.Errorf("review.md of the new board = %q, %v (form: %q)", b, err, f.err)
	}
}

// A lane of the board's own that is gone when enter is pressed is refused:
// the built-in lane of its id is not what the form showed.
func TestBoardFormRefusesALaneThatIsGone(t *testing.T) {
	t.Setenv("JAIRA_HOME", t.TempDir())
	m := newTestModel(t, 120, 40)
	m.mode, m.laneScreen = modeLanes, newLaneScreen(m.store, m.lanes)
	press(m, "B")
	f := m.laneScreen.form
	f.name, f.desc, f.field = "x", "d", formLanes
	if err := os.Remove(filepath.Join(lane.ProjectLanesDir(m.store.Root), "review.md")); err != nil {
		t.Fatal(err)
	}
	press(m, "enter")
	if m.laneScreen.form == nil || !strings.Contains(f.err, `"review" is no longer on today's board`) {
		t.Errorf("form says %q, want a refusal naming review", f.err)
	}
	// Opened again, the form shows the board as it is now.
	press(m, "esc")
	press(m, "B")
	if slices.Contains(m.laneScreen.form.pickedIDs(), "review") {
		t.Error("the form opened again still ticks the lane that is gone")
	}
	if _, err := os.Stat(filepath.Join(m.store.Root, ".jaira", "boards", "x")); err == nil {
		t.Error("the refused board was written")
	}
}

// The form is about today's board, whichever board is on screen: it offers
// and writes today's lanes, and a lane only the other board has is not in it.
func TestBoardFormIsBuiltFromTodaysBoard(t *testing.T) {
	t.Setenv("JAIRA_HOME", t.TempDir())
	m := newTestModel(t, 120, 40)
	if _, err := lane.CreateBoardWithLanes(m.store.Root, "docs", m.lanes, []string{"backlog", "review", "done"}, "d"); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(m.store.Root, ".jaira", "boards", "docs", "lanes")
	for name, text := range map[string]string{
		"review.md": "---\nid: review\nname: DocsReview\n---\n",
		"script.md": "---\nid: script\nname: Script\n---\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	docs, err := lane.LoadBoard(m.store.Root, "docs")
	if err != nil {
		t.Fatal(err)
	}
	m.mode, m.laneScreen = modeLanes, newLaneScreen(m.store, docs)
	press(m, "B")
	f := m.laneScreen.form
	if got := f.pickedIDs(); !slices.Equal(got, m.lanes.IDs()) {
		t.Errorf("ticked %v, want today's board %v", got, m.lanes.IDs())
	}
	for _, l := range f.lanes {
		if l.ID == "script" || l.Name == "DocsReview" {
			t.Errorf("the form offers %s (%s) of the board on screen", l.ID, l.Name)
		}
	}
	f.name, f.desc, f.field = "x", "d", formLanes
	press(m, "enter")
	if m.laneScreen.form != nil {
		t.Errorf("the board was not created: %s", f.err)
	}
}
