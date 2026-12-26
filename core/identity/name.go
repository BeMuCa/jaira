package identity

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/ticket"
)

// NamePath is the file holding the jaira name chosen on this computer, once for
// every repository on it. That it exists at all means the person was asked:
// one that names nobody is a "no", and is not asked again.
func NamePath() string { return userFile("name") }

// MachineName is the jaira name chosen on this computer, or "". A hand-edited
// one the people list could not carry counts as none.
func MachineName() string {
	b, err := os.ReadFile(NamePath())
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(b), "\n") {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
			if people.Check(line) != nil {
				return ""
			}
			return line
		}
	}
	return ""
}

// SetMachineName records name as the one chosen on this computer; "" records
// that the person was asked and chose none.
func SetMachineName(name string) error {
	name = strings.TrimSpace(name)
	content := "# The name jaira shows for you on every board of this computer.\n# 'jaira whoami --set <name>' writes it.\n"
	if name != "" {
		if err := people.Check(name); err != nil {
			return err
		}
		content += name + "\n"
	}
	path := NamePath()
	if path == "" {
		return errors.New("no home directory to keep the name in")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return ticket.WriteAtomic(path, []byte(content))
}

// Unnamed reports whether the person acting in dir should be asked for a name:
// nobody asked on this computer yet, and the people list does not know them.
// Under JAIRA_USER the name is given.
func Unnamed(dir string) bool {
	path := NamePath()
	if path == "" || ByEnv() {
		return false
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		return false
	}
	list := People(dir)
	return list.Find(raw(dir)) == nil && list.Find(gitConfig(dir, "user.email")) == nil
}

// Suggestion is the name to offer the person acting in dir: git's, or "".
func Suggestion(dir string) string {
	name := gitConfig(dir, "user.name")
	if people.Check(name) != nil {
		return ""
	}
	return name
}

// Unpublished reports whether the name chosen on this computer means nobody on
// the people list in dir yet. A name the list has is left alone: it may be
// another person's, and two names chosen on two computers would otherwise take
// turns renaming one person.
func Unpublished(dir string) bool {
	name := MachineName()
	return name != "" && !ByEnv() && People(dir).Find(name) == nil
}

// Claim is the people.Update change that gives the person acting in dir name;
// join as in people.List.Claim. Without a git name they are who raw says, as
// in Current, but never "unknown", which would be everybody.
func Claim(dir, name string, join bool) func(*people.List) (bool, error) {
	gitName, email := raw(dir), gitConfig(dir, "user.email")
	if gitName == unknown {
		gitName = ""
	}
	return func(l *people.List) (bool, error) { return l.Claim(name, gitName, email, join) }
}
