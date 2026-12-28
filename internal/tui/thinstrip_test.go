package tui

import (
	"strings"
	"testing"
)

// In the ten-lane fixture review (6) and signoff (7) are the only two empty
// lanes side by side. Thin (the default, z toggles it) each is a strip of its own, as on 2026-08-27
// (QPJNQP): one box per lane, its full name down the strip, and no '─' row
// parting two lane names inside one strip.
func TestZDrawsEveryEmptyLaneAsItsOwnStrip(t *testing.T) {
	m := newTestModel(t, 240, 40) // empty lanes start thin (NDE933), no z press needed
	out := stripANSI(m.render())
	for _, l := range strings.Split(out, "\n") {
		if strings.Contains(l, "┌") {
			if got, want := strings.Count(l, "┌"), len(m.cols); got != want {
				t.Errorf("%d boxes on the board, want %d (one per lane):\n%s", got, want, l)
			}
			break
		}
	}
	for _, idx := range []int{6, 7} {
		strip := stripANSI(m.renderThinColumn(idx, 30))
		if w := len([]rune(strings.Split(strip, "\n")[0])); w != thinColWidth {
			t.Errorf("strip of lane %d is %d cells wide, want %d", idx, w, thinColWidth)
		}
		var letters strings.Builder
		for _, l := range strings.Split(strip, "\n")[1:] {
			l = strings.Trim(l, "│ ")
			if strings.Contains(l, "─") && !strings.ContainsAny(l, "└┘") {
				t.Errorf("strip of lane %d has a '─' row:\n%s", idx, strip)
			}
			if !strings.ContainsAny(l, "└┘") {
				letters.WriteString(l)
			}
		}
		if want := strings.ReplaceAll(m.cols[idx].lane.Name, " ", ""); letters.String() != want {
			t.Errorf("strip of lane %d reads %q, want %q", idx, letters.String(), want)
		}
	}
}

// A filter nothing matches leaves every lane empty; the thin board then keeps the cursor
// lane full rather than leaving only strips with the cursor in one of them.
func TestZKeepsTheCursorLaneFullWhenEveryLaneIsEmpty(t *testing.T) {
	m := newTestModel(t, 240, 40)
	m.filter = "nothing-matches-this"
	m.rebuild() // empty lanes start thin (NDE933), no z press needed
	win := m.boardFit(240)
	if win.thin[m.laneIdx] {
		t.Fatalf("cursor lane %d is thin with every lane empty", m.laneIdx)
	}
	for i := range m.cols {
		if i != m.laneIdx && !win.thin[i] {
			t.Errorf("lane %d is full, want only the cursor lane full", i)
		}
	}
	if !strings.Contains(stripANSI(m.render()), m.cols[m.laneIdx].lane.Name+" 0") {
		t.Errorf("cursor lane %q is not drawn with its header", m.cols[m.laneIdx].lane.Name)
	}
}
