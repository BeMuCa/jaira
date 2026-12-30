package tui

import (
	"fmt"
	"image/color"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/BeMuCa/jaira/core/gate"
	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/milestone"
	"github.com/BeMuCa/jaira/core/session"
	"github.com/BeMuCa/jaira/core/ticket"
)

// Colours are chosen from the 256-colour cube rather than truecolour so the
// board stays legible in terminals that do not advertise 24-bit colour, and
// every foreground is paired with a shape or label so the UI never depends on
// colour alone to convey state.
// The 256-colour indices the board fills cards with, kept as plain strings
// because refilling needs them as an SGR parameter, not only as a Color.
//
// Cards carry no frame. What separates two of them is that their backgrounds
// alternate — laneShadeA, laneShadeB, laneShadeA — so a card is a band of one
// tone against its neighbours rather than a box drawn around text. The
// selection sits a clear step above both, and must: it is read first as "the
// cursor is here" and only then as a tone.
const (
	laneShadeADark  = "234"
	laneShadeBDark  = "236"
	laneShadeALight = "255"
	laneShadeBLight = "253"

	selBgDark  = "239"
	selBgLight = "250"

	// The ticket handle is not colFaint: on the dark selection fill (239)
	// colFaint is ten levels away and disappears. 248 rather than 250 keeps it
	// calmer than the title; light keeps 240, which already reads on 250.
	handleDark  = "248"
	handleLight = "240"
)

var (
	colDim     = lipgloss.Color("244")
	colFaint   = lipgloss.Color("240")
	colAccent  = lipgloss.Color("39")
	colWarn    = lipgloss.Color("214")
	colErr     = lipgloss.Color("203")
	colOK      = lipgloss.Color("78")
	colAgentic = lipgloss.Color("141")

	// The selected card is filled, one step off the terminal's own background:
	// a coloured title alone was not findable on a full column, which is what
	// the fill answers. "One step off" has a direction, so it needs to know
	// which background it sits on — lighter on a dark terminal, darker on a
	// light one. Both are neutral greys: the fill must not compete with the
	// tag colours the same card already carries.
	colSelBgDark  = lipgloss.Color(selBgDark)
	colSelBgLight = lipgloss.Color(selBgLight)

	styLaneTitle = lipgloss.NewStyle().Bold(true)
	styLaneCount = lipgloss.NewStyle().Foreground(colFaint)
	styMeta      = lipgloss.NewStyle().Foreground(colDim)
	stySelected  = lipgloss.NewStyle().Foreground(colAccent).Bold(true)
	styWarn      = lipgloss.NewStyle().Foreground(colWarn)
	styErr       = lipgloss.NewStyle().Foreground(colErr)
	styOK        = lipgloss.NewStyle().Foreground(colOK)
	styAgentic   = lipgloss.NewStyle().Foreground(colAgentic)
	styHelpKey   = lipgloss.NewStyle().Foreground(colAccent)
	styBar       = lipgloss.NewStyle().Foreground(colDim)
	styAsks      = lipgloss.NewStyle().Foreground(colWarn).Bold(true)
	styReview    = lipgloss.NewStyle().Foreground(colAccent).Bold(true)
	styDoing     = lipgloss.NewStyle().Foreground(colAgentic).Bold(true)
	// The release pill: a newer release exists. Filled, so it is the one
	// thing on the head that reads as a badge rather than as text.
	styPill = lipgloss.NewStyle().Background(colAccent).Foreground(lipgloss.Color("16")).Padding(0, 1)
)

const minColWidth = 22

// thinColWidth is the rendered width of a lane drawn thin, border included:
// one letter of its name per line, indented a cell, and nothing else, because
// nothing else is in it. (lipgloss's Width is the whole box; two cells
// narrower and the letter wraps.)
const thinColWidth = 4

// View satisfies tea.Model, and is where every screen is clamped to the
// terminal.
//
// The clamp lives here, once, rather than being trusted to each screen. A line
// wider than the terminal does not spill — it wraps, silently pushing
// everything below it down a line, so one long warning could shove a footer off
// the bottom of a screen that had carefully measured its own height. Screens
// that already fit themselves lose nothing to this; the ones that never did
// stop being able to break the layout at all.
func (m *Model) View() tea.View {
	start := time.Now()
	out := m.render()
	m.lastRender = time.Since(start)
	if m.width > 0 && m.height > 0 {
		out = clampBlock(out, m.width, m.height)
	}
	v := tea.NewView(out)
	// Mouse capture is on only while the diff divider can be dragged: it takes over
	// the terminal's own text selection, so the rest of the screen keeps it.
	if m.mode == modeDetail && m.diffPaneShown() {
		v.MouseMode = tea.MouseModeCellMotion
	}
	// In v2 the alternate screen is declared on the view rather than requested
	// with a command.
	v.AltScreen = true
	v.WindowTitle = "jaira"
	// Ask the terminal for the physical key behind each keypress, so cmdKey can
	// read a command off a layout this package has no table for. Alternate keys
	// are only reported for keys that arrive as escape codes, which plain
	// letters do not — hence the second flag — and once they do, the text a key
	// produced has to be asked for separately, or typing stops working.
	v.KeyboardEnhancements.ReportAlternateKeys = true
	v.KeyboardEnhancements.ReportAllKeysAsEscapeCodes = true
	v.KeyboardEnhancements.ReportAssociatedText = true
	return v
}

func (m *Model) render() string {
	if m.width == 0 {
		return "loading…"
	}
	// A follow-up being written beside its predecessor owns both halves of the
	// screen, whether the right half is still the editor or already a ticket.
	if m.follow != nil && (m.mode == modeDetail || m.mode == modeEdit) {
		return m.renderSplit()
	}
	switch m.mode {
	case modeHelp:
		return m.renderHelp()
	case modeDetail:
		// A ticket parked at a human checkpoint opens to the screen that asks for
		// the decision, rather than to the generic field dump.
		if m.atHumanCheckpoint() {
			return m.renderSignOff()
		}
		return m.renderDetail()
	case modeEdit:
		return m.renderEdit()
	case modePipeline:
		return m.renderPipeline()
	case modeLaneFocus:
		return m.renderLaneFocus()
	case modeMessage:
		return m.modal(m.renderMessage())
	case modeLegend:
		return m.modal(m.renderLegend())
	case modeReleaseNotes:
		return m.modal(m.notes.render(max(20, m.width-12), m.modalContent()))
	case modeMilestones:
		return m.modal(m.renderMilestones())
	case modeComms:
		return m.modal(m.renderComms())
	case modeUsers:
		return m.modal(m.renderUsers())
	case modeBoards:
		return m.modal(m.renderBoards())
	case modeLinks:
		if m.links != nil {
			return m.modalOver(m.renderLinks(), m.links.from)
		}
		return m.renderBoard()
	case modeLayer:
		return m.renderLayer()
	case modeProjects:
		return m.renderProjects()
	case modeLanes:
		return m.laneScreen.render(m.width, m.height)
	case modeSettings:
		return m.settingsScreen.render(m.width, m.height)
	case modeDefaultBoard:
		return m.board.render(m.width, m.height)
	case modeMove:
		return m.renderBoard() // picker is drawn into the status bar
	case modeDelete:
		return m.renderDelete()
	case modeReject:
		return m.modal(m.rejectWindow())
	case modeHand:
		return m.modalOver(m.handWindow(), m.handing.back)
	case modeSettle:
		return m.modalOver(m.settleWindow(), m.settling.back)
	case modeSendBack:
		if m.sendingBack != nil && m.sendingBack.back == modeDetail && m.detail != nil {
			return m.clipToWindow(m.detailBody(m.detail, max(20, m.width)), m.sendBackPrompt()+" · esc cancel")
		}
	case modeDropBoard:
		if m.drop != nil {
			return m.drop.render(m.width, m.height)
		}
		return m.renderProjects()
	}
	return m.renderBoard()
}

// boardWindow is what boardFit decides: which of m.cols render, in what
// slice, and how wide. Its doc lives on boardFit, since the two are one
// decision split only for return-type reasons.
type boardWindow struct {
	start int          // first rendered lane, an index into m.cols
	end   int          // one past the last rendered lane
	thin  map[int]bool // lanes drawn at thinColWidth because they hold no tickets
	fold  map[int]int  // first lane of a run of thin lanes drawn as one strip → one past its last
	colW  int          // rendered width (border included) of every other column
}

// boardFit is the single place that decides how the lanes are laid out: which
// are drawn thin, how wide the rest are, and which run of them is on screen.
// Every lane stays on the board. An empty lane is still a step in the process,
// and with the toggle on it is drawn thin to say that it holds nothing — an
// earlier version dropped it instead, which read as if the lane did not exist.
//
// With fold-empty-lanes set, neighbouring thin lanes share one strip. The lane
// holding the cursor never folds, so it is always clear where the cursor is.
func (m *Model) boardFit(width int) boardWindow {
	thin := map[int]bool{}
	for i, c := range m.cols {
		if m.thinEmpty && len(c.tickets) == 0 {
			thin[i] = true
		}
	}
	// A board where every lane would be thin — a filter nothing matches —
	// keeps the cursor lane full, so there is still a lane to read rather
	// than a row of strips with the cursor hidden in one of them.
	if len(m.cols) > 0 && len(thin) == len(m.cols) {
		delete(thin, m.laneIdx)
	}

	// What the window is made of: a lane, or a folded run, which is one unit so
	// that the window never starts or ends inside it.
	type unit struct{ from, to int }
	var units []unit
	var costs []int
	cur := 0
	for i := 0; i < len(m.cols); {
		u := unit{i, i + 1}
		if m.foldEmpty && thin[i] && i != m.laneIdx {
			for u.to < len(m.cols) && thin[u.to] && u.to != m.laneIdx {
				u.to++
			}
		}
		if i == m.laneIdx {
			cur = len(units)
		}
		// A column is budgeted at its rendered width: lipgloss's Width is the
		// whole box, border included, and the columns are joined with no gap.
		cost := minColWidth
		if thin[i] {
			cost = stripWidth(u.to - u.from)
		}
		units, costs = append(units, u), append(costs, cost)
		i = u.to
	}
	win := boardWindow{thin: thin, fold: map[int]int{}, colW: minColWidth}
	if len(units) == 0 {
		return win
	}
	start, end := fitWindow(cur, costs, width)
	win.start, win.end = units[start].from, units[end-1].to

	// The full columns stretch to fill what the thin ones leave: a capped
	// column width left the right third of a wide terminal blank, which read
	// as wasted screen rather than as a decision.
	full, thinCells := 0, 0
	for k := start; k < end; k++ {
		u := units[k]
		if !thin[u.from] {
			full++
			continue
		}
		thinCells += costs[k]
		if u.to-u.from > 1 {
			win.fold[u.from] = u.to
		}
	}
	if full > 0 {
		win.colW = max(minColWidth, (width-thinCells)/full)
	}
	return win
}

