package inbox

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"strings"
	"time"

	"filippo.io/age"

	"github.com/BeMuCa/jaira/core/ticket"
)

// Mail is one message. All of it travels encrypted.
type Mail struct {
	At   time.Time `json:"at"`
	From string    `json:"from"`
	To   string    `json:"to"`
	Ask  Ask       `json:"kind"`
	// About is what the message is about: a ticket's handle, or a branch.
	About string `json:"about"`
	// Ticket is that ticket's full id; "" when About is a branch.
	Ticket string `json:"ticket,omitempty"`
	Lang   string `json:"lang"`
	Text   string `json:"text"`
	// Re is the key of the question a teamlead's answer is to (Answering.Reply); ""
	// for everything a person sends.
	Re string `json:"re,omitempty"`
	// Board is the path of the remote it was written for, see boardPath, and Typed says
	// that a person typed it, see TypedHere. Both are for steering, docs/adr/0084; ""
	// and false from an older jaira.
	Board string `json:"board,omitempty"`
	Typed bool   `json:"typed,omitempty"`
}

// envelope is one line of an inbox ref: everything anyone with the repository
// can read of a message. Sig signs the time, the signer, the box and the two slugs
// of the ref, so a line cannot be changed, or moved to another person's inbox.
// From and Text are for jaira 0.7.3 and older, which shows those two fields of
// any line; nothing here reads them.
type envelope struct {
	V   int    `json:"v"`
	At  string `json:"at"`
	By  string `json:"by"`  // the signer's ed25519 public key
	Box string `json:"box"` // age ciphertext of a sealed
	Sig string `json:"sig"`

	From string `json:"from,omitempty"`
	Text string `json:"text,omitempty"`
}

// oldReader is what a jaira that knows no encryption shows for a sealed line.
const oldReader = "(encrypted message: update jaira to read it)"

// sealed is what is inside the box. By repeats the signer: without it somebody
// could put their own signature on a ciphertext they cannot read.
type sealed struct {
	By string `json:"by"`
	Mail
}

func (e envelope) payload(to, from string) []byte {
	return []byte(strings.Join([]string{"jaira message v1", to, from, e.At, e.By, e.Box}, "\n"))
}

// key names a message everywhere on this machine: its inbox entry, its copy and
// its acknowledgement. It hashes what the signature covers, so the same message
// written down another way keeps its key.
func (e envelope) key(to, from string) string {
	sum := sha256.Sum256(e.payload(to, from))
	return "msg:" + hex.EncodeToString(sum[:10])
}

func (e envelope) at() time.Time {
	t, _ := time.Parse(time.RFC3339Nano, e.At)
	return t
}

// maxLine bounds one line of an inbox ref: the longest text in its most
// expensive encoding, with room for the keys of many computers.
const maxLine = 128 << 10

func parseEnvelope(line []byte) (envelope, bool) {
	var e envelope
	if len(line) > maxLine || json.Unmarshal(line, &e) != nil {
		return e, false
	}
	return e, e.V == 1 && e.By != "" && e.Box != "" && e.Sig != "" && !e.at().IsZero()
}

// lineKey is the key of any line of an inbox ref, sealed or not. The same line on
// another ref is another message.
func lineKey(line []byte, to, from string) string {
	if e, ok := parseEnvelope(line); ok {
		return e.key(to, from)
	}
	sum := sha256.Sum256(append([]byte(to+"\n"+from+"\n"), line...))
	return "plain:" + hex.EncodeToString(sum[:10])
}

// parsePlain reads a line jaira 0.7.3 and older wrote: a message in plain text.
// Anybody may have written it, so a ticket that is no ticket id is left out.
func parsePlain(line []byte) (Mail, bool) {
	var m Mail
	if len(line) > maxLine || json.Unmarshal(line, &m) != nil || strings.TrimSpace(m.Text) == "" {
		return Mail{}, false
	}
	out := Mail{At: m.At, Text: m.Text}
	if ticket.ValidID(m.Ticket) {
		out.Ticket, out.About = m.Ticket, ticket.Handle(m.Ticket)
	}
	return out, true
}

