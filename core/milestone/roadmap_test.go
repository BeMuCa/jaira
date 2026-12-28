package milestone

import (
	"errors"
	"io/fs"
	"slices"
	"strings"
	"testing"
)

// put creates a placed milestone the way the roadmap's [+] does.
func put(t *testing.T, root, name string, after ...string) *Milestone {
	t.Helper()
	m, err := CreatePlaced(root, &fakeLock{}, &fakeRec{}, name, "", after)
	if err != nil {
		t.Fatalf("create %s: %v", name, err)
	}
	return m
}

func loadAll(t *testing.T, root string) []*Milestone {
	t.Helper()
	all, err := LoadAll(root)
	if err != nil {
		t.Fatal(err)
	}
	return all
}

func TestPlacementPerSlot(t *testing.T) {
	root := t.TempDir()
	a := put(t, root, "a")
	b := put(t, root, "b", a.ID)
	all := loadAll(t, root)
	for _, c := range []struct {
		slot Slot
		id   string
		want []string
	}{
		{SlotFar, "", []string{}},
		{SlotBelow, b.ID, []string{b.ID}},
		{SlotRight, b.ID, []string{a.ID}}, // a sibling shares the first predecessor
		{SlotRight, a.ID, []string{}},     // a top has none: a sibling is a lane
		{"", a.ID, []string{}},            // a bubble itself places nothing
	} {
		if got := Placement(all, c.slot, c.id); !slices.Equal(got, c.want) {
			t.Errorf("%q on %s: got %v want %v", c.slot, c.id, got, c.want)
		}
	}
}

func TestCreatePlacedRefusesATakenNameAndALoop(t *testing.T) {
	root := t.TempDir()
	a := put(t, root, "a")
	_, err := CreatePlaced(root, &fakeLock{}, &fakeRec{}, "a", "", nil)
	var ee *ExistsError
	if !errors.As(err, &ee) {
		t.Fatalf("taken name: %v", err)
	}
	_, err = CreatePlaced(root, &fakeLock{}, &fakeRec{}, "c", "", []string{"nope"})
	var pe *PredecessorError
	if !errors.As(err, &pe) {
		t.Errorf("unknown predecessor: %v", err)
	}
	if n := len(loadAll(t, root)); n != 1 {
		t.Errorf("a refused create wrote: %d milestones", n)
	}
	if a.Goal != "" {
		t.Error("goal")
	}
}

func TestCreatePlacedFlattensAGoalToOneLine(t *testing.T) {
	root := t.TempDir()
	for _, g := range []string{"one\ntwo", "one\r\ntwo", "  one \r\n\r\n two "} {
		m, err := CreatePlaced(root, &fakeLock{}, &fakeRec{}, "g"+string(rune('a'+len(g))), g, nil)
		if err != nil {
			t.Fatal(err)
		}
		got, _ := Load(root, m.ID)
		if got.Goal != "one two" {
			t.Errorf("%q written as %q", g, got.Goal)
		}
	}
}

func TestEditFieldsRenamesAndWritesTheRest(t *testing.T) {
	root := t.TempDir()
	a := put(t, root, "a")
	b := put(t, root, "b")
	ms, renamed, err := EditFields(root, &fakeLock{}, &fakeRec{}, b.ID, "bee", "the goal", []string{"a"})
	if err != nil || !renamed || ms.Name != "bee" {
		t.Fatalf("edit: %v renamed=%v", err, renamed)
	}
	got, _ := Load(root, b.ID)
	if got.Name != "bee" || got.Goal != "the goal" || !slices.Equal(got.After, []string{a.ID}) {
		t.Errorf("written: %+v", got)
	}
}

func TestEditFieldsKeepsAHandWrittenName(t *testing.T) {
	root := t.TempDir()
	write(t, root, "Q4", "---\ncolor: 45\n---\n")
	_, renamed, err := EditFields(root, &fakeLock{}, &fakeRec{}, "Q4", "Q4", "goal", nil)
	if err != nil || renamed {
		t.Fatalf("err=%v renamed=%v", err, renamed)
	}
	if got, err := Load(root, "Q4"); err != nil || got.Name != "Q4" || got.Goal != "goal" {
		t.Errorf("%v %+v", err, got)
	}
}

func TestEditFieldsRefusals(t *testing.T) {
	root := t.TempDir()
	a := put(t, root, "a")
	b := put(t, root, "b", a.ID)
	for _, c := range []struct {
		name  string
		id    string
		to    string
		preds []string
		want  any
	}{
		{"empty name", b.ID, "  ", nil, new(*InputError)},
		{"invalid name", b.ID, "a/b", nil, new(*InputError)},
		{"invalid predecessor", b.ID, "b", []string{"a/b"}, new(*InputError)},
		{"taken name", b.ID, "a", nil, new(*ExistsError)},
		{"loop", a.ID, "a", []string{"b"}, new(*PredecessorError)},
		{"unknown predecessor", b.ID, "b", []string{"zzz"}, new(*PredecessorError)},
	} {
		before := loadAll(t, root)
		_, _, err := EditFields(root, &fakeLock{}, &fakeRec{}, c.id, c.to, "x", c.preds)
		if err == nil || !errors.As(err, c.want) {
			t.Errorf("%s: %v", c.name, err)
		}
		after := loadAll(t, root)
		if len(before) != len(after) || before[0].Name != after[0].Name || before[1].Goal != after[1].Goal {
			t.Errorf("%s: wrote something", c.name)
		}
	}
	if _, _, err := EditFields(root, &fakeLock{}, &fakeRec{}, "zzz", "b", "", nil); !errors.Is(err, errNotExist) {
		t.Errorf("unknown milestone: %v", err)
	}
}