func (m *Model) renderBoard() string {
	var b strings.Builder
	// The running version, top left, before anything on the board is read —
	// see versionLine() in updatecheck.go for what it says. It gets a row of
	// its own rather than the head line's left end (which the ticket count
	// shares) so that the release pill can hang underneath it; the pill
	// pushes the head line and the board bar down one row (headLines counts it).
	head := truncate(m.versionLine, m.width)
	if m.releasePill != "" {
		head += "\n" + m.releasePill
	}
	b.WriteString(head + "\n")
	b.WriteString(m.header())
	b.WriteString("\n")
	tabs := m.boardProjectLine()
	if tabs != "" {
		b.WriteString(tabs + "\n")
	}
	if panel := m.renderSessions(); panel != "" {
		b.WriteString(panel)
	}
	if len(m.cols) == 0 {
		b.WriteString("\n  No lanes are installed.\n")
		return b.String()
	}

	win := m.boardFit(m.width)

	tabsLine := 0
	if tabs != "" {
		tabsLine = 1
	}
	// Measured rather than assumed to be one row, so a second line added to
	// the identity block later costs the columns a row automatically instead
	// of silently running off the bottom.
	headLines := strings.Count(head, "\n") + 1
	// The status bar is rendered first because it may wrap onto several lines
	// on a narrow terminal, and the columns get whatever height remains.
	sb := m.statusBar()
	sbLines := strings.Count(sb, "\n") + 1
	// The cursor card's links are drawn only on the board itself, not under
	// a dialog or while a move is being picked. Their legend goes flush right
	// on the bar's last line when the longest legend it could get fits there,
	// and on a line of its own when not — decided now, from that longest
	// one, because which links reach a card is only known once the columns
	// are drawn and the columns get the height the bar leaves them.
	cur := m.selected()
	var links []lineLink
	if m.mode == modeBoard && cur != nil {
		links = m.cursorLinks(cur)
	}
	ownLine := len(links) > 0 && !legendFits(sb, m.width, linkLegend(links, len(links)))
	if ownLine {
		sbLines++
	}
	bodyHeight := m.height - 4 - sbLines - tabsLine - headLines - sessionPanelHeight(m.sessions)
	if bodyHeight < 3 {
		bodyHeight = 3
	}

	// Where each card landed, by pointer rather than id: a ticket can be on
	// the board and in the logbook at once (see isLogged), and the line has
	// to start at the copy the cursor is on.
	top := strings.Count(b.String(), "\n")
	spots := map[*ticket.Ticket]cardSpot{}
	x := 0
	rendered := make([]string, 0, win.end-win.start)
	for ci := win.start; ci < win.end; ci++ {
		if win.thin[ci] {
			strip := ""
			if to, ok := win.fold[ci]; ok {
				strip = m.renderFoldedStrip(ci, to, bodyHeight)
				ci = to - 1
			} else {
				strip = m.renderThinColumn(ci, bodyHeight)
			}
			rendered = append(rendered, strip)
			x += lipgloss.Width(strip)
			continue
		}
		col, rows := m.renderColumn(ci, win.colW, bodyHeight)
		w, h := lipgloss.Width(col), lipgloss.Height(col)
		for tk, r := range rows {
			// A card the column clipped before its middle row has nowhere
			// for a line to land.
			if r < h-1 {
				spots[tk] = cardSpot{left: x, right: x + w - 1, row: top + r}
			}
		}
		rendered = append(rendered, col)
		x += w
	}
	b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, rendered...))
	b.WriteString("\n")

	if len(links) == 0 {
		b.WriteString(sb)
		return b.String()
	}
	byID := map[string]cardSpot{}
	for tk, at := range spots {
		if _, seen := byID[tk.ID]; !seen || !m.isLogged(tk) {
			byID[tk.ID] = at
		}
	}
	from, onScreen := spots[cur]
	var drawn []lineLink
	var targets []lineTarget
	for _, l := range links {
		if at, ok := byID[l.id]; ok && onScreen {
			drawn = append(drawn, l)
			targets = append(targets, lineTarget{at: at, colour: lineFamilies[l.family].colour})
		}
	}
	b.WriteString(placeLegend(sb, m.width, ownLine, drawn, len(links)-len(drawn)))
	if len(targets) == 0 {
		return b.String()
	}
	return drawLinkLines(b.String(), m.width, from, targets)
}

// renderSessions shows what each agent session is working on: the board's
// window onto memory that would otherwise vanish when a session ends.
func (m *Model) renderSessions() string {
	if len(m.sessions) == 0 {
		return ""
	}
	var b strings.Builder
	for _, x := range m.sessions {
		if x.Focus == "" && x.TicketID == "" {
			continue
		}
		marker, style := "●", styOK
		if x.Stale() {
			// Dimmed and labelled rather than removed: a crashed session's last
			// known focus is still the most useful thing to show.
			marker, style = "○", styMeta
		}
		line := style.Render(marker + " " + truncate(x.Focus, max(20, m.width/2)))
		if x.TicketID != "" {
			line += m.handleStyle().Render(" " + ticket.Handle(x.TicketID))
		}
		if x.Model != "" {
			line += styAgentic.Render(" " + x.Model)
		}
		if x.Reasoning != "" {
			line += styMeta.Render("  — " + truncate(x.Reasoning, max(10, m.width/3)))
		}
		if x.Stale() {
			line += styMeta.Render(fmt.Sprintf("  (quiet %s)", roughAge(x.Age())))
		}
		b.WriteString(truncate(line, m.width) + "\n")
	}
	if b.Len() == 0 {
		return ""
	}
	return b.String()
}

func sessionPanelHeight(ss []session.Session) int {
	n := 0
	for _, x := range ss {
		if x.Focus != "" || x.TicketID != "" {
			n++
		}
	}
	return n
}

