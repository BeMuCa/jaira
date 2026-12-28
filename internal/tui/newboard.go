package tui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/BeMuCa/jaira/core/lane"
)

// boardForm is the new-board form the lane settings screen opens with B:
// a name, a description and a checklist of lanes — today's board's and the
// catalogue's (lane.PickableLanes), today's ticked. Saving makes the same
// calls 'jaira boards create --lanes' does: lane.CreateBoardWithLanes, then
// lane.SaveToCatalogue, or with --catalogue-only
// lane.CreateCatalogueBoardWithLanes alone.
type boardForm struct {
	field  int // formName to formLanes
	name   string
	desc   string
	mine   bool // into the catalogue only, not into this repository
	lanes  []*lane.Lane
	picked map[string]bool
	idx    int
	err    string
	set    *lane.Set // today's board as it was when the form opened
}

const (
	formName = iota
	formDesc
	formWhere
	formLanes
	formFields
)

func newBoardForm(set *lane.Set) (*boardForm, error) {
	lanes, err := lane.PickableLanes(set)
	if err != nil {
		return nil, err
	}
	f := &boardForm{lanes: lanes, picked: map[string]bool{}, set: set}
	for _, l := range set.Lanes {
		f.picked[l.ID] = true
	}
	return f, nil
}

// openBoardForm is B on the lane settings screen. The form is about today's
// board as it is now, not about the board on screen, which may be another.
func (ls *laneScreen) openBoardForm() {
	set, err := lane.Load(ls.store.Root)
	var f *boardForm
	if err == nil {
		f, err = newBoardForm(set)
	}
	if err != nil {
		ls.msg, ls.isErr = err.Error(), true
		return
	}
	ls.form = f
}

// formKey drives the form: s is the command name of the key, text what it
// typed. tab and shift+tab change field; enter goes on to the next field
// and, on the lanes, creates the board; esc leaves without writing.
func (ls *laneScreen) formKey(s, text string) {
	f := ls.form
	f.err = ""
	switch s {
	case "esc":
		ls.form = nil
		return
	case "tab":
		f.field = (f.field + 1) % formFields
		return
	case "shift+tab":
		f.field = (f.field + formFields - 1) % formFields
		return
	}
	if f.field == formLanes {
		switch s {
		case "j", "down":
			if f.idx < len(f.lanes)-1 {
				f.idx++
			}
		case "k", "up":
			if f.idx > 0 {
				f.idx--
			}
		case " ", "space", "x":
			id := f.lanes[f.idx].ID
			f.picked[id] = !f.picked[id]
		case "enter":
			ls.createBoard()
		}
		return
	}
	if f.field == formWhere {
		switch s {
		case " ", "space", "x":
			f.mine = !f.mine
		case "enter":
			f.field++
		}
		return
	}
	switch s {
	case "enter":
		f.field++
	case "backspace":
		buf := f.buffer()
		if r := []rune(*buf); len(r) > 0 {
			*buf = string(r[:len(r)-1])
		}
	default:
		f.insert(text)
	}
}

// buffer is the text field with focus.
func (f *boardForm) buffer() *string {
	if f.field == formDesc {
		return &f.desc
	}
	return &f.name
}

// pickedIDs is the ticked lanes, in the order the board gets them.
func (f *boardForm) pickedIDs() []string {
	var ids []string
	for _, l := range f.lanes {
		if f.picked[l.ID] {
			ids = append(ids, l.ID)
		}
	}
	return ids
}

// insert types or pastes text into the text field with focus.
func (f *boardForm) insert(text string) {
	if f.field != formName && f.field != formDesc {
		return
	}
	*f.buffer() += foldToOneLine(text)
}

