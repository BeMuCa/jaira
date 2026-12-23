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

// graphGap is the arrow between two lanes. Every box is as wide as the
// longest lane name needs (boxWidth). Where the row is wider than the terminal
// the graph scrolls around the focused lane; it never cuts a name.
const graphGap = 5

// graphSize is one step of fitting the graph to the terminal's height: how
// many lines a plain box takes and how many one agent's block of a fan-out.
// Both are odd, so an arrow meets a box on its middle line.
type graphSize struct{ box, block int }

// graphSizes run from the largest (Berk, 23.12.2026: half the 13 and 5 lines
// of b6550b33) down to what a 24-line terminal holds.
var graphSizes = []graphSize{{7, 3}, {5, 3}, {3, 3}}

// stackedH is the lines the lane stacked over the next one takes: it sits
// above the row, where every line is taken from the boxes' height.
const stackedH = 3

// humanFigure is drawn for a lane a person answers in, with "human" under it.
var humanFigure = []string{" O ", "/|\\", "/ \\"}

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
	block       int  // the lines one block of a fan-out takes
	detour      bool // a lane a person answers in: a figure above the arrow that passes it by
	stacked     bool // drawn over the next lane, which it feeds downwards
	top, bottom int  // the first and the last line the lane takes
}

// blocks reports whether the lane is drawn as one block per agent, the shape
// that needs a branching arrow in and out.
func (n graphNode) blocks() bool { return n.fan > 0 && !n.rows }

// blockTop is the first line of the first of a fan-out's blocks: the blocks
// sit around the row's middle line, the middle one on it when there is one.
func (n graphNode) blockTop() int { return -(n.block / 2) - n.block*((n.fan-1)/2) }

// mids are the lines an arrow meets the lane on: the middle line of each
// block, or the row's middle line, which is the middle of every plain box.
func (n graphNode) mids() []int {
	if !n.blocks() {
		return []int{0}
	}
	var out []int
	for j := range n.fan {
		out = append(out, n.blockTop()+n.block*j+n.block/2)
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
	label string // the limit, written on the rail's line right of the rails
}

type graphLayout struct {
	nodes       []graphNode
	rails       []graphRail
	width       int
	top, bottom int // lines the lanes take, rails not included
}

// height is every line the graph takes: the lanes, then a line for the stubs
// down to the rails and one line per rail.
func (l graphLayout) height() int {
	h := l.bottom - l.top + 1
	if len(l.rails) > 0 {
		h += 1 + len(l.rails)
	}
	return h
}

// drop is the column lane i's rail stub leaves from: its centre, or one
// right of it where a rail also comes up into the lane, so neither line
// ends in the other.
func (l graphLayout) drop(i int) int {
	for _, r := range l.rails {
		if r.to == i {
			return l.nodes[i].centre() + 1
		}
	}
	return l.nodes[i].centre()
}

// span is the run of columns rail r's line covers: its target's centre and
// the stub of every lane sending work back along it.
func (l graphLayout) span(r graphRail) (lo, hi int) {
	var xs []int
	if r.to >= 0 {
		xs = append(xs, l.nodes[r.to].centre())
	}
	for _, f := range r.from {
		xs = append(xs, l.drop(f))
	}
	return slices.Min(xs), slices.Max(xs)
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
		rails[i].label = railLabel(steps, rails[i])
	}
	return rails
}

// railLabel is what a rail says beside its line: its limit, "↺ ×3". One
// limit shared by every lane is said once; differing ones stand beside their
// lanes' names. A target not on the board has no line leading to it, so the
// label names it.
func railLabel(steps []pipelineStep, r graphRail) string {
	limit := func(s pipelineStep) string {
		if l := loopLimit(s); l != "" {
			return l
		}
		return "no limit"
	}
	lim := limit(steps[r.from[0]])
	for _, f := range r.from {
		if steps[f].loopMax != steps[r.from[0]].loopMax {
			var parts []string
			for _, f := range r.from {
				parts = append(parts, cellText(steps[f].name)+" "+limit(steps[f]))
			}
			lim = strings.Join(parts, " · ")
			break
		}
	}
	if r.to < 0 {
		return "→ " + cellText(r.toID) + " " + lim
	}
	return "↺ " + lim
}

// stacks reports whether the first lane is drawn over the second: Ideas
// over Backlog (Berk 15.12.2026, an experiment). Not where a loop runs from
// or to Ideas, whose rail would have to cross Backlog's box, and not when
// Ideas runs agents of its own, whose blocks have no room over Backlog.
func stacks(steps []pipelineStep) bool {
	if len(steps) < 2 || steps[0].id != "ideas" || steps[1].id != "backlog" || len(steps[0].loopTo) > 0 ||
		(steps[0].agentic && steps[0].planned >= 2) {
		return false
	}
	for _, s := range steps {
		if slices.Contains(s.loopTo, "ideas") {
			return false
		}
	}
	return true
}

