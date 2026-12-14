package tui

import (
	"fmt"
	"image"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
)

// The graph view draws the lanes as one row of boxes on a canvas, in board
// order, with an arrow between neighbours. A board is a chain with loops
// back, so board order is the layout: no general graph layouter. Drawing cell
// by cell rather than joining lipgloss blocks is what lets the loop rails run
// under the row and an agent fan-out branch off it.

// A lane's box is as wide as its full name, never narrower than boxInner
// cells inside: room for one "◆ HANDLE" line with a space either side. Where the row is wider than the
// terminal the graph scrolls around the focused lane; it never cuts a name.
const (
	boxInner = 10
	graphGap = 3 // the arrow between two lanes
)

// graphRows is the most content lines a plain box gets: its count, then the
// tickets in it by handle. A short terminal gets fewer, down to the count.
const graphRows = 5

// rowsFrom is the agent count from which a fan-out is drawn as rows in one
// box: three blocks of three lines each are the most a 24-line terminal has
// room for beside the rail.
const rowsFrom = 4

type boxGlyphs struct{ tl, tr, bl, br, h, v rune }

// A lane someone works is rounded, a lane with no step dashed, the focused
// lane heavy and the target of its loop double: each readable without colour.
var (
	glyphRound  = boxGlyphs{'╭', '╮', '╰', '╯', '─', '│'}
	glyphDashed = boxGlyphs{'┌', '┐', '└', '┘', '╌', '╎'}
	glyphHeavy  = boxGlyphs{'┏', '┓', '┗', '┛', '━', '┃'}
	glyphDouble = boxGlyphs{'╔', '╗', '╚', '╝', '═', '║'}
)

// graphNode is where one lane stands. Lines are counted from the middle line
// of the row, y 0, so a lane that grows grows up and down around it.
type graphNode struct {
	x, w        int
	fan         int  // one block or row per agent; 0 is a plain box
	rows        bool // the fan-out as rows in one box
	top, bottom int  // the first and the last line the lane takes
}

// blocks reports whether the lane is drawn as one block per agent, the shape
// that needs a branching arrow in and out.
func (n graphNode) blocks() bool { return n.fan > 0 && !n.rows }

// blockTop is the first line of the first of a fan-out's blocks: the blocks
// sit around the row's middle line, the middle one on it when there is one.
func (n graphNode) blockTop() int { return -1 - 3*((n.fan-1)/2) }

// mids are the lines an arrow meets the lane on.
func (n graphNode) mids() []int {
	if !n.blocks() {
		return []int{0}
	}
	var out []int
	for j := range n.fan {
		out = append(out, n.blockTop()+3*j+1)
	}
	return out
}

func (n graphNode) centre() int { return n.x + n.w/2 }

// graphRail is one loop's way back: every lane that sends work to the same
// target shares one rail.
type graphRail struct {
	to    int    // the target's index, -1 when the target is not on the board
	toID  string // the target as rejects-to names it
	from  []int  // the lanes that send work back along it
	label string
}

type graphLayout struct {
	nodes       []graphNode
	rails       []graphRail
	width       int
	top, bottom int // lines the lanes take, rails not included
}

// height is every line the graph takes: the lanes, a line for the stubs down
// to the rails, the rails and one label per loop.
func (l graphLayout) height() int {
	h := l.bottom - l.top + 1
	if l.railed() > 0 {
		h += 1 + l.railed()
	}
	return h + len(l.rails)
}

// railed counts the rails that are drawn: a loop to a lane not on the board
// has a label and nothing to draw a line to.
func (l graphLayout) railed() int {
	n := 0
	for _, r := range l.rails {
		if r.to >= 0 {
			n++
		}
	}
	return n
}