func roughAge(d time.Duration) string {
	switch {
	case d < time.Minute:
		return "moments"
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
	return fmt.Sprintf("%dd", int(d.Hours()/24))
}

// timespan says when a ticket appeared and when it was last touched. The two
// answer different questions — how old the thought is, and whether anyone has
// been near it since — and a ticket where those diverge is exactly the one worth
// noticing.
func timespan(created, updated time.Time) string {
	if created.IsZero() {
		return ""
	}
	s := created.Local().Format("2 Jan 2006") + " · " + roughAge(time.Since(created)) + " old"
	// A minute of slack: every ticket is written a moment after it is created, and
	// reporting that as a separate event would put "touched moments ago" on every
	// card ever made.
	if !updated.IsZero() && updated.After(created.Add(time.Minute)) {
		s += ", touched " + roughAge(time.Since(updated)) + " ago"
	}
	return s
}

// fitWindow is the run of lanes drawn around idx — the focused one — when each
// lane has a cost in cells and budget cells are available. It grows from the
// focused lane outward, one lane to the left and then one to the right, as
// long as the next lane still fits.
//
// So the focused lane sits in the middle of the row, not at its right edge.
// Edge-anchoring meant the lanes *after* the focused one were never on screen
// — and what comes after a lane is where its work goes next, which is the
// question the board is being read to answer. At either end the row stays
// full rather than padded with blanks: centring a first or last lane would
// trade the same information away again, for symmetry nobody asked for. And
// the focused lane is inside the window even when it alone exceeds the
// budget — a row that scrolled past the lane you are on would be worse than
// one that is too wide.
//
// With thin lanes in the mix this is the only definition of "how many fit".
func fitWindow(idx int, costs []int, budget int) (start, end int) {
	if len(costs) == 0 {
		return 0, 0
	}
	start, end = idx, idx+1
	used := costs[idx]
	for grew := true; grew; {
		grew = false
		if start > 0 && used+costs[start-1] <= budget {
			start--
			used += costs[start]
			grew = true
		}
		if end < len(costs) && used+costs[end] <= budget {
			used += costs[end]
			end++
			grew = true
		}
	}
	return start, end
}

// renderThinColumn draws a lane that holds nothing at thinColWidth: its name
// down the column, one letter per line, so it still reads as a step in the
// process while the room for cards goes to the lanes that have some. No count
// — being drawn thin is what says zero.
func (m *Model) renderThinColumn(idx, h int) string {
	col := m.cols[idx]
	style := m.columnStyle(idx, thinColWidth, h)
	title := col.lane.Name
	if col.lane.Unknown {
		title = "? " + title
	}
	var body strings.Builder
	for i, r := range []rune(title) {
		if i >= h {
			break
		}
		body.WriteString(styLaneTitle.Render(" "+string(r)) + "\n")
	}
	return style.Render(clampBlock(body.String(), thinColWidth, h))
}

// stripWidth is the rendered width of a strip holding n lanes, border included:
// thinColWidth, and a cell more from x10 on, so the count stays on one line.
func stripWidth(n int) int {
	return max(thinColWidth, len(stripCount(n))+2)
}

// characters splits s into what a reader sees as one character each: an emoji
// with its variation selector, or a letter with its combining accent, is one,
// though it is several runes.
func characters(s string) []string {
	var out []string
	for s != "" {
		c, _ := ansi.FirstGraphemeCluster(s, ansi.GraphemeWidth)
		if c == "" {
			break
		}
		out = append(out, c)
		s = s[len(c):]
	}
	return out
}

func stripCount(n int) string { return fmt.Sprintf("x%d", n) }

// renderFoldedStrip draws the empty lanes from..to-1 as one strip: how many
// they are on top, below it which — their names down the strip, or one initial
// per lane when the names do not fit the height. A blank row parts two names;
// the spaces inside a name are left out, so a blank row never means anything
// else.
func (m *Model) renderFoldedStrip(from, to, h int) string {
	w := stripWidth(to - from)
	var names, initials []string
	for i := from; i < to; i++ {
		name := characters(strings.Join(strings.Fields(m.cols[i].lane.Name), ""))
		if i > from {
			names = append(names, "")
		}
		if m.cols[i].lane.Unknown {
			names = append(names, "?")
		}
		names = append(names, name...)
		// From the name itself: the "?" of an unknown lane would make every one
		// of them read the same.
		initials = append(initials, name[:min(1, len(name))]...)
	}
	// Height counts the border, and one row is the count's.
	rows, room := names, max(0, h-3)
	if len(rows) > room {
		rows = initials[:min(len(initials), room)]
	}
	var body strings.Builder
	body.WriteString(styLaneTitle.Render(stripCount(to-from)) + "\n")
	for _, r := range rows {
		// Indented like a single strip's letters, unless that is too wide: a
		// double-width one takes both cells. Measured with the indent, since a
		// lone variation selector widens the space it follows.
		row := " " + r
		if lipgloss.Width(row) > thinColWidth-2 {
			row = r
		}
		body.WriteString(styLaneTitle.Render(row) + "\n")
	}
	return m.columnStyle(from, w, h).Render(strings.TrimSuffix(body.String(), "\n"))
}

// columnStyle is the bordered box every lane is drawn in, full or thin: faint,
// and accented when the lane holds the cursor.
func (m *Model) columnStyle(idx, w, h int) lipgloss.Style {
	style := lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(colFaint).Width(w).Height(h)
	if idx == m.laneIdx {
		style = style.BorderForeground(colAccent)
	}
	return style
}

// renderColumn draws one lane, and reports for each card it drew the row of
// that card's middle line, counted from the column's top border.
func (m *Model) renderColumn(idx, w, h int) (string, map[*ticket.Ticket]int) {
	col := m.cols[idx]
	focused := idx == m.laneIdx
	style := m.columnStyle(idx, w, h)

	// Lane headers carry no agentic marker. Every lane can be driven by an agent
	// — creating, moving and filling in tickets are all CLI operations — so
	// marking two of them said less than it implied. What is worth marking is on
	// the cards: a ticket that needs an answer, or one waiting to be signed off.
	title := col.lane.Name
	if col.lane.Unknown {
		title = "? " + title
	}
	// The count is what is on the board. Logbook cards below it are history
	// and carry their own marker; counting them would make a lane that has
	// just been emptied by a cut look as full as before it.
	head := styLaneTitle.Render(truncate(title, w-6)) + " " + styLaneCount.Render(fmt.Sprintf("%d", len(col.tickets)-col.filed))

	var body strings.Builder
	body.WriteString(head + "\n")
	if col.lane.Unknown {
		body.WriteString(styWarn.Render(truncate("read-only", w-4)) + "\n")
	}
	body.WriteString(styBar.Render(strings.Repeat("─", max(1, w-4))) + "\n")

	// Keep the cursor visible within a lane taller than the pane. Cards are no
	// longer a fixed height: a tagged card whose first tag has a registry
	// colour grows a border, costing two extra rows. Dividing the budget by a
	// constant (the old "/3") would overcount how many fit whenever a taller
	// card is in the window, and clampBlock below would silently cut its
	// bottom border off rather than the column showing "+N more" honestly —
	// so the window is grown by summing each card's own height instead.
	budget := max(1, h-4)
	first := m.scroll[col.lane.ID]
	if first > len(col.tickets) {
		first = 0
	}
	if focused {
		if m.cardIdx < first {
			first = m.cardIdx
		}
		// Bounded by the ticket count: cardIdx is kept in range elsewhere, but
		// the bound here means a stale cardIdx can never spin this forever.
		for i := 0; i < len(col.tickets) && m.cardIdx >= first+m.cardsInBudget(col.tickets, first, budget); i++ {
			first++
		}
		m.scroll[col.lane.ID] = first
	}

	shown := m.cardsInBudget(col.tickets, first, budget)
	rows := map[*ticket.Ticket]int{}
	for i := first; i < first+shown; i++ {
		// Counted off what has been written, plus the top border and the
		// card's own first row, so a line drawn to it lands where it is.
		rows[col.tickets[i]] = strings.Count(body.String(), "\n") + 2
		// w-2 is the lane's inside: columnStyle's Width counts its own border.
		// The band runs all of it — there is no box to centre any more, so the
		// column that used to sit unpainted at the right goes to the title
		// along with the two the frame gave back.
		//
		// The stripe follows the ticket's own index, not its position in the
		// window, so scrolling a lane does not invert the pattern under the
		// cursor.
		body.WriteString(m.renderCardBlock(col.tickets[i], w-2, focused && i == m.cardIdx, i%2 == 1))
	}
	if rest := len(col.tickets) - (first + shown); rest > 0 {
		body.WriteString(styMeta.Render(fmt.Sprintf(" +%d more", rest)))
	}
	return style.Render(clampBlock(body.String(), w, h)), rows
}

// cardHeight is the rows renderCardBlock will draw a ticket's card in: the
// three content rows, and nothing else. A card is a band of background now, not
// a box, so there are no border rows to count — which is also two rows per card
// given back to the lane.
//
// It is cardSlots because it has to be: renderCardBlock paints one bar cell per
// row and reads that cell's colour out of a slot, so a card taller than the bar
// has slots it indexes past. Naming the same constant is what keeps the two
// from drifting apart.
func (m *Model) cardHeight(*ticket.Ticket) int {
	return cardSlots
}

// cardsInBudget is how many tickets starting at first fit within budget rows,
// each counted at its own renderCardBlock height. At least one card always
// counts, even one that alone would not fit, so the cursor is never on a
// card the "+N more" line hides instead of showing.
func (m *Model) cardsInBudget(tickets []*ticket.Ticket, first, budget int) int {
	if first >= len(tickets) {
		return 0
	}
	used, n := 0, 0
	for i := first; i < len(tickets); i++ {
		ch := m.cardHeight(tickets[i])
		if n > 0 && used+ch > budget {
			break
		}
		used += ch
		n++
	}
	return n
}

// renderCardBlock draws one card as a filled band, w columns wide: no frame, a
// one-cell bar of tag colour down the left, a one-cell bar of milestone colour
// down the right, and a background that alternates with the card above.
//
// The bar is one cell wide and cardHeight rows tall, and each of those rows is
// a slot of cardColors: row 1 the ticket's first tag, row 2 its second, row 3
// its third. Stacking the slots down the rows that were being drawn anyway is
// what lets a card show three tags at once without becoming a row taller.
//
// The frame is gone rather than recoloured. Two glyphs of it stood between the
// lane's edges and the title on every row, and a title cut at eighteen
// characters was the board's most-complained-of surface; the band says the same
// thing — where this card starts and stops — using the colour of rows that were
// being drawn anyway. The tag colour moves from the frame into a whole inked
// cell, because a border glyph inks about half of one and read as "the frame is
// a slightly different colour" rather than as a marker.
func (m *Model) renderCardBlock(t *ticket.Ticket, w int, selected, alt bool) string {
	slots := m.cardColors(t)
	right := m.milestoneColors(t)

	bgParams := ""
	switch {
	case selected:
		_, bgParams = m.selectionFill()
	case m.isLogged(t):
		bgParams = m.logbookShade(alt)
	default:
		_, bgParams = m.laneShade(alt)
	}

	// One cell goes to each bar — tags on the left, milestones on the right —
	// and the rest to renderCard, which budgets its own leading space inside
	// the width it is given, so that space is the air between the bar and the
	// text.
	//
	// The right cell is reserved on every card, whether or not the ticket is
	// in a milestone. Reserving it only when it is used would make the text
	// width depend on membership, so the titles in one lane would flutter in
	// and out by a column as tickets joined a group.
	inner := max(1, w-2)
	content := strings.TrimSuffix(m.renderCard(t, inner, selected), "\n")

	lines := strings.Split(content, "\n")
	var snake map[int]map[int]bool
	var snakeBG string
	if k := m.snakeOf(t); k != snakeNone {
		snake = m.snakeCells(t.ID, w, len(lines))
		snakeBG = snakeParams(k)
	}

	var b strings.Builder
	for i, line := range lines {
		// A slot with no colour — an absent tag, or a tag with no registry
		// line — gets the card's own shade, so the text still lines up with
		// every other card in the lane.
		barParams := bgParams
		if slots[i].coloured {
			barParams = "5;" + strconv.Itoa(slots[i].colour)
		}
		rightParams := bgParams
		if right[i].coloured {
			rightParams = "5;" + strconv.Itoa(right[i].colour)
		}
		if row := snake[i]; row != nil {
			if row[0] {
				barParams = snakeBG
			}
			if row[w-1] {
				rightParams = snakeBG
			}
			b.WriteString(paintRow(barParams, " "))
			b.WriteString(paintCells(padDisplay(line, inner), inner, func(c int) string {
				if row[c+1] {
					return snakeBG
				}
				return bgParams
			}))
			b.WriteString(paintRow(rightParams, " "))
			b.WriteString("\n")
			continue
		}
		b.WriteString(paintRow(barParams, " "))
		b.WriteString(paintRow(bgParams, padDisplay(line, inner)))
		b.WriteString(paintRow(rightParams, " "))
		b.WriteString("\n")
	}
	return b.String()
}

// handleStyle is the tone of a ticket handle beside its title, picked for the
// terminal's background (see handleDark).
func (m *Model) handleStyle() lipgloss.Style {
	if m.darkBG {
		return lipgloss.NewStyle().Foreground(lipgloss.Color(handleDark))
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color(handleLight))
}

// laneShade is the background of an unselected card. alt alternates down the
// lane, which is the whole of what tells two stacked cards apart now that
// neither has a frame.
func (m *Model) laneShade(alt bool) (color.Color, string) {
	a, b := laneShadeADark, laneShadeBDark
	if !m.darkBG {
		a, b = laneShadeALight, laneShadeBLight
	}
	if alt {
		return lipgloss.Color(b), "5;" + b
	}
	return lipgloss.Color(a), "5;" + a
}

// paintRow fills one rendered row with a background. The row's own spans each
// end on a full SGR reset, which clears the background along with their colour,
// so refill re-opens it after every reset inside the row — without that the
// fill reaches only as far as the first styled word.
func paintRow(params, s string) string {
	return "\x1b[48;" + params + "m" + refill(s, params) + "\x1b[m"
}

// refill re-applies a background after every SGR reset inside s, so a block
// whose content carries its own styling stays filled end to end.
//
// params is an SGR parameter list rather than a palette index — "5;236" for a
// palette colour, "2;49;82;87" for a 24-bit one — because the glow is mixed and
// has no palette index to name on a terminal that can show it.
//
// A reset at the end of a line is left alone: re-opening the background there
// would paint the rest of the terminal row, past the card's right edge.
func refill(s, params string) string {
	const reset = "\x1b[m"
	bg := "\x1b[48;" + params + "m"
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		trailing := strings.HasSuffix(line, reset)
		if trailing {
			line = strings.TrimSuffix(line, reset)
		}
		line = strings.ReplaceAll(line, reset, reset+bg)
		if trailing {
			line += reset
		}
		lines[i] = line
	}
	return strings.Join(lines, "\n")
}

