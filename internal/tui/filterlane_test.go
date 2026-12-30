package tui

import "testing"

// Setting a filter takes the cursor off a lane it emptied: to the nearest lane
// with a hit, right before left, and nowhere when there is no hit or the lane
// still has one. "session" hits in-progress (4) and done (8), "cookie"
// in-progress and human (5), "Refactor" todo (2) alone.
func TestFilterLeavesAnEmptiedLane(t *testing.T) {
	for _, c := range []struct {
		name, filter, end string
		from, want        int
	}{
		{"nearest to the right", "session", "enter", 2, 4},
		{"nearest to the left", "session", "enter", 5, 4},
		{"equally near goes right", "session", "enter", 6, 8},
		{"lane with a hit stays", "cookie", "enter", 5, 5},
		{"no hit stays", "matches-nothing", "enter", 3, 3},
		{"the only hit", "Refactor", "enter", 9, 2},
		{"esc keeps the typed filter", "Refactor", "esc", 0, 2},
		{"no filter stays on an empty lane", "", "enter", 3, 3},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := newTestModel(t, 240, 40)
			m.laneIdx, m.cardIdx = c.from, 0
			press(m, "/")
			for _, r := range c.filter {
				press(m, string(r))
			}
			press(m, c.end)
			if m.laneIdx != c.want {
				t.Fatalf("cursor on lane %d, want %d", m.laneIdx, c.want)
			}
			if c.name == "the only hit" && (m.selected() == nil || m.selected().Title != "Refactor auth middleware") {
				t.Errorf("the only hit is not selected: %v", m.selected())
			}
		})
	}
}

// A picker sets the same filter, so it leaves the emptied lane as well.
func TestPickedFilterLeavesAnEmptiedLane(t *testing.T) {
	m := newTestModel(t, 240, 40)
	m.laneIdx = 9
	m.setFilterTerm("lane", "todo")
	if m.laneIdx != 2 {
		t.Errorf("cursor on lane %d, want todo (2)", m.laneIdx)
	}
}

// With the empty lanes drawn whole the arrows step onto them, filter or not,
// and a reload leaves the cursor there.
func TestFilterLeavesTheArrowsAlone(t *testing.T) {
	m := newTestModel(t, 240, 40)
	m.thinEmpty = false
	m.setFilterTerm("lane", "todo")
	pressKey(m, "right")
	if m.laneIdx != 3 {
		t.Fatalf("right went to lane %d, want the empty lane 3", m.laneIdx)
	}
	if err := m.reload(); err != nil {
		t.Fatal(err)
	}
	if m.laneIdx != 3 {
		t.Errorf("a reload moved the cursor to lane %d", m.laneIdx)
	}
}
