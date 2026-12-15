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
	// Parent is the id of the session that started this one, and Role what
	// this one is to it (teamlead, worker, subagent). Both are optional: a
	// file without them is a session nobody started, shown at the top level.
	Parent string `json:"parent,omitempty"`
	Role   string `json:"role,omitempty"`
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
	matches, err := filepath.Glob(filepath.Join(s.SessionsDir(), "*.json"))
	if err != nil {
		return nil, err
	}
	var out []Session
	for _, m := range matches {
		if filepath.Base(m) == "task-map.json" {
			continue
		}
		b, err := os.ReadFile(m)
		if err != nil {
			continue
		}
		var sess Session
		if err := json.Unmarshal(b, &sess); err != nil {
			continue
		}
		if sess.ID == "" {
			sess.ID = filepath.Base(m)
		}
		out = append(out, sess)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UpdatedAt > out[j].UpdatedAt })
	return out, nil
}

// Worker is a session together with the working tree that holds it, and the
// board directory whose sessions directory holds it. The two differ only for a
// board in a subdirectory of its tree.
type Worker struct {
	Session
	Tree string // top of the working tree
	Root string // the board directory the session was read from
}

// LoadAll reads the sessions of s's own working tree and of every tree in trees,
// the working trees of s's repository as git lists them. A session is counted
// once even when its tree is named twice, and a tree that cannot be read is
// skipped, so a board never fails for want of a worker's state.
func LoadAll(s *ticket.Store, trees []string) []Worker {
	type board struct{ tree, root string }
	top, sub := splitTree(s.Root, trees)
	boards := []board{{top, s.Root}}
	for _, t := range trees {
		boards = append(boards, board{t, filepath.Join(t, sub)})
	}
	seen := map[string]bool{}
	var out []Worker
	for _, b := range boards {
		st, err := ticket.At(b.root)
		if err != nil {
			continue
		}
		sess, _ := Load(st)
		for _, x := range sess {
			if seen[x.ID] {
				continue
			}
			seen[x.ID] = true
			out = append(out, Worker{Session: x, Tree: b.tree, Root: b.root})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].UpdatedAt > out[j].UpdatedAt })
	return out
}

// splitTree names the working tree that holds root, the longest of trees that
// is root or one of its parents, and root's place inside it as a path relative
// to that tree's top. Without such a tree, root is its own tree, at ".".
func splitTree(root string, trees []string) (top, sub string) {
	found := ""
	for _, t := range trees {
		if (root == t || strings.HasPrefix(root, t+string(filepath.Separator))) && len(t) > len(found) {
			found = t
		}
	}
	if found == "" {
		return root, "."
	}
	rel, err := filepath.Rel(found, root)
	if err != nil {
		return root, "."
	}
	return found, rel
}

// Stale reports whether a session has gone quiet.
func (s Session) Stale() bool {
	t, err := time.Parse(time.RFC3339, s.UpdatedAt)
	if err != nil {
		return true
	}
	return time.Since(t) > StaleAfter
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

// CleanID is s as a session id is written: what DefaultID makes of the same
// value, so an id passed on by hand matches the session it names.
func CleanID(s string) string { return sanitize(s) }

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
