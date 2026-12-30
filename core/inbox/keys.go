package inbox

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"filippo.io/age"

	"github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/ticket"
)

// MachineKeyFile holds this computer's secret message keys, in jaira's per-user
// directory.
const MachineKeyFile = PrivateDir + "/message-key"

const (
	keyWord     = people.KeyPrefix + "v1."
	endorseWord = people.EndorsePrefix + "v1."
)

var b64 = base64.RawURLEncoding.Strict()

// Key is the public half of one computer's message keys: what to encrypt to and
// what its signatures are checked with. Word is how the people list carries it.
type Key struct {
	Word string
	box  *age.X25519Recipient
	sign ed25519.PublicKey
}

func newKey(box *age.X25519Recipient, sign ed25519.PublicKey) Key {
	return Key{Word: keyWord + box.String() + "." + b64.EncodeToString(sign), box: box, sign: sign}
}

func parseKey(word string) (Key, bool) {
	rest, ok := strings.CutPrefix(word, keyWord)
	if !ok {
		return Key{}, false
	}
	boxed, signed, ok := strings.Cut(rest, ".")
	if !ok {
		return Key{}, false
	}
	box, err := age.ParseX25519Recipient(boxed)
	if err != nil {
		return Key{}, false
	}
	sign, err := b64.DecodeString(signed)
	if err != nil || len(sign) != ed25519.PublicKeySize {
		return Key{}, false
	}
	k := newKey(box, sign)
	return k, k.Word == word
}

func (k Key) by() string { return b64.EncodeToString(k.sign) }

// Fingerprint is the short form two people compare: eighty bits of the hash of
// both public keys.
func (k Key) Fingerprint() string {
	sum := sha256.Sum256([]byte(k.Word))
	h := hex.EncodeToString(sum[:10])
	parts := make([]string, 0, 5)
	for i := 0; i < len(h); i += 4 {
		parts = append(parts, h[i:i+4])
	}
	return strings.Join(parts, "-")
}

func sameFingerprint(a, b string) bool { return TypedID(a) == TypedID(b) }

// TypedID is the Key.ID of a fingerprint as a person types it: in any case, with dashes,
// spaces or neither.
func TypedID(fingerprint string) string {
	return strings.ToLower(strings.NewReplacer("-", "", " ", "").Replace(strings.TrimSpace(fingerprint)))
}

// machine is this computer's secret keys.
type machine struct {
	box  *age.X25519Identity
	sign ed25519.PrivateKey
}

func (m *machine) key() Key { return newKey(m.box.Recipient(), m.sign.Public().(ed25519.PublicKey)) }

type machineFile struct {
	Age  string `json:"age"`
	Sign []byte `json:"sign"` // the ed25519 seed
}

func init() {
	identity.OwnKey = func(home string) string {
		m, err := loadMachine(home)
		if err != nil {
			return ""
		}
		return m.key().Word
	}
}

// loadMachine reads this computer's keys. fs.ErrNotExist means it has none yet.
// A file others may read is closed to them again.
func loadMachine(home string) (*machine, error) {
	path, err := private(home, MachineKeyFile)
	if err != nil {
		return nil, err
	}
	raw, err := ticket.ReadAtomic(path)
	if err != nil {
		return nil, err
	}
	if fi, err := os.Stat(path); err == nil && runtime.GOOS != "windows" && fi.Mode().Perm()&0o077 != 0 {
		if err := os.Chmod(path, 0o600); err != nil {
			return nil, fmt.Errorf("%s is readable by others: %w", path, err)
		}
	}
	var f machineFile
	if err := json.Unmarshal(raw, &f); err != nil || len(f.Sign) != ed25519.SeedSize {
		return nil, badMachineFile(path)
	}
	box, err := age.ParseX25519Identity(f.Age)
	if err != nil {
		return nil, badMachineFile(path)
	}
	return &machine{box: box, sign: ed25519.NewKeyFromSeed(f.Sign)}, nil
}

// A damaged key file is never replaced: it may still be repaired, and a new key
// opens none of the messages sent to the old one.
func badMachineFile(path string) error {
	return fmt.Errorf("%s holds no readable message key; restore it, or move it away to get a new key", path)
}

// ensureMachine is loadMachine that makes the keys when there are none.
func ensureMachine(home string) (*machine, error) {
	if home == "" {
		return nil, errors.New("no home directory to keep a message key in")
	}
	m, err := loadMachine(home)
	if !errors.Is(err, fs.ErrNotExist) {
		return m, err
	}
	if err := makePrivate(home); err != nil {
		return nil, err
	}
	unlock, err := ticket.LockFile(filepath.Join(home, MachineKeyFile+".lock"))
	if err != nil {
		return nil, err
	}
	defer unlock()
	if m, err := loadMachine(home); !errors.Is(err, fs.ErrNotExist) {
		return m, err // another process made them meanwhile
	}
	box, err := age.GenerateX25519Identity()
	if err != nil {
		return nil, err
	}
	_, sign, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(machineFile{Age: box.String(), Sign: sign.Seed()})
	if err != nil {
		return nil, err
	}
	if err := ticket.WriteAtomicPrivate(filepath.Join(home, MachineKeyFile), append(raw, '\n')); err != nil {
		return nil, err
	}
	return &machine{box: box, sign: sign}, nil
}

func endorsePayload(word string) []byte { return []byte("jaira endorses key v1\n" + word) }

// endorse is the word that says: the computer holding m vouches for k as another
// computer of the same person.
func (m *machine) endorse(k Key) string {
	sig := ed25519.Sign(m.sign, endorsePayload(k.Word))
	return endorseWord + m.key().by() + "." + b64.EncodeToString(sig)
}

// endorsed says whether one of the words is a signature of k by a key in good.
func endorsed(k Key, words []string, good []Key) bool {
	for _, w := range words {
		rest, ok := strings.CutPrefix(w, endorseWord)
		if !ok {
			continue
		}
		by, sig, ok := strings.Cut(rest, ".")
		if !ok {
			continue
		}
		raw, err := b64.DecodeString(sig)
		if err != nil {
			continue
		}
		if slices.ContainsFunc(good, func(g Key) bool {
			return g.by() == by && ed25519.Verify(g.sign, endorsePayload(k.Word), raw)
		}) {
			return true
		}
	}
	return false
}
