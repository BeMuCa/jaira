package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"toolshed/internal/textutil"
)

// command is a subcommand like "item add".
type command struct {
	name    string
	args    string // positional arguments, for the help
	summary string
	run     func(a *app, cmd *command, args []string) error
}

// commands lists all subcommands in the order of the help. It is filled in init
// because the help refers back to it.
var commands []*command

func init() {
	commands = []*command{
		{"init", "", "create a data directory with a config.json", (*app).initData},
		{"serve", "", "run the web pages, the API, reminders and webhooks", (*app).serve},
		{"item add", "<name>", "add an item", (*app).itemAdd},
		{"item list", "", "list the items", (*app).itemList},
		{"item show", "<item>", "show an item and who has it", (*app).itemShow},
		{"item log", "<item>", "show what happened to an item", (*app).itemLog},
		{"item edit", "<item>", "change an item", (*app).itemEdit},
		{"item retire", "<item>", "take an item out of lending", (*app).itemRetire},
		{"member add", "<name>", "add a member", (*app).memberAdd},
		{"member list", "", "list the members", (*app).memberList},
		{"member show", "<member>", "show a member and their open loans", (*app).memberShow},
		{"member log", "<member>", "show what happened to a member", (*app).memberLog},
		{"member block", "<member>", "keep a member from borrowing", (*app).memberBlock},
		{"member unblock", "<member>", "let a member borrow again", (*app).memberUnblock},
		{"member forget", "<member>", "erase the personal data of a member", (*app).memberForget},
		{"lend", "<item> <member>", "lend an item", (*app).lend},
		{"return", "<loan>", "take an item back", (*app).takeBack},
		{"renew", "<loan>", "extend a loan by another loan period", (*app).renew},
		{"loan list", "", "list the loans", (*app).loanList},
		{"loan show", "<loan>", "show a loan", (*app).loanShow},
		{"import items", "<file>", "add items from a CSV file", (*app).importItems},
		{"import members", "<file>", "add members from a CSV file", (*app).importMembers},
		{"report overdue", "", "list the loans that are overdue", (*app).reportOverdue},
		{"report revenue", "", "sum up the fees per month", (*app).reportRevenue},
		{"report usage", "", "count how often the items were lent", (*app).reportUsage},
		{"hooks events", "", "list the events that webhooks can subscribe to", (*app).hooksEvents},
		{"compact", "", "move the journal into a snapshot", (*app).compact},
		{"verify", "", "check the data directory", (*app).verify},
	}
}

// findCommand returns the command args begin with and the rest of args.
func findCommand(args []string) (*command, []string, error) {
	for _, cmd := range commands {
		words := strings.Fields(cmd.name)
		if len(args) >= len(words) && strings.Join(args[:len(words)], " ") == cmd.name {
			return cmd, args[len(words):], nil
		}
	}
	var group []string
	for _, cmd := range commands {
		if first, second, ok := strings.Cut(cmd.name, " "); ok && first == args[0] {
			group = append(group, second)
		}
	}
	if group != nil {
		return nil, nil, usagef("%s needs one of: %s", args[0], strings.Join(group, ", "))
	}
	return nil, nil, usagef("unknown command %q, see \"toolshed help\"", args[0])
}

func (a *app) help(args []string) error {
	if len(args) > 0 {
		cmd, _, err := findCommand(args)
		if err != nil {
			return err
		}
		return cmd.run(a, cmd, []string{"-h"})
	}
	fmt.Fprint(a.out, "Usage: toolshed [--data <dir>] [--clock-file <file>] <command> [arguments]\n\nCommands:\n")
	table := textutil.NewTable("", "")
	for _, cmd := range commands {
		table.Row("  "+cmd.name+" "+cmd.args, cmd.summary)
	}
	var b strings.Builder
	table.WriteTo(&b)
	// The table starts with its empty header.
	fmt.Fprint(a.out, strings.TrimPrefix(b.String(), "\n"))
	fmt.Fprint(a.out, "\nRun \"toolshed help <command>\" for the flags of a command.\n")
	return nil
}

// usageError is a mistake on the command line.
type usageError struct{ msg string }

func (e *usageError) Error() string { return e.msg }

func usagef(format string, args ...any) error {
	return &usageError{fmt.Sprintf(format, args...)}
}

// errHelp ends a command after its help was printed.
var errHelp = errors.New("help")

// flags returns a flag set that knows the global flags.
func (a *app) flags(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	// Messages are printed by flagError, in the same form as all others.
	fs.SetOutput(io.Discard)
	fs.StringVar(&a.dataDir, "data", a.dataDir, "data `directory`")
	fs.StringVar(&a.clockFile, "clock-file", a.clockFile, "read the time from `file` instead of the system")
	return fs
}

// flagError turns an error of the flag package into a usage error. A request
// for help prints it and is no error.
func (a *app) flagError(cmd *command, err error) error {
	if errors.Is(err, flag.ErrHelp) {
		if cmd == nil {
			return a.help(nil)
		}
		return errHelp
	}
	if cmd == nil {
		return usagef("%v", err)
	}
	return usagef("%s: %v, see \"toolshed help %s\"", cmd.name, err, cmd.name)
}

// parse reads the flags and the positional arguments of a command, in any
// order. The number of positional arguments must match the ones in cmd.args.
func (a *app) parse(cmd *command, fs *flag.FlagSet, args []string) ([]string, error) {
	var positional []string
	for {
		if err := fs.Parse(args); err != nil {
			err = a.flagError(cmd, err)
			if errors.Is(err, errHelp) {
				a.commandHelp(cmd, fs)
			}
			return nil, err
		}
		rest := fs.Args()
		if len(rest) == 0 {
			break
		}
		// After "--" everything is positional, even if it looks like a flag.
		if n := len(args) - len(rest); n > 0 && args[n-1] == "--" {
			positional = append(positional, rest...)
			break
		}
		positional, args = append(positional, rest[0]), rest[1:]
	}
	if want := len(strings.Fields(cmd.args)); len(positional) != want {
		if want == 0 {
			return nil, usagef("%s takes no arguments, got %q", cmd.name, positional[0])
		}
		return nil, usagef("usage: toolshed %s %s [flags]", cmd.name, cmd.args)
	}
	return positional, nil
}

func (a *app) commandHelp(cmd *command, fs *flag.FlagSet) {
	fmt.Fprintf(a.out, "Usage: %s\n\n%s.\n\nFlags:\n",
		strings.Join(strings.Fields("toolshed "+cmd.name+" "+cmd.args+" [flags]"), " "),
		strings.ToUpper(cmd.summary[:1])+cmd.summary[1:])
	fs.SetOutput(a.out)
	fs.PrintDefaults()
}