func (m *Model) renderCard(t *ticket.Ticket, w int, selected bool) string {
	// Selection is the card's fill; the title only goes bold. It used to be
	// coloured in the tag's own colour, which now names the same hue twice —
	// the fill is mixed from that colour — and put bright text on a background
	// of its own shade, where it read as muddy rather than as selected.
	title := truncate(oneLine(t.Title), w-1)
	if selected {
		title = lipgloss.NewStyle().Bold(true).Render(title)
	}

	// State is shown with a glyph plus a word, never colour alone.
	var flags []string
	if m.isLogged(t) {
		flags = append(flags, m.logbookFlag(t))
	}
	env := m.gateEnv()
	// Fewer checks than its neighbours, so it says so before anything else.
	if t.Bugfix() {
		flags = append(flags, styWarn.Render("» "+t.ShortPath))
	}
	if !t.AcceptedAway.IsZero() {
		flags = append(flags, styAsks.Render("⚑ teamlead"))
	}
	if !gate.Ready(t) {
		flags = append(flags, styWarn.Render("○ spec"))
	}
	if len(t.BlockedBy) > 0 && !gate.Actionable(env, t) {
		flags = append(flags, styErr.Render("■ blocked"))
	}
	// Two lanes both mean "waiting on you", but they ask for different things —
	// answering a question, or signing off finished work — so they are labelled
	// and coloured apart rather than collapsed into one "needs attention".
	if l, ok := m.lanes.Get(t.Status); ok {
		switch {
		case l.RequiresQuestion:
			flags = append(flags, styAsks.Render(askWords(t).card))
		case l.RequiresHumanExit:
			flags = append(flags, styReview.Render("◆ sign off"))
		}
		// A lane that still owes its declared output has not been run on this
		// ticket. Without this, nine tickets sitting in a critique lane
		// uncritiqued looked exactly like the two that had been through it, and
		// the only way to tell was to open each one and find the field empty.
		//
		// Only for a lane whose work an agent does: 'todo' and 'backlog' declare
		// no output and would never light up anyway, but a hand-written lane may,
		// and the claim being made here is specifically that the agent has not
		// run.
		if l.Agentic && len(gate.OutputOwed(l, t)) > 0 {
			flags = append(flags, styAgentic.Render("◇ unworked"))
		}
	}
	// Somebody else wrote this ticket last. Several people and several agent
	// sessions write the same store, and a ticket that moved under you is the
	// one thing you want to know before touching it — updated-at said when,
	// never who. Your own changes are not marked: the marker is about the other
	// person, and one that fired on everything would be read as decoration.
	if !m.isMe(t.UpdatedBy) && strings.TrimSpace(t.UpdatedBy) != "" {
		flags = append(flags, styAsks.Render("✎ "+truncate(boardPeople.Load().Canonical(t.UpdatedBy), 10)))
	}
	// Written here, not yet on the remote. It is not an error and not a
	// conflict: the ticket is correct on this machine and has not left it, and
	// the next command with a route sends it. Saying so is what keeps the
	// offline case from looking like a lost write.
	if m.unsent[t.ID] {
		flags = append(flags, styMeta.Render("⇅ unsent"))
	}
	// Something was assigned to you, or handed over, about this ticket and has
	// not been looked at yet. The i list is where it is acked.
	if mark := m.inboxMarkFor(t.ID); mark != "" {
		flags = append(flags, mark)
	}
	if n, total := checklistProgress(t.PlanItems); total > 0 {
		flags = append(flags, styMeta.Render(fmt.Sprintf("Plan %d/%d", n, total)))
	}
	if n, total := checklistProgress(t.DoDItems); total > 0 {
		flags = append(flags, styMeta.Render(fmt.Sprintf("DoD %d/%d", n, total)))
	}
	if len(t.Commits) > 0 {
		flags = append(flags, styOK.Render(fmt.Sprintf("✓ %d", len(t.Commits))))
	}
	if t.ExecutedBy != "" {
		flags = append(flags, styAgentic.Render(truncate(t.ExecutedBy, 8)))
	}

	meta := m.handleStyle().Render(ticket.Handle(t.ID))
	if t.Assignee != "" {
		// Someone else's ticket is marked, not merely named: after a pull the
		// board can hold teammates' claims, and whose lane a card sits in is
		// exactly what you scan for before touching it. @ plus colour, so the
		// state never rests on colour alone.
		who := boardPeople.Load().Canonical(t.Assignee)
		if boardPeople.Load().Same(t.Assignee, m.me) {
			meta += styMeta.Render(" " + truncate(who, max(3, w-14)))
		} else {
			meta += styWarn.Render(" @" + truncate(who, max(3, w-15)))
		}
	}

	// The one-space inset lives inside the width budget: a line wider than w
	// wraps inside the card's box and breaks the three-content-row contract
	// cardHeight promises — unboxed cards used to hide this behind clampBlock.
	out := " " + title + "\n"
	out += " " + truncate(oneLine(meta), w-1) + "\n"
	if len(flags) > 0 {
		out += " " + truncate(oneLine(strings.Join(flags, " ")), w-1) + "\n"
	} else {
		out += "\n"
	}
	return out
}

// checklistProgress counts items that are no longer outstanding. An item in
// progress counts as unfinished and a superseded one counts as settled, matching
// the gate: the point of the counter is to show how much work is left, not how
// much has been started. Counting only ticks would leave a ticket that can be
// completed sitting at 4/5 for good.
func checklistProgress(items []ticket.DoDItem) (done, total int) {
	for _, it := range items {
		if it.Settled() {
			done++
		}
	}
	return done, len(items)
}

// renderChecklist prints one checklist with its state markers, arrowing the item
// being worked on. That arrow is the answer to "which step is the agent on",
// which is the question the board exists to make answerable at a glance.
func renderChecklist(b *strings.Builder, label string, items []ticket.DoDItem, width int) {
	if len(items) == 0 {
		return
	}
	done, total := checklistProgress(items)
	// The same two-column shape as every other field: label left, content
	// right, so the checklists read as fields of the ticket rather than as a
	// second document below it. The label line carries the progress count; the
	// items follow in the content column, keeping their state markers, the
	// arrow on the item being worked on, and the proof line under its item.
	//
	// A pane too narrow for the label column falls back to items at the left
	// edge — the column layout must never be the thing that pushes a line past
	// the pane, which is what the width guard below is for.
	itemCol := 13
	if width < 40 {
		itemCol = 0
	}
	pad := strings.Repeat(" ", itemCol)
	fmt.Fprintf(b, "\n%s %s\n", styMeta.Render(fmt.Sprintf("%-12s", label)),
		styLaneCount.Render(fmt.Sprintf("%d/%d", done, total)))
	for _, it := range items {
		lead, sty := "  ", styMeta
		switch it.State {
		case ticket.StateDoing:
			lead, sty = styDoing.Render("→ "), styDoing
		case ticket.StateDone:
			sty = styOK
		}
		fmt.Fprintf(b, "%s%s%s %s\n", pad, lead,
			sty.Render("["+it.State.Marker()+"]"), wrap(it.Text, max(1, width-itemCol-6), itemCol+6))
		if it.Proof != "" {
			fmt.Fprintf(b, "%s      %s\n", pad,
				styleLines(styMeta, wrap("proof: "+it.Proof, max(1, width-itemCol-13), itemCol+13)))
		}
	}
}

// renderBodySections renders what remains of the body — Options, Progress,
// and whatever headings a hand edit added — in the same two-column shape as
// every other field: the heading as the left label, its lines in the content
// column. Raw "## Heading" markdown between styled fields read as a second
// document glued below the ticket. A heading with nothing under it is skipped
// entirely; the seeded empty Progress section says nothing yet.
func renderBodySections(b *strings.Builder, body string, width int) {
	label := ""
	var content []string
	flush := func() {
		filled := false
		for _, l := range content {
			if strings.TrimSpace(l) != "" {
				filled = true
				break
			}
		}
		if !filled {
			// A heading saying more than a section's name is text of its own.
			if label != "" && !ticket.BareSectionName(label) {
				b.WriteString("\n" + styleLines(styMeta, wrap(strings.ToLower(label), width, 0)) + "\n")
			}
			label, content = "", nil
			return
		}
		b.WriteString("\n")
		first := true
		for _, l := range content {
			l = strings.TrimSpace(l)
			if l == "" {
				continue
			}
			// A bullet's dash is layout, not content, once the line sits in a
			// column of its own.
			l = strings.TrimPrefix(l, "- ")
			lead := strings.Repeat(" ", 13)
			if first {
				name := strings.ToLower(label)
				lead = styMeta.Render(fmt.Sprintf("%-12s", name)) + " "
				if lipgloss.Width(name) > 12 {
					// Wider than its column: a line of its own, or the text beside it overflows.
					lead = styleLines(styMeta, wrap(name, width, 0)) + "\n" + strings.Repeat(" ", 13)
				}
				first = false
			}
			b.WriteString(lead + wrap(l, max(10, width-14), 13) + "\n")
		}
		label, content = "", nil
	}
	for _, line := range strings.Split(body, "\n") {
		if heading, ok := ticket.HeadingText(line); ok {
			flush()
			label = heading
			continue
		}
		content = append(content, line)
	}
	flush()
}

// dropLeadingTitle removes the body's opening "# <title>" heading. Every new
// ticket's body starts with one (see ticket.NewBody), but the pane already
// names the ticket in its header — rendered raw it reads as a mystery section
// between the checklists and the notes.
func dropLeadingTitle(rest string) string {
	lines := strings.Split(rest, "\n")
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "# ") {
			return strings.TrimLeft(strings.Join(lines[i+1:], "\n"), "\n")
		}
		break
	}
	return rest
}

// boardProjectLine is a single line of numbered board names above the
// columns, so 1-9 means the same board here as in the compact view. The board
// has far less spare room than the compact view's own banner, so a line that
// does not fit is dropped entirely rather than wrapped — a wrapped second line
// would misalign the bordered columns drawn under it.
func (m *Model) boardProjectLine() string {
	if len(m.projects) < 2 {
		return ""
	}
	line := strings.Join(m.projectTabs(), styBar.Render("  │  "))
	// Truncated rather than dropped: a narrow terminal used to hide the whole
	// line, so the boards — and which one you are in — silently disappeared
	// instead of merely being cut short.
	return truncate(line, m.width)
}

func (m *Model) header() string {
	// The board's name is dropped when the project line below already carries it,
	// marked and in first position: the same word twice on two consecutive lines
	// is noise. With a single recorded board that line does not render, so the
	// name stays here rather than disappearing entirely.
	var left string
	if m.boardProjectLine() == "" {
		name := "jaira"
		if root := m.store.Root; root != "" {
			parts := strings.Split(root, string(os.PathSeparator))
			name = parts[len(parts)-1]
		}
		left = styLaneTitle.Render(name)
	}
	if m.boardName != "" {
		left += styMeta.Render("   board: " + m.boardName)
	}
	if m.filter != "" {
		// As typed, not %q: a filter quotes names with a space in them, and
		// %q would print those quotes back escaped.
		left += styMeta.Render("   filter: " + m.filter)
	}
	total := 0
	for _, c := range m.cols {
		total += len(c.tickets) - c.filed
	}
	tickets := styMeta.Render(fmt.Sprintf("%d tickets", total))
	right := tickets + "   " + m.commsBlock()
	gap := m.width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		right = tickets + "   " + m.commsBlockShort()
		gap = m.width - lipgloss.Width(left) - lipgloss.Width(right)
	}
	if gap < 1 {
		gap = 1
	}
	if lipgloss.Width(left)+lipgloss.Width(right)+1 > m.width {
		return truncate(left, m.width)
	}
	return left + strings.Repeat(" ", gap) + right
}