// createBoard writes the board the form describes, into this repository and
// the catalogue or into the catalogue only, or leaves the form open with what
// stopped it.
func (ls *laneScreen) createBoard() {
	f := ls.form
	name, err := lane.NormalizeBoard(f.name)
	switch {
	case err != nil:
		f.err = err.Error()
		return
	case name == "":
		f.err = "a board needs a name of its own; default is today's board"
		return
	case strings.TrimSpace(f.desc) == "":
		f.err = "a board needs a description: which tickets belong on it"
		return
	}
	ids := f.pickedIDs()
	// Loaded afresh: a lane file repaired or added since the form opened counts.
	set, err := lane.Load(ls.store.Root)
	if err != nil {
		f.err = err.Error()
		return
	}
	for _, id := range ids {
		_, shown := f.set.Get(id)
		if _, ok := set.Get(id); shown && !ok {
			f.err = fmt.Sprintf("lane %q is no longer on today's board; untick it, or esc and open the form again", id)
			if len(set.Warnings) > 0 {
				f.err += ": " + strings.Join(set.Warnings, "; ")
			}
			return
		}
	}
	if f.mine {
		path, err := lane.CreateCatalogueBoardWithLanes(ls.store.Root, name, set, ids, f.desc)
		if err != nil {
			f.err = err.Error()
			return
		}
		ls.form = nil
		ls.msg, ls.isErr = fmt.Sprintf("board %s created with %d lanes in your catalogue only, %s; 'jaira boards create --type %s' puts it on a repository", name, len(ids), path, name), false
		return
	}
	if _, err := lane.CreateBoardWithLanes(ls.store.Root, name, set, ids, f.desc); err != nil {
		f.err = err.Error()
		return
	}
	ls.form = nil
	ls.msg, ls.isErr = fmt.Sprintf("board %s created with %d lanes", name, len(ids)), false
	path, saved, err := lane.SaveToCatalogue(ls.store.Root, name)
	switch {
	case err != nil:
		ls.msg, ls.isErr = ls.msg+"; not saved to your catalogue: "+err.Error(), true
	case saved:
		ls.msg += "; saved to your catalogue, " + path
	}
}

// renderBoardForm draws the form in place of the whole screen: the title, the
// two text fields, where the board goes and the lanes, as many of them around
// the cursor as height leaves beside what stopped the board and the key hints.
// Where that is not
// even one lane, the head shrinks to the field with focus.
func (ls *laneScreen) renderBoardForm(w, height int) string {
	f := ls.form
	head := []string{styLaneTitle.Render("New board"), styBar.Render(strings.Repeat("─", w))}
	field := func(i int, label, val string) {
		lead := "  "
		if f.field == i {
			lead = stySelected.Render("▌ ")
			// The end is where the typing happens, so that is what stays.
			// A cut through a double-width character leaves half of it, so the
			// cut grows until the rest fits.
			wide := func() int { return lipgloss.Width(label+": "+val) + 3 - w }
			full := val
			for cut := wide() + 1; wide() > 0 && cut <= lipgloss.Width(full); cut++ {
				val = ansi.TruncateLeft(full, cut, "…")
			}
			val += "▏"
		}
		head = append(head, truncate(lead+label+": "+val, w))
	}
	field(formName, "name", f.name)
	field(formDesc, "description", f.desc)
	where, lead := "this repository and my catalogue", "  "
	if f.mine {
		where = "my catalogue only"
	}
	if f.field == formWhere {
		lead = stySelected.Render("▌ ")
	}
	head = append(head, truncate(lead+"save in: "+where, w))
	head = append(head, styMeta.Render(truncate(fmt.Sprintf("  lanes, in this order (%d of %d ticked):", len(f.pickedIDs()), len(f.lanes)), w)))

	space := "space tick"
	if f.field == formWhere {
		space = "space switch"
	}
	hints := wrapHints([]string{"tab next field", space, "enter create", "esc cancel"}, max(1, w))
	var foot []string
	if f.err != "" {
		lines := strings.Split(wrap(f.err, w, 0), "\n")
		// One row stays for the field or lane with focus.
		if most := max(1, height-len(hints)-1); len(lines) > most {
			lines = lines[:most]
			lines[most-1] = truncate(lines[most-1]+" …", w)
		}
		for _, l := range lines {
			foot = append(foot, styErr.Render(l))
		}
	}
	for _, l := range hints {
		foot = append(foot, styMeta.Render(l))
	}

	if height < len(head)+1+len(foot) {
		if f.field == formLanes {
			head = nil
		} else {
			head = head[2+f.field : 3+f.field]
		}
	}
	room := height - len(head) - len(foot)
	if f.field == formLanes {
		room = max(1, room)
	}

	costs := make([]int, len(f.lanes))
	for i := range costs {
		costs[i] = 1
	}
	start, end := 0, 0
	if room > 0 {
		start, end = fitWindow(f.idx, costs, room)
	}
	rows := head
	for i := start; i < end; i++ {
		l := f.lanes[i]
		box := "[ ]"
		if f.picked[l.ID] {
			box = "[x]"
		}
		row := truncate(fmt.Sprintf("    %s %s (%s)", box, l.Name, ls.sourceLabel(l)), w)
		if f.field == formLanes && i == f.idx {
			row = stySelected.Render(row)
		}
		rows = append(rows, row)
	}
	return strings.Join(append(rows, foot...), "\n")
}
