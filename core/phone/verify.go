// Package phone lets a person decide about a ticket from a phone, and nobody
// else: which phones may, whether a decision really was signed by one, and the
// queue the cockpit takes decisions from. Beside it a second queue, ask.go: what
// the page asks the cockpit for, and its answers. And change.go: what the page
// writes itself, with no cockpit.
//
// Two signatures carry a decision. The phone's passkey, which the phone uses
// only after Face ID, signs a session key and the hour it ends; that key,
// which the browser never hands out, signs each decision. So the person looks
// at the phone once, for every project of this computer, and every press after
// that is still theirs, for the one project it names: a program on
// this machine can read everything stored here and still sign nothing.
//
// What it does not stop: a program running as the same user can call
// 'jaira move --force', or rewrite the files this package reads.
package phone

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	// SessionFor is how long a phone stays open after Face ID.
	SessionFor = 12 * time.Hour
	// signedFor is how long after it was signed a decision may arrive.
	signedFor = 2 * time.Minute
)

// ErrRefused is wrapped by every refusal a person can do something about: its
// text is shown on the phone.
var ErrRefused = errors.New("not accepted")

// refusal is an ErrRefused with its kind, which the page has short words for.
type refusal struct{ kind, text string }

func (r refusal) Error() string { return ErrRefused.Error() + ": " + r.text }
func (r refusal) Unwrap() error { return ErrRefused }

// refuse makes a refusal. kind is one of HEADS in
// core/mod/builtin/jaira-cockpit/hooks/phone-words.ts; a test there holds
// every kind named here against it.
func refuse(kind, format string, args ...any) error {
	return refusal{kind, fmt.Sprintf(format, args...)}
}

// Refuse is refuse for what a Check finds.
func Refuse(kind, text string) error { return refusal{kind, text} }

// KindOf is the kind of a refusal, "" of any other error.
func KindOf(err error) string {
	var r refusal
	if errors.As(err, &r) {
		return r.kind
	}
	return ""
}

// Outcome is what became of a press in parts, for a phone to show in few
// words; the long text goes beside it. This package only carries it: the
// words, and which kinds there are, belong to phone-words.ts.
type Outcome struct {
	Kind string `json:"kind"`
	// What is the one thing the kind's line names: a lane, tickets, a reason.
	What string `json:"what,omitempty"`
	// From and To are the lanes of a ticket that moved, Round the round of
	// acceptance it was in.
	From  string `json:"from,omitempty"`
	To    string `json:"to,omitempty"`
	Round int    `json:"round,omitempty"`
	// Notes are what the person still has to know.
	Notes []OutcomeNote `json:"notes,omitempty"`
}

// OutcomeNote is one of an Outcome's notes.
type OutcomeNote struct {
	Kind string `json:"kind"`
	What string `json:"what,omitempty"`
}

// refusedAs is the outcome of what jaira itself refused, nil without a kind.
func refusedAs(err error) *Outcome {
	if kind := KindOf(err); kind != "" {
		return &Outcome{Kind: kind}
	}
	return nil
}

// Phone is one registered passkey. Key is its public key as SPKI.
type Phone struct {
	Name  string    `json:"name"`
	Host  string    `json:"host"`
	ID    []byte    `json:"id"`
	Key   []byte    `json:"key"`
	Added time.Time `json:"added"`
}

// Session is a session key (SPKI) a passkey signed, valid until Expires (Unix
// seconds). The last three fields are what the browser's authenticator returned.
type Session struct {
	Phone      []byte `json:"phone"`
	Key        []byte `json:"key"`
	Expires    int64  `json:"expires"`
	AuthData   []byte `json:"auth_data"`
	ClientData []byte `json:"client_data"`
	Signature  []byte `json:"signature"`
}

// Signed is what the phone sends: Payload is the JSON of a Decision, an Ask, a
// Look or a Change, kept as the text that was signed.
type Signed struct {
	Payload   string  `json:"payload"`
	Signature []byte  `json:"signature"`
	Session   Session `json:"session"`
}

// Choice is the person's answer on one review note, the note word for word.
type Choice struct {
	Text   string `json:"text"`
	Choice string `json:"choice"`
}

// Decision is what the person chose. Commit and Stand are the ticket as the
// phone showed it; a ticket that is no longer there is not decided about.
type Decision struct {
	// ID is the phone's random number for this one press.
	ID      string   `json:"id"`
	Ticket  string   `json:"ticket"`
	Commit  string   `json:"commit"`
	Stand   string   `json:"stand"`
	At      int64    `json:"at"`
	Choices []Choice `json:"choices"`
	// Seen are the numbers of the definition-of-done items ticked as seen.
	Seen  []int  `json:"seen"`
	Typed string `json:"typed"`
}

// signedID is the phone's random number for one press.
var signedID = regexp.MustCompile(`^[0-9a-f]{32}$`)

// registerChallenge is what the passkey made with a code answers.
func registerChallenge(code string) []byte {
	return digest("jaira-register-v1\n" + code)
}

// sessionChallenge is what the passkey signs to open a session.
func sessionChallenge(key []byte, expires int64) []byte {
	return digest("jaira-session-v1\n" + strconv.FormatInt(expires, 10) + "\n" + base64.StdEncoding.EncodeToString(key))
}

// What a session key signs opens with what it is and the project it is for, so
// none passes for another: one session opens every project, and the same ticket
// may be in two.
const (
	decisionPrefix = "jaira-decision-v2\n"
	askPrefix      = "jaira-ask-v2\n"
	lookPrefix     = "jaira-look-v2\n"
	changePrefix   = "jaira-change-v2\n"
)