// detourLabel is what stands under the figure of a lane a person answers
// in: "human", and how many tickets wait there for an answer.
func detourLabel(s pipelineStep) string {
	if s.tickets > 0 {
		return "human " + countText(s.tickets, 9)
	}
	return "human"
}

// detours marks the lanes drawn as a figure above the arrow. A lane a person
// answers in is passed by unless a ticket carries a question, so it is a way
// off the arrow and back, not a step on it. Not at either end, where there is
// no arrow to leave, and not right after another one, whose way back would
// end in this one's.
func detours(steps []pipelineStep, stack bool) []bool {
	out := make([]bool, len(steps))
	for i, s := range steps {
		out[i] = s.asksPerson && i > 0 && i < len(steps)-1 && !out[i-1] && !(stack && i == 1)
	}
	return out
}

// layoutGraph places every lane at size sz. blocks false draws every fan-out
// as rows, the shape for a terminal too short for blocks.
func layoutGraph(steps []pipelineStep, sz graphSize, blocks bool) graphLayout {
	lay := graphLayout{rails: graphRails(steps)}
	stack := stacks(steps)
	detour := detours(steps, stack)
	w := boxWidth(steps, detour)
	x := 0
	for i, s := range steps {
		n := graphNode{w: w, block: sz.block, detour: detour[i]}
		if s.agentic && s.planned >= 2 {
			n.fan = max(s.planned, len(s.held))
			n.rows = !blocks
		}
		waiting := 0
		if s.unheld() > 0 {
			waiting = 1
		}
		switch {
		case n.detour:
			n.w = max(7, len([]rune(detourLabel(s)))+2) | 1 // odd: the ▲ under the figure's middle
			n.top, n.bottom = -2-len(humanFigure), 0
		case n.blocks():
			n.top = n.blockTop() - waiting
			n.bottom = n.blockTop() + n.block*n.fan - 1
		case n.fan > 0:
			// An odd number of lines, so the arrow meets the box's middle.
			lines := n.fan + waiting
			if lines%2 == 0 {
				lines++
			}
			n.top = -1 - (lines-1)/2
			n.bottom = n.top + lines + 1
		default:
			n.top, n.bottom = -(sz.box / 2), sz.box/2
		}
		switch {
		case stack && i == 0:
			n.stacked = true
		case stack && i == 1:
			// Backlog under Ideas: one column, with Ideas' box just over
			// Backlog's and an arrow down.
			up := &lay.nodes[0]
			up.bottom = n.top - 2
			up.top = up.bottom - stackedH + 1
		case i > 0:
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
		if !(stack && i == 0) {
			x += n.w
		}
		lay.nodes = append(lay.nodes, n)
	}
	for _, n := range lay.nodes {
		lay.top = min(lay.top, n.top)
		lay.bottom = max(lay.bottom, n.bottom)
	}
	lay.width = x
	for _, r := range lay.rails {
		lay.width = max(lay.width, lay.labelX()+len([]rune(r.label)))
	}
	return lay
}

// labelX is the column the rails' limits are written from: right of every
// rail's line, so no stub on its way down to a lower rail runs through one.
func (l graphLayout) labelX() int {
	x := 0
	for _, r := range l.rails {
		_, hi := l.span(r)
		x = max(x, hi+2)
	}
	return x
}

// boxWidth is the one width every box has: the longest lane name in a box
// plus the frame (Berk, 23.12.2026). Only a foot, an agent's row or a count
// longer than every name makes it wider. A figure is no box.
func boxWidth(steps []pipelineStep, detour []bool) int {
	inner := 0
	need := func(t string) { inner = max(inner, len([]rune(t))) }
	for i, s := range steps {
		if detour[i] {
			continue
		}
		need(s.name)
		need(tierFoot(s))
		if s.agentic && s.planned >= 2 {
			for j := range max(s.planned, len(s.held)) {
				need(agentRow(s, j))
			}
			need(fmt.Sprintf("●%d", s.unheld()))
			continue
		}
		count := fmt.Sprintf("●%d", s.tickets)
		if s.agents > 0 {
			count += fmt.Sprintf(" ◆%d", s.agents)
		}
		need(count)
	}
	return 2 + inner
}

// graphCanvas draws the lanes, the arrows and the rails. The returned line
// is the canvas line of the row's middle.
func (m *Model) graphCanvas(steps []pipelineStep, lay graphLayout, focus int) (*layerCanvas, int) {
	railLines := 0
	if len(lay.rails) > 0 {
		railLines = 1 + len(lay.rails)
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
		case n.detour:
			// The figure takes the focus colour, having no frame to draw heavy.
			fst := sty
			if i == focus {
				fst = accent
			}
			for k, l := range humanFigure {
				cv.centre(n.x, n.top+k+off, n.w, l, fst)
			}
			cv.centre(n.x, n.top+len(humanFigure)+off, n.w, detourLabel(s), fst)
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
				drawBox(cv, n.x, top+n.block*j, n.w, n.block, g, bst, nm, sty, ft, meta)
				cv.centre(n.x+1, top+n.block*j+n.block/2, n.w-2, agentRow(s, j), pickStyle(j < len(s.held), agentic, meta))
			}
		case n.fan > 0:
			y := n.top + off
			drawBox(cv, n.x, y, n.w, n.bottom-n.top+1, g, bst, name, sty, foot, meta)
			y++
			if waiting > 0 {
				cv.centre(n.x+1, y, n.w-2, waitingText(waiting, n.w-2), sty)
				y++
			}
			for j := range n.fan {
				cv.centre(n.x+1, y+j, n.w-2, agentRow(s, j), pickStyle(j < len(s.held), agentic, meta))
			}
		default:
			drawBox(cv, n.x, n.top+off, n.w, n.bottom-n.top+1, g, bst, name, sty, foot, meta)
			boxContent(cv, n, (n.top+n.bottom)/2+off, s, sty, meta, agentic)
		}

		// The arrow from the lane before, lit when this lane has just
		// received work. A lane stacked over the next one feeds it down; a
		// figure is reached by a branch of the arrow that passes it.
		if n.detour || n.stacked {
			continue
		}
		st := bar
		if s.fresh {
			st = ok
		}
		if i == 1 && lay.nodes[0].stacked {
			cv.put(n.centre(), n.top-1+off, '▼', st)
			continue
		}
		j := i - 1
		for j >= 0 && lay.nodes[j].detour {
			j--
		}
		if j < 0 {
			continue
		}
		p := lay.nodes[j]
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
		// The way off the arrow to each figure in between and back onto it.
		for _, d := range lay.nodes[j+1 : i] {
			l, r := d.x, d.x+d.w-1
			al.path([]image.Point{{l, off}, {l, off - 1}, {r, off - 1}, {r, off}}, false)
		}
		al.draw(cv, st)
		for _, d := range lay.nodes[j+1 : i] {
			cv.put(d.centre(), off-1, '▲', st)
		}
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
	// loop are drawn bright, the rest dim. Every line is drawn before any
	// ▲, so a later rail never covers an earlier one's head; the limit is
	// written in one column right of every line.
	type head struct{ x, y, st int }
	var heads []head
	for r, rail := range lay.rails {
		y := lay.bottom + 2 + r + off
		al := newArrowLines()
		for _, f := range rail.from {
			s := lay.nodes[f]
			al.link(image.Pt(lay.drop(f), s.bottom+1+off), image.Pt(lay.drop(f), y), false)
			al.mark(image.Pt(lay.drop(f), s.bottom+1+off), sideUp, false)
		}
		lo, hi := lay.span(rail)
		al.link(image.Pt(lo, y), image.Pt(hi, y), false)
		st := bar
		if focus == rail.to || slices.Contains(rail.from, focus) {
			st = accent
		}
		if rail.to >= 0 {
			t := lay.nodes[rail.to]
			al.link(image.Pt(t.centre(), y), image.Pt(t.centre(), t.bottom+1+off), false)
			heads = append(heads, head{t.centre(), t.bottom + 1 + off, st})
		}
		al.draw(cv, st)
		cv.text(lay.labelX(), y, rail.label, meta)
	}
	for _, h := range heads {
		cv.put(h.x, h.y, '▲', h.st)
	}
	return cv, off
}

