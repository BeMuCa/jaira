package textutil

import (
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

// Table lays out rows in aligned columns for the terminal.
type Table struct {
	header []string
	right  []bool
	rows   [][]string
}

// NewTable returns a table with the given column titles. A title starting with
// ">" makes a right-aligned column, which suits numbers.
func NewTable(titles ...string) *Table {
	t := &Table{}
	for _, title := range titles {
		name, right := strings.CutPrefix(title, ">")
		t.header = append(t.header, name)
		t.right = append(t.right, right)
	}
	return t
}

// Row adds a row. Missing cells stay empty, surplus cells are dropped.
func (t *Table) Row(cells ...string) {
	row := make([]string, len(t.header))
	copy(row, cells)
	t.rows = append(t.rows, row)
}

// Len returns the number of rows, the header not counted.
func (t *Table) Len() int { return len(t.rows) }

// WriteTo prints the table.
func (t *Table) WriteTo(w io.Writer) (int64, error) {
	widths := make([]int, len(t.header))
	for _, row := range append([][]string{t.header}, t.rows...) {
		for i, cell := range row {
			widths[i] = max(widths[i], utf8.RuneCountInString(cell))
		}
	}
	var b strings.Builder
	t.writeRow(&b, t.header, widths)
	for _, row := range t.rows {
		t.writeRow(&b, row, widths)
	}
	n, err := io.WriteString(w, b.String())
	return int64(n), err
}

func (t *Table) writeRow(b *strings.Builder, row []string, widths []int) {
	var line strings.Builder
	for i, cell := range row {
		if i > 0 {
			line.WriteString("  ")
		}
		pad := strings.Repeat(" ", widths[i]-utf8.RuneCountInString(cell))
		if t.right[i] {
			line.WriteString(pad + cell)
		} else {
			line.WriteString(cell + pad)
		}
	}
	b.WriteString(strings.TrimRight(line.String(), " "))
	b.WriteByte('\n')
}

// Pairs prints label/value lines with the values aligned. Pairs without a value
// are left out.
func Pairs(w io.Writer, pairs ...[2]string) error {
	width := 0
	for _, p := range pairs {
		if p[1] != "" {
			width = max(width, utf8.RuneCountInString(p[0]))
		}
	}
	for _, p := range pairs {
		if p[1] == "" {
			continue
		}
		pad := strings.Repeat(" ", width-utf8.RuneCountInString(p[0]))
		if _, err := fmt.Fprintf(w, "%s:%s %s\n", p[0], pad, p[1]); err != nil {
			return err
		}
	}
	return nil
}