// graphRails groups the loops by target, the target in board order; a target
// missing from the board comes last, under its own id.
func graphRails(steps []pipelineStep) []graphRail {
	var rails []graphRail
	at := map[string]int{}
	add := func(to string, from int) {
		i, ok := at[to]
		if !ok {
			idx := -1
			for j, s := range steps {
				if s.id == to {
					idx = j
				}
			}
			i = len(rails)
			at[to] = i
			rails = append(rails, graphRail{to: idx, toID: to})
		}
		rails[i].from = append(rails[i].from, from)
	}
	for i, s := range steps {
		for _, to := range s.loopTo {
			add(to, i)
		}
	}
	// Board order of the targets, missing ones last: the rails stack top to
	// bottom in the order the eye meets their targets.
	slices.SortStableFunc(rails, func(a, b graphRail) int {
		switch {
		case a.to == b.to || (a.to < 0 && b.to < 0):
			return 0
		case a.to < 0:
			return 1
		case b.to < 0:
			return -1
		}
		return a.to - b.to
	})
	for i := range rails {
		r := &rails[i]
		toName := r.toID
		if r.to >= 0 {
			toName = steps[r.to].name
		}
		r.label = railLabel(steps, r.from, toName)
	}
	return rails
}

// railLabel names a rail's lanes, its target and its limit. One limit shared
// by every lane is said once; differing ones stand beside their lanes.
func railLabel(steps []pipelineStep, from []int, to string) string {
	same := true
	for _, f := range from {
		if steps[f].loopMax != steps[from[0]].loopMax {
			same = false
		}
	}
	var names []string
	for _, f := range from {
		n := steps[f].name
		if !same {
			if l := loopLimit(steps[f]); l != "" {
				n += " " + l
			}
		}
		names = append(names, n)
	}
	label := "↺ " + strings.Join(names, " · ") + " → " + to
	if same {
		if lim := steps[from[0]].loopMax; lim > 0 {
			label += fmt.Sprintf(", at most %d× in a row", lim)
		} else {
			label += ", no limit"
		}
	}
	return label
}

// layoutGraph places every lane with rows content lines in a plain box.
// blocks false draws every fan-out as rows, the shape for a terminal too
// short for blocks.
func layoutGraph(steps []pipelineStep, rows int, blocks bool) graphLayout {
	lay := graphLayout{rails: graphRails(steps)}
	x := 0
	for i, s := range steps {
		n := graphNode{w: 2 + max(boxInner, max(len([]rune(s.name)), len([]rune(tierFoot(s)))))}
		if s.agentic && s.planned >= 2 {
			n.fan = max(s.planned, len(s.held))
			n.rows = !blocks || n.fan >= rowsFrom
		}
		waiting := 0
		if s.unheld() > 0 {
			waiting = 1
		}
		switch {
		case n.blocks():
			n.top = n.blockTop() - waiting
			n.bottom = n.blockTop() + 3*n.fan - 1
		case n.fan > 0:
			lines := n.fan + waiting
			n.top = -1 - (lines-1)/2
			n.bottom = n.top + lines + 1
		default:
			n.top, n.bottom = -1, rows
		}
		if i > 0 {
			// A branching arrow needs a column for its trunk on each side
			// it branches, and one for the head.
			need := 1
			if lay.nodes[i-1].blocks() {
				need++
			}
			if n.blocks() {
				need++
			}
			x += max(graphGap, need)
		}
		n.x = x
		x += n.w
		lay.top = min(lay.top, n.top)
		lay.bottom = max(lay.bottom, n.bottom)
		lay.nodes = append(lay.nodes, n)
	}
	lay.width = x
	return lay
}

