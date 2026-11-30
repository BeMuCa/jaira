package inbox

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
)

// Mail is one line of a person's inbox ref: a note somebody sent them, or
// to the assignee of a ticket they hold.
type Mail struct {
	At     time.Time `json:"at"`
	From   string    `json:"from"`
	Ticket string    `json:"ticket,omitempty"`
	Text   string    `json:"text"`
}

// Received is a message as it was read from an inbox. Key is the hash of its
// line, the same key an inbox entry for it carries, so a message is shown once
// however many fetches bring it.
type Received struct {
	Key string
	Mail
}

// Repo is what a send needs from the remote. *gitref.Repo implements it; a
// test can hand in a fake that loses races on demand.
type Repo interface {
	Usable() error
	Fetch() error
	ReadInbox(to, from string) ([]byte, string, error)
	WriteInbox(to, from string, content []byte, lease string) (string, error)
}

// sendAttempts bounds how often a send is redone after losing a race. Each
// loss means somebody else appended in between; a few rounds are plenty.
const sendAttempts = 4

// ErrBusy means the send lost every round to somebody else's. Nothing of it
// arrived; running the command again sends it on the newest inbox.
var ErrBusy = errors.New("the inbox kept changing on the remote while this message was sent")

// Send appends m to the inbox of the pair: what the sender with slug from writes
// to the recipient with slug to. It is synchronous and needs the remote: a
// message that could not be pushed is not kept anywhere to be sent later, and
// the caller is told at once.
func Send(r Repo, to, from string, m Mail) error {
	if to == "" || from == "" {
		return errors.New("inbox: no recipient or sender")
	}
	if err := r.Usable(); err != nil {
		return err
	}
	line, err := json.Marshal(m)
	if err != nil {
		return err
	}
	for range sendAttempts {
		if err := r.Fetch(); err != nil {
			return err
		}
		content, lease, err := r.ReadInbox(to, from)
		if err != nil && !errors.Is(err, gitref.ErrNoRef) {
			return err
		}
		if len(content) > 0 && content[len(content)-1] != '\n' {
			content = append(content, '\n')
		}
		next := append(append([]byte{}, content...), append(line, '\n')...)
		commit, err := r.WriteInbox(to, from, next, lease)
		// A commit with the error means the push landed and only the local copy
		// of the ref failed to move: the message is on the remote.
		if err == nil || commit != "" {
			return nil
		}
		if !errors.Is(err, gitref.ErrRaceLost) {
			return err
		}
	}
	return fmt.Errorf("%w — run it again", ErrBusy)
}

// Parse reads an inbox's messages file, one JSON message per line. A line that
// does not parse is an error and not skipped: a message that vanished unseen
// is the failure this package exists to prevent.
func Parse(content []byte) ([]Received, error) {
	var out []Received
	for i, line := range bytes.Split(content, []byte("\n")) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var m Mail
		if err := json.Unmarshal(line, &m); err != nil {
			return nil, fmt.Errorf("inbox: message line %d: %w", i+1, err)
		}
		sum := sha1.Sum(line)
		out = append(out, Received{Key: "msg:" + hex.EncodeToString(sum[:]), Mail: m})
	}
	return out, nil
}