// boxContent writes a plain box's middle line y: a dot per ticket, or a count
// where dots stop being countable, and the agents working there. Where the
// box is too narrow for both, the count loses its dot first, then the
// agents go; countText writes the number.
func boxContent(cv *layerCanvas, n graphNode, y int, s pipelineStep, sty, meta, agentic int) {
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
	cv.text(x, y, cut(dots, inner), dst)
	if tail != "" {
		cv.text(x+len([]rune(dots))+1, y, tail, agentic)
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
// largest boxes that fit, blocks for every agent of a fan-out wherever the
// height allows them at any size, and a window around the focused lane when
// the row is wider than the terminal.
func (m *Model) graphLines(steps []pipelineStep, room int) []string {
	focus := m.laneIdx
	var lay graphLayout
fit:
	for _, blocks := range []bool{true, false} {
		for _, sz := range graphSizes {
			lay = layoutGraph(steps, sz, blocks)
			if lay.height() <= room {
				break fit
			}
		}
	}
	cv, off := m.graphCanvas(steps, lay, focus)

	var out []string
	if lay.width <= m.width {
		pad := strings.Repeat(" ", (m.width-lay.width)/2)
		for y := range cv.h {
			out = append(out, pad+cv.line(y, 0, cv.w))
		}
		return out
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
	return out
}