// graphCanvas draws the lanes, the arrows and the rails. The returned line
// is the canvas line of the row's middle.
func (m *Model) graphCanvas(steps []pipelineStep, lay graphLayout, focus int) (*layerCanvas, int) {
	railLines := 0
	if r := lay.railed(); r > 0 {
		railLines = 1 + r
	}
	cv := newLayerCanvas(max(1, lay.width), lay.bottom-lay.top+1+railLines)
	off := -lay.top
	bar := cv.style(styBar)
	ok := cv.style(styOK)
	faint := cv.style(lipgloss.NewStyle().Foreground(colFaint))
	accent := cv.style(lipgloss.NewStyle().Foreground(colAccent))
	meta := cv.style(styMeta)
	agentic := cv.style(styAgentic)

	targets := loopTargets(steps, focus)
	for i, s := range steps {
		n := lay.nodes[i]
		g, bst := glyphRound, bar
		if s.who == "" {
			g = glyphDashed
		}
		if s.tickets == 0 {
			bst = faint
		}
		switch {
		case i == focus:
			g, bst = glyphHeavy, accent
		case slices.Contains(targets, i):
			g, bst = glyphDouble, accent
		}
		sty := cv.style(stepStyle(s, i == focus))
		name := cellText(s.name)
		foot := cellText(tierFoot(s))

		waiting := s.unheld()
		switch {
		case n.blocks():
			top := n.blockTop() + off
			if waiting > 0 {
				cv.centre(n.x, top-1, n.w, waitingText(waiting, n.w), sty)
			}
			for j := range n.fan {
				nm, ft := "", ""
				if j == 0 {
					nm = name
				}
				if j == n.fan-1 {
					ft = foot
				}
				drawBox(cv, n.x, top+3*j, n.w, 3, g, bst, nm, sty, ft, meta)
				cv.centre(n.x+1, top+3*j+1, n.w-2, agentRow(s, j), pickStyle(j < len(s.held), agentic, meta))
			}
		case n.fan > 0:
			lines := n.fan
			if waiting > 0 {
				lines++
			}
			y := n.top + off
			drawBox(cv, n.x, y, n.w, lines+2, g, bst, name, sty, foot, meta)
			y++
			if waiting > 0 {
				cv.centre(n.x+1, y, n.w-2, waitingText(waiting, n.w-2), sty)
				y++
			}
			for j := range n.fan {
				cv.centre(n.x+1, y+j, n.w-2, agentRow(s, j), pickStyle(j < len(s.held), agentic, meta))
			}
		default:
			drawBox(cv, n.x, off-1, n.w, n.bottom+2, g, bst, name, sty, foot, meta)
			boxContent(cv, n, off, s, sty, meta, agentic)
			handleRows(cv, n, off, s, sty, meta, agentic)
		}

		if i == 0 {
			continue
		}
		// The arrow from the lane before, lit when this lane has just
		// received work.
		p := lay.nodes[i-1]
		st := bar
		if s.fresh {
			st = ok
		}
		al := newArrowLines()
		first, head := p.x+p.w, n.x-1
		last := head - 1 // the last line cell before the head
		if p.blocks() {
			mids := p.mids()
			for _, y := range mids {
				al.mark(image.Pt(first, y+off), sideLeft, false)
			}
			al.link(image.Pt(first, mids[0]+off), image.Pt(first, mids[len(mids)-1]+off), false)
		}
		if n.blocks() {
			mids := n.mids()
			trunk := head - 1
			for _, y := range mids {
				al.mark(image.Pt(trunk, y+off), sideRight, false)
			}
			al.link(image.Pt(trunk, mids[0]+off), image.Pt(trunk, mids[len(mids)-1]+off), false)
			last = trunk
		}
		switch {
		case last > first:
			al.link(image.Pt(first, off), image.Pt(last, off), false)
		case last == first:
			// One cell between the lanes: it joins whichever sides are not
			// already a trunk's.
			side := 0
			if !p.blocks() {
				side |= sideLeft
			}
			if !n.blocks() {
				side |= sideRight
			}
			al.mark(image.Pt(first, off), side, false)
		}
		al.draw(cv, st)
		for _, y := range n.mids() {
			cv.put(head, y+off, '▶', st)
		}
		if s.fresh {
			for x := first; x <= last; x++ {
				if cv.runes[off*cv.w+x] == '─' {
					cv.put(x, off, '━', ok)
				}
			}
		}
	}

	// The rails run under the lanes: down from each lane that sends work
	// back, along, and up into the target. The rails of the focused lane's
	// loop are drawn bright, the rest dim.
	// A lane that both sends work back and receives it drops its own rail
	// one column right of where the other rail's ▲ comes up, so neither
	// line ends in the other. Every line is drawn before any ▲, so a later
	// rail never covers an earlier one's head.
	target := map[int]bool{}
	for _, rail := range lay.rails {
		if rail.to >= 0 {
			target[rail.to] = true
		}
	}
	drop := func(i int) int {
		if target[i] {
			return lay.nodes[i].centre() + 1
		}
		return lay.nodes[i].centre()
	}
	type head struct{ x, y, st int }
	var heads []head
	r := 0
	for _, rail := range lay.rails {
		if rail.to < 0 {
			continue
		}
		y := lay.bottom + 2 + r + off
		r++
		al := newArrowLines()
		t := lay.nodes[rail.to]
		xs := []int{t.centre()}
		for _, f := range rail.from {
			s := lay.nodes[f]
			al.link(image.Pt(drop(f), s.bottom+1+off), image.Pt(drop(f), y), false)
			al.mark(image.Pt(drop(f), s.bottom+1+off), sideUp, false)
			xs = append(xs, drop(f))
		}
		lo, hi := xs[0], xs[0]
		for _, x := range xs {
			lo, hi = min(lo, x), max(hi, x)
		}
		al.link(image.Pt(lo, y), image.Pt(hi, y), false)
		al.link(image.Pt(t.centre(), y), image.Pt(t.centre(), t.bottom+1+off), false)
		st := bar
		if focus == rail.to || slices.Contains(rail.from, focus) {
			st = accent
		}
		al.draw(cv, st)
		heads = append(heads, head{t.centre(), t.bottom + 1 + off, st})
	}
	for _, h := range heads {
		cv.put(h.x, h.y, '▲', h.st)
	}
	return cv, off
}

