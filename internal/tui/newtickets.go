package tui

import (
	"slices"
	"strings"

	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/ticket"
)

// newTicketsScreen edits which lanes of the board take new tickets and what a
// ticket needs there. It hangs off the settings menu and saves every key at
// once, like that menu does.
type newTicketsScreen struct {
	root, board string
	set         *lane.Set
	idx         int
	err         string
}

// newTicketsKeys are the keys that switch a required field.
var newTicketsKeys = map[string]string{
	"g": ticket.FieldGoal, "c": ticket.FieldContext, "a": ticket.FieldAssignee,
}

func openNewTickets(root, board string) (*newTicketsScreen, error) {
	set, err := lane.LoadBoard(root, board)
	if err != nil {
		return nil, err
	}
	return &newTicketsScreen{root: root, board: board, set: set}, nil
}

// key reports whether the screen is finished.
func (n *newTicketsScreen) key(k string) bool {
	switch k {
	case "esc", "q":
		return true
	case "j", "down":
		n.idx = min(n.idx+1, len(n.set.Lanes)-1)
	case "k", "up":
		n.idx = max(n.idx-1, 0)
	case "enter", "space":
		n.change(func(rule map[string][]string, id string) bool {
			if _, on := rule[id]; on {
				delete(rule, id)
			} else {
				rule[id] = nil
			}
			return true
		})
	default:
		field, ok := newTicketsKeys[k]
		if !ok {
			return false
		}
		n.change(func(rule map[string][]string, id string) bool {
			needs, on := rule[id]
			if !on {
				return false // nothing is created here, so nothing is needed
			}
			var next []string
			for _, f := range lane.NewTicketFields {
				if slices.Contains(needs, f) != (f == field) {
					next = append(next, f)
				}
			}
			rule[id] = next
			return true
		})
	}
	return false
}

// change applies fn to the rule as the file has it now, not as it was when the
// screen opened, and saves it when fn reports a change.
func (n *newTicketsScreen) change(fn func(rule map[string][]string, id string) bool) {
	n.err = ""
	if n.idx >= len(n.set.Lanes) {
		return
	}
	id := n.set.Lanes[n.idx].ID
	set, err := lane.LoadBoard(n.root, n.board)
	if err != nil {
		n.err = err.Error()
		return
	}
	rule := map[string][]string{}
	for _, l := range set.NewTicketLanes() {
		rule[l], _ = set.TakesNew(l)
	}
	if !fn(rule, id) {
		return
	}
	if err := lane.SaveNewTickets(n.root, n.board, set, rule); err != nil {
		n.err = err.Error()
		return
	}
	if set, err = lane.LoadBoard(n.root, n.board); err != nil {
		n.err = err.Error()
		return
	}
	n.set = set
	n.idx = max(0, set.Index(id))
}

func (n *newTicketsScreen) render(w, height int) string {
	head := []string{
		styLaneTitle.Render("New tickets"),
		styBar.Render(strings.Repeat("─", w)),
	}
	var foot []string
	if n.err != "" {
		foot = append(foot, styErr.Render(wrap(n.err, w, 0)))
	}
	for _, l := range wrapHints([]string{"enter on/off", "g goal", "c context", "a assignee", "esc back"}, max(1, w)) {
		foot = append(foot, styMeta.Render(l))
	}
	rows := make([]string, 0, len(n.set.Lanes))
	for i, l := range n.set.Lanes {
		lead, name := "  ", l.Name
		if i == n.idx {
			lead, name = stySelected.Render("▌ "), stySelected.Render(name)
		}
		needs, on := n.set.TakesNew(l.ID)
		row := lead + "[ ] " + name
		if on {
			row = lead + "[x] " + name + "  " + styMeta.Render("needs "+strings.Join(append([]string{"title"}, needs...), ", "))
		}
		rows = append(rows, truncate(row, w))
	}
	room := height - len(head) - len(strings.Split(strings.Join(foot, "\n"), "\n")) - 1
	return strings.Join(slices.Concat(head, keepInView(rows, n.idx, room), []string{""}, foot), "\n")
}

// keepInView cuts a list of blocks to height lines around the one at idx, so
// neither the cursor nor what stands below the list leaves a short terminal.
func keepInView(blocks []string, idx, height int) []string {
	if idx >= len(blocks) {
		return blocks
	}
	size := func(i int) int { return strings.Count(blocks[i], "\n") + 1 }
	first, end, room := idx, idx+1, height-size(idx)
	for first > 0 && size(first-1) <= room {
		first--
		room -= size(first)
	}
	for end < len(blocks) && size(end) <= room {
		room -= size(end)
		end++
	}
	return blocks[first:end]
}