func TestEditFieldsRenameThatLandsBeforeALaterRefusalStays(t *testing.T) {
	root := t.TempDir()
	a := put(t, root, "a")
	// The rename lands; the predecessors then change under it (a taken id
	// stands in for any refusal of the second write).
	lk := &failSecondLock{}
	_, renamed, err := EditFields(root, lk, &fakeRec{}, a.ID, "bee", "", nil)
	if err == nil || !renamed {
		t.Fatalf("err=%v renamed=%v", err, renamed)
	}
	if got, _ := Load(root, a.ID); got.Name != "bee" {
		t.Errorf("rename lost: %s", got.Name)
	}
}

func TestConnectPlacesAnUnplacedOneAndAddsAnArrowToAPlacedOne(t *testing.T) {
	root := t.TempDir()
	a := put(t, root, "a")
	b := put(t, root, "b")
	write(t, root, "c", "---\ncolor: 45\n---\n") // not on the roadmap
	if _, err := Connect(root, &fakeLock{}, &fakeRec{}, "c", []string{a.ID}); err != nil {
		t.Fatal(err)
	}
	c, _ := Load(root, "c")
	if !c.Placed || !slices.Equal(c.After, []string{a.ID}) {
		t.Errorf("c: %+v", c)
	}
	if _, err := Connect(root, &fakeLock{}, &fakeRec{}, b.ID, []string{a.ID}); err != nil {
		t.Fatal(err)
	}
	b2, _ := Load(root, b.ID)
	if !slices.Equal(b2.After, []string{a.ID}) {
		t.Errorf("b: %v", b2.After)
	}
	if _, err := Connect(root, &fakeLock{}, &fakeRec{}, a.ID, []string{b.ID}); err == nil {
		t.Error("a loop was written")
	}
}

func TestConnectableOffersWhatTheWriteWouldTake(t *testing.T) {
	root := t.TempDir()
	a := put(t, root, "a")
	b := put(t, root, "b", a.ID)
	c := put(t, root, "c", b.ID)
	write(t, root, "free", "---\ncolor: 45\n---\n")
	free, _ := Load(root, "free")
	all := loadAll(t, root)
	// below c: not c, not what would loop (a, b are before c), the unplaced one.
	if got := Connectable(all, SlotBelow, c.ID); !slices.Equal(got, []string{free.ID}) {
		t.Errorf("below c: %v", got)
	}
	// far: only what is not on the roadmap.
	if got := Connectable(all, SlotFar, ""); !slices.Equal(got, []string{free.ID}) {
		t.Errorf("far: %v", got)
	}
	// beside c (after b): c itself excluded, b is a predecessor so a loop, a is not after b.
	for _, id := range Connectable(all, SlotRight, c.ID) {
		if id == c.ID || id == b.ID {
			t.Errorf("right of c offers %s", id)
		}
	}
	// a milestone that already comes after the same predecessor is not offered.
	if got := Connectable(all, SlotBelow, a.ID); slices.Contains(got, b.ID) {
		t.Errorf("below a offers b, which is already after a: %v", got)
	}
}

func TestNextColourSkipsColoursInUse(t *testing.T) {
	root := t.TempDir()
	a := put(t, root, "a")
	b := put(t, root, "b")
	i := slices.Index(Palette, a.Colour)
	want := Palette[(i+1)%len(Palette)]
	if want == b.Colour {
		want = Palette[(i+2)%len(Palette)]
	}
	got, err := NextColour(root, &fakeLock{}, &fakeRec{}, a.ID)
	if err != nil || got.Colour != want {
		t.Errorf("colour %d, want %d (b wears %d): %v", got.Colour, want, b.Colour, err)
	}
	if _, err := NextColour(root, &fakeLock{}, &fakeRec{}, "zzz"); !errors.Is(err, errNotExist) {
		t.Errorf("unknown: %v", err)
	}
}

func TestUnplaceReattachesSuccessors(t *testing.T) {
	root := t.TempDir()
	a := put(t, root, "a")
	b := put(t, root, "b", a.ID)
	c := put(t, root, "c", b.ID)
	moved, err := Unplace(root, &fakeLock{}, &fakeRec{}, b.ID)
	if err != nil || !slices.Equal(moved, []string{c.ID}) {
		t.Fatalf("moved=%v err=%v", moved, err)
	}
	got, _ := Load(root, b.ID)
	cc, _ := Load(root, c.ID)
	if got.Placed || !slices.Equal(cc.After, []string{a.ID}) {
		t.Errorf("b placed=%v c after=%v", got.Placed, cc.After)
	}
}

