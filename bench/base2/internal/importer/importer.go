// Package importer reads items and members from CSV files, for example from the
// spreadsheet a library kept before.
package importer

import (
	"bufio"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"

	"toolshed/internal/desk"
	"toolshed/internal/model"
)

// The columns of the two files. The order in the file does not matter, and all
// columns but the name may be missing.
var (
	ItemColumns   = []string{"name", "category", "tags", "copies", "daily_fee", "deposit", "notes"}
	MemberColumns = []string{"name", "email", "phone", "tier", "joined_on"}
)

// LineError says which line of the file is wrong.
type LineError struct {
	Line int
	Err  error
}

func (e *LineError) Error() string { return fmt.Sprintf("line %d: %v", e.Line, e.Err) }

// Unwrap returns the cause.
func (e *LineError) Unwrap() error { return e.Err }

// Items adds an item for every row of r and returns how many were added.
func Items(d *desk.Desk, r io.Reader) (int, error) {
	return eachRow(r, ItemColumns, func(row record) error {
		it, err := itemFrom(row)
		if err != nil {
			return err
		}
		_, err = d.AddItem(it)
		return err
	})
}

// Members adds a member for every row of r and returns how many were added.
// Days are read in the zone loc.
func Members(d *desk.Desk, loc *time.Location, r io.Reader) (int, error) {
	return eachRow(r, MemberColumns, func(row record) error {
		m, err := memberFrom(row, loc)
		if err != nil {
			return err
		}
		_, err = d.AddMember(m)
		return err
	})
}

func itemFrom(row record) (model.Item, error) {
	it := model.Item{
		Name:     row.get("name"),
		Category: row.get("category"),
		Tags:     model.SplitTags(row.get("tags")),
		Copies:   1,
		Notes:    row.get("notes"),
	}
	var err error
	if s := row.get("copies"); s != "" {
		if it.Copies, err = strconv.Atoi(s); err != nil {
			return it, fmt.Errorf("copies: not a number: %q", s)
		}
	}
	if it.DailyFeeCents, err = row.money("daily_fee"); err != nil {
		return it, err
	}
	it.DepositCents, err = row.money("deposit")
	return it, err
}

func memberFrom(row record, loc *time.Location) (model.Member, error) {
	m := model.Member{
		Name:  row.get("name"),
		Email: row.get("email"),
		Phone: row.get("phone"),
		Tier:  model.Tier(row.get("tier")),
	}
	if s := row.get("joined_on"); s != "" {
		day, err := model.ParseDate(s)
		if err != nil {
			return m, fmt.Errorf("joined_on: %w", err)
		}
		m.JoinedAt = day.In(loc).UTC()
	}
	return m, nil
}

// record is one row, with the cells found by the title of their column.
type record struct {
	columns map[string]int
	cells   []string
}

func (r record) get(column string) string {
	i, ok := r.columns[column]
	if !ok {
		return ""
	}
	return strings.TrimSpace(r.cells[i])
}

func (r record) money(column string) (int64, error) {
	s := r.get(column)
	if s == "" {
		return 0, nil
	}
	cents, err := model.ParseMoney(s)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", column, err)
	}
	return cents, nil
}

// eachRow calls add for every row below the header and returns the number of
// rows added. It stops at the first row that cannot be added.
func eachRow(r io.Reader, known []string, add func(record) error) (int, error) {
	buf := bufio.NewReader(r)
	// Spreadsheet programs like to put a byte order mark in front.
	if mark, _ := buf.Peek(3); string(mark) == "\uFEFF" {
		buf.Discard(3)
	}
	in := csv.NewReader(buf)
	columns, err := readHeader(in, known)
	if err != nil {
		return 0, err
	}
	for n := 0; ; n++ {
		cells, err := in.Read()
		if err == io.EOF {
			return n, nil
		}
		if err != nil {
			return n, rowError(err)
		}
		if err := add(record{columns, cells}); err != nil {
			line, _ := in.FieldPos(0)
			return n, &LineError{Line: line, Err: err}
		}
	}
}

// rowError puts the message of the csv package, which names the line itself,
// into the form of the other errors.
func rowError(err error) error {
	var parse *csv.ParseError
	if errors.As(err, &parse) {
		return &LineError{Line: parse.Line, Err: parse.Err}
	}
	return err
}

func readHeader(in *csv.Reader, known []string) (map[string]int, error) {
	titles, err := in.Read()
	if err == io.EOF {
		return nil, errors.New("the file is empty, a header line is needed")
	}
	if err != nil {
		return nil, rowError(err)
	}
	columns := map[string]int{}
	for i, title := range titles {
		title = strings.ToLower(strings.TrimSpace(title))
		if !slices.Contains(known, title) {
			return nil, fmt.Errorf("unknown column %q (known: %s)", title, strings.Join(known, ", "))
		}
		if _, twice := columns[title]; twice {
			return nil, fmt.Errorf("column %q appears twice", title)
		}
		columns[title] = i
	}
	if _, ok := columns["name"]; !ok {
		return nil, errors.New("the column \"name\" is missing")
	}
	return columns, nil
}
