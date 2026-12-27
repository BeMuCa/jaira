// Package phonetest is a phone or a computer in software, for tests: a passkey, and the
// session key its browser holds. It writes the signed texts out itself, as the
// page's passkey.ts does, so a change to one side alone fails.
package phonetest

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/phone"
)

// The flags a real authenticator sets: somebody touched it, and it knows who.
const (
	Present  = 0x01
	Verified = 0x04
	hasKey   = 0x40
)

// Device is what somebody decides on. Origin, Site and Flags are what a real one says about
// itself; a test sets them wrong on purpose.
type Device struct {
	t       *testing.T
	ID      []byte
	passkey crypto.Signer
	Session *ecdsa.PrivateKey
	Origin  string
	Site    string
	Flags   byte
	// Project is the one whose page is open.
	Project string
}

// New is a device nobody registered yet, with a page of host open and an ES256
// passkey, as Face ID, Touch ID, Android and a security key make it.
func New(t *testing.T, host string) *Device { return NewWith(t, host, es256(t)) }

func es256(t *testing.T) *ecdsa.PrivateKey {
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

// NewWith is New with a passkey of another kind: an RSA key signs as RS256, as
// Windows Hello does on some computers.
func NewWith(t *testing.T, host string, passkey crypto.Signer) *Device {
	id := make([]byte, 16)
	_, _ = rand.Read(id)
	return &Device{t: t, ID: id, passkey: passkey, Session: es256(t), Origin: "https://" + host, Site: host, Flags: Present | Verified}
}

func digest(s string) []byte {
	h := sha256.Sum256([]byte(s))
	return h[:]
}

// SPKI is k's public key as the browser exports it.
func (d *Device) SPKI(k crypto.Signer) []byte {
	b, err := x509.MarshalPKIXPublicKey(k.Public())
	if err != nil {
		d.t.Fatal(err)
	}
	return b
}

func (d *Device) client(typ, asked string) []byte {
	b, _ := json.Marshal(map[string]any{"type": typ, "challenge": base64.RawURLEncoding.EncodeToString(digest(asked)), "origin": d.Origin, "crossOrigin": false})
	return b
}

func (d *Device) auth(flags byte) []byte {
	return append(append(digest(d.Site), flags), 0, 0, 0, 0)
}

// Registration is a new passkey made with code.
func (d *Device) Registration(code string) phone.Registration {
	auth := append(d.auth(d.Flags|hasKey), make([]byte, 16)...)
	auth = binary.BigEndian.AppendUint16(auth, uint16(len(d.ID)))
	auth = append(auth, d.ID...)
	return phone.Registration{Code: code, ID: d.ID, Key: d.SPKI(d.passkey), AuthData: auth, ClientData: d.client("webauthn.create", "jaira-register-v1\n"+strings.ReplaceAll(code, "-", ""))}
}

// Open is what the passkey signs: the session key, until expires.
func (d *Device) Open(expires time.Time) phone.Session {
	s := phone.Session{Phone: d.ID, Key: d.SPKI(d.Session), Expires: expires.Unix(), AuthData: d.auth(d.Flags)}
	s.ClientData = d.client("webauthn.get", "jaira-session-v1\n"+strconv.FormatInt(s.Expires, 10)+"\n"+base64.StdEncoding.EncodeToString(s.Key))
	client := sha256.Sum256(s.ClientData)
	sum := sha256.Sum256(append(append([]byte{}, s.AuthData...), client[:]...))
	sig, err := d.passkey.Sign(rand.Reader, sum[:], crypto.SHA256)
	if err != nil {
		d.t.Fatal(err)
	}
	s.Signature = sig
	return s
}

// Sign is an Execute pressed in session s.
func (d *Device) Sign(s phone.Session, v phone.Decision) phone.Signed {
	return d.sign(s, "jaira-decision-v2", v)
}

// Ask is a button pressed in session s that a cockpit answers.
func (d *Device) Ask(s phone.Session, v phone.Ask) phone.Signed {
	return d.sign(s, "jaira-ask-v2", v)
}

// Look is the page of session s asking for its answers.
func (d *Device) Look(s phone.Session, v phone.Look) phone.Signed {
	return d.sign(s, "jaira-look-v2", v)
}

// Change is a form sent in session s that jaira web writes itself.
func (d *Device) Change(s phone.Session, v phone.Change) phone.Signed {
	return d.sign(s, "jaira-change-v2", v)
}

func (d *Device) sign(s phone.Session, as string, v any) phone.Signed {
	payload, _ := json.Marshal(v)
	r, x, err := ecdsa.Sign(rand.Reader, d.Session, digest(as+"\n"+d.Project+"\n"+string(payload)))
	if err != nil {
		d.t.Fatal(err)
	}
	sig := make([]byte, 64)
	r.FillBytes(sig[:32])
	x.FillBytes(sig[32:])
	return phone.Signed{Payload: string(payload), Signature: sig, Session: s}
}
