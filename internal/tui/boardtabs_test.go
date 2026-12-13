package tui

import (
	"cmp"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/BeMuCa/jaira/core/lane"
)

// barColumn reads the bar back out of a drawn board: the first
// boardTabsWidth cells of each row the first lane spans, borders included.
func barColumn(t *testing.T, out string) []string {
	t.Helper()
	var bar []string
	in := false
	for _, l := range strings.Split(stripANSI(out), "\n") {
		cells := []rune(l)
		if !in && len(cells) > boardTabsWidth && cells[boardTabsWidth] == '┌' {
			in = true
		}
		if in {
			if len(cells) < boardTabsWidth {
				cells = append(cells, []rune(strings.Repeat(" ", boardTabsWidth-len(cells)))...)
			}
			bar = append(bar, string(cells[:boardTabsWidth]))
			if cells[boardTabsWidth] == '└' {
				break
			}
		}
	}
	return bar
}

// One test over the cases the bar has to get right: how many boards there
// are against the height, which one is open, and whether it is active.
func TestBoardTabsBar(t *testing.T) {
	cases := []struct {
		name     string
		boards   []string // besides today's
		inactive []string
		open     string
		w, h     int
		noBar    bool
		want     []string // labels the bar must show, as read top to bottom
		up, down bool
	}{
		{name: "one board: no bar", w: 80, h: 24, noBar: true},
		{name: "one active board of two: no bar", boards: []string{"docs"}, inactive: []string{"docs"}, w: 80, h: 24, noBar: true},
		{name: "two boards fit", boards: []string{"ui"}, w: 80, h: 24, want: []string{"def⋮", "ui"}},
		{name: "long names cut", boards: []string{"documentation", "infrastructure"}, open: "infrastructure", w: 80, h: 24,
			want: []string{"def⋮", "doc⋮", "inf⋮"}},
		{name: "more than fit, open at the top", boards: []string{"backend", "docs", "infra", "release", "research", "security", "ui"}, w: 80, h: 24,
			want: []string{"def⋮", "bac⋮", "docs"}, down: true},
		{name: "more than fit, open further down stays in view", boards: []string{"backend", "docs", "infra", "release", "research", "security", "ui"}, open: "security", w: 80, h: 24,
			want: []string{"rel⋮", "res⋮", "sec⋮"}, up: true, down: true},
		{name: "open board not active is still listed", boards: []string{"docs", "video"}, inactive: []string{"docs"}, open: "docs", w: 80, h: 24,
			want: []string{"def⋮", "docs", "vid⋮"}},
		{name: "short terminal: one letter each, never a bare ⋮", boards: []string{"backend", "docs"}, w: 80, h: 17,
			want: []string{"d", "b", "d"}},
		{name: "tall terminal: names up to the cap", boards: []string{"documentation", "ui"}, w: 150, h: 60,
			want: []string{"default", "documen⋮", "ui"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := newTestModel(t, c.w, c.h)
			for _, b := range c.boards {
				addBoard(t, m, b, "Todo")
			}
			for _, b := range c.inactive {
				if err := lane.SetBoardActive(m.store.Root, b, false); err != nil {
					t.Fatal(err)
				}
			}
			m.boardName = c.open
			if err := m.reload(); err != nil {
				t.Fatal(err)
			}
			out := m.render()
			for i, l := range strings.Split(out, "\n") {
				if w := ansi.StringWidth(l); w > c.w {
					t.Fatalf("row %d is %d wide on a %d-wide terminal", i, w, c.w)
				}
			}
			bar := barColumn(t, out)
			if c.noBar {
				if len(bar) != 0 {
					t.Fatalf("want no bar, the lanes start in column %d:\n%s", boardTabsWidth, stripANSI(out))
				}
				return
			}
			if len(bar) == 0 {
				t.Fatalf("no bar drawn:\n%s", stripANSI(out))
			}

			// Read the names down the letter column; a blank row ends one.
			var labels []string
			var cur strings.Builder
			marked := -1
			for _, row := range bar {
				r := []rune(row)
				if r[1] == ' ' || r[1] == '▲' || r[1] == '▼' {
					if cur.Len() > 0 {
						labels = append(labels, cur.String())
						cur.Reset()
					}
					continue
				}
				cur.WriteRune(r[1])
				if r[0] == '▌' {
					marked = len(labels)
				}
			}
			if cur.Len() > 0 {
				labels = append(labels, cur.String())
			}
			if strings.Join(labels, ",") != strings.Join(c.want, ",") {
				t.Errorf("bar reads %q, want %q", labels, c.want)
			}
			if marked < 0 || marked >= len(labels) ||
				!strings.HasPrefix(cmp.Or(c.open, lane.DefaultBoardName), strings.TrimSuffix(labels[marked], "⋮")) {
				t.Errorf("▌ does not mark the open board %q: bar %q, marked %d", cmp.Or(c.open, lane.DefaultBoardName), labels, marked)
			}
			if got := strings.ContainsRune(bar[0], '▲'); got != c.up {
				t.Errorf("▲ at the top: %v, want %v", got, c.up)
			}
			if got := strings.ContainsRune(strings.Join(bar, ""), '▼'); got != c.down {
				t.Errorf("▼ at the bottom: %v, want %v", got, c.down)
			}
		})
	}
}

// At least three names fit at every height the board draws, the arrows
// included, and a name never takes more than boardTabLetterCap rows.
func TestBoardTabLettersLeaveRoomForThree(t *testing.T) {
	for h := 3; h <= 80; h++ {
		l := boardTabLetters(h)
		if l < 1 || l > boardTabLetterCap {
			t.Fatalf("height %d: %d letters", h, l)
		}
		if h >= 7 && 3*l+2+2 > h {
			t.Errorf("height %d: %d letters leave no room for three names", h, l)
		}
	}
}

// The bar is exactly boardTabsWidth wide and height tall whatever it lists,
// so the lanes beside it never shift.
func TestBoardTabsBlockSize(t *testing.T) {
	names := []string{"", "a", "backend", "documentation", "infrastructure", "x", "zz"}
	for h := 1; h <= 30; h++ {
		for _, open := range names {
			bar := renderBoardTabs(names, open, h)
			rows := strings.Split(bar, "\n")
			if len(rows) != h {
				t.Fatalf("height %d, open %q: %d rows", h, open, len(rows))
			}
			for _, r := range rows {
				if w := ansi.StringWidth(r); w != boardTabsWidth {
					t.Fatalf("height %d, open %q: row %q is %d wide", h, open, r, w)
				}
			}
			if h >= 7 && !strings.Contains(stripANSI(bar), "▌") {
				t.Errorf("height %d: open board %q not in view:\n%s", h, open, stripANSI(bar))
			}
		}
	}
}
