package tui

import (
	"strings"

	"github.com/BeMuCa/jaira/core/lane"
)

// boardTabsWidth is the bar of boards down the left edge of the board view:
// a marker column, the letters, and a blank column before the lanes — a rule
// there would double the first lane's own border.
const boardTabsWidth = 3

// boardTabLetterCap caps a name in the bar even on a tall terminal, so the
// height goes to more boards rather than to longer names; the full name is in
// the header.
const boardTabLetterCap = 8

// boardTabNames is what the bar lists: the active boards in the order
// shift+up/down steps through them, plus the board on screen when it is not
// one of them, so the bar always says where you are. Read on reload rather
// than on every frame.
func boardTabNames(root, open string) []string {
	active := map[string]bool{open: true}
	for _, b := range lane.ActiveBoards(root) {
		active[b] = true
	}
	var out []string
	for _, b := range lane.AllBoards(root) {
		if active[b] {
			out = append(out, b)
		}
	}
	return out
}

// boardTabLetters is how many letters a name keeps in a bar height rows
// tall: few enough that three names, the blank row between two of them and
// the two arrow rows fit, and never fewer than one.
func boardTabLetters(height int) int {
	return max(1, min(boardTabLetterCap, (height-4)/3))
}

// renderBoardTabs draws the bar height rows tall, boardTabsWidth cells wide,
// or "" with fewer than two boards to list. Each name runs down one letter
// per row, cut to boardTabLetters with ⋮ standing for the rest; the open
// board is marked with ▌ beside its letters, not by colour alone. When the
// names do not all fit, the window keeps the open board in view and ▲ / ▼
// say more boards lie above / below.
func renderBoardTabs(names []string, open string, height int) string {
	if len(names) < 2 || height < 1 {
		return ""
	}
	letters := boardTabLetters(height)
	size := make([]int, len(names))
	total := len(names) - 1 // the blank row between two names
	at := 0
	for i, n := range names {
		if n == open {
			at = i
		}
		size[i] = min(len(boardTabLabel(n)), letters)
		total += size[i]
	}

	start, end := 0, len(names)
	if total > height {
		// The earliest window that still holds the open board, in the rows
		// the two arrow rows leave.
		for start = 0; ; start++ {
			end = start
			for used := 0; end < len(names) && used+size[end] <= height-2; end++ {
				used += size[end] + 1
			}
			if at < end || start == at {
				end = max(end, start+1)
				break
			}
		}
	}

	type row struct{ mark, letter string }
	var rows []row
	if start > 0 || end < len(names) {
		up := ""
		if start > 0 {
			up = styMeta.Render("▲")
		}
		rows = append(rows, row{letter: up})
	}
	for i := start; i < end; i++ {
		if i > start {
			rows = append(rows, row{})
		}
		label := []rune(boardTabLabel(names[i]))
		sty, mark := styMeta, ""
		if names[i] == open {
			sty, mark = stySelected, stySelected.Render("▌")
		}
		for k := 0; k < size[i]; k++ {
			ch := string(label[k])
			if k == size[i]-1 && len(label) > size[i] {
				ch = "⋮"
			}
			rows = append(rows, row{mark: mark, letter: sty.Render(ch)})
		}
	}
	if end < len(names) {
		rows = rows[:min(len(rows), height-1)]
		for len(rows) < height-1 {
			rows = append(rows, row{})
		}
		rows = append(rows, row{letter: styMeta.Render("▼")})
	}

	lines := make([]string, height)
	for i := range lines {
		r := row{}
		if i < len(rows) {
			r = rows[i]
		}
		if r.mark == "" {
			r.mark = " "
		}
		if r.letter == "" {
			r.letter = " "
		}
		lines[i] = r.mark + r.letter + " "
	}
	return strings.Join(lines, "\n")
}

// boardTabLabel is the name a board goes by in the bar: today's board is
// "default", as everywhere else it is named.
func boardTabLabel(name string) string {
	if name == "" {
		return lane.DefaultBoardName
	}
	return name
}
