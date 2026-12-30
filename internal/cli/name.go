package cli

import (
	"bufio"
	"cmp"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/gitref"
	coreidentity "github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// What is still open between the person at this computer and jaira.
const (
	askForName   = "name"   // no name is set on this computer
	askIfYou     = "taken"  // the board's people list has the name; is that them?
	askForRename = "rename" // they go by another name on this board
	askIfLine    = "line"   // their key is on a line about somebody; is that them?
)

// nameQuestion is the one thing to ask the person about their name, for the
// terminal, the page and an agent alike. Ask is "" when nothing is open.
type nameQuestion struct {
	Ask string `json:"ask"`
	// Name is the one set on this computer; Here the one on the board's list
	// that the question is about.
	Name string `json:"name"`
	Here string `json:"here"`
	// Suggested is offered for a first name.
	Suggested string `json:"suggested"`
	// line is the one Here names, as it was when the question was made.
	line *people.Person
}

// nameBoard is the board at dir and the repository its people list travels in,
// or nil where there is no list to be on: no board, or no remote.
func nameBoard(dir string) (*ticket.Store, *gitref.Repo) {
	s, err := ticket.Discover(dir)
	if err != nil {
		return nil, nil
	}
	// Not a bare gitref.Repo: every fetch has to pass the journal.
	r := refsync.New(s, settings.Load().RemoteFor(s.Root), "").Repo
	if r.Usable() != nil {
		return nil, nil
	}
	return s, r
}

// openQuestion is askedHere for the page, which knows no askIfLine and asks askIfYou for
// it: its no is the same, and its yes, which names no line, is refused in answerFromPage.
func openQuestion(dir string) nameQuestion {
	q := askedHere(dir)
	if q.Ask == askIfLine {
		q.Ask = askIfYou
	}
	return q
}

// askedHere reads what is open off this computer and the people list as it
// was last fetched. It writes nothing and asks no remote.
func askedHere(dir string) nameQuestion {
	if coreidentity.ByEnv() {
		return nameQuestion{}
	}
	q := nameQuestion{Name: coreidentity.MachineName()}
	if q.Name == "" {
		q.Ask, q.Suggested = askForName, suggestedName(dir)
		return q
	}
	list, me := coreidentity.Lookup(dir)
	mine, named := list.Entry(me), list.Find(q.Name)
	unsaid := list.Unsaid(me)
	switch {
	case named != nil && named != mine:
		// With an entry of their own already they said that it is not them.
		if list.ByID(me.ID) == nil {
			q.Ask, q.Here, q.line = askIfYou, named.Name, named
		}
	case unsaid != nil:
		q.Ask, q.Here, q.line = askIfLine, unsaid.Name, unsaid
	case mine != nil && mine.Name != q.Name:
		if s, _ := nameBoard(dir); s != nil && !keepsName(s, q.Name) {
			q.Ask, q.Here = askForRename, mine.Name
		}
	}
	return q
}

// suggestedName is what to offer the person at dir as their name: the one a
// people list has for them, else git's, or "" when jaira could not take it.
func suggestedName(dir string) string {
	list, me := coreidentity.Lookup(dir)
	name := me.Git
	if p := list.ByGit(me); p != nil {
		name = p.Name
	}
	if people.Check(name) != nil {
		return ""
	}
	return name
}

// keptNameFile remembers, for one repository, the name of this computer the
// person did not want on its board, so that they are asked once per change.
func keptNameFile(s *ticket.Store) string { return filepath.Join(s.RepoStateDir(), "name-kept") }

func keepsName(s *ticket.Store, name string) bool {
	b, err := os.ReadFile(keptNameFile(s))
	return err == nil && strings.TrimSpace(string(b)) == name
}

func keepName(dir string) error {
	s, err := ticket.Discover(dir)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(s.RepoStateDir(), 0o755); err != nil {
		return err
	}
	return ticket.WriteAtomic(keptNameFile(s), []byte(coreidentity.MachineName()+"\n"))
}

// errNoList means there is no people list here to be on.
var errNoList = errors.New("there is no board with a remote here")

// errLineChanged means that the line a yes was about is another one by now.
var errLineChanged = errors.New("is not the line you were asked about any more, so nothing was changed. Look again with 'jaira whoami'")

// otherKeys are message keys of other computers that writeName met, by fingerprint.
type otherKeys struct {
	// Beside are on the person's line, whose messages they can read.
	Beside []string `json:"beside"`
	// Left are on the lines this computer stood on before, by name.
	Left map[string][]string `json:"left"`
	// Elsewhere are the lines that have this computer's own key beside others', see
	// people.List.Elsewhere.
	Elsewhere []string `json:"elsewhere"`
	// Off says that the mailbox of the person's line is off.
	Off bool `json:"mailbox_off"`
}

// lines says them to the person.
func (k otherKeys) lines() []string {
	var out []string
	for _, name := range slices.Sorted(maps.Keys(k.Left)) {
		if len(k.Left[name]) > 0 {
			out = append(out, fmt.Sprintf("Message keys of other computers stay on the line %s, only this computer's came along: %s. If one is yours, run on that computer: jaira whoami --set <name>, then jaira whoami --join.",
				inbox.Written(name), strings.Join(k.Left[name], ", ")))
		}
		out = append(out, fmt.Sprintf("What you sent from the line %s and nobody fetched yet does not count as yours any more: send it again.", inbox.Written(name)))
	}
	for _, name := range k.Elsewhere {
		out = append(out, elsewhereLine(name))
	}
	if k.Off {
		out = append(out, "Your mailbox on this board is off, nobody can write to you: 'jaira mailbox on' switches it on.")
	}
	if len(k.Beside) > 0 {
		out = append(out, fmt.Sprintf("Message keys of other computers on your line, which can read what is written to you: %s. If one is not yours, run: jaira people distrust <fingerprint>.", strings.Join(k.Beside, ", ")))
	}
	return out
}

// elsewhereLine says that this computer's key stands on the line name too, and the way out.
func elsewhereLine(name string) string {
	return fmt.Sprintf("This computer's message key also stands on the line %s, beside those of other computers, so it opens what is written to %s. "+
		"If that line is an agent's of yours, leave it. If it was yours: git config user.name %s, then jaira whoami --set <your name>, then git's name back.",
		inbox.Written(name), inbox.Written(name), shellWord(name))
}

// writeName writes the person at this computer onto the people list of the
// board at dir, under name and with their user id. shown, where not nil, is the line they
// said is them: another one that has the name by now is left alone.
func writeName(dir, name string, how people.How, shown *people.Person) (otherKeys, error) {
	others := otherKeys{Beside: []string{}, Left: map[string][]string{}, Elsewhere: []string{}}
	s, r := nameBoard(dir)
	if s == nil {
		return others, errNoList
	}
	if _, err := coreidentity.EnsureUserID(); err != nil {
		return others, err
	}
	_, me := coreidentity.Lookup(dir)
	r.AuthorName = name
	if err := takeSharedMail(s, r, me); err != nil {
		return others, err
	}
	l, _, err := people.Update(r, func(l *people.List) (bool, error) {
		clear(others.Left) // a lost race runs this again
		if shown != nil {
			if p := l.Find(name); p == nil || !p.Is(shown) {
				return false, fmt.Errorf("%q %w", name, errLineChanged)
			}
		}
		was := map[string][]string{}
		for _, p := range l.Of(me) {
			was[p.Name] = inbox.Fingerprints(p.OtherKeys(me))
		}
		did, err := l.Claim(me, name, how)
		for name, keys := range was {
			if p := l.Find(name); p != nil && !p.Has(me) {
				others.Left[p.Name] = keys
			}
		}
		return did, err
	})
	if err != nil {
		clear(others.Left) // nothing was written, so nothing moved
		return others, err
	}
	if p := l.ByID(me.ID); p != nil {
		others.Beside, others.Off = inbox.Fingerprints(p.OtherKeys(me)), p.MailboxOff()
	}
	others.Elsewhere = l.Elsewhere(me)
	return others, nil
}

// takeSharedMail reads the messages to a line that other computers stand on too, before
// this one may leave it: afterwards they are not this person's to fetch.
func takeSharedMail(s *ticket.Store, r *gitref.Repo, me people.Me) error {
	if err := r.Fetch(); err != nil {
		return err
	}
	l, err := people.Load(r)
	if err != nil {
		return err
	}
	for _, p := range l.Of(me) {
		box := newSyncer(s, nil, shownName).Mail()
		if box == nil || !p.Shared(me) {
			continue
		}
		box.Me, box.Names = append([]string{p.Name}, p.Aliases...), nil
		got, err := box.Receive()
		if err != nil {
			return err
		}
		if _, err := inbox.Record(box.Dir, got.Entries...); err != nil {
			return err
		}
	}
	return nil
}

// nameHere gives the person a name of their own on this board only.
func nameHere(dir, name string) (otherKeys, error) {
	others, err := writeName(dir, strings.TrimSpace(name), people.Rename, nil)
	if err != nil {
		return others, err
	}
	return others, keepName(dir)
}

// joinName puts the person on the entry that has the name of this computer, as this clone
// knew it when they were asked.
func joinName(dir string) (otherKeys, error) {
	name := coreidentity.MachineName()
	return joinLine(dir, name, coreidentity.People(dir).Find(name))
}

// joinLine puts the person on the entry called name, which they were shown.
// The entry keeps the name it shows: joining was a yes to who they are.
func joinLine(dir, name string, shown *people.Person) (otherKeys, error) {
	others, err := writeName(dir, name, people.Join, shown)
	if err != nil {
		return others, err
	}
	return others, keepName(dir)
}

// linkName puts the name of this computer on the people list of the board at
// dir where that takes no answer: nobody has the name, or the entry is found
// by git and nobody's id is on it. Anything else is left for openQuestion.
func linkName(dir string) (otherKeys, error) {
	name := coreidentity.MachineName()
	if name == "" || coreidentity.ByEnv() {
		return otherKeys{}, nil
	}
	list, me := coreidentity.Lookup(dir)
	if list.ByID(me.ID) != nil || list.Unsaid(me) != nil {
		return otherKeys{}, nil
	}
	if p := list.Find(name); p != nil && p != list.Entry(me) {
		return otherKeys{}, nil
	}
	return writeName(dir, name, people.Link, nil)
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

// personAsks reports whether there is a person at a terminal to ask: not a
// script, not an agent, not a command that was told --json.
func personAsks() bool { return !g.jsonOut && atATerminal() && !forAgent() }

// asker puts questions on the terminal.
type asker struct {
	cmd *cobra.Command
	in  *bufio.Reader
}

func newAsker(cmd *cobra.Command) asker { return asker{cmd, bufio.NewReader(cmd.InOrStdin())} }

func (a asker) say(format string, v ...any) { fmt.Fprintf(a.cmd.OutOrStdout(), format+"\n", v...) }

// line is one typed line, trimmed; ended says the input is over (Ctrl-D), which
// is no answer, whatever stands before it.
func (a asker) line(format string, v ...any) (line string, ended bool) {
	fmt.Fprintf(a.cmd.OutOrStdout(), format, v...)
	line, err := a.in.ReadString('\n')
	if err != nil {
		fmt.Fprintln(a.cmd.OutOrStdout())
		return "", true
	}
	return strings.TrimSpace(line), false
}

// yesNo is 'y', 'n' or, for anything else, no answer.
func (a asker) yesNo(format string, v ...any) string {
	answer, _ := a.line(format+" [y/n]: ", v...)
	switch strings.ToLower(answer) {
	case "y", "yes":
		return "y"
	case "n", "no":
		return "n"
	}
	return ""
}

// name asks for the name of this computer and keeps it. It reports whether
// there is one now.
func (a asker) name(suggested string) bool {
	a.say("What should jaira call you? The name stands on your tickets, in the chat and in\n" +
		"'jaira people', on every board of this computer.")
	prompt := "Your name: "
	if suggested != "" {
		prompt = fmt.Sprintf("Your name [%s]: ", suggested)
	}
	for {
		name, ended := a.line("%s", prompt)
		if name = cmp.Or(name, suggested); ended || name == "" {
			return false
		}
		err := coreidentity.SetMachineName(name)
		if errors.Is(err, people.ErrBadName) {
			a.say("%v", err)
			continue
		}
		if err != nil {
			a.say("jaira: the name could not be kept: %v", err)
			return false
		}
		a.say("jaira calls you %s. 'jaira whoami --set <name>' changes it.", name)
		return true
	}
}

// nameFetchWait is how long a board waits for the people list before it opens
// without having asked.
const nameFetchWait = 3 * time.Second

// fetchPeople fetches the people list of the board at dir and reports whether it
// came in time.
func fetchPeople(dir string) bool {
	_, r := nameBoard(dir)
	if r == nil {
		return false
	}
	// It may outlive the wait, and the board then has the terminal: ssh must ask
	// for no passphrase there.
	r.Env = []string{"SSH_ASKPASS_REQUIRE=force"}
	if os.Getenv("SSH_ASKPASS") == "" {
		r.Env = append(r.Env, "SSH_ASKPASS=false")
	}
	fetched := make(chan error, 1)
	go func() { fetched <- r.Fetch() }()
	select {
	case err := <-fetched:
		return err == nil
	case <-time.After(nameFetchWait):
		return false
	}
}

// settleName asks the person at the terminal what is open about their name, and
// goes on without an answer: then the next start asks again. A name is a
// nicety, so nothing that goes wrong here stops the command.
func settleName(a asker, dir string) {
	if coreidentity.ByEnv() || !personAsks() {
		return
	}
	online := false
	if askedHere(dir).Ask != "" || len(coreidentity.People(dir).People) == 0 {
		// The list may know them since, and a fresh clone has none yet.
		online = fetchPeople(dir)
	}
	defer func() { peopleCache = nil }()
	for {
		q := askedHere(dir)
		if q.Ask == askForName {
			if !a.name(q.Suggested) {
				return
			}
			continue
		}
		if !online {
			return
		}
		others, err := linkName(dir)
		switch q.Ask {
		case "":
			for _, line := range others.lines() {
				a.say("%s", line)
			}
			if err != nil {
				a.say("jaira: not on this board's people list yet: %v", err)
			}
			return
		case askIfYou, askIfLine:
			switch a.yesNo("%q is already on this board's people list%s. Is that you?", q.Here, alsoCalled(dir, q.Here)) {
			case "y":
				others, err = joinLine(dir, q.Here, q.line)
			case "n":
				name, _ := a.line("Your name on this board (elsewhere you stay %s): ", q.Name)
				if name == "" {
					return
				}
				others, err = nameHere(dir, name)
			default:
				return
			}
		case askForRename:
			switch a.yesNo("On this board you are %q. Rename to %s? %q stays yours as an alias.", q.Here, q.Name, q.Here) {
			case "y":
				others, err = writeName(dir, q.Name, people.Rename, nil)
			case "n":
				err = keepName(dir)
			default:
				return
			}
		}
		for _, line := range others.lines() {
			a.say("%s", line)
		}
		if err != nil {
			a.say("%v", err)
			if !errors.Is(err, people.ErrBadName) && !errors.Is(err, people.ErrTaken) {
				return
			}
		}
	}
}

// alsoCalled is ' (also "a, b")' for somebody on the board at dir with other
// names, quoted: an agent and a terminal read what anybody may have pushed.
func alsoCalled(dir, name string) string {
	if names := coreidentity.People(dir).Names(name); len(names) > 1 {
		return fmt.Sprintf(" (also %q)", strings.Join(names[1:], ", "))
	}
	return ""
}

// nudgeForName tells an agent to put an open question about the name to the
// person: one line on stderr, never a wait. An agent starts its work with the
// commands that call it; a person at a terminal is asked by the board itself.
// Whoever may push can write the names of the list: they are quoted.
func nudgeForName() {
	if personAsks() {
		return
	}
	q := askedHere(g.dir)
	line := ""
	switch q.Ask {
	case askForName:
		line = "no jaira name is set on this computer - ask the person what jaira should call them, then run 'jaira whoami --set <name>'; do not make one up"
	case askIfYou:
		line = fmt.Sprintf("%q is already on this board's people list%s - ask the person whether that is them; on yes run 'jaira whoami --join', on no ask for another name and run 'jaira whoami --here <name>'", q.Here, alsoCalled(g.dir, q.Here))
	case askIfLine:
		line = fmt.Sprintf("the message key of this computer is on the line %q of this board's people list%s - ask the person whether that is them; %s", q.Here, alsoCalled(g.dir, q.Here), lineAnswers(q))
	case askForRename:
		line = fmt.Sprintf("the person is %q on this board and %q on this computer - ask them whether to rename them here; on yes run: jaira whoami --set=%s - on no: jaira whoami --here=%s", q.Here, q.Name, shellWord(q.Name), shellWord(q.Here))
	default:
		return
	}
	fmt.Fprintf(os.Stderr, "jaira: %s\n", line)
}

// lineAnswers are the commands that answer askIfLine.
func lineAnswers(q nameQuestion) string {
	return fmt.Sprintf("yes: jaira whoami --set=%s, then jaira whoami --join (you are called that on every board of this computer then) - no: jaira whoami --here <another name>", shellWord(q.Here))
}

// startsSession is the PostRun of the commands an agent's session starts with.
func startsSession(cmd *cobra.Command, args []string) {
	warnNewerRelease(cmd, args)
	nudgeForName()
}

// nameFlags are what 'jaira whoami' takes to change who somebody is.
type nameFlags struct {
	set, here string
	join, ask bool
}

func (f nameFlags) given(cmd *cobra.Command) bool {
	return cmd.Flags().Changed("set") || cmd.Flags().Changed("here") || f.join || f.ask
}

func (f nameFlags) run(cmd *cobra.Command) error {
	if coreidentity.ByEnv() {
		return fail(ExitUsage, "jaira_user", "JAIRA_USER names who is acting here; unset it to choose a name")
	}
	if f.ask {
		if !personAsks() {
			fmt.Fprintln(cmd.OutOrStdout(), "No terminal to ask for your jaira name; set it with: jaira whoami --set <name>")
			return nil
		}
		newAsker(cmd).name(cmp.Or(coreidentity.MachineName(), suggestedName(g.dir)))
		return nil
	}
	if cmd.Flags().Changed("set") {
		if err := nameFailure(coreidentity.SetMachineName(f.set)); err != nil {
			return err
		}
	}
	name := coreidentity.MachineName()
	var others otherKeys
	var err error
	switch {
	case cmd.Flags().Changed("here"):
		others, err = nameHere(g.dir, f.here)
	case name == "":
		return fail(ExitUsage, "no_name", "no name is set on this computer; set it with 'jaira whoami --set <name>'")
	case f.join:
		others, err = joinName(g.dir)
	default:
		others, err = writeName(g.dir, name, people.Rename, nil)
	}
	peopleCache = nil
	if errors.Is(err, people.ErrTaken) && !cmd.Flags().Changed("here") {
		return fail(ExitValidation, "name_taken",
			"%s is your name on this computer now, but on this board somebody has it%s: if that is you, run 'jaira whoami --join'; if not, 'jaira whoami --here <another name>'", name, alsoCalled(g.dir, name))
	}
	// Without the list a name still holds on this computer.
	pending := err
	if !cmd.Flags().Changed("set") || errors.Is(err, people.ErrBadName) || errors.Is(err, errLineChanged) {
		if err := nameFailure(err); err != nil {
			return err
		}
	}
	if g.jsonOut {
		out := map[string]any{"identity": identity(), "name": name, "name_file": coreidentity.NamePath(), "published": pending == nil, "other_keys": others}
		if pending != nil {
			out["pending"] = pending.Error()
		}
		return emit(cmd.OutOrStdout(), out)
	}
	w := cmd.OutOrStdout()
	if cmd.Flags().Changed("set") {
		fmt.Fprintf(w, "jaira calls you %s on every board of this computer.\n", name)
	}
	switch {
	case pending != nil:
		fmt.Fprintf(w, "The people list does not have it yet: %v. jaira sees to it when you next use a board.\n", pending)
	default:
		fmt.Fprintf(w, "On this board you are %s.\n", identity())
	}
	for _, line := range others.lines() {
		fmt.Fprintln(w, line)
	}
	return nil
}

// nameFailure turns an error of the name code into its exit code.
func nameFailure(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, people.ErrBadName):
		return fail(ExitUsage, "bad_name", "%v", err)
	case errors.Is(err, people.ErrTaken):
		return fail(ExitValidation, "name_taken", "%v — 'jaira people' lists who has which name", err)
	case errors.Is(err, errLineChanged):
		return fail(ExitValidation, "line_changed", "%v", err)
	case errors.Is(err, errNoList):
		return fail(ExitValidation, "no_refs", "%v", err)
	}
	return fail(ExitError, "error", "%v", err)
}

