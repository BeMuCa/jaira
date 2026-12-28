package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"toolshed/internal/model"
	"toolshed/internal/store"
	"toolshed/internal/textutil"
)

func (a *app) itemLog(cmd *command, args []string) error {
	return a.printLog(cmd, args, func(lib *library, id string) (store.LogQuery, error) {
		if _, ok := lib.store.Item(id); !ok {
			return store.LogQuery{}, fmt.Errorf("no item %q", id)
		}
		return store.LogQuery{Item: id}, nil
	})
}

func (a *app) memberLog(cmd *command, args []string) error {
	return a.printLog(cmd, args, func(lib *library, id string) (store.LogQuery, error) {
		if _, ok := lib.store.Member(id, lib.desk.Today()); !ok {
			return store.LogQuery{}, fmt.Errorf("no member %q", id)
		}
		return store.LogQuery{Member: id}, nil
	})
}

// printLog prints the log of the record named on the command line, which find
// looks up.
func (a *app) printLog(cmd *command, args []string, find func(lib *library, id string) (store.LogQuery, error)) error {
	fs := a.flags(cmd.name)
	sort := fs.String("sort", "seq", "sort by seq; \"-seq\" puts the newest first")
	asJSON := fs.Bool("json", false, "print JSON")
	pos, err := a.parse(cmd, fs, args)
	if err != nil {
		return err
	}
	return a.with(func(lib *library) error {
		id := model.NormalizeID(pos[0])
		q, err := find(lib, id)
		if err != nil {
			return err
		}
		q.Sort = *sort
		page, err := lib.store.Log(q)
		if err != nil {
			return usagef("%s: %v", cmd.name, err)
		}
		if *asJSON {
			return a.printJSON(page.Rows)
		}
		table := textutil.NewTable("Time", "By", "Event", "Records", "Changes")
		for _, e := range page.Rows {
			table.Row(e.At.In(lib.cfg.Location()).Format("2006-01-02 15:04"), e.By, e.Type,
				otherRecords(e, id), describeChanges(e.Changes))
		}
		_, err = table.WriteTo(a.out)
		return err
	})
}

// otherRecords names the records of an entry besides the one the log is for.
func otherRecords(e store.LogEntry, id string) string {
	var others []string
	for _, other := range []string{e.LoanID, e.ItemID, e.MemberID} {
		if other != "" && other != id {
			others = append(others, other)
		}
	}
	return strings.Join(others, " ")
}

// describeChanges writes changes like "copies=3 daily_fee=12.50".
func describeChanges(changes store.Changes) string {
	var parts []string
	for _, field := range slices.Sorted(maps.Keys(changes)) {
		value := string(changes[field])
		var text string
		var cents int64
		if json.Unmarshal(changes[field], &text) == nil {
			value = text
			if text == "" || strings.ContainsFunc(text, unicode.IsSpace) {
				value = strconv.Quote(text)
			}
		} else if name, ok := strings.CutSuffix(field, "_cents"); ok && json.Unmarshal(changes[field], &cents) == nil {
			field, value = name, model.FormatMoney(cents)
		}
		parts = append(parts, field+"="+textutil.Truncate(value, 40))
	}
	return strings.Join(parts, " ")
}
