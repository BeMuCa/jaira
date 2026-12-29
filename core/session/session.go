// Package session records what each agent session is currently doing.
//
// This is scratch state, stored per working tree and never committed: it changes
// every few minutes and would swamp the history of a repository whose whole point
// is readable diffs. The consequence, stated plainly, is that a teammate on their
// own clone cannot see your session — there is no sync channel for it, by design.
package session

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
)

// Session is one agent session's current focus.
type Session struct {
	ID        string `json:"id"`
	TicketID  string `json:"ticket_id,omitempty"`
	Focus     string `json:"focus"`
	Reasoning string `json:"reasoning,omitempty"`
	Model     string `json:"model,omitempty"`
	Host      string `json:"host,omitempty"`
	PID       int    `json:"pid,omitempty"`
	UpdatedAt string `json:"updated_at"`
}

// StaleAfter is how long a session may go without a checkpoint before the board
// dims it. Sessions are never deleted automatically: a crashed session's last
// known focus is useful information, not garbage.
const StaleAfter = 20 * time.Minute

// Path is where a session's state lives.
func Path(s *ticket.Store, id string) string {
	return filepath.Join(s.SessionsDir(), id+".json")
}

// Load reads every session file for this working tree.
func Load(s *ticket.Store) ([]Session, error) {
	dir := s.SessionsDir()
	// The folder is no part of the pattern: a [ in its name would match nothing.
	names, err := fs.Glob(os.DirFS(dir), "*.json")
	if err != nil {
		return nil, err
	}
	var out []Session
	for _, name := range names {
		if name == "task-map.json" {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			continue
		}
		var sess Session
		if err := json.Unmarshal(b, &sess); err != nil {
			continue
		}
		if sess.ID == "" {
			sess.ID = name
		}
		out = append(out, sess)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UpdatedAt > out[j].UpdatedAt })
	return out, nil
}

// Stale reports whether a session has gone quiet.
func (s Session) Stale() bool {
	t, err := time.Parse(time.RFC3339, s.UpdatedAt)
	if err != nil {
		return true
	}
	return time.Since(t) > StaleAfter
}

// Age is how long since the last checkpoint.
func (s Session) Age() time.Duration {
	t, err := time.Parse(time.RFC3339, s.UpdatedAt)
	if err != nil {
		return 0
	}
	return time.Since(t)
}

// Save writes a session record.
func Save(s *ticket.Store, sess Session) error {
	path := Path(s, sess.ID)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(sess, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

// Read loads one session, returning a zero value when absent.
func Read(s *ticket.Store, id string) Session {
	sess := Session{ID: id}
	if b, err := os.ReadFile(Path(s, id)); err == nil {
		_ = json.Unmarshal(b, &sess)
		sess.ID = id
	}
	return sess
}

// Remove deletes a session record.
func Remove(s *ticket.Store, id string) error {
	err := os.Remove(Path(s, id))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

// DefaultID prefers an identifier supplied by the harness, falling back to
// something stable for the shell so repeated calls update one record rather than
// littering the directory. The fallback is a random per-machine token plus the
// parent pid: ids end up in a ticket's claimed-by, which is committed, so they
// must never carry the machine's name.
func DefaultID() string {
	for _, k := range []string{"CLAUDE_SESSION_ID", "JAIRA_SESSION_ID", "TERM_SESSION_ID"} {
		if v := os.Getenv(k); v != "" {
			return sanitize(v)
		}
	}
	return sanitize(fmt.Sprintf("%s-%d", machineToken(), os.Getppid()))
}

// machineToken is a random 6-character token created once per machine and kept
// in the per-user jaira directory ($JAIRA_HOME, else ~/.jaira), in `machine-id`.
// When it cannot be stored, a fixed word keeps ids stable within the process tree.
func machineToken() string {
	const fallback = "local"
	dir := os.Getenv("JAIRA_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return fallback
		}
		dir = filepath.Join(home, ".jaira")
	}
	path := filepath.Join(dir, "machine-id")
	if b, err := os.ReadFile(path); err == nil {
		if tok := strings.TrimSpace(string(b)); len(tok) == 6 && sanitize(tok) == tok {
			return tok
		}
	}
	tok := ticket.Handle(ticket.NewID(time.Now()))
	if os.MkdirAll(dir, 0o755) != nil || os.WriteFile(path, []byte(tok+"\n"), 0o644) != nil {
		return fallback
	}
	return tok
}

// LegacyLocal reports whether id is the hostname-based form an older build wrote
// for this machine (`<hostname>-<digits>`). It only compares; no id is built
// from the hostname any more.
func LegacyLocal(id string) bool {
	host, err := os.Hostname()
	if err != nil || host == "" {
		return false
	}
	prefix := sanitize(host + "-")
	if len(prefix) >= 48 { // sanitize cut the id short: nothing but the prefix is left
		return id == prefix
	}
	digits := strings.TrimPrefix(id, prefix)
	if digits == id || digits == "" {
		return false
	}
	for _, r := range digits {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func sanitize(s string) string {
	out := make([]rune, 0, len(s))
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			out = append(out, r)
		default:
			out = append(out, '-')
		}
	}
	if len(out) > 48 {
		out = out[:48]
	}
	return string(out)
}
