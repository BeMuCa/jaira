package inbox

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/people"
)

// A control line is what one computer of a person tells another one of theirs
// (core/remote): sealed like a message, with the same keys, but to one computer and
// from one computer, both named by their key. What is signed starts with another
// word than a message's, so that neither ever passes for the other.

// ID names a computer in a ref: its key's fingerprint without the dashes.
func (k Key) ID() string { return strings.ReplaceAll(k.Fingerprint(), "-", "") }

// MyKeys are the keys of this user's computers that count here: this computer's own
// one, and those the user confirmed. fs.ErrNotExist means this computer has none
// yet; see OpenMailbox.
func (b *Box) MyKeys() (own Key, others []Key, err error) {
	m, err := loadMachine(b.Home)
	if err != nil {
		return Key{}, nil, err
	}
	l, err := people.Load(b.Repo)
	if err != nil {
		return Key{}, nil, err
	}
	r, err := b.roster(l)
	if err != nil {
		return Key{}, nil, err
	}
	own = m.key()
	good, _ := r.keys(b.me())
	return own, slices.DeleteFunc(slices.Clone(good), func(k Key) bool { return k.Word == own.Word }), nil
}

type sealedControl struct {
	By   string          `json:"by"`
	At   string          `json:"at"`
	To   string          `json:"to"`
	Body json.RawMessage `json:"body"`
}

func controlPayload(e envelope, to, from string) []byte {
	return []byte(strings.Join([]string{"jaira control v1", to, from, e.At, e.By, e.Box}, "\n"))
}

func controlID(e envelope, to, from string) string {
	sum := sha256.Sum256(controlPayload(e, to, from))
	return hex.EncodeToString(sum[:10])
}

// SealControl is body as one line from this computer that only to can read, and the
// ID the line has there.
func (b *Box) SealControl(to Key, body any) (line []byte, id string, err error) {
	m, err := loadMachine(b.Home)
	if err != nil {
		return nil, "", err
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, "", err
	}
	own := m.key()
	e := envelope{V: 1, At: b.now().UTC().Format(time.RFC3339Nano), By: own.by()}
	plain, err := json.Marshal(sealedControl{By: e.By, At: e.At, To: to.ID(), Body: raw})
	if err != nil {
		return nil, "", err
	}
	if e.Box, err = encrypt(plain, []Key{to}); err != nil {
		return nil, "", err
	}
	e.Sig = b64.EncodeToString(ed25519.Sign(m.sign, controlPayload(e, to.ID(), own.ID())))
	line, err = json.Marshal(e)
	if err == nil && len(line) > maxLine {
		return nil, "", ErrBadMail
	}
	return line, controlID(e, to.ID(), own.ID()), err
}

// Control is an opened control line. ID is the same for the same line however it is
// written down, and no other line has it.
type Control struct {
	ID   string
	At   time.Time
	Body json.RawMessage
}

// OpenControl opens a line that from wrote to this computer. Any error means it is
// not proven to be that.
func (b *Box) OpenControl(line []byte, from Key) (Control, error) {
	m, err := loadMachine(b.Home)
	if err != nil {
		return Control{}, err
	}
	e, ok := parseEnvelope(line)
	if !ok {
		return Control{}, errForged
	}
	to := m.key().ID()
	sig, err := b64.DecodeString(e.Sig)
	if err != nil || e.By != from.by() || !ed25519.Verify(from.sign, controlPayload(e, to, from.ID()), sig) {
		return Control{}, errForged
	}
	plain, err := m.decrypt(e.Box)
	if err != nil {
		return Control{}, err
	}
	var s sealedControl
	if json.Unmarshal(plain, &s) != nil || s.By != e.By || s.At != e.At || s.To != to {
		return Control{}, errForged
	}
	return Control{ID: controlID(e, to, from.ID()), At: e.at(), Body: s.Body}, nil
}

// ControlID is the ID of a line that computer from wrote to computer to, without
// opening it; "" for what is no line. Only for the lines this computer wrote itself.
func ControlID(line []byte, to, from string) string {
	e, ok := parseEnvelope(line)
	if !ok {
		return ""
	}
	return controlID(e, to, from)
}

// ControlAt is when a line says it was written, without opening it. Only for the
// lines this computer wrote itself.
func ControlAt(line []byte) time.Time {
	e, _ := parseEnvelope(line)
	return e.at()
}