// answerFromPage carries out an answer given on the page 'jaira web' serves.
func answerFromPage(dir string, a web.NameAnswer) error {
	var others otherKeys
	var err error
	switch a.Do {
	case "set":
		if err = coreidentity.SetMachineName(a.Name); err == nil {
			// What fails here is asked again, or done by the next fetch.
			others, _ = linkName(dir)
		}
	case "join":
		// The page's yes names no line. While the key is on somebody's, the question is
		// about that one or about the chosen name, and may change before the click.
		if list, me := coreidentity.Lookup(dir); list.Unsaid(me) != nil {
			return fmt.Errorf("%w: a yes is only possible in a terminal here, as the message key of this computer is on the line %q: run 'jaira whoami' in the directory of this board, it names the commands", web.ErrInvalid, list.Unsaid(me).Name)
		}
		others, err = joinName(dir)
	case "here":
		others, err = nameHere(dir, a.Name)
	case "rename":
		others, err = writeName(dir, coreidentity.MachineName(), people.Rename, nil)
	case "keep":
		err = keepName(dir)
	default:
		return fmt.Errorf("%w: unknown answer %q", web.ErrInvalid, a.Do)
	}
	switch {
	case errors.Is(err, people.ErrTaken), errors.Is(err, errLineChanged):
		return fmt.Errorf("%w: %v", web.ErrConflict, err)
	case errors.Is(err, people.ErrBadName):
		return fmt.Errorf("%w: %v", web.ErrInvalid, err)
	}
	if err == nil && len(others.Left)+len(others.Elsewhere) > 0 {
		// The page has no place for an answer: the inbox says it.
		if s, _ := nameBoard(dir); s != nil {
			now := time.Now().UTC()
			_, err = inbox.Record(s.RepoStateDir(), inbox.Entry{Key: "leftline:" + now.Format(time.RFC3339Nano), Kind: inbox.FirstKey, At: now, Text: strings.Join(others.lines(), " ")})
		}
	}
	return err
}
