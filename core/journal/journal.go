// Package journal keeps what happened in a project, one line per event, on
// this machine only: under ~/.jaira, never in the repository or on a ref. A
// board can be public; the journal is private.
//
// Lines are only ever appended. jaira writes the facts itself (a lane change,
// a merged pull request, a release); the teamlead adds what no command can
// know (done, decided, stuck, now, next). Beside it lies one short summary,
// which the teamlead rewrites (summary.go).
package journal

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/BeMuCa/jaira/core/ticket"
)

// Kind is what a line records.
type Kind string

// The kinds a teamlead writes.
const (
	Done    Kind = "done"
	Decided Kind = "decided"
	Stuck   Kind = "stuck"
	Now     Kind = "now"
	Next    Kind = "next"
)

// The kinds only jaira writes.
const (
	Lane    Kind = "lane"
	Merged  Kind = "merged"
	Release Kind = "release"
	// Accepted is a ticket the teamlead accepted for a person who was away.
	Accepted Kind = "accepted"
)

// Written lists the kinds 'jaira journal add' takes.
var Written = []Kind{Done, Decided, Stuck, Now, Next}

// Entry is one line.
type Entry struct {
	At      time.Time `json:"at"`
	Kind    Kind      `json:"kind"`
	Tickets []string  `json:"tickets"`
	Text    string    `json:"text"`
	By      string    `json:"by,omitempty"`
	// From and To are the lanes of a lane change.
	From string `json:"from,omitempty"`
	To   string `json:"to,omitempty"`
	// Ref is the pull request ("#12") or the release tag.
	Ref string `json:"ref,omitempty"`
	// Moves is set by Fold: how many lane changes the line stands for.
	Moves int `json:"moves,omitempty"`
}

// key is what makes a fact the same fact read twice. Of a pull request or a
// release that is its number or tag: the title and the tickets are read again
// each time, and may have changed.
func (e Entry) key() string {
	if e.Kind != Lane {
		return string(e.Kind) + " " + e.Ref
	}
	return strings.Join([]string{string(e.Kind), strings.Join(e.Tickets, ","), e.From, e.To, e.At.UTC().Format(time.RFC3339)}, "\x00")
}

// ErrNoHome means there is no directory outside the repository to write to.
var ErrNoHome = errors.New("no home directory: the journal is private and is not written into the repository")

// Journal is the journal of one repository. All its worktrees share it.
type Journal struct{ Dir string }

// Of is the journal of the repository s belongs to.
func Of(s *ticket.Store) (*Journal, error) { return In(s, s.RepoStateDir()) }

// In is Of for a caller that already knows s.RepoStateDir(), which asks git.
func In(s *ticket.Store, dir string) (*Journal, error) {
	if rel, err := filepath.Rel(filepath.Join(s.Root, ticket.DirName), dir); err == nil && filepath.IsLocal(rel) {
		return nil, ErrNoHome
	}
	return &Journal{Dir: filepath.Join(dir, "journal")}, nil
}

func (j *Journal) file(name string) string { return filepath.Join(j.Dir, name) }

// lock keeps two writers apart. The directory and its files are the user's
// alone to read.
func (j *Journal) lock() (func(), error) {
	if err := os.MkdirAll(j.Dir, 0o700); err != nil {
		return nil, err
	}
	return ticket.LockFile(j.file("lock"))
}

// OneLine makes text fit a line: line breaks and runs of blanks become one
// blank, and control characters go, so a title from elsewhere cannot steer
// the terminal it is printed on.
func OneLine(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return -1
		}
		return r
	}, strings.ToValidUTF8(text, ""))
}

// clean is e as it may be stored and printed. Everything in it can come from
// a ref somebody else pushed: no field may carry control characters, and a
// time JSON cannot write must not keep every other line out.
func (e Entry) clean() Entry {
	e.At = e.At.UTC().Truncate(time.Second)
	if y := e.At.Year(); e.At.IsZero() || y < 1 || y > 9999 {
		e.At = time.Now().UTC().Truncate(time.Second)
	}
	for _, p := range []*string{&e.Text, &e.By, &e.From, &e.To, &e.Ref} {
		*p = OneLine(*p)
	}
	tickets := []string{}
	for _, t := range e.Tickets {
		tickets = append(tickets, OneLine(t))
	}
	e.Tickets = tickets
	return e
}

