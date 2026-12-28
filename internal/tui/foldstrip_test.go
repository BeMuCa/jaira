package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/BeMuCa/jaira/core/settings"
)

// In the ten-lane fixture review (6) and signoff (7) are the only two empty
// lanes side by side; brainstorm (1), pre-process (3) and blocked (9) are
// empty on their own.

// foldModel is a board on a machine whose settings.json asks for folding.
func foldModel(t *testing.T, w, h int) *Model {
	t.Helper()
	m := newTestModel(t, w, h)
	if _, err := settings.Update(func(s *settings.Settings) { s.FoldEmptyLanes = true }); err != nil {
		t.Fatal(err)
	}
	if err := m.reload(); err != nil {
		t.Fatal(err)
	}
	return m
}

// boxes is how many lanes and strips the board draws.
func boxes(m *Model) int {
	for _, l := range strings.Split(stripANSI(m.render()), "\n") {
		if strings.Contains(l, "┌") {
			return strings.Count(l, "┌")
		}
	}
	return 0
}

// stripRows is a strip's text, one entry per row, borders and padding gone.
func stripRows(s string) []string {
	var rows []string
	for _, l := range strings.Split(stripANSI(s), "\n") {
		if !strings.ContainsAny(l, "┌└") {
			rows = append(rows, strings.Trim(l, "│ "))
		}
	}
	return rows
}

// Without the setting nothing folds; with it, set by hand in settings.json,
// the next reload folds the neighbouring empty lanes and leaves single ones
// alone.
func TestEmptyLanesFoldOnlyWhenSettingsSaySo(t *testing.T) {
	m := newTestModel(t, 240, 40)
	m.anim = false // a band of light moves round the cards between two renders
	// A warning from start-up leaves the status bar with the first reload.
	if err := m.reload(); err != nil {
		t.Fatal(err)
	}
	before := m.render()
	if got := boxes(m); got != len(m.cols) || len(m.boardFit(240).fold) != 0 {
		t.Fatalf("without the setting: %d boxes for %d lanes, fold = %v", got, len(m.cols), m.boardFit(240).fold)
	}

	path := settings.Path()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		file string
		fold bool
	}{
		{`{"fold-empty-lanes": true}`, true},
		{`{"fold-empty-lanes": false}`, false},
		{`{}`, false},
	} {
		if err := os.WriteFile(path, []byte(c.file), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := m.reload(); err != nil {
			t.Fatal(err)
		}
		win := m.boardFit(240)
		if !c.fold {
			if len(win.fold) != 0 || m.render() != before {
				t.Errorf("%s: the board differs from one without the setting", c.file)
			}
			continue
		}
		if len(win.fold) != 1 || win.fold[6] != 8 {
			t.Errorf("%s: fold = %v, want review and signoff only", c.file, win.fold)
		}
		if got := boxes(m); got != len(m.cols)-1 {
			t.Errorf("%s: %d boxes, want %d", c.file, got, len(m.cols)-1)
		}
	}
}

// S has a row for it: enter switches it, writes settings.json and the board
// follows at once.
func TestSettingsEnterSwitchesFolding(t *testing.T) {
	m := newTestModel(t, 240, 40)
	m.key(key("S"))
	for settingsEntries[m.settingsScreen.idx].action != settingsActionFold {
		at := m.settingsScreen.idx
		m.key(key("j"))
		if m.settingsScreen.idx == at {
			t.Fatal("no row for folding under S")
		}
	}
	for _, want := range []bool{true, false} {
		m.key(key("enter"))
		if got := settings.Load().FoldEmptyLanes; got != want {
			t.Fatalf("settings.json says %v, want %v", got, want)
		}
		word := map[bool]string{true: "Fold empty lanes  on", false: "Fold empty lanes  off"}[want]
		if out := stripANSI(m.settingsScreen.render(150, 40)); !strings.Contains(out, word) {
			t.Errorf("the row does not say %q:\n%s", word, out)
		}
		if got := len(m.boardFit(240).fold) > 0; got != want {
			t.Errorf("board folds = %v, want %v", got, want)
		}
	}
}

