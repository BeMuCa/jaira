package main

import (
	"strings"

	"toolshed/internal/journal"
	"toolshed/internal/textutil"
)

// hooksEvents needs no data directory: the events are part of the program.
func (a *app) hooksEvents(cmd *command, args []string) error {
	fs := a.flags(cmd.name)
	asJSON := fs.Bool("json", false, "print JSON")
	if _, err := a.parse(cmd, fs, args); err != nil {
		return err
	}
	if *asJSON {
		return a.printJSON(journal.Catalogue)
	}
	table := textutil.NewTable("Event", "Sent when", "Data")
	for _, info := range journal.Catalogue {
		table.Row(info.Type, info.When, strings.Join(info.Data, ","))
	}
	_, err := table.WriteTo(a.out)
	return err
}
