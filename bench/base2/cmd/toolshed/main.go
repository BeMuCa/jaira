// Command toolshed is the lending desk of a neighbourhood tool library.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"toolshed/internal/desk"
	"toolshed/internal/journal"
)

// The exit codes are documented in the README; scripts rely on them.
const (
	exitOK      = 0
	exitFailure = 1
	exitUsage   = 2
	exitLocked  = 3
	exitRefused = 4
)

func main() {
	a := &app{in: os.Stdin, out: os.Stdout, errOut: os.Stderr, env: os.Getenv}
	os.Exit(a.main(os.Args[1:]))
}

// app is one run of the program with its surroundings, which tests replace.
type app struct {
	in     io.Reader
	out    io.Writer
	errOut io.Writer
	env    func(string) string

	dataDir   string
	clockFile string
}

func (a *app) main(args []string) int {
	err := a.run(args)
	if err == nil || errors.Is(err, errHelp) {
		return exitOK
	}
	fmt.Fprintf(a.errOut, "toolshed: %v\n", err)
	return exitCode(err)
}

func exitCode(err error) int {
	var usage *usageError
	var answer *desk.Error
	switch {
	case errors.As(err, &usage):
		return exitUsage
	case errors.Is(err, journal.ErrLocked):
		return exitLocked
	case errors.As(err, &answer) && answer.Kind == desk.Refused:
		return exitRefused
	}
	return exitFailure
}

func (a *app) run(args []string) error {
	a.dataDir = a.env("TOOLSHED_DATA")
	if a.dataDir == "" {
		a.dataDir = "data"
	}
	a.clockFile = a.env("TOOLSHED_CLOCK_FILE")

	// Global flags may stand before the command; the commands accept them too.
	fs := a.flags("")
	if err := fs.Parse(args); err != nil {
		return a.flagError(nil, err)
	}
	args = fs.Args()
	if len(args) == 0 {
		return usagef("a command is missing, see \"toolshed help\"")
	}
	if args[0] == "help" {
		return a.help(args[1:])
	}
	cmd, rest, err := findCommand(args)
	if err != nil {
		return err
	}
	return cmd.run(a, cmd, rest)
}
