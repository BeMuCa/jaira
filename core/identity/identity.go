// Package identity answers "who is acting" the same way for every caller —
// the CLI, the TUI, and the core gate — so a ticket is attributed and owned
// consistently no matter which one wrote to it.
package identity

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/people"
)

// Current determines who is acting: the jaira name the board's people list
// gives this person, whom it knows by the user id of this computer or, for an
// entry without any id, by git's user.name or user.email. A person the list
// does not know acts under the name chosen on this computer (MachineName), and
// without one under git's configured name. dir scopes the git lookup to a
// particular repository.
func Current(dir string) string {
	return currentIn(Lookup(dir))
}

// Lookup is the people list of the board at dir and what this computer knows
// of the person at it.
func Lookup(dir string) (*people.List, people.Me) {
	return People(dir), Me(dir)
}

// OwnKey reads the word of this computer's message key in the jaira home directory, ""
// for none. core/inbox, which keeps the key and imports this package, sets it.
var OwnKey = func(home string) string { return "" }

// Me is what this computer knows of the person at dir without the people list.
func Me(dir string) people.Me {
	me := people.Me{ID: UserID(), Git: gitConfig(dir, "user.name"), Email: gitConfig(dir, "user.email")}
	if f := userFile("user-id"); f != "" {
		me.Key = OwnKey(filepath.Dir(f))
	}
	return me
}

// currentIn is Current from what was already read, so Aliases asks git for
// each of them once.
//
// JAIRA_USER, when set, is the only name looked up: it says who is acting on
// purpose, and everything else belongs to whoever configured this checkout and
// computer — a second agent or a teammate borrowing it must not become that
// person.
//
// Where the list has the chosen name but nothing ties that entry to this
// computer, it may be somebody else's, and the person has not said yet: they
// go on under git's name. So they do on a line that has their key and
// somebody else's id.
func currentIn(list *people.List, me people.Me) string {
	if ByEnv() {
		return list.Canonical(raw(me.Git))
	}
	if p := list.Entry(me); p != nil {
		return p.Name
	}
	if p := list.Unsaid(me); p != nil {
		return p.Name
	}
	name := MachineName()
	named := list.Find(name)
	if name != "" && named == nil {
		return name
	}
	if p := list.ByGit(me); p != nil && (name == "" || p == named) {
		return p.Name
	}
	return raw(me.Git)
}

// ByEnv reports whether JAIRA_USER names who is acting. Then git's email and
// the machine's alias file are the checkout owner's, not this person's.
func ByEnv() bool {
	return strings.TrimSpace(os.Getenv("JAIRA_USER")) != ""
}

// raw is who git's user.name and the environment say is acting, before the
// people list has been asked.
func raw(gitName string) string {
	if v := strings.TrimSpace(os.Getenv("JAIRA_USER")); v != "" {
		return v
	}
	if gitName != "" {
		return gitName
	}
	for _, k := range []string{"USER", "USERNAME", "LOGNAME"} {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
	}
	return Unknown
}

// Unknown is who acts when neither git nor the environment names anybody.
const Unknown = "unknown"

func gitConfig(dir, key string) string {
	out, err := exec.Command("git", "-C", dir, "config", key).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// People is the board's people list as the local ref in dir carries it. No
// repository, no ref or an unreadable one is an empty list: who is acting must
// always have an answer, and without a list it is the one it always was.
func People(dir string) *people.List {
	out, err := exec.Command("git", "-C", dir, "show", gitref.PeopleRef+":"+gitref.PeopleFile).Output()
	if err != nil {
		return &people.List{}
	}
	return people.Parse(out)
}

// Initials renders name as the first letter of each word, lowercased — the
// form used to stamp a sync folder, so a teammate can tell whose sweep it was
// at a glance rather than reading a full slug. A name with only one word has
// no initials to take, so its whole Slug is used instead: a folder named
// "b-20260823" tells a teammate nothing, but one named "berk-20260823" does.
// Reuses Slug for that single-word case and for the empty-name fallback, so
// there is one definition of "no usable characters" rather than two.
func Initials(name string) string {
	fields := strings.Fields(name)
	if len(fields) < 2 {
		return Slug(name)
	}
	var b strings.Builder
	for _, f := range fields {
		for _, r := range strings.ToLower(f) {
			if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
				b.WriteRune(r)
				break
			}
		}
	}
	if b.Len() == 0 {
		return Slug(name)
	}
	return b.String()
}

// Slug reduces name to a string safe as a path component: lowercase,
// [a-z0-9-] only, with runs of anything else collapsed to a single dash and
// no leading or trailing dash. A name that reduces to nothing gets a
// non-empty fallback, since an empty path component would silently write to
// the parent directory.
func Slug(name string) string {
	var b strings.Builder
	dashed := false
	for _, r := range strings.ToLower(name) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
			dashed = false
			continue
		}
		if b.Len() > 0 && !dashed {
			b.WriteByte('-')
			dashed = true
		}
	}
	s := strings.TrimRight(b.String(), "-")
	if s == "" {
		return "unnamed"
	}
	return s
}