// The strip says how many lanes it holds and which: names where the height
// allows, initials where not, never a '─' between them, and never taller or
// wider than it was budgeted.
func TestFoldedStripSaysHowManyAndWhich(t *testing.T) {
	for _, c := range []struct {
		name    string
		lanes   int
		h       int
		rename  string
		unknown bool
		want    string
	}{
		{"names", 2, 30, "", false, "x2 R e v i e w _ H u m a n R e v i e w"},
		{"names just fit", 2, 21, "", false, "x2 R e v i e w _ H u m a n R e v i e w"},
		{"initials", 2, 20, "", false, "x2 R H"},
		{"unknown lanes", 2, 10, "", true, "x2 R H"},
		{"unknown lanes, names", 2, 30, "", true, "x2 ? R e v i e w _ ? H u m a n R e v i e w"},
		{"double-width name", 2, 5, "審査", false, "x2 審 H"},
		{"emoji with variation selector", 2, 30, "⚙️ Go", false, "x2 ⚙️ G o _ H u m a n R e v i e w"},
		{"joined emoji", 2, 5, "👩‍💻 Dev", false, "x2 👩‍💻 H"},
		{"flag", 2, 5, "🇩🇪 Team", false, "x2 🇩🇪 H"},
		{"combining accent", 2, 5, "U\u0308bung", false, "x2 U\u0308 H"},
		{"lone variation selector", 2, 5, "\uFE0F Setup", false, "x2 \uFE0F H"},
		{"ten lanes", 10, 20, "", false, "x10 B B T P I H R H D B"},
		{"no room for all", 10, 6, "", false, "x10 B B T"},
		{"lowest board", 2, 3, "", false, "x2"},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := newTestModel(t, 240, 40)
			from := 6
			if c.lanes == len(m.cols) {
				from = 0
			}
			if c.rename != "" {
				m.cols[from].lane.Name = c.rename
			}
			for i := from; i < from+c.lanes; i++ {
				m.cols[i].lane.Unknown = c.unknown
			}
			s := m.renderFoldedStrip(from, from+c.lanes, c.h)
			rows := stripRows(s)
			for i, r := range rows {
				if r == "" {
					rows[i] = "_"
				}
			}
			if got := strings.TrimRight(strings.Join(rows, " "), " _"); got != c.want {
				t.Errorf("strip reads %q, want %q", got, c.want)
			}
			if w := lipgloss.Width(s); w != stripWidth(c.lanes) {
				t.Errorf("strip is %d cells wide, budgeted %d", w, stripWidth(c.lanes))
			}
			if h := lipgloss.Height(s); h != c.h {
				t.Errorf("strip is %d rows high, want %d", h, c.h)
			}
		})
	}
	if stripWidth(1) != thinColWidth || stripWidth(9) != thinColWidth || stripWidth(10) != thinColWidth+1 {
		t.Errorf("strip widths %d %d %d", stripWidth(1), stripWidth(9), stripWidth(10))
	}
}

// An empty lane alone between full ones looks the same with and without the
// setting.
func TestSingleEmptyLaneLooksAsWithoutFolding(t *testing.T) {
	plain := newTestModel(t, 240, 40)
	m := foldModel(t, 240, 40)
	win := m.boardFit(240)
	for _, i := range []int{1, 3, 9} {
		if _, ok := win.fold[i]; ok || !win.thin[i] {
			t.Errorf("lane %d: folded %v, thin %v", i, ok, win.thin[i])
		}
		name := m.cols[i].lane.Name
		if m.renderThinColumn(i, 30) != plain.renderThinColumn(i, 30) || !strings.Contains(stripANSI(m.render()), "│ "+name[:1]+"│") {
			t.Errorf("strip of %q changed", name)
		}
	}
}

// z widens every lane, the folded ones too, and folds them again.
func TestZWidensFoldedLanes(t *testing.T) {
	m := foldModel(t, 240, 40)
	m.key(key("z"))
	if win := m.boardFit(240); len(win.fold) != 0 || len(win.thin) != 0 {
		t.Errorf("after z: fold %v, thin %v", win.fold, win.thin)
	}
	if got := boxes(m); got != len(m.cols) {
		t.Errorf("after z: %d boxes, want %d", got, len(m.cols))
	}
	m.key(key("z"))
	if win := m.boardFit(240); win.fold[6] != 8 {
		t.Errorf("after a second z: fold %v", win.fold)
	}
}

