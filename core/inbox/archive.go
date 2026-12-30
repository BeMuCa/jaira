package inbox

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/BeMuCa/jaira/core/ticket"
)

// ArchiveFile is this computer's own copy of every message sent and received, in
// jaira's per-user directory, one JSON object per line. Nothing but Forget takes
// a message out of it.
const ArchiveFile = PrivateDir + "/messages.jsonl"

// Stored is one message in that copy. Board says which repository it travelled
// in (gitref.Repo.Board). A message a person deleted keeps its Key, so the next
// fetch does not bring it back while it is still on its ref.
type Stored struct {
	Key     string `json:"key"`
	Board   string `json:"board,omitempty"`
	Out     bool   `json:"out,omitempty"`
	Deleted bool   `json:"deleted,omitempty"`
	// Unproven marks a message that came in plain text and unsigned, from a jaira
	// older than the encryption or from anybody who may push. From is whose inbox
	// ref it was on.
	Unproven bool `json:"unproven,omitempty"`
	// AnswerTo is Re of a deleted answer: the question stays answered.
	AnswerTo string `json:"answer_to,omitempty"`
	*Mail
}

// storedID is what a message is kept once under. The board is part of it because
// History reads by board: two clones on one computer may spell the remote's URL
// differently, and each must list the message.
type storedID struct {
	board, key string
	out        bool
}

func (s Stored) id() storedID { return storedID{s.Board, s.Key, s.Out} }

// deletedKeys are the messages a person deleted. That holds on every board.
func deletedKeys(all []Stored) map[string]bool {
	out := map[string]bool{}
	for _, s := range all {
		if s.Deleted {
			out[s.Key] = true
		}
	}
	return out
}

// maxUnproven bounds, in bytes, the unproven messages in the copy: anybody who
// may push can write them, and nothing deletes them here but a person.
const maxUnproven = 4 << 20

// size is how much of the copy s takes.
func (s Stored) size() int {
	line, _ := json.Marshal(s)
	return len(line) + 1
}

// readArchive returns every line that parses, deleted ones included.
func readArchive(home string) ([]Stored, []byte, error) {
	path, err := private(home, ArchiveFile)
	if err != nil {
		return nil, nil, err
	}
	raw, err := ticket.ReadAtomic(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	var out []Stored
	for _, line := range bytes.Split(raw, []byte("\n")) {
		if s, ok := parseStored(line); ok {
			out = append(out, s)
		}
	}
	return out, raw, nil
}

func parseStored(line []byte) (Stored, bool) {
	var s Stored
	if json.Unmarshal(line, &s) != nil || s.Key == "" || s.Mail == nil && !s.Deleted {
		return s, false
	}
	return s, true
}

// History is the messages this computer kept of one board, in the order they
// were stored.
func History(home, board string) ([]Stored, error) {
	all, _, err := readArchive(home)
	if err != nil {
		return nil, err
	}
	var out []Stored
	for _, s := range all {
		if s.Board == board && !s.Deleted {
			out = append(out, s)
		}
	}
	return out, nil
}

// repliedTo are the keys of the questions of one board that this user has answered,
// also where the answer was deleted since.
func repliedTo(home, board string) (map[string]bool, error) {
	all, _, err := readArchive(home)
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, s := range all {
		switch {
		case s.Board != board || !s.Out:
		case s.AnswerTo != "":
			out[s.AnswerTo] = true
		case s.Mail != nil && s.Re != "":
			out[s.Re] = true
		}
	}
	return out, nil
}

// Matches says whether every word of query is in the message, ignoring case.
func (s Stored) Matches(query string) bool {
	hay := strings.ToLower(strings.Join([]string{s.From, s.To, s.About, string(s.Ask), s.Text}, "\n"))
	for _, w := range strings.Fields(strings.ToLower(query)) {
		if !strings.Contains(hay, w) {
			return false
		}
	}
	return true
}

func lockArchive(home string) (func(), error) {
	if home == "" {
		return nil, errors.New("no home directory to keep messages in")
	}
	if err := makePrivate(home); err != nil {
		return nil, err
	}
	return ticket.LockFile(filepath.Join(home, ArchiveFile+".lock"))
}

// keep adds the messages that are not in the copy yet and were not deleted from it.
func keep(home string, add ...Stored) error {
	if len(add) == 0 {
		return nil
	}
	unlock, err := lockArchive(home)
	if err != nil {
		return err
	}
	defer unlock()
	have, raw, err := readArchive(home)
	if err != nil {
		return err
	}
	ids, deleted := map[storedID]bool{}, deletedKeys(have)
	for _, s := range have {
		ids[s.id()] = true
	}
	var buf bytes.Buffer
	if len(raw) > 0 && raw[len(raw)-1] != '\n' {
		buf.WriteByte('\n') // the rest of a write that was cut off
	}
	n := 0
	for _, s := range add {
		if ids[s.id()] || deleted[s.Key] {
			continue
		}
		ids[s.id()] = true
		line, err := json.Marshal(s)
		if err != nil {
			return err
		}
		buf.Write(append(line, '\n'))
		n++
	}
	if n == 0 {
		return nil
	}
	f, err := os.OpenFile(filepath.Join(home, ArchiveFile), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	if err := errors.Join(f.Chmod(0o600), writeAll(f, buf.Bytes())); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func writeAll(f *os.File, b []byte) error {
	if _, err := f.Write(b); err != nil {
		return err
	}
	return f.Sync()
}

// Forget deletes one message's text from the copy, on every board, and reports
// whether it was there. Lines it cannot read stay as they are.
func Forget(home, key string) (bool, error) {
	unlock, err := lockArchive(home)
	if err != nil {
		return false, err
	}
	defer unlock()
	_, raw, err := readArchive(home)
	if err != nil {
		return false, err
	}
	lines, found := bytes.Split(raw, []byte("\n")), false
	for i, line := range lines {
		s, ok := parseStored(line)
		if !ok || s.Key != key || s.Deleted {
			continue
		}
		found = true
		gone := Stored{Key: s.Key, Board: s.Board, Out: s.Out, Deleted: true}
		if s.Mail != nil && s.Out {
			gone.AnswerTo = s.Re
		}
		if lines[i], err = json.Marshal(gone); err != nil {
			return false, err
		}
	}
	if !found {
		return false, nil
	}
	return true, ticket.WriteAtomicPrivate(filepath.Join(home, ArchiveFile), bytes.Join(lines, []byte("\n")))
}