// boxContent writes a plain box's middle line: a dot per ticket, or a count
// where dots stop being countable, and the agents working there. Where the
// box is too narrow for both, the count loses its dot first, then the
// agents go; countText writes the number.
func boxContent(cv *layerCanvas, n graphNode, off int, s pipelineStep, sty, meta, agentic int) {
	inner := n.w - 2
	dots, dst := "·", meta
	if s.tickets > 0 {
		dots, dst = fmt.Sprintf("●%d", s.tickets), sty
		if s.tickets <= 6 {
			dots = strings.Repeat("●", s.tickets)
		}
	}
	tail := ""
	if s.agents > 0 {
		tail = fmt.Sprintf("◆%d", s.agents)
	}
	width := func(d string) int {
		w := len([]rune(d))
		if tail != "" {
			w += 1 + len([]rune(tail))
		}
		return w
	}
	if width(dots) > inner && s.tickets > 0 {
		// The agents give way before a digit of the count does.
		room := inner - (width(dots) - len([]rune(dots)))
		if len(fmt.Sprint(s.tickets)) > room {
			tail, room = "", inner
		}
		dots = countText(s.tickets, room)
	}
	x := n.x + 1 + max(0, (inner-width(dots))/2)
	cv.text(x, off, cut(dots, inner), dst)
	if tail != "" {
		cv.text(x+len([]rune(dots))+1, off, tail, agentic)
	}
}

// handleRows lists a plain box's tickets by handle under its count, the
// ones a worker holds first and marked ◆; what does not fit is counted.
func handleRows(cv *layerCanvas, n graphNode, off int, s pipelineStep, sty, meta, agentic int) {
	room := n.bottom - 1
	if room <= 0 {
		return
	}
	type row struct {
		text string
		st   int
	}
	var rows []row
	for _, h := range slices.Compact(slices.Clone(s.held)) {
		rows = append(rows, row{"◆ " + h, agentic})
	}
	for _, h := range s.handles {
		if !slices.Contains(s.held, h) {
			rows = append(rows, row{"● " + h, sty})
		}
	}
	if len(rows) > room {
		more := len(rows) - room + 1
		rows = append(rows[:room-1], row{fmt.Sprintf("+%d more", more), meta})
	}
	for j, r := range rows {
		cv.text(n.x+2, off+1+j, cut(r.text, n.w-4), r.st)
	}
}

