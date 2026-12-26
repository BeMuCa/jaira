package cli

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/gitref"
	coreidentity "github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// nameRepo is the repository whose people list the board at dir uses, or nil
// where there is no board: jaira writes no name into a repository without one.
func nameRepo(dir string) *gitref.Repo {
	s, err := ticket.Discover(dir)
	if err != nil {
		return nil
	}
	return &gitref.Repo{Dir: s.Root, Remote: settings.Load().RemoteFor(s.Root)}
}

// chooseName makes name the jaira name of the person at this computer: in the
// people list of the board at dir, and in the per-user directory for every
// other board. A name the list refuses is recorded nowhere. When the list
// cannot be written now, a name new to it holds all the same: pending says why
// it is not there yet, and publishName brings it there when the board is next
// opened. A name the list knows would never get there that way, so it is
// refused until the remote is back.
func chooseName(dir, name string, join bool) (pending, err error) {
	name = strings.TrimSpace(name)
	if err := people.Check(name); err != nil {
		return nil, err
	}
	if name == "-" { // what the question takes for a no
		return nil, fmt.Errorf("%w: %q", people.ErrBadName, name)
	}
	pending = errors.New("there is no board here")
	if r := nameRepo(dir); r != nil && r.Usable() != nil {
		pending = errors.New("this board has no remote")
	} else if r != nil {
		r.AuthorName = name
		_, _, pending = people.Update(r, coreidentity.Claim(r.Dir, name, join))
		if errors.Is(pending, people.ErrTaken) {
			return nil, pending
		}
	}
	if pending != nil && coreidentity.Current(dir) != name {
		if _, err := coreidentity.Claim(dir, name, join)(coreidentity.People(dir)); errors.Is(err, people.ErrTaken) {
			return nil, err
		}
		if coreidentity.People(dir).Find(name) != nil {
			return nil, fmt.Errorf("the people list cannot be changed now, so nothing was: %w", pending)
		}
	}
	return pending, coreidentity.SetMachineName(name)
}

// publishName brings the name chosen on this computer into the people list of
// the board at dir, where nobody there has it yet. It talks to the remote, so
// a board opens beside it and never waits for it; what fails is tried again
// the next time.
func publishName(dir string) {
	if !coreidentity.Unpublished(dir) {
		return
	}
	if r := nameRepo(dir); r != nil {
		name := coreidentity.MachineName()
		r.AuthorName = name
		_, _, _ = people.Update(r, coreidentity.Claim(r.Dir, name, false))
	}
}

// forAgent reports whether an agent runs this command. One whose harness gives
// its commands a terminal would otherwise pass for a person.
func forAgent() bool {
	for _, k := range []string{"JAIRA_SESSION_ID", "CLAUDE_SESSION_ID", "CLAUDECODE"} {
		if os.Getenv(k) != "" {
			return true
		}
	}
	return false
}

// askName asks the person at the terminal once per computer what jaira should
// call them, if the board at dir does not know them. It asks nobody else: not
// a script, not an agent, not a command that was told --json. A name is a
// nicety, so nothing that goes wrong here stops the command.
func askName(cmd *cobra.Command, dir string) {
	if g.jsonOut || !atATerminal() || forAgent() || !coreidentity.Unnamed(dir) {
		return
	}
	// A fresh clone has not fetched the list that may know them already.
	if r := nameRepo(dir); r != nil && r.Usable() == nil && r.Fetch() == nil && !coreidentity.Unnamed(dir) {
		return
	}
	peopleCache = nil
	w, in := cmd.OutOrStdout(), bufio.NewReader(cmd.InOrStdin())
	// ok is false once the input has ended.
	read := func(prompt string) (line string, ok bool) {
		fmt.Fprint(w, prompt)
		line, err := in.ReadString('\n')
		if err != nil {
			fmt.Fprintln(w)
		}
		return strings.TrimSpace(line), err == nil
	}
	suggested := coreidentity.Suggestion(dir)
	prompt, keys := "Your name: ", "Enter: do not ask again."
	if suggested != "" {
		prompt, keys = fmt.Sprintf("Your name [%s]: ", suggested), "Enter: the name in brackets. -: do not ask again."
	}
	fmt.Fprintf(w, "What should jaira call you? The name stands on your tickets, in the chat and in\n"+
		"'jaira people', on every board of this computer.\n"+
		"%s\n'jaira whoami --set <name>' changes it later.\n", keys)
	for {
		name, ok := read(prompt)
		if ok && name == "" {
			name = suggested
		}
		if !ok || name == "" || name == "-" {
			if err := coreidentity.SetMachineName(""); err != nil {
				fmt.Fprintf(w, "jaira: could not remember that: %v\n", err)
			}
			return
		}
		pending, err := chooseName(dir, name, false)
		if errors.Is(err, people.ErrTaken) {
			yes, ok := read(fmt.Sprintf("%v. Is that you? [y/N]: ", err))
			if !ok || !strings.EqualFold(yes, "y") && !strings.EqualFold(yes, "yes") {
				continue
			}
			pending, err = chooseName(dir, name, true)
		}
		if err != nil {
			fmt.Fprintf(w, "%v\n", err)
			if !errors.Is(err, people.ErrBadName) && !errors.Is(err, people.ErrTaken) {
				return
			}
			continue
		}
		peopleCache = nil
		fmt.Fprintln(w, nameSaved(name, pending))
		return
	}
}

