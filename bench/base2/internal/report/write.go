package report

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"

	"toolshed/internal/textutil"
)

// Format is the form a report is written in.
type Format string

// The formats.
const (
	Table Format = "table"
	CSV   Format = "csv"
	JSON  Format = "json"
)

// ParseFormat checks the name of a format.
func ParseFormat(s string) (Format, error) {
	switch f := Format(s); f {
	case Table, CSV, JSON:
		return f, nil
	}
	return "", fmt.Errorf("unknown format %q (want table, csv or json)", s)
}

// Report is one of the reports of this package.
type Report interface {
	columns() []column
	records() [][]string
	summary() string
}

// column has a name for CSV and a title for people, which starts with ">" when
// the column is aligned to the right.
type column struct {
	name, title string
}

// Write writes rep to w. Only the table has a summary below the rows; the CSV
// is meant for a spreadsheet, which sums up by itself.
func Write(w io.Writer, f Format, rep Report) error {
	switch f {
	case JSON:
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(rep)
	case CSV:
		return writeCSV(w, rep)
	}
	var titles []string
	for _, c := range rep.columns() {
		titles = append(titles, c.title)
	}
	table := textutil.NewTable(titles...)
	for _, row := range rep.records() {
		table.Row(row...)
	}
	if table.Len() > 0 {
		if _, err := table.WriteTo(w); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintln(w, rep.summary())
	return err
}

func writeCSV(w io.Writer, rep Report) error {
	out := csv.NewWriter(w)
	var names []string
	for _, c := range rep.columns() {
		names = append(names, c.name)
	}
	if err := out.Write(names); err != nil {
		return err
	}
	if err := out.WriteAll(rep.records()); err != nil {
		return err
	}
	return out.Error()
}