func (m *Model) statusBar() string {
	if m.mode == modeMove {
		var parts []string
		for i, l := range m.moveLanes.Lanes {
			label := l.Name
			if i == m.moveTarget {
				label = stySelected.Render("[" + label + "]")
			} else {
				label = styMeta.Render(label)
			}
			parts = append(parts, label)
		}
		// The picked lane stays on the line, whatever has to go in front of it.
		what, first := "move "+ticket.Handle(m.moving.ID)+" to: ", 0
		for first < m.moveTarget && lipgloss.Width(what+strings.Join(parts[first:m.moveTarget+1], " ")) >= m.width {
			first++
		}
		return truncate(what+strings.Join(parts[first:], " "), m.width)
	}
	if m.mode == modeFilter {
		return truncate(styHelpKey.Render("/")+m.input+stySelected.Render("▏"), m.width)
	}
	if m.mode == modeCreate {
		return truncate(styHelpKey.Render("new: ")+m.input+stySelected.Render("▏"), m.width)
	}
	if m.mode == modeSendBack {
		return truncate(m.sendBackPrompt(), m.width)
	}

	// Hints are dropped from the right as the terminal narrows, rather than
	// letting the bar wrap and push the board off-screen.
	// "m move" rather than "m lane": the key moves the ticket, and calling it
	// after its destination read as if m selected a lane to look at.
	keys := []string{"enter open", "l links", "t tags", "u users", "M milestones", "L roadmap", "n new", "m move", "H hand over", "T take over", "S settings", "/ filter", "? help", "q quit"}
	prefix := ""
	if len(m.warnings) > 0 {
		prefix += styWarn.Render(fmt.Sprintf("⚠ %d ", len(m.warnings)))
	}
	// Something arrived while you were looking at something else.
	var news []string
	if line := m.flashLine(); lipgloss.Width(line) > m.width/2 {
		// Lines of its own: beside it the hints would wrap into a narrow column.
		news = strings.Split(styledWrap(styAsks, "● "+line, max(1, m.width-2), 2), "\n")
	} else if line != "" {
		prefix += styAsks.Render("● " + line + " ")
	}
	// Finished tickets waiting to be filed. The board says how many and which
	// command cuts them; it never files anything itself, because filing is a
	// statement about bookkeeping that somebody makes days after the work — and
	// a board that decided it for them once swept forty-nine people's tickets
	// into one commit.
	if n := m.readyToFile(); n > 0 {
		prefix += styMeta.Render(fmt.Sprintf("⌸ %d to file: %s ", n, fileCommand))
	}

	// Wrapped, never dropped: a key the bar has no room for is a key the reader
	// does not know exists. renderBoard measures this bar and gives the columns
	// whatever height is left.
	lines := wrapHints(keys, max(1, m.width-lipgloss.Width(prefix)))
	for i, l := range lines {
		if i == 0 {
			lines[i] = prefix + styMeta.Render(l)
		} else {
			lines[i] = styMeta.Render(l)
		}
	}
	for _, warn := range []string{m.refused, m.notFetchedLine()} {
		// A line of its own: it stays until it is dealt with.
		if warn != "" {
			lines = append([]string{truncate(styWarn.Render("⚠ "+warn), m.width)}, lines...)
		}
	}
	return strings.Join(append(news, lines...), "\n")
}

// renderDetail draws the open ticket at the full width of the terminal.
func (m *Model) renderDetail() string {
	if m.detail == nil {
		return m.renderBoard()
	}
	hint := m.detailHints(m.detail) + " · esc back"
	if m.diffPaneShown() {
		m.loadDiff(m.detail)
		return m.withDiff(m.detailBody(m.detail, m.diffLeft()), hint)
	}
	return m.clipToWindow(m.detailBody(m.detail, max(20, m.width)), hint)
}

// renderDelete keeps the ticket on screen while its handle is typed back. What
// is about to be destroyed stays in front of the person destroying it.
func (m *Model) renderDelete() string {
	if m.detail == nil {
		return m.renderBoard()
	}
	handle := ticket.Handle(m.detail.ID)
	prompt := styWarn.Render("delete "+handle+" — type the handle: ") + m.input + stySelected.Render("▏")
	return m.clipToWindow(m.detailBody(m.detail, max(20, m.width)), prompt+" · esc cancel")
}

// detailHints names the actions an open ticket offers. Basic movement (arrows,
// jk, paging) is deliberately not listed: the footer names actions, the help
// screen teaches movement. b appears only when there is a blocker to jump to.
func (m *Model) detailHints(t *ticket.Ticket) string {
	hint := "e fields · E editor · y copy id · m move · H hand over · T take over · l links · n follow-up · R reject · X delete"
	if m.waitsHere(t) {
		hint = askWords(t).hint + " · " + hint
	}
	if len(t.BlockedBy) > 0 {
		hint += " · b blocked-by"
	}
	return hint
}

// declaredField pairs the label a pane prints with the ticket field behind it,
// so the renderer can ask which lane still owes the field as well as print its
// value.
type declaredField struct{ label, field, value string }

// labelPad lays out the label column. The shipped fields all fit in twelve
// columns, but a lane may declare a key of its own that does not, and assuming
// twelve for it pushes the value past the pane edge — so the text budget is
// measured from the label actually printed.
func labelPad(label string) (string, int) {
	pad := fmt.Sprintf("%-12s", label)
	return pad, lipgloss.Width(pad) + 1
}

// fieldRow prints one label-and-value row at a pane width. Like row and the
// sign-off section it keeps the author's own line breaks (wrapField), so a
// lane field written as steps reads as steps here too.
func fieldRow(b *strings.Builder, label, text string, width int) {
	pad, indent := labelPad(label)
	fmt.Fprintf(b, "%s %s\n", styMeta.Render(pad), wrapField(text, max(10, width-indent-1), indent))
}

// sourced prefixes a filled declared value with the lane that declares the
// field — "(critique) none" — so a filled field says where its value comes
// from the way an empty one says who owes it. goal is exempt: it is a base
// field the creator writes at capture (a brainstorm lane only sometimes),
// and a label there would claim a provenance the file does not carry.
func sourced(srcs map[string][]string, field, value string) string {
	if field == ticket.FieldGoal {
		return value
	}
	if ls := srcs[field]; len(ls) > 0 {
		return "(" + strings.Join(ls, "/") + ") " + value
	}
	return value
}

// owedRow stands in for a declared field nobody has filled in yet: the label
// column keeps its place in the reading order and the value names the lane
// that owes it. One function so the wording is identical on every screen that
// shows a ticket's fields.
//
// The wrapped text is styled line by line, per styleLines' comment: styling
// the block as one string pads every line to the widest, and a padded line
// printed after the label column overshoots the pane.
func owedRow(b *strings.Builder, label, lane string, width int) {
	pad, indent := labelPad(label)
	fmt.Fprintf(b, "%s %s\n", styMeta.Render(pad),
		styleLines(styMeta, wrap("— owed by "+lane, max(10, width-indent-1), indent)))
}

// fieldsWithTheirOwnRow are the fields this pane already has a place for: the
// base rows, the Outcome and Review groups, the checklists, the commit list.
// The catch-all below skips them rather than printing a second copy.
//
// plan and diff are in here for a different reason than the rest: they are not
// frontmatter values at all — plan is a body checklist and diff is assembled
// from the commit list — so a label-and-value row could only ever be a worse
// version of what the checklist and the Commits block already show.
var fieldsWithTheirOwnRow = map[string]bool{
	ticket.FieldID: true, ticket.FieldTitle: true, ticket.FieldStatus: true,
	ticket.FieldReady: true, ticket.FieldCreator: true, ticket.FieldAssignee: true,
	ticket.FieldExecutedBy: true, ticket.FieldModelTier: true,
	ticket.FieldCreatedAt: true, ticket.FieldUpdatedAt: true, ticket.FieldUpdatedBy: true,
	ticket.FieldClaimedBy: true, ticket.FieldClaimedAt: true,
	ticket.FieldGoal: true, ticket.FieldContext: true, ticket.FieldDoD: true,
	ticket.FieldBlockedBy: true, ticket.FieldBlockedReason: true, ticket.FieldTags: true,
	ticket.FieldFollows: true, ticket.FieldCommits: true, ticket.FieldQuestion: true,
	ticket.FieldMode:        true,
	ticket.FieldExternal:    true,
	ticket.FieldOutcomeWhat: true, ticket.FieldOutcomeWhy: true, ticket.FieldOutcomeResolves: true,
	ticket.FieldReviewSummary: true, ticket.FieldReviewGaps: true,
	ticket.FieldReviewVerdict: true, ticket.FieldReviewCheck: true,
	"plan": true, "diff": true,
}

// laneFields lists the fields installed lanes declare that no row above
// accounts for — a board that installs a lane producing a field of its own
// (a secrets scan, a changelog writer) would otherwise have a debt the gate
// enforces and no screen shows, which is the whole gap this pane closes.
//
// The order is the board's: lanes in display order, each lane's own
// output-produces order within that, never the owed map's iteration order,
// so the pane does not reshuffle itself between renders. A field is listed
// when the ticket carries a value for it or a lane still owes it; a field
// every declaring lane has been opted out of is listed by neither, the same
// way the gate does not ask for it.
//
// The label is the key itself. Turning keys into prose labels is the schema
// grammar's job, not this pane's, and a wrong guess at a label is worse here
// than a key a reader can grep for.
func (m *Model) laneFields(t *ticket.Ticket, owed map[string]string) []declaredField {
	var out []declaredField
	emitted := map[string]bool{}
	for _, l := range m.lanesShown(t).Lanes {
		for _, f := range l.OutputProduces {
			if fieldsWithTheirOwnRow[f] || emitted[f] {
				continue
			}
			v := ""
			// An unmodelled field lives only in the document, and a ticket
			// built in memory rather than loaded from disk has none.
			if d := t.Doc(); d != nil {
				if got, _, err := d.Scalar(f); err == nil {
					v = got
				}
			}
			// Empty and owed by a lane further along: leave it to that lane's
			// turn, so the row appears where the board puts the debt.
			if strings.TrimSpace(v) == "" && owed[f] != l.ID {
				continue
			}
			emitted[f] = true
			out = append(out, declaredField{f, f, v})
		}
	}
	return out
}

// wrapField wraps one field value for the label-column layout, keeping the
// author's own line breaks: a field written as numbered steps (review-check)
// renders one step per line instead of a flattened paragraph (Berk, 03.09.).
// A single-line value passes through wrap unchanged.
func wrapField(v string, width, indent int) string {
	lines := strings.Split(v, "\n")
	if len(lines) == 1 {
		return wrap(v, width, indent)
	}
	out := make([]string, 0, len(lines))
	for _, l := range lines {
		out = append(out, wrap(l, width, indent))
	}
	return strings.Join(out, "\n"+strings.Repeat(" ", indent))
}

// oneStepPerLine lays a review-check written inline ("1. a  2. b  3. c") out one
// step per line. The stored field is not rewritten; this only changes how it is
// shown. Text that already has line breaks, or does not start at step 1, is
// returned as it is. A step is split where the next number in sequence follows
// as " N. "; a step whose own text contains that is split there too, so such a
// check has to be written one step per line.
func oneStepPerLine(s string) string {
	s = strings.TrimSpace(s)
	if strings.Contains(s, "\n") || !strings.HasPrefix(s, "1. ") {
		return s
	}
	var out []string
	rest := s
	for n := 2; ; n++ {
		i := strings.Index(rest, fmt.Sprintf(" %d. ", n))
		if i < 0 {
			break
		}
		out = append(out, strings.TrimSpace(rest[:i]))
		rest = rest[i+1:]
	}
	out = append(out, strings.TrimSpace(rest))
	return strings.Join(out, "\n")
}