func TestRoadmapWritesRefuseAFiledOneAndATwinName(t *testing.T) {
	root := t.TempDir()
	a := put(t, root, "a")
	write(t, root, "done", "---\nstatus: filed\n---\n")
	var fe *FiledError
	if _, err := NextColour(root, &fakeLock{}, &fakeRec{}, "done"); !errors.As(err, &fe) {
		t.Errorf("filed: %v", err)
	}
	// two milestones named alike: the bare name is ambiguous, the ID is not.
	twin := New("a", 45, a.CreatedAt)
	if err := twin.Save(root); err != nil {
		t.Fatal(err)
	}
	var amb *AmbiguousError
	if _, err := NextColour(root, &fakeLock{}, &fakeRec{}, "a"); !errors.As(err, &amb) {
		t.Errorf("twin by name: %v", err)
	}
	if _, err := NextColour(root, &fakeLock{}, &fakeRec{}, twin.ID); err != nil {
		t.Errorf("twin by id: %v", err)
	}
}

var errNotExist = fs.ErrNotExist

// failSecondLock lets the first lock through and refuses the second, which is
// how a write that is refused after an earlier one landed is made.
type failSecondLock struct{ n int }

func (l *failSecondLock) Lock(string) (func(), error) {
	l.n++
	if l.n > 1 {
		return nil, errors.New("locked by somebody else")
	}
	return func() {}, nil
}

// The loop and colour checks run on IDs, so a milestone named by its name (what
// the page's URLs and the command line carry) must be refused and coloured just
// as one named by its ID.
func TestRoadmapWritesTakeANameAsWellAsAnID(t *testing.T) {
	root := t.TempDir()
	a := put(t, root, "a")
	b := put(t, root, "b", a.ID)
	var pe *PredecessorError
	if _, err := Connect(root, &fakeLock{}, &fakeRec{}, "a", []string{"b"}); !errors.As(err, &pe) || pe.Cycle == nil {
		t.Errorf("a loop by name: %v", err)
	}
	if _, err := Connect(root, &fakeLock{}, &fakeRec{}, "a", []string{"a"}); !errors.As(err, &pe) {
		t.Errorf("itself by name: %v", err)
	}
	got, err := NextColour(root, &fakeLock{}, &fakeRec{}, "a")
	if err != nil || got.Colour == b.Colour {
		t.Errorf("colour by name wore b's %d: %v", got.Colour, err)
	}
	c := put(t, root, "c", b.ID)
	moved, err := Unplace(root, &fakeLock{}, &fakeRec{}, "b")
	if err != nil || !slices.Equal(moved, []string{c.ID}) {
		t.Errorf("unplace by name: %v %v", moved, err)
	}
}

// Nil predecessors are "not given": the place and the arrows stay as they are.
// An empty, non-nil list is "none": a swimlane top.
func TestEditFieldsPredecessorsNilIsUnchangedEmptyIsATop(t *testing.T) {
	root := t.TempDir()
	a := put(t, root, "a")
	b := put(t, root, "b", a.ID)
	write(t, root, "loose", "---\ncolor: 45\n---\n") // not on the roadmap

	if _, _, err := EditFields(root, &fakeLock{}, &fakeRec{}, "loose", "loose", "only a goal", nil); err != nil {
		t.Fatal(err)
	}
	if l, _ := Load(root, "loose"); l.Placed || l.Goal != "only a goal" {
		t.Errorf("goal-only edit of an unplaced milestone: %+v", l)
	}
	if _, _, err := EditFields(root, &fakeLock{}, &fakeRec{}, b.ID, "b", "g", nil); err != nil {
		t.Fatal(err)
	}
	if got, _ := Load(root, b.ID); !slices.Equal(got.After, []string{a.ID}) || !got.Placed {
		t.Errorf("nil wiped the predecessors: %+v", got)
	}
	if _, _, err := EditFields(root, &fakeLock{}, &fakeRec{}, b.ID, "b", "g", []string{}); err != nil {
		t.Fatal(err)
	}
	if got, _ := Load(root, b.ID); len(got.After) != 0 || !got.Placed {
		t.Errorf("empty list is a swimlane top: %+v", got)
	}
}

func TestConnectWithNoPredecessorsPlacesASwimlaneTop(t *testing.T) {
	root := t.TempDir()
	write(t, root, "loose", "---\ncolor: 45\n---\n")
	if _, err := Connect(root, &fakeLock{}, &fakeRec{}, "loose", []string{}); err != nil {
		t.Fatal(err)
	}
	if l, _ := Load(root, "loose"); !l.Placed || len(l.After) != 0 {
		t.Errorf("%+v", l)
	}
}

func TestTakenNameRefusalCarriesNoKeyHint(t *testing.T) {
	root := t.TempDir()
	put(t, root, "a")
	_, err := CreatePlaced(root, &fakeLock{}, &fakeRec{}, "a", "", nil)
	if err == nil || strings.Contains(err.Error(), "[+]") {
		t.Errorf("%v", err)
	}
}