// AliasesPath is the file listing the other names that mean you: one per line,
// blank lines and # comments ignored. It exists because jaira knew an identity
// as exactly one string, while a person is several — a git user.name on one
// machine, a work email in a ticket's assignee, a personal email in another
// repository. The ownership rail compared those strings and concluded that your
// own tickets were not yours, which trained the habit of passing --force to
// every move. $JAIRA_HOME relocates it, as it does the rest of the per-user
// state.
func AliasesPath() string { return userFile("identity") }

// userFile is a file of the per-user jaira directory, or "" without a home.
func userFile(name string) string {
	if v := os.Getenv("JAIRA_HOME"); v != "" {
		return filepath.Join(v, name)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".jaira", name)
}

// Aliases lists every string that means "me", starting with Current(dir) so the
// canonical name is always first. git's user.email is included without being
// configured, because a ticket assigned by a teammate's tooling routinely
// carries an address rather than a name, and nobody should have to discover that
// by being refused.
//
// The result is deduplicated case-insensitively and never empty.
//
// Every name the board's people list gives this person is included too, and
// git's own user.name when the list renamed it and does not give it to
// somebody else: a ticket written under any of them is this person's.
//
// JAIRA_USER, when set, narrows this to that name and the people list's names
// for it. git's email and the alias file belong to whoever configured this
// checkout and machine; under JAIRA_USER the one acting may be somebody else,
// whose list --mine must not show the owner's tickets.
func Aliases(dir string) []string { return AliasesIn(Lookup(dir)) }

// AliasesIn is Aliases from what Lookup already read.
func AliasesIn(list *people.List, git people.Me) []string {
	rawName := raw(git.Git)
	me := currentIn(list, git)
	out := []string{me}
	add := func(v string) {
		v = strings.TrimSpace(v)
		if v == "" {
			return
		}
		for _, have := range out {
			if strings.EqualFold(have, v) {
				return
			}
		}
		out = append(out, v)
	}
	for _, n := range list.Names(me)[1:] {
		add(n)
	}
	if ByEnv() {
		add(rawName)
		return out
	}
	// A git name can be shared, "vscode" in every container: where the list
	// says it is somebody else's it is not this person's.
	mine := list.Find(me)
	for _, n := range []string{rawName, git.Email} {
		if p := list.Find(n); p == nil || p == mine {
			add(n)
		}
	}
	for _, n := range aliasFile() {
		add(n)
	}
	return out
}

// Held are the names this computer holds for the person at it by itself: JAIRA_USER
// alone where it is set, else the name chosen here, git's and the alias file's. The
// people list, which everybody who may push can write, has no say in them.
func Held(dir string) []string {
	git := gitConfig(dir, "user.name")
	names := []string{raw(git)}
	if !ByEnv() {
		names = append(append(names, MachineName(), gitConfig(dir, "user.email")), aliasFile()...)
	}
	return slices.DeleteFunc(names, func(n string) bool { return strings.TrimSpace(n) == "" || n == Unknown })
}

// Own are the names of Held that the people list does not give to somebody else: it
// can take a name from the person here, never add one.
func Own(dir string) []string {
	known := Aliases(dir)
	return slices.DeleteFunc(Held(dir), func(n string) bool {
		return !slices.ContainsFunc(known, func(k string) bool { return Same(k, n) })
	})
}

// aliasFile is the names in the file at AliasesPath.
func aliasFile() []string {
	p := AliasesPath()
	if p == "" {
		return nil
	}
	content, err := os.ReadFile(p)
	if err != nil {
		return nil
	}
	var out []string
	for _, line := range strings.Split(string(content), "\n") {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
			out = append(out, line)
		}
	}
	return out
}

// Same is the one comparison every caller uses for "are these the same person":
// case-insensitive, ignoring surrounding space. Two empty strings are not the
// same person — an unassigned ticket belongs to nobody, not to everybody.
func Same(a, b string) bool {
	a, b = strings.TrimSpace(a), strings.TrimSpace(b)
	if a == "" || b == "" {
		return false
	}
	return strings.EqualFold(a, b)
}

// IsMe reports whether who names the person acting in dir, under any of their
// aliases.
func IsMe(dir, who string) bool { return Matcher(dir)(who) }

// Matcher is IsMe for many names: it reads who is acting once, here, and the
// function it returns runs no git.
func Matcher(dir string) func(who string) bool { return MatcherOf(Aliases(dir)) }

// MatcherOf is Matcher for names Aliases already found.
func MatcherOf(aliases []string) func(who string) bool {
	return func(who string) bool {
		return slices.ContainsFunc(aliases, func(a string) bool { return Same(a, who) })
	}
}