// detailBody builds an open ticket's content at a given width, so the same
// rendering serves the full screen and one half of the split follow-up view.
func (m *Model) detailBody(t *ticket.Ticket, width int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s  %s\n", m.handleStyle().Render(ticket.Handle(t.ID)), styleLines(styLaneTitle, wrap(t.Title, max(10, width-8), 8)))
	b.WriteString(styBar.Render(strings.Repeat("─", max(1, width))) + "\n")

	row := func(k, v string) {
		if strings.TrimSpace(v) == "" {
			return
		}
		fmt.Fprintf(&b, "%s %s\n", styMeta.Render(fmt.Sprintf("%-12s", k)), wrapField(v, max(10, width-14), 13))
	}
	lanes := m.lanesShown(t)
	owed := gate.OwedBy(lanes, t)
	srcs := gate.DeclaredBy(lanes)
	declared := func(f declaredField) {
		if strings.TrimSpace(f.value) != "" {
			row(f.label, sourced(srcs, f.field, f.value))
			return
		}
		if l, ok := owed[f.field]; ok {
			owedRow(&b, f.label, l, width)
		}
	}
	// On a ticket waiting on a person, the check is what they do first, so it
	// opens the pane, above the identity rows. Only there: on other lanes the
	// check stays in the Review group after the verdict.
	l, onHuman := lanes.Get(t.Status)
	onHuman = onHuman && (l.RequiresQuestion || l.RequiresHumanExit)
	if onHuman {
		declared(declaredField{"try it", ticket.FieldReviewCheck, oneStepPerLine(t.ReviewCheck)})
	}
	if m.copied {
		row("id", t.ID+styOK.Render("  copied"))
	} else {
		row("id", t.ID)
	}
	if l, ok := lanes.Get(t.Status); ok && l.RequiresQuestion {
		row("lane", t.Status+"  "+styAsks.Render(askWords(t).ticket))
	} else if ok && l.RequiresHumanExit {
		row("lane", t.Status+styReview.Render("  ◆ waiting on your sign-off"))
	} else {
		row("lane", t.Status)
	}
	assignee := boardPeople.Load().Canonical(t.Assignee)
	if from := boardPeople.Load().Handed(t.AssignedBy, t.Assignee); from != "" {
		assignee = from
	}
	row("assignee", assignee)
	row("message", t.HandedMessage(boardPeople.Load().Canonical))
	row("creator", boardPeople.Load().Canonical(t.Creator))
	// A ticket that sat in a lane for three weeks and one touched an hour ago look
	// identical without this. The board is read to answer "where does this stand",
	// and how long it has stood there is part of that answer — especially for a
	// thought captured in one session and picked up in another.
	row("when", timespan(t.CreatedAt, t.UpdatedAt))
	row("executed-by", t.ExecutedBy)
	row("tier", t.ModelTier)
	// Next to the tier, for the reason the tier has a row: both say how the
	// ticket is worked rather than what it says. Without it the mode is
	// writable from this pane's editor and readable only in --json.
	row("mode", t.Mode)
	if !t.AcceptedAway.IsZero() {
		row("accepted", ticket.AcceptedAwayText+", "+t.AcceptedAway.Local().Format("2006-01-02 15:04"))
	}
	if t.Bugfix() {
		row("short path", t.ShortPath+": "+t.ShortPathWhy)
		row("unchecked", strings.Join(lanes.NotChecked(t), ", "))
		row("red test", t.RedTest)
	}
	// A base row, shown whenever the ticket carries tags: what subject a ticket
	// belongs to is read as often as who owns it, and a tag nothing displays is
	// a tag nobody reuses. Plain text, not coloured — the colours in .jaira/tags
	// exist for 'jaira tags', and styling a wrapped block after a label column
	// pads every line to the widest and overshoots the pane (see styleLines).
	row("tags", strings.Join(t.Tags, " "))
	// The identity rows above stay tight; the prose fields below each get a
	// blank line, because two wrapped paragraphs with no gap between them read
	// as one — which field a sentence belongs to should not need re-reading.
	prose := func(k, v string) {
		if strings.TrimSpace(v) == "" {
			return
		}
		b.WriteString("\n")
		row(k, v)
	}
	// A field an installed lane declares it produces belongs to this ticket
	// whether or not anyone has filled it in yet, and an empty one is a debt.
	// Suppressing it made a ticket that reached review unworked look exactly
	// like one that had been through every lane — nothing on the screen said
	// what was owed, which is the first thing a reviewer needs to know.
	// A group appears when any of its fields carries something to show: a
	// value, or a debt.
	shown := func(fs []declaredField) bool {
		for _, f := range fs {
			if strings.TrimSpace(f.value) != "" {
				return true
			}
			if _, ok := owed[f.field]; ok {
				return true
			}
		}
		return false
	}
	// The same, in the prose rhythm: the blank line is written only when the
	// row itself will be, or an unowed empty field leaves a gap behind.
	declaredProse := func(f declaredField) {
		if !shown([]declaredField{f}) {
			return
		}
		b.WriteString("\n")
		declared(f)
	}
	// The goal is a declared field like any other — a brainstorm lane produces
	// it — so it goes through declared rather than prose: on a ticket that
	// opted into brainstorming and has no goal, the debt is exactly what the
	// row is for, and prose would suppress it as before.
	declaredProse(declaredField{"goal", ticket.FieldGoal, t.Goal})
	prose("context", t.Context)
	// The checklist below carries the same label; showing the one-line scalar
	// too would print "done when" twice for every ticket that has both.
	if len(t.DoDItems) == 0 {
		prose("done when", t.DoD)
	}
	if len(t.BlockedBy) > 0 {
		var hs []string
		for _, d := range t.BlockedBy {
			hs = append(hs, ticket.Handle(d))
		}
		prose("blocked by", strings.Join(hs, ", "))
	}
	if t.Follows != "" {
		prose("follows", ticket.Handle(t.Follows))
	}
	// Shown only while the ticket is parked, same as the CLI: a stale reason
	// rendered on an active ticket reads as its current state.
	if l, ok := lanes.Get(t.Status); ok && l.RequiresBlockedReason {
		prose("waiting on", t.BlockedReason)
	}
	prose(askWords(t).row, t.Question)

	outcome := []declaredField{
		{"what", ticket.FieldOutcomeWhat, t.Outcome.What},
		{"why", ticket.FieldOutcomeWhy, t.Outcome.Why},
		{"resolves", ticket.FieldOutcomeResolves, t.Outcome.Resolves},
	}
	review := []declaredField{
		{"summary", ticket.FieldReviewSummary, t.ReviewSummary},
		{"gaps", ticket.FieldReviewGaps, t.ReviewGaps},
		{"verdict", ticket.FieldReviewVerdict, t.ReviewVerdict},
	}
	if !onHuman {
		review = append(review, declaredField{"check", ticket.FieldReviewCheck, t.ReviewCheck})
	}
	if shown(outcome) {
		b.WriteString("\n" + styLaneTitle.Render("Outcome") + "\n")
		for _, f := range outcome {
			declared(f)
		}
	}
	if shown(review) {
		b.WriteString("\n" + styLaneTitle.Render("Review") + "\n")
		for _, f := range review {
			declared(f)
		}
	}
	if fs := m.laneFields(t, owed); len(fs) > 0 {
		b.WriteString("\n" + styLaneTitle.Render("Lane fields") + "\n")
		for _, f := range fs {
			if strings.TrimSpace(f.value) != "" {
				fieldRow(&b, f.label, sourced(srcs, f.field, f.value), width)
				continue
			}
			owedRow(&b, f.label, owed[f.field], width)
		}
	}
	if len(t.Commits) > 0 {
		b.WriteString("\n" + styLaneTitle.Render("Commits") + "\n")
		if stat, err := (&gitStat{root: m.store.Root}).of(t.Commits); err == nil && stat != "" {
			b.WriteString(styMeta.Render(wrapLines(stat, max(10, width))) + "\n")
		} else {
			row("commits", strings.Join(t.Commits, " "))
		}
	}
	if miss := missing(t); len(miss) > 0 {
		b.WriteString("\n" + styWarn.Render(wrap("Before this can start: "+strings.Join(miss, ", "), max(10, width), 0)) + "\n")
	}
	renderChecklist(&b, "plan", t.PlanItems, width)
	renderChecklist(&b, "done when", t.DoDItems, width)
	renderChecklist(&b, "after done", t.AfterDoneItems, width)

	renderBodySections(&b, dropLeadingTitle(ticket.StripChecklistSections(t.Body)), width)
	return b.String()
}

// clipPane clips one pane of the split to a fixed height, clamping the scroll it
// is handed and padding short content so two panes joined side by side keep
// their rows lined up. It returns the clamped scroll, because only the renderer
// knows how long the content came out. The last row is spent saying how much is
// below rather than showing one more line of it — nothing off-screen goes
// unnamed here either.
// The block comes out exactly width x height, for the reason clampBlock spells
// out: a sized lipgloss style wraps overlong lines onto extra rows and pads
// without clipping, so a pane that is not already the right shape silently
// changes the shape of the layout around it.
func clipPane(content string, width, height, scroll int) (string, int) {
	lines := strings.Split(strings.TrimRight(content, "\n"), "\n")
	height = max(1, height)
	if scroll > len(lines)-height {
		scroll = len(lines) - height
	}
	if scroll < 0 {
		scroll = 0
	}
	out := make([]string, 0, height)
	if len(lines) > scroll+height {
		end := scroll + height - 1
		out = append(out, lines[scroll:end]...)
		out = append(out, styMeta.Render(fmt.Sprintf(" +%d more", len(lines)-end)))
	} else {
		out = append(out, lines[scroll:min(len(lines), scroll+height)]...)
	}
	for len(out) < height {
		out = append(out, "")
	}
	// Every row is cut and then padded to exactly width, so the block is a true
	// rectangle and the border drawn around it cannot be ragged.
	for i, l := range out {
		l = truncate(l, width)
		if pad := width - lipgloss.Width(l); pad > 0 {
			l += strings.Repeat(" ", pad)
		}
		out[i] = l
	}
	return strings.Join(out, "\n"), scroll
}

// clipToWindow clips an open ticket's content to the terminal, applying and
// clamping the scroll offset, and appends the footer hint — prefixed with how
// much is hidden below, so a short terminal never silently swallows the rest.
// The content of an open ticket has no upper bound in length; rendering it
// whole pushed the handle, the title and the goal off the top of the terminal
// with no key that could bring them back. The offset is clamped here rather
// than in the key handler because only the renderer knows how long the content
// came out.
func (m *Model) clipToWindow(content, hint string) string {
	lines := strings.Split(strings.TrimRight(content, "\n"), "\n")
	// The footer wraps rather than truncates — a key the terminal is too narrow
	// to show is a key the reader does not know exists — so the space reserved
	// for it is however many lines it needs, plus the blank line above it.
	width := max(1, m.width)
	items := strings.Split(hint, " · ")
	footer := wrapHints(items, width)
	visible := max(1, m.height-1-len(footer))

	// The scroll range is defined against the plain footer: at the very bottom
	// nothing is hidden below, so nothing extra is in the footer there.
	if m.detailScroll > len(lines)-visible {
		m.detailScroll = len(lines) - visible
	}
	if m.detailScroll < 0 {
		m.detailScroll = 0
	}
	end := min(len(lines), m.detailScroll+visible)

	if end < len(lines) {
		// Something is hidden below, so the footer leads with how much. The
		// extra item can wrap the footer onto one more line, which shrinks the
		// window again — one recomputation settles it, and the count is written
		// against the window actually shown.
		for range 2 {
			more := fmt.Sprintf("+%d more", len(lines)-end)
			footer = wrapHints(append([]string{more}, items...), width)
			visible = max(1, m.height-1-len(footer))
			end = min(len(lines), m.detailScroll+visible)
		}
	}
	var b strings.Builder
	b.WriteString(strings.Join(lines[m.detailScroll:end], "\n") + "\n")
	for _, l := range footer {
		b.WriteString("\n" + styMeta.Render(l))
	}
	return b.String()
}

