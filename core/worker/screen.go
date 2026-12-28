package worker

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// Screen replays what a terminal was sent and returns the lines it would show,
// without colours, trailing blanks and trailing empty lines. 'claude logs'
// prints the raw stream: text is placed by cursor moves and overwritten in
// place, so taking the escape sequences out alone leaves scraps of a line
// wherever a word changed. Text without any escape sequence passes through.
//
// It knows the moves such a stream uses - position, column, up, down, left,
// right, next and previous line, erase in line and display - and skips the
// rest. The screen grows downwards as needed: how high the terminal was is not
// in the stream.
func Screen(b []byte) []string {
	var rows [][]string // one cell per column; "" is the second half of a wide one
	x, y := 0, 0
	row := func() []string {
		for len(rows) <= y {
			rows = append(rows, nil)
		}
		return rows[y]
	}
	p := ansi.NewParser()
	var state byte
	for len(b) > 0 {
		seq, width, n, next := ansi.DecodeSequence(b, state, p)
		state, b = next, b[n:]
		if width > 0 {
			r := row()
			for len(r) < x+width {
				r = append(r, " ")
			}
			r[x] = string(seq)
			for i := 1; i < width; i++ {
				r[x+i] = ""
			}
			rows[y] = r
			x = min(x+width, limit)
			continue
		}
		switch {
		case len(seq) == 1 && seq[0] == '\n':
			x, y = 0, min(y+1, limit)
		case len(seq) == 1 && seq[0] == '\r':
			x = 0
		case len(seq) == 1 && seq[0] == '\b':
			x = max(0, x-1)
		case len(seq) == 1 && seq[0] == '\t':
			x = min(x/8*8+8, limit)
		case ansi.HasCsiPrefix(seq):
			cmd := ansi.Cmd(p.Command())
			if cmd.Prefix() != 0 || cmd.Intermediate() != 0 {
				continue
			}
			arg := func(i, def int) int {
				v, _ := p.Param(i, def)
				return min(max(v, 0), limit)
			}
			by := max(1, arg(0, 1))
			switch cmd.Final() {
			case 'H', 'f':
				y, x = by-1, max(1, arg(1, 1))-1
			case 'G':
				x = by - 1
			case 'd':
				y = by - 1
			case 'A':
				y = max(0, y-by)
			case 'B':
				y = min(y+by, limit)
			case 'C':
				x = min(x+by, limit)
			case 'D':
				x = max(0, x-by)
			case 'E':
				x, y = 0, min(y+by, limit)
			case 'F':
				x, y = 0, max(0, y-by)
			case 'K':
				rows = eraseLine(rows, y, x, arg(0, 0))
			case 'J':
				switch arg(0, 0) {
				case 0:
					rows = eraseLine(rows, y, x, 0)
					rows = rows[:min(len(rows), y+1)]
				case 1:
					for i := 0; i < y && i < len(rows); i++ {
						rows[i] = nil
					}
					rows = eraseLine(rows, y, x, 1)
				default:
					rows = nil
				}
			}
		}
	}
	out := make([]string, len(rows))
	last := 0
	for i, r := range rows {
		out[i] = strings.TrimRight(strings.Join(r, ""), " \u00a0")
		if out[i] != "" {
			last = i + 1
		}
	}
	return out[:last]
}

// limit bounds a position a stream asks for, so a broken one cannot ask for
// all the memory there is.
const limit = 10000

// eraseLine blanks row y from column x on (how 0), up to it (1), or whole (2).
func eraseLine(rows [][]string, y, x, how int) [][]string {
	if y >= len(rows) {
		return rows
	}
	r := rows[y]
	switch how {
	case 0:
		rows[y] = r[:min(x, len(r))]
	case 1:
		for i := 0; i <= x && i < len(r); i++ {
			r[i] = " "
		}
	default:
		rows[y] = nil
	}
	return rows
}
