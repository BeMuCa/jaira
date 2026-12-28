package phone

import (
	"bytes"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base32"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
)

const (
	// CodeFor and codeTries bound how long a one-time code can be guessed at.
	CodeFor   = 5 * time.Minute
	codeTries = 5
)

// Registry is the devices that decide on this computer, in every project alike,
// and the open code. It lies in Home/phone.
type Registry struct {
	// Home is jaira's directory of this user, ~/.jaira.
	Home string
	// Now is the clock, for tests; nil is time.Now.
	Now func() time.Time
}

func (r *Registry) now() time.Time {
	if r.Now != nil {
		return r.Now()
	}
	return time.Now()
}

func (r *Registry) file(name string) string { return filepath.Join(r.Home, "phone", name) }

var errNoHome = errors.New("this user has no home directory to keep phones in")

func lockIn(dir string) (func(), error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return ticket.LockFile(filepath.Join(dir, ".lock"))
}

// readFile fills v from a file; a missing one leaves it as it is.
func readFile(path string, v any) error {
	b, err := ticket.ReadAtomic(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err == nil {
		err = json.Unmarshal(b, v)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

func writeFile(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return ticket.WriteAtomic(path, append(b, '\n'))
}

// lock holds the registry, with every phone in it that an older jaira kept
// elsewhere.
func (r *Registry) lock() (func(), error) {
	if r.Home == "" {
		return nil, errNoHome
	}
	unlock, err := lockIn(filepath.Join(r.Home, "phone"))
	if err != nil {
		return nil, err
	}
	if err := r.adopt(); err != nil {
		unlock()
		return nil, err
	}
	return unlock, nil
}

// perProject lists where an older jaira kept each project's phones. A place
// that cannot be looked into is an error, as it may hold some.
func (r *Registry) perProject() ([]string, error) {
	var dirs []string
	for _, kind := range []string{"repo", "state"} {
		projects, err := dirsIn(filepath.Join(r.Home, kind))
		if err != nil {
			return nil, err
		}
		dirs = append(dirs, projects...)
		for _, p := range projects {
			boards, err := dirsIn(filepath.Join(p, "boards"))
			if err != nil {
				return nil, err
			}
			dirs = append(dirs, boards...)
		}
	}
	var out []string
	for _, d := range dirs {
		f := filepath.Join(d, "phone", "phones.json")
		switch _, err := os.Stat(f); {
		case err == nil:
			out = append(out, f)
		case !errors.Is(err, os.ErrNotExist):
			return nil, err
		}
	}
	return out, nil
}

// dirsIn lists the directories in dir and the links to one, none where there is
// no dir. A link to nothing holds nothing.
func dirsIn(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		path := filepath.Join(dir, e.Name())
		switch at, err := os.Stat(path); {
		case err == nil && at.IsDir():
			out = append(out, path)
		case err != nil && !errors.Is(err, os.ErrNotExist):
			return nil, err
		}
	}
	return out, nil
}

// adopt takes over the phones an older jaira registered per project, and
// deletes those files: a phone removed here must not come back from one. For
// the same reason one that cannot be read is an error and not passed over.
// The caller holds the lock.
func (r *Registry) adopt() error {
	files, err := r.perProject()
	if len(files) == 0 || err != nil {
		return err
	}
	all, err := r.registered()
	if err != nil {
		return err
	}
	for _, f := range files {
		var old []Phone
		if err := readFile(f, &old); err != nil {
			return err
		}
		for _, p := range old {
			if !slices.ContainsFunc(all, func(o Phone) bool { return bytes.Equal(o.ID, p.ID) }) {
				all = append(all, p)
			}
		}
	}
	slices.SortStableFunc(all, func(a, b Phone) int { return a.Added.Compare(b.Added) })
	if err := writeFile(r.file("phones.json"), all); err != nil {
		return err
	}
	for _, f := range files {
		if err := os.Remove(f); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

// Phones lists the registered phones, the oldest first.
func (r *Registry) Phones() ([]Phone, error) {
	if r.Home == "" {
		return nil, errNoHome
	}
	old, err := r.perProject()
	if err != nil {
		return nil, err
	}
	if len(old) > 0 {
		unlock, err := r.lock()
		if err != nil {
			return nil, err
		}
		unlock()
	}
	return r.registered()
}

// registered is Phones for a caller that holds the lock.
func (r *Registry) registered() ([]Phone, error) {
	var out []Phone
	return out, readFile(r.file("phones.json"), &out)
}

// Remove takes out every phone called name: one phone registered in two
// projects by an older jaira is here twice. What it signed and nobody carried
// out yet is refused from then on, in every project.
func (r *Registry) Remove(name string) error {
	unlock, err := r.lock()
	if err != nil {
		return err
	}
	defer unlock()
	phones, err := r.registered()
	if err != nil {
		return err
	}
	left := slices.DeleteFunc(slices.Clone(phones), func(p Phone) bool { return p.Name == name })
	if len(left) == len(phones) {
		return refuse("wrongCode", "no device is called %q", name)
	}
	return writeFile(r.file("phones.json"), left)
}

type code struct {
	Name    string    `json:"name"`
	Hash    []byte    `json:"hash"`
	Expires time.Time `json:"expires"`
	Tries   int       `json:"tries"`
}

// NewCode opens the registration of one phone under name and returns the code
// to type there. It replaces a code still open.
func (r *Registry) NewCode(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 40 {
		return "", refuse("wrongCode", "a device needs a name of at most 40 characters")
	}
	unlock, err := r.lock()
	if err != nil {
		return "", err
	}
	defer unlock()
	phones, err := r.registered()
	if err != nil {
		return "", err
	}
	for _, p := range phones {
		if p.Name == name {
			return "", refuse("wrongCode", "a device called %q is registered already; remove it or take another name", name)
		}
	}
	raw := make([]byte, 5)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	plain := base32.StdEncoding.EncodeToString(raw)
	if err := writeFile(r.file("code.json"), code{Name: name, Hash: digest(plain), Expires: r.now().Add(CodeFor)}); err != nil {
		return "", err
	}
	return plain[:4] + "-" + plain[4:], nil
}

// Enrolling reports whether a code is open.
func (r *Registry) Enrolling() bool {
	var c code
	return readFile(r.file("code.json"), &c) == nil && c.Name != "" && r.now().Before(c.Expires)
}

// normalCode is a code as it was made, however the person typed it.
func normalCode(typed string) string {
	return strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(typed))
}

// openCode is the open code if typed is it. A wrong one counts as a try. The
// caller holds the lock.
func (r *Registry) openCode(typed string) (code, error) {
	var c code
	if err := readFile(r.file("code.json"), &c); err != nil {
		return code{}, err
	}
	if c.Name == "" || !r.now().Before(c.Expires) {
		return code{}, refuse("wrongCode", "no code is open; run 'jaira web device add' on the computer")
	}
	if subtle.ConstantTimeCompare(digest(normalCode(typed)), c.Hash) == 1 {
		return c, nil
	}
	if c.Tries++; c.Tries >= codeTries {
		if err := r.closeCode(); err != nil {
			return code{}, err
		}
		return code{}, refuse("wrongCode", "wrong code, and the last try; run 'jaira web device add' again")
	}
	if err := writeFile(r.file("code.json"), c); err != nil {
		return code{}, err
	}
	return code{}, refuse("wrongCode", "wrong code, %d tries left", codeTries-c.Tries)
}

func (r *Registry) closeCode() error {
	err := os.Remove(r.file("code.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// CheckCode says whether typed is the open code, so that a phone makes no
// passkey for a wrong one. The code stays open.
func (r *Registry) CheckCode(typed string) error {
	unlock, err := r.lock()
	if err != nil {
		return err
	}
	defer unlock()
	_, err = r.openCode(typed)
	return err
}

// Registration is a new passkey as the browser returned it.
type Registration struct {
	Code       string `json:"code"`
	ID         []byte `json:"id"`
	Key        []byte `json:"key"`
	AuthData   []byte `json:"auth_data"`
	ClientData []byte `json:"client_data"`
}

// Register adds the phone in describes, for pages under host, and closes the
// code. It returns the phone's name.
func (r *Registry) Register(in Registration, host string) (string, error) {
	unlock, err := r.lock()
	if err != nil {
		return "", err
	}
	defer unlock()
	c, err := r.openCode(in.Code)
	if err != nil {
		return "", err
	}
	if err := checkClient(in.ClientData, "webauthn.create", registerChallenge(normalCode(in.Code)), host); err != nil {
		return "", err
	}
	if err := checkAuth(in.AuthData, host); err != nil {
		return "", err
	}
	if len(in.ID) == 0 || !bytes.Equal(credentialID(in.AuthData), in.ID) {
		return "", refuse("wrongCode", "the passkey's answer cannot be read")
	}
	if _, err := passkey(in.Key); err != nil {
		return "", err
	}
	phones, err := r.registered()
	if err != nil {
		return "", err
	}
	for _, p := range phones {
		if bytes.Equal(p.ID, in.ID) {
			return "", refuse("wrongCode", "this device is registered already, as %q", p.Name)
		}
	}
	// Closed first: a code must not register two phones, whatever fails here.
	if err := r.closeCode(); err != nil {
		return "", err
	}
	return c.Name, writeFile(r.file("phones.json"), append(phones, Phone{Name: c.Name, Host: strings.ToLower(host), ID: in.ID, Key: in.Key, Added: r.now().UTC()}))
}