// wrapHints lays key hints into as many lines as the width needs, breaking at
// the " · " separators, so a narrow terminal shows every key instead of
// silently dropping or truncating the tail.
func wrapHints(items []string, width int) []string {
	var lines []string
	cur := ""
	for _, it := range items {
		if it == "" {
			continue
		}
		cand := it
		if cur != "" {
			cand = cur + " · " + it
		}
		if cur != "" && lipgloss.Width(cand) > width {
			lines = append(lines, cur)
			cur = it
			continue
		}
		cur = cand
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	return lines
}

type gitStat struct{ root string }

func (g *gitStat) of(shas []string) (string, error) {
	// Every sha, not the first: the heading over this block says "Commits",
	// and a five-commit ticket whose stat shows one misrepresents the change
	// more politely than the plain sha list ever would.
	// Only commit ids reach git: commits: is hand-editable, and an entry such
	// as "--output=<path>" would be read as an option (see gitrepo.IsSHA).
	// A commit recorded from a second repository ("<repo>@<sha>") is not in
	// this git; it is named after the stat, so a ticket with local commits too
	// does not show it as having none there.
	args := []string{"-C", g.root, "show", "--stat=120", "--format=%h %s"}
	n := len(args)
	var elsewhere []string
	for _, sha := range shas {
		if gitrepo.IsSHA(sha) {
			args = append(args, sha)
		} else if name, _, ok := gitrepo.ForeignCommit(sha); ok {
			elsewhere = append(elsewhere, sha+"  (in repository "+name+")")
		}
	}
	var stat string
	if len(args) > n {
		out, err := exec.Command("git", args...).Output()
		if err != nil {
			return "", err
		}
		stat = strings.TrimRight(string(out), "\n")
	}
	return strings.Join(slices.DeleteFunc(append([]string{stat}, elsewhere...), func(s string) bool { return s == "" }), "\n"), nil
}

// colorizeDiff highlights a patch without pulling in a syntax-highlighting
// dependency: for a diff, the leading character carries all the meaning.

func (m *Model) renderMessage() string {
	style := styOK
	label := "note"
	if m.isErr {
		style, label = styErr, "refused"
	}
	var b strings.Builder
	b.WriteString(style.Render(strings.ToUpper(label)) + "\n\n")
	b.WriteString(wrapLines(m.message, max(10, m.width-2)) + "\n\n")
	switch {
	case m.pending == nil:
		b.WriteString(styMeta.Render("esc dismiss"))
	case m.pending.confirm:
		b.WriteString(styMeta.Render("y override · n cancel"))
	default:
		b.WriteString(styMeta.Render("f override · esc dismiss"))
	}
	return b.String()
}

// renderLegend maps every tag in use on the board to the swatch its cards are
// boxed in. A tag with no registry colour still gets a line — it is real, it
// just gets the neutral frame on the card and no swatch here, matching
// renderCardBlock.
func (m *Model) renderLegend() string {
	var b strings.Builder
	b.WriteString(styLaneTitle.Render("Tags") + "\n")
	b.WriteString(styBar.Render(strings.Repeat("─", min(m.width, 40))) + "\n\n")
	tags := m.activeTags()
	if len(tags) == 0 {
		b.WriteString(styMeta.Render("No tags on this board.") + "\n")
	}
	for _, name := range tags {
		if c, ok := m.tags.Colour(name); ok {
			b.WriteString(swatch(c) + " " + name + "\n")
		} else {
			b.WriteString(styMeta.Render("· "+name+" (no colour)") + "\n")
		}
	}
	for _, l := range wrapHints([]string{"esc close", "t close"}, max(1, m.width)) {
		b.WriteString("\n" + styMeta.Render(l))
	}
	return b.String()
}

// swatch is the coloured block a legend and a picker put in front of a name.
// One expression rather than two: the mark is what ties a list entry to the
// cell painted on a card, and two spellings of it drift apart.
func swatch(colour int) string {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(strconv.Itoa(colour))).Render("■")
}

// milestoneMark is a milestone's swatch in a list, and a dim dot for one with
// no colour or one gone since the list was built.
func milestoneMark(ms *milestone.Milestone) string {
	if ms == nil || !ms.HasColour() {
		return styMeta.Render("·")
	}
	return swatch(ms.Colour)
}

// renderMilestones is the picker behind M: the board's rounds of work, each in
// the colour it paints on the right edge of its cards, so the list and the
// board read as the same thing.
func (m *Model) renderMilestones() string {
	var b strings.Builder
	b.WriteString(styLaneTitle.Render("Milestones") + "\n")
	b.WriteString(styBar.Render(strings.Repeat("─", min(m.width, 40))) + "\n\n")
	if len(m.milestones) == 0 {
		b.WriteString(styMeta.Render("No milestones on this board.") + "\n")
	}
	labels := milestone.Labels(m.milestones)
	for i, ms := range m.milestones {
		marker := "  "
		name := labels[ms.ID]
		if i == m.pick.idx {
			marker = stySelected.Render("▌ ")
			name = stySelected.Render(name)
		}
		count := styMeta.Render(fmt.Sprintf("  %d", len(ms.Members())))
		if m.isTwin(ms.ID) {
			count += styWarn.Render(" ⚠ same name")
		}
		b.WriteString(marker + m.tickMark(labels[ms.ID]) + " " + milestoneMark(ms) + " " + name + count + "\n")
	}
	for _, l := range wrapHints([]string{"space tick", "enter show only the ticked", "x show everything again", "esc close"}, max(1, m.width)) {
		b.WriteString("\n" + styMeta.Render(l))
	}
	return b.String()
}

func (m *Model) renderProjects() string {
	var b strings.Builder
	b.WriteString(styLaneTitle.Render("Switch board") + "\n")
	b.WriteString(styBar.Render(strings.Repeat("─", min(m.width, 78))) + "\n\n")
	for i, p := range m.projects {
		marker := "  "
		name := p.Name
		if i == m.projIdx {
			marker = stySelected.Render("▌ ")
			name = stySelected.Render(name)
		}
		cur := ""
		if p.Root == m.projectRoot {
			cur = styMeta.Render("  (current)")
		}
		b.WriteString(marker + name + cur + "\n")
		b.WriteString("    " + styleLines(styMeta, wrap(p.Root, max(10, m.width-6), 4)) + "\n")
	}
	for _, l := range wrapHints([]string{"enter switch", "x remove a board", "esc back"}, max(1, m.width)) {
		b.WriteString("\n" + styMeta.Render(l))
	}
	return b.String()
}

