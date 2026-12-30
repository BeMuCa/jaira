package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// A modal is a window drawn on top of the board rather than instead of it.
//
// Every dialog here used to replace the whole screen, which cost the reader
// the one thing they were reasoning about: a link window that hides the board
// makes you remember which card you were on and which lane it sat in. Keeping
// the board visible behind the box means the answer and the question are on
// screen together.
//
// It is one helper rather than per-dialog drawing because the alternative is
// each window inventing its own geometry, and a box that lands somewhere else
// for every dialog reads as a different program each time.

// styModal frames a modal: a rounded border in the accent colour so the box
// reads as being in front, and padding so the board behind never touches the
// text.
var styModal = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(colAccent).
	Padding(0, 1)

// modal centres content in a bordered box over whatever is behind it. The
// content is clipped to the window rather than overflowing it: a box taller
// than the terminal would push the board out of the frame and defeat the
// point.
func (m *Model) modal(content string) string {
	return m.modalOver(content, m.returnTo)
}

// modalOver draws content over a named view rather than over whatever the
// last dialog happened to be returning to. A modal opened from a modal — a
// refusal raised inside the link window — needs to say what it covers, or
// the two dialogs fight over one field and the wrong screen shows through.
func (m *Model) modalOver(content string, under mode) string {
	behind := m.underlying(under)
	if m.width <= 0 || m.height <= 0 {
		return behind
	}
	if m.mode == modeComms && under == m.returnTo {
		// Comms keeps one size: the box does not follow its content.
		return boxOver(behind, content, m.width, m.height, m.commsWidth(), m.modalHeight(), true)
	}
	return overBox(behind, content, m.width, m.height)
}

// overBox draws content in the modal frame centred over behind, a view already
// laid out for width x height. The launcher's release notes use it as well as
// the board's modals, so both sit on what is under them the same way.
func overBox(behind, content string, width, height int) string {
	// Leave a margin so the view is visible around all four sides — that
	// margin is what says "this is on top of something", not "this is the
	// screen now".
	return boxOver(behind, content, width, height, max(20, width-8), modalHeightOf(height), false)
}

// boxOver is overBox with the box's size given: at most maxW x maxH, or
// exactly that when fixed.
func boxOver(behind, content string, width, height, maxW, maxH int, fixed bool) string {
	// The trailing newline every view ends with counts as a line once the
	// content is split, and one line over the budget is what the clip then
	// eats — the hint line at the bottom, which is the one part of a window
	// a reader cannot work without.
	st := styModal.MaxWidth(maxW)
	if fixed {
		st = styModal.Width(maxW).Height(maxH)
	}
	box := st.Render(clipHeight(strings.TrimRight(content, "\n"), maxH-2))

	x := max(0, (width-lipgloss.Width(box))/2)
	y := max(0, (height-lipgloss.Height(box))/2)
	// A Layer only carries its position for a Compositor to read; drawing one
	// straight onto a Canvas ignores x and y and lands everything at the
	// origin, which renders as the box alone on an empty screen.
	return lipgloss.NewCanvas(width, height).Compose(
		lipgloss.NewCompositor(
			lipgloss.NewLayer(fitCanvas(behind, width, height)),
			lipgloss.NewLayer(box).X(x).Y(y).Z(1),
		),
	).Render()
}

// modalHeightOf is how tall the box may be in a window of the given height,
// and modalContentOf how many lines fit inside its border. A window that
// budgets its own lines has to ask here rather than repeat the arithmetic:
// three rounds of review found the same defect, each time because the lines
// were counted in one place and spent in another.
func modalHeightOf(height int) int { return max(6, height-6) }

// modalHeight is modalHeightOf for the board's window; Comms is taller.
func (m *Model) modalHeight() int {
	if m.mode == modeComms {
		return max(6, min(m.height, m.height*9/10))
	}
	return modalHeightOf(m.height)
}

// commsWidth is the fixed outer width of the Comms box, about nine tenths of
// the terminal, and commsInner the text width inside its border and padding.
func (m *Model) commsWidth() int { return max(20, min(m.width, m.width*9/10)) }
func (m *Model) commsInner() int { return max(16, m.commsWidth()-4) }

// modalContentOf is modalHeightOf less the two border lines.
func modalContentOf(height int) int { return modalHeightOf(height) - 2 }

// modalContent is modalHeight less the two border lines, for the board's window.
func (m *Model) modalContent() int { return m.modalHeight() - 2 }

// underlying renders the view a modal sits on, so closing the modal changes
// nothing but the box going away.
func (m *Model) underlying(md mode) string {
	switch md {
	case modeDetail:
		return m.renderDetail()
	case modeHand:
		if m.handing != nil {
			return m.modalOver(m.handWindow(), m.handing.back)
		}
	case modeSettle:
		if m.settling != nil {
			return m.modalOver(m.settleWindow(), m.settling.back)
		}
	case modeLaneFocus:
		return m.renderLaneFocus()
	case modePipeline:
		return m.renderPipeline()
	case modeLinks:
		// A dialog raised from the link window keeps the window on screen
		// under it, rather than dropping the reader back to the board.
		if m.links != nil {
			return m.modalOver(m.renderLinks(), m.links.from)
		}
	case modeLayer:
		if m.layer != nil {
			return m.renderLayerBase()
		}
	case modeSettings:
		if m.settingsScreen != nil {
			return m.settingsScreen.render(m.width, m.height)
		}
	case modeLanes:
		if m.laneScreen != nil {
			return m.laneScreen.render(m.width, m.height)
		}
	case modeDefaultBoard:
		if m.board != nil {
			return m.board.render(m.width, m.height)
		}
	case modeProjects:
		return m.renderProjects()
	}
	return m.renderBoard()
}

// clipHeight keeps the first n lines and says nothing about the rest — a
// modal that scrolled its own content would be a second scrolling model to
// keep in step with the pane it covers.
func clipHeight(s string, n int) string {
	if n <= 0 {
		return s
	}
	lines := strings.Split(s, "\n")
	if len(lines) <= n {
		return s
	}
	kept := append([]string{}, lines[:n-1]...)
	return strings.Join(append(kept, styMeta.Render("…")), "\n")
}

// fitCanvas pads a rendered view out to the full window, so the layer under
// the modal covers the whole canvas instead of leaving holes where the view
// happened to end early.
func fitCanvas(s string, w, h int) string {
	lines := strings.Split(s, "\n")
	for len(lines) < h {
		lines = append(lines, "")
	}
	for i, l := range lines {
		if pad := w - lipgloss.Width(l); pad > 0 {
			lines[i] = l + strings.Repeat(" ", pad)
		}
	}
	return strings.Join(lines[:h], "\n")
}