func digest(s string) []byte {
	h := sha256.Sum256([]byte(s))
	return h[:]
}

// verify returns the decision s carries, if one of phones signed it for
// project and its session still runs.
func verify(s Signed, project string, phones []Phone, now time.Time) (Decision, error) {
	var d Decision
	if err := open(s, decisionPrefix, project, phones, now, &d); err != nil {
		return Decision{}, err
	}
	if !signedID.MatchString(d.ID) || d.Ticket == "" || d.Stand == "" {
		return Decision{}, errUnreadable
	}
	return d, nil
}

var errUnreadable = refuse("textChanged", "what the page sent cannot be read; reload the page")

// open reads the payload of s into v, if one of phones signed it as what
// prefix names, for project, and its session still runs.
func open(s Signed, prefix, project string, phones []Phone, now time.Time, v any) error {
	var by *Phone
	for i := range phones {
		if bytes.Equal(phones[i].ID, s.Session.Phone) {
			by = &phones[i]
		}
	}
	if by == nil {
		return refuse("phoneUnknown", "this phone is not registered (any more)")
	}
	ends := time.Unix(s.Session.Expires, 0)
	if !now.Before(ends) {
		return refuse("locked", "the page was opened more than %d hours ago; open it with Face ID again", int(SessionFor.Hours()))
	}
	if ends.After(now.Add(SessionFor + time.Minute)) {
		return refuse("locked", "the session is longer than %d hours", int(SessionFor.Hours()))
	}
	if err := checkClient(s.Session.ClientData, "webauthn.get", sessionChallenge(s.Session.Key, s.Session.Expires), by.Host); err != nil {
		return err
	}
	if err := checkAuth(s.Session.AuthData, by.Host); err != nil {
		return err
	}
	passkey, err := parseKey(by.Key)
	if err != nil {
		return err
	}
	client := sha256.Sum256(s.Session.ClientData)
	signed := sha256.Sum256(append(bytes.Clone(s.Session.AuthData), client[:]...))
	if !ecdsa.VerifyASN1(passkey, signed[:], s.Session.Signature) {
		return refuse("locked", "the session was not signed by the phone %q", by.Name)
	}
	session, err := parseKey(s.Session.Key)
	if err != nil {
		return err
	}
	// WebCrypto signs as the two numbers side by side, not in ASN.1.
	if len(s.Signature) != 64 || !ecdsa.Verify(session, digest(prefix+project+"\n"+s.Payload), new(big.Int).SetBytes(s.Signature[:32]), new(big.Int).SetBytes(s.Signature[32:])) {
		return refuse("locked", "what the page sent was not signed in this session for this project, or was changed since; reload the page")
	}
	dec := json.NewDecoder(strings.NewReader(s.Payload))
	dec.DisallowUnknownFields()
	if dec.Decode(v) != nil {
		return errUnreadable
	}
	return nil
}

func parseKey(spki []byte) (*ecdsa.PublicKey, error) {
	k, err := x509.ParsePKIXPublicKey(spki)
	if err != nil {
		return nil, refuse("again", "the key cannot be read")
	}
	ec, ok := k.(*ecdsa.PublicKey)
	if !ok || ec.Curve != elliptic.P256() {
		return nil, refuse("again", "the key is not an ES256 one")
	}
	return ec, nil
}

// checkClient checks what the browser says it was asked: the challenge, and
// the page that asked.
func checkClient(raw []byte, typ string, challenge []byte, host string) error {
	var c struct {
		Type        string `json:"type"`
		Challenge   string `json:"challenge"`
		Origin      string `json:"origin"`
		CrossOrigin bool   `json:"crossOrigin"`
	}
	if err := json.Unmarshal(raw, &c); err != nil || c.Type != typ {
		return refuse("again", "the passkey's answer cannot be read")
	}
	if c.Challenge != base64.RawURLEncoding.EncodeToString(challenge) {
		return refuse("again", "the passkey answered another question")
	}
	if c.CrossOrigin || !OriginOf(c.Origin, host) {
		return refuse("again", "the passkey was used on %q, not on %s", c.Origin, host)
	}
	return nil
}

// OriginOf reports whether origin is a page served over HTTPS under host, on
// whatever port.
func OriginOf(origin, host string) bool {
	u, err := url.Parse(origin)
	return err == nil && u.Scheme == "https" && host != "" && strings.EqualFold(u.Hostname(), host)
}

const (
	flagPresent  = 0x01
	flagVerified = 0x04
	flagKey      = 0x40
)

// checkAuth checks the authenticator's own statement: which site, and that it
// verified the person rather than only felt a touch.
func checkAuth(data []byte, host string) error {
	if len(data) < 37 {
		return refuse("again", "the passkey's answer cannot be read")
	}
	if !bytes.Equal(data[:32], digest(strings.ToLower(host))) {
		return refuse("again", "the passkey belongs to another address than %s", host)
	}
	if data[32]&flagPresent == 0 || data[32]&flagVerified == 0 {
		return refuse("again", "the phone did not check who holds it (Face ID, fingerprint or its code)")
	}
	return nil
}

// credentialID is the id in the authenticator data of a new passkey.
func credentialID(data []byte) []byte {
	const at = 37 + 16
	if len(data) < at+2 || data[32]&flagKey == 0 {
		return nil
	}
	n := int(binary.BigEndian.Uint16(data[at:]))
	if n == 0 || len(data) < at+2+n {
		return nil
	}
	return data[at+2 : at+2+n]
}