// agentRow is what the j-th agent of a fan-out shows: the ticket its worker
// holds, or that it is free. centre cuts the handle rather than ellipsing
// it: its first letters are what a person matches against the board.
func agentRow(s pipelineStep, j int) string {
	if j < len(s.held) {
		return "◆ " + s.held[j]
	}
	return "· free"
}

func pickStyle(b bool, yes, no int) int {
	if b {
		return yes
	}
	return no
}

// waitingText says how many tickets in a fan-out lane no agent holds.
func waitingText(n, w int) string {
	dots := strings.Repeat("●", n)
	if n > 3 {
		dots = fmt.Sprintf("●%d", n)
	}
	if t := dots + " waiting"; len([]rune(t)) <= w {
		return t
	}
	if len([]rune(dots)) <= w {
		return dots
	}
	return countText(n, w)
}

// countText writes a ticket count in w cells: "●12", then "12" without the
// dot, then thousands ("10k") rather than dropping digits. It is cut only
// where not even that fits, from a million tickets in one lane.
func countText(n, w int) string {
	for _, t := range []string{fmt.Sprintf("●%d", n), fmt.Sprint(n), fmt.Sprintf("%dk", n/1000)} {
		if len([]rune(t)) <= w {
			return t
		}
	}
	return cut(fmt.Sprintf("%dk", n/1000), w)
}

// tierFoot is what the bottom of a lane's box says: who runs it, with the
// agent count in front where a lane runs more than one at once.
func tierFoot(s pipelineStep) string {
	if s.agentic && s.planned > 1 {
		return fmt.Sprintf("%d×%s", s.planned, s.who)
	}
	return s.who
}

// drawBox draws a w×h box with name set into its top edge and foot centred in
// its bottom edge, both cut to fit.
func drawBox(cv *layerCanvas, x, y, w, h int, g boxGlyphs, bst int, name string, nst int, foot string, fst int) {
	if w < 2 || h < 2 {
		return
	}
	for i := x + 1; i < x+w-1; i++ {
		cv.put(i, y, g.h, bst)
		cv.put(i, y+h-1, g.h, bst)
	}
	for j := y + 1; j < y+h-1; j++ {
		cv.put(x, j, g.v, bst)
		cv.put(x+w-1, j, g.v, bst)
	}
	cv.put(x, y, g.tl, bst)
	cv.put(x+w-1, y, g.tr, bst)
	cv.put(x, y+h-1, g.bl, bst)
	cv.put(x+w-1, y+h-1, g.br, bst)
	if name != "" {
		cv.text(x+1, y, truncate(name, w-2), nst)
	}
	if foot != "" {
		f := truncate(foot, w-2)
		cv.text(x+(w-len([]rune(f)))/2, y+h-1, f, fst)
	}
}

// centre writes s centred in the w cells from x.
func (cv *layerCanvas) centre(x, y, w int, s string, st int) {
	s = cut(s, w)
	cv.text(x+(w-len([]rune(s)))/2, y, s, st)
}

// cut keeps the first n runes of s.
func cut(s string, n int) string {
	r := []rune(s)
	if n <= 0 {
		return ""
	}
	if len(r) > n {
		r = r[:n]
	}
	return string(r)
}

// cellText makes a lane name safe for a canvas of one rune per cell: a rune
// the terminal draws wider or narrower than one cell would push the rest of
// the line out of its column, so it becomes '?'.
func cellText(s string) string {
	r := []rune(s)
	for i, c := range r {
		if lipgloss.Width(string(c)) != 1 {
			r[i] = '?'
		}
	}
	return string(r)
}

// railCell reports whether the canvas cell carries a line that runs across.
func railCell(cv *layerCanvas, x, y int) bool {
	return strings.ContainsRune("─┴┬┼└┘┌┐", cv.runes[y*cv.w+x])
}