// Add appends one line.
func (j *Journal) Add(e Entry) error {
	unlock, err := j.lock()
	if err != nil {
		return err
	}
	defer unlock()
	return j.append([]Entry{e.clean()})
}

// addFacts appends, under the lock, those facts the journal does not hold yet.
func (j *Journal) addFacts(facts []Entry) error {
	if len(facts) == 0 {
		return nil
	}
	have, err := j.All()
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, e := range have {
		seen[e.key()] = true
	}
	var add []Entry
	for _, e := range facts {
		if !seen[e.key()] {
			seen[e.key()] = true
			add = append(add, e)
		}
	}
	return j.append(add)
}

// append writes under the lock. A last line cut off by a crash is closed
// first, or the new line would be lost with it.
func (j *Journal) append(entries []Entry) error {
	if len(entries) == 0 {
		return nil
	}
	var b bytes.Buffer
	for _, e := range entries {
		line, err := json.Marshal(e)
		if err != nil {
			return err
		}
		b.Write(line)
		b.WriteByte('\n')
	}
	f, err := os.OpenFile(j.file("journal.jsonl"), os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	out := b.Bytes()
	if st, err := f.Stat(); err == nil && st.Size() > 0 {
		last := make([]byte, 1)
		if _, err := f.ReadAt(last, st.Size()-1); err != nil {
			return err
		}
		if last[0] != '\n' {
			out = append([]byte{'\n'}, out...)
		}
	}
	if _, err := f.Write(out); err != nil {
		return err
	}
	return f.Close()
}

// All is every line in the order it was written. A line that cannot be read
// is left out; the rest still counts.
func (j *Journal) All() ([]Entry, error) {
	b, err := os.ReadFile(j.file("journal.jsonl"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Entry
	for line := range bytes.Lines(b) {
		var e Entry
		if json.Unmarshal(line, &e) == nil && e.Kind != "" {
			out = append(out, e)
		}
	}
	return out, nil
}

// Since is every line about something that happened at or after t, oldest
// first. A change from another machine may be written long after it happened.
func (j *Journal) Since(t time.Time) ([]Entry, error) {
	all, err := j.All()
	if err != nil {
		return nil, err
	}
	return byTime(slices.DeleteFunc(all, func(e Entry) bool { return e.At.Before(t) })), nil
}

func byTime(es []Entry) []Entry {
	sort.SliceStable(es, func(a, b int) bool { return es[a].At.Before(es[b].At) })
	return es
}

// Fold leaves one line per ticket of its lane changes, from the first lane to
// the last, at the time of the last. A ticket crosses about ten lanes, and
// whoever rewrites the summary needs only where it ended up.
func Fold(entries []Entry) []Entry {
	first := map[string]Entry{}
	moves := map[string]int{}
	last := map[string]int{}
	entries = byTime(slices.Clone(entries))
	for i, e := range entries {
		if e.Kind != Lane {
			continue
		}
		id := strings.Join(e.Tickets, ",")
		if moves[id] == 0 {
			first[id] = e
		}
		moves[id]++
		last[id] = i
	}
	var out []Entry
	for i, e := range entries {
		if e.Kind == Lane {
			id := strings.Join(e.Tickets, ",")
			if last[id] != i {
				continue
			}
			e.From, e.Moves = first[id].From, moves[id]
		}
		out = append(out, e)
	}
	return out
}

// Line is e as a person reads it, without its time.
func (e Entry) Line() string {
	parts := []string{fmt.Sprintf("%-8s", e.Kind)}
	if len(e.Tickets) > 0 {
		parts = append(parts, strings.Join(e.Tickets, ","))
	}
	if e.Ref != "" {
		parts = append(parts, e.Ref)
	}
	if e.Kind == Lane {
		move := e.From + " -> " + e.To
		if e.Moves > 1 {
			move += fmt.Sprintf(" (%d moves)", e.Moves)
		}
		parts = append(parts, move+":")
	}
	if e.Text != e.Ref { // a release is often named like its tag
		parts = append(parts, e.Text)
	}
	return strings.Join(parts, " ")
}
