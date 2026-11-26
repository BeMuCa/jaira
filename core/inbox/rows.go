package inbox

import (
	"strings"
	"time"
)

// Row is what the inbox shows: one entry, or the assignments one fetch brought
// from one person for tickets in the same milestone or epic.
type Row struct {
	Kind    Kind
	From    string
	At      time.Time
	Group   string // the milestone or epic a bundle's tickets share; "" for a single entry
	Entries []Entry
}

// Rows groups entries for display. Assignments and handovers that one fetch
// brought from the same person, for tickets in the same milestone or epic,
// become one row; everything else is a row of its own. group names the
// milestone or epic of a ticket, and "" when it has none.
func Rows(entries []Entry, group func(id string) string) []Row {
	var rows []Row
	bundle := map[string]int{}
	for _, e := range entries {
		g := ""
		if e.Kind != Message && group != nil {
			g = group(e.ID)
		}
		if g == "" {
			rows = append(rows, Row{Kind: e.Kind, From: e.From, At: e.At, Entries: []Entry{e}})
			continue
		}
		k := strings.Join([]string{string(e.Kind), e.Batch, e.From, g}, "\x00")
		i, ok := bundle[k]
		if !ok {
			i = len(rows)
			bundle[k] = i
			rows = append(rows, Row{Kind: e.Kind, From: e.From, At: e.At, Group: g})
		}
		rows[i].Entries = append(rows[i].Entries, e)
	}
	return rows
}