func (m *Model) renderHelp() string {
	var b strings.Builder
	b.WriteString(styLaneTitle.Render("jaira") + "\n")
	b.WriteString(styBar.Render(strings.Repeat("─", min(m.width, 78))) + "\n\n")

	sections := []struct {
		name string
		keys [][2]string
	}{
		{"Move around", [][2]string{
			{"← →", "previous / next lane"},
			{"j k ↓ ↑", "previous / next card"},
			{"g G", "first / last card in lane"},
			{"q", "one page back, to where esc goes; on the board: back to the launcher, or quit; in a text field q is a letter"},
		}},
		{"Look at things", [][2]string{
			{"enter", "open the selected ticket"},
			{"↓ ↑", "scroll an open ticket; jk jump to the next/previous one"},
			{"b", "open the ticket this one is blocked by (follow the chain)"},
			{"l", "every ticket linked to this one, logbook and archive included"},
			{"/", "filter as you type; key:value narrows to one field, spaces combine, a comma means or, \"quotes\" keep words together"},
			{"M", "narrow the board to some milestones: space ticks them, enter applies (x there shows everything again)"},
			{"u", "narrow the board to some people: space ticks them, enter applies (x there shows everyone)"},
			{"esc", "clear the filter"},
			{"y", "copy the full ticket id (detail pane)"},
			{"z", "draw lanes with no tickets thin and skip them with ←/→ (on by default; press again to widen them)"},
			{"c", "stop or start the band running round the cards being worked on"},
			{"L", "the milestone roadmap (its keys are further down)"},
			{"i", "Comms: notifications (N) and chats (C), counted until selected; enter opens or unfolds, m opens a named ticket, x deletes, esc closes"},
		}},
		{"Change things", [][2]string{
			{"n", "create a ticket, then fill it in straight away"},
			{"n", "on an open ticket: write its follow-up beside it (esc discards)"},
			{"tab", "in that split: the other pane; shift+↓↑ scrolls the left one"},
			{"e", "edit fields in the detail pane (enter newline, ctrl+s save)"},
			{"E", "open the ticket body and checklists in $EDITOR"},
			{"a f", "accept, or raise a follow-up (on a ticket awaiting sign-off)"},
			{"a", "on a ticket in a lane that asks you: answer its question, report its task as done or confirm its information; it goes back to the lane it came from"},
			{"m", "move the selected ticket to another lane"},
			{"H T", "hand the ticket over to a person, or take it over; with a message for them, if you like"},
			{"f", "override a move the gate refused, after confirming with y"},
			{"x R", "archive the selected ticket; R: a window asks, then rejects it with a reason (restore brings either back)"},
			{"X", "on an open ticket: delete its file, after typing the handle back"},
			{"r", "reload from disk now"},
			{"p b ⇧↓↑", "switch to another board; b: this repository's boards, space marks one active; shift+↓↑: next / previous active one"},
			{"x", "in that list: remove a board, choosing what goes (default no)"},
			{"S", "settings: lanes (read a prompt, use it, publish it), the default board, days of logbook and of notifications, folding empty lanes"},
		}},
		{"Compact view", [][2]string{
			{"v", "the whole flow at a glance, agents counted per step"},
			{"q esc", "leave it, as q leaves the board"},
			{"enter", "open the highlighted step: one lane, filling the screen"},
			{"h l ← →", "in that view, next / previous lane, without leaving it"},
			{"q esc v", "back to the compact view"},
		}},
	}
	for _, s := range sections {
		b.WriteString(styLaneTitle.Render(s.name) + "\n")
		for _, k := range s.keys {
			// Wrapped to the terminal rather than left to run past it. The
			// clamp in View would otherwise cut these descriptions off, and a
			// key whose explanation ends mid-sentence teaches nothing.
			fmt.Fprintf(&b, "  %s  %s\n", styHelpKey.Render(fmt.Sprintf("%-9s", k[0])),
				styledWrap(styMeta, k[1], max(9, m.width-15), 13))
		}
		b.WriteString("\n")
	}

	// The marks a card can carry. They are the board's whole vocabulary for
	// state — every one of them is a glyph plus a word, never colour alone —
	// and until now the only place that explained them was the source. Styled
	// exactly as the cards style them, so this reads as a key to the board
	// rather than as a list of names for things.
	b.WriteString(styLaneTitle.Render("What a card can say") + "\n")
	for _, k := range [][2]string{
		{styWarn.Render("○ spec"), "not specified enough to leave the backlog"},
		{styErr.Render("■ blocked"), "waiting on a ticket that is not done"},
		{styAsks.Render("▲ asks"), "a question is waiting for you to answer it"},
		{styAsks.Render("▲ to do"), "a task is waiting for you to do it and report it done"},
		{styAsks.Render("▲ to note"), "an information is waiting for you to confirm that you read it"},
		{styReview.Render("◆ sign off"), "finished work waiting for a person to accept it"},
		{styAgentic.Render("◇ unworked"), "its lane has not produced what it declares yet"},
		{styWarn.Render("» bugfix"), "on the short path: fewer checks, the details name them"},
		{styAsks.Render("⚑ teamlead"), ticket.AcceptedAwayText},
		{styAsks.Render("✎ name"), "somebody else wrote this ticket last"},
		{styMeta.Render("Plan 2/5"), "checklist progress: settled steps of the plan"},
		{styMeta.Render("DoD 2/5"), "the same for the definition of done; [-] counts as settled"},
		{styOK.Render("✓ 3"), "commits recorded on the ticket"},
		{styAgentic.Render("sonnet"), "the model that last ran a lane on it"},
		{styMeta.Render("@name"), "who owns the outcome"},
		{styOK.Render("⎙ filed 4 Oct"), "in the logbook, filed that day: read-only, 'jaira restore' brings it back"},
		{snakeLegend(snakeAgent, "▬") + snakeLegend(snakeReview, "▬") + snakeLegend(snakeHuman, "▬") + " worked", "a band runs round the card: an agent works it, a fresh agent reviews it, or it waits for a person (c stops it moving)"},
	} {
		fmt.Fprintf(&b, "  %s  %s\n", padDisplay(k[0], 11), styledWrap(styMeta, k[1], max(9, m.width-17), 15))
	}
	b.WriteString("\n")

	// The layer is a screen of its own, so its keys follow the board's marks
	// rather than sitting among the board's keys.
	b.WriteString(styLaneTitle.Render("Milestone Roadmap (L)") + "\n")
	b.WriteString(styledWrap(styMeta, "Each milestone placed on the roadmap is a bubble, filled as far as its tickets are done; "+
		"arrows run from what comes first to what comes after.", max(20, m.width-2), 0) + "\n")
	for _, k := range [][2]string{
		{"← → ↑ ↓", "the nearest bubble or [+] in that direction"},
		{"enter", "on a bubble: its goal and its tickets — enter opens one, b shows the board filtered to it, esc comes back"},
		{"enter", "on a [+]: n a new milestone there, c connect one that exists"},
		{"↑ enter", "from a swimlane's top ↑ reaches its header: enter names the road it is, esc cancels; a lane nobody named is Road-1, Road-2 …"},
		{"e", "edit a milestone's name, goal and what it comes after (comma-separated; empty makes it the top of a swimlane); a new name renames it everywhere"},
		{"c", "give it the next colour no other milestone has"},
		{"x", "take it off the roadmap, after y: its tickets stay, what came after it moves up"},
		{"L esc q", "back to the board"},
	} {
		fmt.Fprintf(&b, "  %s  %s\n", styHelpKey.Render(fmt.Sprintf("%-9s", k[0])),
			styledWrap(styMeta, k[1], max(9, m.width-15), 13))
	}
	b.WriteString("\n")

	b.WriteString(styledWrap(styMeta,
		"Gates are enforced here exactly as on the command line: a ticket needs a goal, "+
			"a definition of done, context and an assignee before it can leave the backlog.",
		max(20, m.width-2), 0) + "\n")

	if len(m.warnings) > 0 {
		b.WriteString("\n" + styWarn.Render("Warnings") + "\n")
		for _, w := range m.warnings {
			b.WriteString("  " + styWarn.Render("⚠ ") + truncate(w, m.width-4) + "\n")
		}
	}
	// Scrolled, not dumped: this screen is longer than most terminals — longer
	// still since it explains the card marks — and a help page whose top half
	// has scrolled out of reach, taking its own "esc back" with it, is the one
	// screen where being unreadable is unforgivable.
	return m.clipToWindow(b.String(), "↓ ↑ scroll · esc back")
}

func missing(t *ticket.Ticket) []string {
	var out []string
	if strings.TrimSpace(t.Goal) == "" {
		out = append(out, "goal")
	}
	// A checklist in the body counts, exactly as it does for the gate. Checking
	// only the scalar told a ticket carrying a full checklist that it still
	// needed a definition of done — the board contradicting the rules it renders.
	if !t.HasDoD() {
		out = append(out, "definition-of-done")
	}
	if strings.TrimSpace(t.Context) == "" {
		out = append(out, "context")
	}
	if strings.TrimSpace(t.Assignee) == "" {
		out = append(out, "assignee")
	}
	return out
}

// padDisplay right-pads to a display width, counting what the terminal shows
// rather than bytes. fmt's %-11s counts bytes, so a string carrying ANSI colour
// or a wide glyph — which every card mark does — would be padded to the wrong
// place and the column behind it would stagger.
// styledWrap wraps text to a width and styles each line on its own.
//
// lipgloss pads a multi-line block out to its widest line, so styling the
// wrapped text in one call leaves trailing spaces on every short line —
// invisible until something counts them, which the clamp in View does.
func styledWrap(sty lipgloss.Style, text string, width, indent int) string {
	pad := strings.Repeat(" ", indent)
	lines := strings.Split(wrap(text, width, 0), "\n")
	for i, l := range lines {
		if i == 0 {
			lines[i] = sty.Render(l)
			continue
		}
		lines[i] = pad + sty.Render(l)
	}
	return strings.Join(lines, "\n")
}

func padDisplay(s string, n int) string {
	if w := lipgloss.Width(s); w < n {
		return s + strings.Repeat(" ", n-w)
	}
	return s
}

// oneLine folds a value onto a single row. Ticket fields are hand-editable and
// the CLI takes them verbatim: `jaira create` accepts a title with a newline in
// it and writes it as a YAML block scalar, which parses straight back. A card
// row built from such a value is two rows, and then renderCard returns more
// lines than cardHeight promises — the lane's row budget is wrong, the cards
// below it are drawn over, and renderCardBlock indexes past the card's colour
// slots. The break is not information the card could show anyway: three rows is
// all a card has, so the newline becomes a space and the row count holds for
// every value a ticket can carry.
func oneLine(s string) string {
	if !strings.ContainsAny(s, "\r\n") {
		return s
	}
	return strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ").Replace(s)
}

// truncate cuts to a display width, counting grapheme width rather than bytes so
// wide characters and emoji do not break column alignment.
func truncate(s string, n int) string {
	if n <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= n {
		return s
	}
	// From the end of a long text it would measure all of it again for every rune.
	r, k := []rune(s), 4*n
	for k < len(r) && lipgloss.Width(string(r[:k])) <= n {
		k *= 2
	}
	r = r[:min(k, len(r))]
	for len(r) > 0 && lipgloss.Width(string(r)+"…") > n {
		r = r[:len(r)-1]
	}
	return string(r) + "…"
}

// clampBlock cuts a rendered block to a hard w x h budget. lipgloss's Width()
// wraps overlong lines onto extra rows and Height() pads without clipping, so
// a block handed to a sized style can silently grow the layout around it —
// which is exactly how a flag-heavy review lane once pushed the board past the
// bottom of the terminal. Clamping here means over-tall content is cut, never
// spilled.
func clampBlock(s string, w, h int) string {
	if w <= 0 || h <= 0 {
		return ""
	}
	lines := strings.Split(s, "\n")
	if len(lines) > h {
		lines = lines[:h]
	}
	for i, l := range lines {
		lines[i] = truncate(l, w)
	}
	return strings.Join(lines, "\n")
}

func wrap(s string, width, indent int) string {
	if width <= 8 {
		// Below a readable line there is nothing to lay out, but an over-wide
		// line still must not escape the pane: break it hard instead.
		return strings.Join(hardBreak(s, max(1, width)), "\n"+strings.Repeat(" ", indent))
	}
	words := strings.Fields(s)
	var lines []string
	cur := ""
	for _, w := range words {
		// A word wider than the whole line — a path, a URL, an identifier —
		// can never fit by moving it down a line, so it is the one case that
		// breaks mid-word; prose still breaks at spaces only. Without this a
		// long path stayed a single line and was cut off at the pane edge,
		// unreadable on a terminal that cannot scroll sideways.
		if lipgloss.Width(w) > width {
			if cur != "" {
				lines = append(lines, cur)
			}
			parts := hardBreak(w, width)
			lines = append(lines, parts[:len(parts)-1]...)
			cur = parts[len(parts)-1]
			continue
		}
		if cur == "" {
			cur = w
			continue
		}
		if lipgloss.Width(cur+" "+w) > width {
			lines = append(lines, cur)
			cur = w
			continue
		}
		cur += " " + w
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	return strings.Join(lines, "\n"+strings.Repeat(" ", indent))
}

// hardBreak cuts one over-wide word into pieces of at most width display
// cells. It measures display cells via lipgloss but cuts on runes — the same
// compromise truncate makes — so a ZWJ emoji sequence can split apart.
func hardBreak(word string, width int) []string {
	var parts []string
	cur := ""
	for _, r := range word {
		if cur != "" && lipgloss.Width(cur+string(r)) > width {
			parts = append(parts, cur)
			cur = ""
		}
		cur += string(r)
	}
	if cur != "" {
		parts = append(parts, cur)
	}
	return parts
}

// wrapLines wraps text that already has line structure — a lane prompt, a
// git stat, a multi-sentence error — one line at a time, so paragraphs,
// blank lines and leading indentation survive where wrap alone would flatten
// them into one stream.
func wrapLines(s string, width int) string {
	lines := strings.Split(s, "\n")
	out := make([]string, 0, len(lines))
	for _, l := range lines {
		if strings.TrimSpace(l) == "" || lipgloss.Width(l) <= width {
			// A line that already fits passes through untouched — wrap would
			// collapse its internal spacing and destroy pre-aligned columns.
			out = append(out, l)
			continue
		}
		trimmed := strings.TrimLeft(l, " ")
		// Indentation gives way before the budget does: unbounded, a deeply
		// indented line at a narrow pane collapses into one rune per row.
		lead := min(len(l)-len(trimmed), max(0, width-9))
		wrapped := strings.Repeat(" ", lead) + wrap(trimmed, width-lead, lead)
		out = append(out, strings.Split(wrapped, "\n")...)
	}
	return strings.Join(out, "\n")
}

// styleLines styles each line of a wrapped block separately. Styling the
// block as one string makes lipgloss pad every line to the widest one, and a
// padded line rendered after a prefix — a handle, a label column — overshoots
// the pane by exactly that padding.
func styleLines(sty lipgloss.Style, s string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = sty.Render(l)
	}
	return strings.Join(lines, "\n")
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