// ←/→ step from the lane before a folded strip to the one behind it and back,
// at any width: the cursor lane is drawn, the row fits the terminal, and a
// click changes nothing.
func TestArrowsAndMouseAcrossAFoldedStrip(t *testing.T) {
	for _, w := range []int{30, 60, 100, 150, 240} {
		m := foldModel(t, w, 40)
		m.anim = false
		human, done := laneIndex(t, m, "human"), laneIndex(t, m, "done")
		m.laneIdx = human
		check := func(step string, want int) {
			t.Helper()
			if m.laneIdx != want {
				t.Fatalf("w=%d %s: cursor on lane %d, want %d", w, step, m.laneIdx, want)
			}
			win := m.boardFit(w)
			if want < win.start || want >= win.end {
				t.Errorf("w=%d %s: cursor lane %d outside the window %d..%d", w, step, want, win.start, win.end)
			}
			for _, l := range strings.Split(m.render(), "\n") {
				if lipgloss.Width(l) > w {
					t.Errorf("w=%d %s: a row is %d cells wide", w, step, lipgloss.Width(l))
				}
			}
		}
		m.key(tea.KeyPressMsg{Code: tea.KeyRight})
		check("right", done)
		m.key(tea.KeyPressMsg{Code: tea.KeyLeft})
		check("left", human)
		before := m.render()
		for x := range w {
			m.Update(tea.MouseClickMsg{X: x, Y: 10, Button: tea.MouseLeft})
			m.Update(tea.MouseReleaseMsg{X: x, Y: 10, Button: tea.MouseLeft})
		}
		check("click", human)
		if m.render() != before {
			t.Errorf("w=%d: a click changed the board", w)
		}
	}
}

// A ticket can be moved into a lane of the strip: the lane is drawn full with
// its card, and the empty one beside it is a strip of its own again.
func TestMovingATicketIntoAFoldedLane(t *testing.T) {
	m := foldModel(t, 240, 40)
	m.laneIdx = laneIndex(t, m, "human")
	id := m.selected().ID
	m.key(key("m"))
	if m.mode != modeMove {
		t.Fatalf("m did not open the move picker, mode %v", m.mode)
	}
	if !strings.Contains(stripANSI(m.render()), "Human Review") {
		t.Error("the picker does not name a folded lane")
	}
	for m.moveTarget < 6 {
		m.key(key("l"))
	}
	m.key(key("enter"))
	if m.mode == modeMessage {
		t.Fatalf("the move was refused: %s", m.message)
	}
	if got := m.selected(); got == nil || got.ID != id || got.Status != "review" {
		t.Fatalf("the cursor did not follow the ticket into review: %v", got)
	}
	win := m.boardFit(240)
	if win.thin[6] || !win.thin[7] {
		t.Errorf("after the move: review thin %v, signoff thin %v", win.thin[6], win.thin[7])
	}
	if !strings.Contains(stripANSI(m.render()), "Review 1") {
		t.Error("the lane that got the ticket is not drawn with its header")
	}
}

// A cursor on an empty lane keeps it apart, so it stays visible; a filter
// nothing matches keeps the cursor lane full and folds what is left and right
// of it, wherever the cursor steps.
func TestCursorLaneNeverFolds(t *testing.T) {
	m := foldModel(t, 240, 40)
	m.laneIdx = 6
	if win := m.boardFit(240); len(win.fold) != 0 || !win.thin[6] {
		t.Errorf("cursor on review: fold %v", win.fold)
	}

	m.filter = "nothing-matches-this"
	m.rebuild()
	for range m.cols {
		m.key(tea.KeyPressMsg{Code: tea.KeyRight})
		i, n := m.laneIdx, len(m.cols)
		win := m.boardFit(240)
		want := map[int]int{}
		if i > 1 {
			want[0] = i
		}
		if n-i > 2 {
			want[i+1] = n
		}
		if win.thin[i] || len(win.fold) != len(want) {
			t.Errorf("cursor on %d: thin %v, fold %v, want %v", i, win.thin[i], win.fold, want)
		}
		for from, to := range want {
			if win.fold[from] != to {
				t.Errorf("cursor on %d: fold %v, want %v", i, win.fold, want)
			}
		}
		if win.start != 0 || win.end != n {
			t.Errorf("cursor on %d: window %d..%d, want all lanes", i, win.start, win.end)
		}
		if !strings.Contains(stripANSI(m.render()), m.cols[i].lane.Name+" 0") {
			t.Errorf("cursor lane %d is not drawn with its header", i)
		}
	}
}

// The width folding saves goes to the lanes with tickets.
func TestFoldingGivesItsWidthToFullLanes(t *testing.T) {
	const w = 204
	m := foldModel(t, w, 40)
	if got, want := m.boardFit(w).colW, (w-4*thinColWidth)/5; got != want {
		t.Errorf("colW = %d, want %d", got, want)
	}
	m.foldEmpty = false
	if got, want := m.boardFit(w).colW, (w-5*thinColWidth)/5; got != want {
		t.Errorf("colW without folding = %d, want %d", got, want)
	}
}
