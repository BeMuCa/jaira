package store

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// ErrBadCursor is returned for a window that starts after a record that does
// not exist.
var ErrBadCursor = errors.New("the list has no such position")

// ErrBadSort is returned for an unknown sort key.
var ErrBadSort = errors.New("unknown sort key")

// Window selects a part of a list: either the rows after the record with the ID
// After, or those from Offset on. Limit 0 means all.
type Window struct {
	After  string
	Offset int
	Limit  int
}

// Page is a part of a list.
type Page[T any] struct {
	Rows  []T
	Total int  // rows in the whole list
	More  bool // whether rows follow after this part
}

type compareFunc[T any] func(a, b T) int

// order builds the comparison for a sort key like "name" or "-name". Rows with
// equal keys are ordered by byID, so that every list has one fixed order.
func order[T any](sort string, keys map[string]compareFunc[T], byID compareFunc[T]) (compareFunc[T], error) {
	name, descending := strings.CutPrefix(sort, "-")
	if name == "" && !descending {
		return byID, nil
	}
	key, ok := keys[name]
	if !ok {
		return nil, fmt.Errorf("%w %q", ErrBadSort, sort)
	}
	return func(a, b T) int {
		c := key(a, b)
		if descending {
			c = -c
		}
		if c == 0 {
			c = byID(a, b)
		}
		return c
	}, nil
}

// cut sorts rows and returns the part the window asks for. after is the row of
// w.After and only used when that is set.
func cut[T any](rows []T, compare compareFunc[T], w Window, after T) Page[T] {
	slices.SortFunc(rows, compare)
	page := Page[T]{Total: len(rows)}
	start := min(max(0, w.Offset), len(rows))
	if w.After != "" {
		start = len(rows)
		if i := slices.IndexFunc(rows, func(row T) bool { return compare(row, after) > 0 }); i >= 0 {
			start = i
		}
	}
	rows = rows[start:]
	if w.Limit > 0 && len(rows) > w.Limit {
		rows, page.More = rows[:w.Limit], true
	}
	page.Rows = rows
	return page
}
