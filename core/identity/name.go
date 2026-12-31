package identity

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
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

// hereFile keeps, in a repository's state directory, the name the person goes by
// on that board only.
const hereFile = "name-here"

// HereName is the name chosen for the board at dir alone, or "".
func HereName(dir string) string {
	s, err := ticket.Discover(dir)
	if err != nil {
		return ""
	}
	name := firstLine(filepath.Join(s.RepoStateDir(), hereFile))
	if people.Check(name) != nil {
		return ""
	}
	return name
}

// SetHereName records name as the one chosen for the board at dir; "" forgets it.
func SetHereName(dir, name string) error {
	s, err := ticket.Discover(dir)
	if err != nil {
		return err
	}
	path := filepath.Join(s.RepoStateDir(), hereFile)
	if name == "" {
		if err := os.Remove(path); !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	return write(path, name+"\n")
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