// nameUnused says why the name chosen on this computer is not the one jaira
// uses on this board, and what to do about it; "" when it is.
func nameUnused(name, me string) string {
	p := peopleList().Find(name)
	switch {
	case name == me || coreidentity.ByEnv() || p == nil:
		return ""
	case p == peopleList().Find(me):
		return fmt.Sprintf("the people list calls you %s here; 'jaira whoami --set %q' changes it", me, name)
	}
	why := fmt.Sprintf("a name of %s here", p.Name)
	if peopleList().Find(me) == nil && people.Check(me) == nil {
		why += fmt.Sprintf("; if that is you: jaira people alias %q %q", p.Name, me)
	}
	return why
}

// nameSaved tells the person where their new name stands.
func nameSaved(name string, pending error) string {
	line := fmt.Sprintf("jaira calls you %s on every board of this computer.", name)
	if errors.Is(pending, people.ErrNoGitName) {
		line += fmt.Sprintf("\nOnly this computer knows it: %v. Set one without colon or comma (git config --global user.name <name>) and open the board, and others see it too.", pending)
	} else if pending != nil {
		line += fmt.Sprintf("\nNot in the people list yet: %v. It gets there when you open a board that has a remote.", pending)
	}
	return line
}

// setOwnName is 'jaira whoami --set <name>'.
func setOwnName(cmd *cobra.Command, name string) error {
	if coreidentity.ByEnv() {
		return fail(ExitUsage, "jaira_user", "JAIRA_USER names who is acting here; unset it to choose the name of this computer")
	}
	name = strings.TrimSpace(name)
	pending, err := chooseName(g.dir, name, false)
	switch {
	case errors.Is(err, people.ErrBadName):
		return fail(ExitUsage, "bad_name", "%v", err)
	case errors.Is(err, people.ErrTaken):
		own := coreidentity.Suggestion(g.dir)
		if own == "" || peopleList().Find(own) != nil {
			return fail(ExitValidation, "name_taken", "%v — 'jaira people' lists who has which name", err)
		}
		return fail(ExitValidation, "name_taken", "%v — if that is you, run: jaira people alias %q %q, then this again", err, name, own)
	case err != nil:
		return err
	}
	peopleCache = nil
	if g.jsonOut {
		out := map[string]any{"identity": identity(), "name": name, "name_file": coreidentity.NamePath(), "published": pending == nil}
		if pending != nil {
			out["pending"] = pending.Error()
		}
		return emit(cmd.OutOrStdout(), out)
	}
	fmt.Fprintln(cmd.OutOrStdout(), nameSaved(name, pending))
	return nil
}

// nameFromPage takes the answer to the question 'jaira web' asks, "" for a no.
func nameFromPage(dir, name string, join bool) error {
	if strings.TrimSpace(name) == "" {
		return coreidentity.SetMachineName("")
	}
	_, err := chooseName(dir, name, join)
	switch {
	case errors.Is(err, people.ErrTaken):
		return fmt.Errorf("%w: %v", web.ErrConflict, err)
	case errors.Is(err, people.ErrBadName):
		return fmt.Errorf("%w: %v", web.ErrInvalid, err)
	}
	return err
}