// graphWindow is the run of lanes around focus that fits in w columns,
// grown one lane at a time on either side, so the focused lane stays near
// the middle while scrolling.
func graphWindow(lay graphLayout, focus, w int) (lo, hi int) {
	if len(lay.nodes) == 0 {
		return 0, -1
	}
	focus = min(max(focus, 0), len(lay.nodes)-1)
	lo, hi = focus, focus
	span := func(a, b int) int { return lay.nodes[b].x + lay.nodes[b].w - lay.nodes[a].x }
	for {
		grown := false
		if hi+1 < len(lay.nodes) && span(lo, hi+1) <= w {
			hi++
			grown = true
		}
		if lo > 0 && span(lo-1, hi) <= w {
			lo--
			grown = true
		}
		if !grown {
			return lo, hi
		}
	}
}

// graphLines draws the graph for a space of m.width by room lines: the
// tallest boxes that fit, blocks for a fan-out where the height allows them,
// and a window around the focused lane when the row is wider than the
// terminal. The second result names the lanes outside that window, empty
// when nothing is.
func (m *Model) graphLines(steps []pipelineStep, room int) ([]string, string) {
	focus := m.laneIdx
	var lay graphLayout
	// The most content lines that fit, blocks before rows where both do.
fit:
	for rows := graphRows; rows >= 1; rows-- {
		for _, blocks := range []bool{true, false} {
			lay = layoutGraph(steps, rows, blocks)
			if lay.height() <= room {
				break fit
			}
		}
	}
	cv, off := m.graphCanvas(steps, lay, focus)

	var out []string
	outside := ""
	if lay.width <= m.width {
		pad := strings.Repeat(" ", (m.width-lay.width)/2)
		for y := range cv.h {
			out = append(out, pad+cv.line(y, 0, cv.w))
		}
		for _, r := range lay.rails {
			out = append(out, pad+styMeta.Render(truncate(r.label, m.width-len(pad))))
		}
		return out, outside
	}

	// Too wide for the terminal: a window that follows the focused
	// lane, with the count of lanes beyond each edge on the row's line.
	const margin = 3
	view := max(1, m.width-2*margin)
	lo, hi := graphWindow(lay, focus, view)
	x0 := lay.nodes[lo].x
	vw := min(view, lay.nodes[hi].x+lay.nodes[hi].w-x0)
	pad := strings.Repeat(" ", (view-vw)/2)
	railTop := lay.bottom + 2 + off
	for y := range cv.h {
		left, right := strings.Repeat(" ", margin), ""
		if y >= railTop {
			// A rail that runs on past an edge says so with an arrow there.
			// Only the rail lines are asked: a fan-out's trunk above them
			// has corners of the same shapes.
			if x0 > 0 && railCell(cv, x0-1, y) {
				left = styBar.Render("  ◀")
			}
			if x0+vw < cv.w && railCell(cv, x0+vw, y) {
				right = styBar.Render("▶")
			}
		}
		if y == off {
			if lo > 0 {
				left = styBar.Render(fmt.Sprintf("◀%-2d", lo))
			}
			if n := len(lay.nodes) - 1 - hi; n > 0 {
				right = styBar.Render(fmt.Sprintf("%2d▶", n))
			}
		}
		line := pad + cv.line(y, x0, vw)
		if right != "" {
			line += strings.Repeat(" ", max(0, view-lipgloss.Width(line))) + right
		}
		out = append(out, left+line)
	}
	for _, r := range lay.rails {
		out = append(out, styMeta.Render(truncate(r.label, m.width)))
	}
	var l, rt []string
	for i, s := range steps {
		item := fmt.Sprintf("%s %d", s.name, s.tickets)
		if s.waiting || s.asking {
			item += " !"
		}
		switch {
		case i < lo:
			l = append(l, item)
		case i > hi:
			rt = append(rt, item)
		}
	}
	var parts []string
	if len(l) > 0 {
		parts = append(parts, "◀ "+strings.Join(l, ", "))
	}
	if len(rt) > 0 {
		parts = append(parts, "▶ "+strings.Join(rt, ", "))
	}
	outside = strings.Join(parts, " · ")
	return out, outside
}
