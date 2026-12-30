package identity

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/ticket"
)

// NamePath is the file holding the jaira name chosen on this computer, once for
// every repository on it.
func NamePath() string { return userFile("name") }

// MachineName is the jaira name chosen on this computer, or "". A hand-edited
// one the people list could not carry counts as none.
func MachineName() string {
	name := firstLine(NamePath())
	if people.Check(name) != nil {
		return ""
	}
	return name
}

// SetMachineName records name as the one chosen on this computer.
func SetMachineName(name string) error {
	if err := people.Check(name); err != nil {
		return err
	}
	return write(NamePath(), "# The name jaira shows for you on every board of this computer.\n"+
		"# 'jaira whoami --set <name>' writes it.\n"+strings.TrimSpace(name)+"\n")
}

// UserID is the random id by which the people list knows this computer, or ""
// while it has none. It is no secret and proves nothing: see people.Me.
func UserID() string {
	id := firstLine(userFile("user-id"))
	if b, err := hex.DecodeString(id); err != nil || len(b) != idBytes {
		return ""
	}
	return id
}

const idBytes = 8

// EnsureUserID is UserID, made now when there is none: random, so that nothing
// about the person or the computer can be read off it.
func EnsureUserID() (string, error) {
	if id := UserID(); id != "" {
		return id, nil
	}
	path := userFile("user-id")
	if path == "" {
		return "", errNoHome
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	unlock, err := ticket.LockFile(path + ".lock")
	if err != nil {
		return "", err
	}
	defer unlock()
	if id := UserID(); id != "" {
		return id, nil // another jaira was faster
	}
	b := make([]byte, idBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	id := hex.EncodeToString(b)
	return id, write(path, "# The random id by which a board's people list knows this computer.\n"+
		"# Without it jaira asks again who you are.\n"+id+"\n")
}

var errNoHome = errors.New("no home directory to keep the name in")

// firstLine is the first line of path that is neither blank nor a comment.
func firstLine(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	// Windows Notepad may put a byte order mark before the first line.
	for _, line := range strings.Split(strings.TrimPrefix(string(b), "\ufeff"), "\n") {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
			return line
		}
	}
	return ""
}

func write(path, content string) error {
	if path == "" {
		return errNoHome
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return ticket.WriteAtomic(path, []byte(content))
}

// LinkEntry puts the user id of this computer on the entry of l that the person at dir
// goes by, or gives them one under the chosen name, where that takes no answer. Where
// the list has that name for somebody who may be another person it refuses with
// people.ErrTaken: they have to say first. Reports whether l changed.
func LinkEntry(dir string, l *people.List) (bool, error) {
	name := MachineName()
	if name == "" || ByEnv() {
		return false, nil
	}
	if _, err := EnsureUserID(); err != nil {
		return false, err
	}
	me := Me(dir)
	if l.ByID(me.ID) != nil {
		return false, nil
	}
	changed, err := l.Claim(me, name, people.Link)
	if errors.Is(err, people.ErrTaken) {
		err = fmt.Errorf("%w. If that is you, run 'jaira whoami --join'; if not, 'jaira whoami --here <another name>'", err)
	}
	return changed, err
}

// NamesOn is AliasesIn for a person who chose a name on this computer: the name they
// go by can be another one on a list that was fetched just now. nil for anybody else,
// whom every list finds under the names they have already.
func NamesOn(l *people.List, me people.Me) []string {
	if MachineName() == "" || ByEnv() {
		return nil
	}
	me.ID = UserID() // LinkEntry may have made it since
	return AliasesIn(l, me)
}