// encrypt is plain for whoever holds one of the keys.
func encrypt(plain []byte, to []Key) (string, error) {
	var rcpt []age.Recipient
	seen := map[string]bool{}
	for _, k := range to {
		if !seen[k.Word] {
			seen[k.Word] = true
			rcpt = append(rcpt, k.box)
		}
	}
	var buf bytes.Buffer
	w, err := age.Encrypt(&buf, rcpt...)
	if err != nil {
		return "", err
	}
	if _, err := w.Write(plain); err != nil {
		return "", err
	}
	if err := w.Close(); err != nil {
		return "", err
	}
	return b64.EncodeToString(buf.Bytes()), nil
}

// decrypt opens what encrypt made for this computer: errNotForMe when it was made
// for others, errForged when it is damaged.
func (m *machine) decrypt(box string) ([]byte, error) {
	raw, err := b64.DecodeString(box)
	if err != nil {
		return nil, errForged
	}
	r, err := age.Decrypt(bytes.NewReader(raw), m.box)
	if err != nil {
		var none *age.NoIdentityMatchError
		if errors.As(err, &none) {
			return nil, errNotForMe
		}
		return nil, errForged
	}
	plain, err := io.ReadAll(io.LimitReader(r, maxLine))
	if err != nil {
		return nil, errForged
	}
	return plain, nil
}

// seal encrypts m to the keys and signs it as this computer.
func (m *machine) seal(mail Mail, to []Key) ([]byte, envelope, error) {
	by := m.key().by()
	plain, err := json.Marshal(sealed{By: by, Mail: mail})
	if err != nil {
		return nil, envelope{}, err
	}
	box, err := encrypt(plain, to)
	if err != nil {
		return nil, envelope{}, err
	}
	e := envelope{V: 1, At: mail.At.Format(time.RFC3339Nano), By: by, Box: box, From: mail.From, Text: oldReader}
	e.Sig = b64.EncodeToString(ed25519.Sign(m.sign, e.payload(Slug(mail.To), Slug(mail.From))))
	line, err := json.Marshal(e)
	return line, e, err
}

var (
	// errForged: the signature is not one of the sender's, or what it covers
	// contradicts itself.
	errForged = errors.New("not proven to be from the sender")
	// errFresh: signed with a key on the sender's line that nobody confirmed.
	errFresh = errors.New("signed with an unconfirmed key")
	// errNotForMe: a real message, encrypted before this computer had a key.
	errNotForMe = errors.New("not encrypted for this computer")
)

// open checks one line of the inbox to <- from and decrypts it. good and fresh
// are the sender's keys; m may be nil, a computer without a key.
func (m *machine) open(e envelope, to, from string, good, fresh []Key) (Mail, Key, error) {
	sig, err := b64.DecodeString(e.Sig)
	if err != nil {
		return Mail{}, Key{}, errForged
	}
	signed := func(k Key) bool { return k.by() == e.By && ed25519.Verify(k.sign, e.payload(to, from), sig) }
	if i := slices.IndexFunc(good, signed); i < 0 {
		if i := slices.IndexFunc(fresh, signed); i >= 0 {
			return Mail{}, fresh[i], errFresh
		}
		return Mail{}, Key{}, errForged
	}
	if m == nil {
		return Mail{}, Key{}, errNotForMe
	}
	plain, err := m.decrypt(e.Box)
	if err != nil {
		return Mail{}, Key{}, err
	}
	var s sealed
	if json.Unmarshal(plain, &s) != nil || s.By != e.By || !s.At.Equal(e.at()) ||
		Slug(s.To) != to || Slug(s.From) != from || s.Mail.check() != nil {
		return Mail{}, Key{}, errForged
	}
	return s.Mail, Key{}, nil
}
