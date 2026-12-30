// Package question reads the questions the cockpit put to the person in a chat,
// and keeps an answer given on the board until a cockpit takes it. The list of
// open questions itself is in Claude Code's store, which nothing here reaches:
// what jaira reads are the records the cockpit leaves, a file each (recordOf in
// its asks.ts). Both the records and the answers may hold what is private: they
// stay in jaira's per-user directory and go onto no ref.
package question

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/BeMuCa/jaira/core/gitwt"
	"github.com/BeMuCa/jaira/core/ticket"
)

const (
	recordsDir = "questions"
	// answersFile lies among the records, whose names all have a "-".
	answersFile = recordsDir + "/answers.json"
)

// dismissed is a question settled without an answer (Settled in the cockpit's threads.ts).
const dismissed = "dismissed"

// answeredFor is how long an answered question about a ticket is still read, so
// that the ticket's own question field does not ask it again while the session
// that asked has yet to clear it. As long as the cockpit lists it (ANSWERED_MS).
const answeredFor = 24 * time.Hour

// Question is one open question, or one answered just now or closed.
type Question struct {
	// File is its record, relative to the directory of records, with slashes.
	File    string
	Asked   time.Time
	Project string
	// Ticket is a handle, "" where the question is about none.
	Ticket string
	// Text is the question, and what stands under it from its second line on.
	Text        string
	Options     []string
	Recommended string
	// Lane is where its ticket waited for the person when it was asked, "" where
	// it did not or the cockpit wrote no lane.
	Lane string
	// AskedBy is the Claude Code session that asked, "" where it is not known.
	AskedBy string
	// IsAnswered says that nobody is to answer it any more: the answer waits for a
	// cockpit, one took it less than answeredFor ago, or the question about a
	// ticket was closed without one.
	IsAnswered bool
	// Answered is when a cockpit took the answer or the question was closed, zero
	// before that.
	Answered time.Time
}

// Head is the question itself: the first line of its text.
func (q Question) Head() string {
	head, _, _ := strings.Cut(strings.TrimSpace(q.Text), "\n")
	return strings.TrimSpace(head)
}

// Body is what stands under the question, "" for nothing.
func (q Question) Body() string {
	_, body, _ := strings.Cut(strings.TrimSpace(q.Text), "\n")
	return strings.Trim(body, "\n")
}

type record struct {
	Asked       time.Time  `json:"asked"`
	Project     string     `json:"project"`
	Ticket      string     `json:"ticket"`
	Question    string     `json:"question"`
	Options     []string   `json:"options"`
	Recommended string     `json:"recommended"`
	Answer      *string    `json:"answer"`
	Answered    *time.Time `json:"answered"`
	Settled     *string    `json:"settled"`
	Lane        string     `json:"lane"`
	AskedBy     string     `json:"asked_by"`
}

// isOver says that it is still read though it is settled, so that its ticket's
// question field does not ask it again. One that was closed is so without end:
// no session heard of it, and nobody clears the field.
func (r record) isOver() bool {
	if r.Answered == nil || r.Ticket == "" {
		return false
	}
	if r.Answer == nil {
		return r.Settled != nil && *r.Settled == dismissed
	}
	return time.Since(*r.Answered) < answeredFor
}

func (r record) isOpen() bool { return r.Answered == nil && r.Settled == nil }

// Project is the name the cockpit files a question under, whichever worktree of
// the repository it was asked in: the top of the main checkout.
func Project(root string) string {
	top := gitwt.Top(root)
	if top == "" {
		return root
	}
	if main := gitwt.MainCheckout(top); main != "" {
		return main
	}
	return top
}

// Reader reads the open questions of one project, again and again: a record
// that was settled once is not opened again when it no longer counts.
type Reader struct {
	home, project string
	settled       map[string]bool
}

// NewReader reads for the board at root. home is jaira's per-user directory; ""
// is one that is not known, and has no questions.
func NewReader(home, root string) *Reader {
	return &Reader{home: home, project: Project(root), settled: map[string]bool{}}
}

var notInName = regexp.MustCompile(`[^\w.-]`)

// Open is what the cockpit filed for the project and nobody settled, and what
// was answered just now or closed (IsAnswered), the one asked last first. A file that
// cannot be read is in the error, and the others are still answered.
func (r *Reader) Open() ([]Question, error) {
	if r.home == "" {
		return nil, nil
	}
	var bad []error
	// Before the records: an answer taken in between is then in neither, and not
	// in the list again for a moment.
	answers, err := readAnswers(r.home)
	if err != nil {
		bad = append(bad, err)
	}
	// The name says the project too, so that another one's files stay closed.
	mark := notInName.ReplaceAllString(filepath.Base(r.project), "_") + "-"
	dir := filepath.Join(r.home, recordsDir)
	var out []Question
	err = filepath.WalkDir(dir, func(path string, f fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			bad = append(bad, err)
			return nil
		}
		if f.IsDir() || filepath.Ext(path) != ".json" || !strings.Contains(f.Name(), mark) || r.settled[path] {
			return nil
		}
		rec, err := readRecord(path)
		if err != nil {
			bad = append(bad, fmt.Errorf("%s: %w", f.Name(), err))
			return nil
		}
		if !rec.isOpen() && !rec.isOver() {
			// The cockpit asks again in the file of one that was closed.
			r.settled[path] = rec.Settled == nil || *rec.Settled != dismissed
			return nil
		}
		if !sameDir(rec.Project, r.project) {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		q := Question{
			File: filepath.ToSlash(rel), Asked: rec.Asked, Project: rec.Project, Ticket: rec.Ticket,
			Text: rec.Question, Options: rec.Options, Recommended: rec.Recommended, Lane: rec.Lane, AskedBy: rec.AskedBy,
		}
		if rec.Answered != nil {
			q.Answered = *rec.Answered
		}
		q.IsAnswered = !rec.isOpen() || slices.ContainsFunc(answers, func(a Answer) bool { return a.File == q.File })
		out = append(out, q)
		return nil
	})
	slices.SortStableFunc(out, func(a, b Question) int { return b.Asked.Compare(a.Asked) })
	return out, errors.Join(append(bad, err)...)
}

// Current is asked without the open questions whose ticket has left the lane it
// waited in since: the move was the answer. The cockpit settles them too (moved
// in its threads.ts), but only while one is open. all are the tickets of the
// board in s; one that is in none of its places is not known, and its question
// stays.
//
// Only where tickets travel on refs is the lane read here everybody's. Without
// them the copy in this checkout may be behind, and would hide an open question:
// there it stays until a cockpit settles it or somebody closes it.
func Current(s *ticket.Store, all []*ticket.Ticket, asked []Question) []Question {
	refs, ok := s.Recorder.(interface{ Usable() error })
	isShared := ok && refs.Usable() == nil
	// Read only for a question that needs them: this runs with every look.
	gone := sync.OnceValue(func() map[string]bool {
		out := map[string]bool{}
		for id := range s.FiledAwayIDs() {
			out[ticket.Handle(id)] = true
		}
		for _, t := range s.RejectedOffBoard() {
			out[ticket.Handle(t.ID)] = true
		}
		return out
	})
	return slices.DeleteFunc(slices.Clone(asked), func(q Question) bool {
		if q.IsAnswered || q.Ticket == "" || q.Lane == "" {
			return false
		}
		var now *ticket.Ticket
		for _, t := range all {
			// Of a ticket in two files the one written last counts.
			if strings.EqualFold(ticket.Handle(t.ID), q.Ticket) && (now == nil || t.UpdatedAt.After(now.UpdatedAt)) {
				now = t
			}
		}
		if now == nil {
			return gone()[strings.ToUpper(q.Ticket)]
		}
		return isShared && now.Status != q.Lane
	})
}

func readRecord(path string) (record, error) {
	var rec record
	b, err := ticket.ReadAtomic(path)
	if err == nil {
		err = json.Unmarshal(b, &rec)
	}
	return rec, err
}

// sameDir also holds for one directory under two names, through a symlink.
func sameDir(a, b string) bool {
	a, b = filepath.Clean(filepath.FromSlash(a)), filepath.Clean(b)
	if a == b {
		return true
	}
	x, err := os.Stat(a)
	if err != nil {
		return false
	}
	y, err := os.Stat(b)
	return err == nil && os.SameFile(x, y)
}

// Answer is what the person answered on the board, as the cockpit reads it
// (boardAnswersIn in its asks.ts). Text and Options are the question as they saw
// it: one that reads differently by now is not the question they answered.
type Answer struct {
	File    string   `json:"file"`
	Project string   `json:"project"`
	Text    string   `json:"question"`
	Options []string `json:"options"`
	Answer  string   `json:"answer"`
	// Closed says that the question was closed: Answer is "" and nobody gets one.
	Closed bool      `json:"closed,omitempty"`
	At     time.Time `json:"at"`
}

// Give keeps the person's answer to q for the next look of a cockpit of its
// project. It refuses one to a question that was settled, changed or answered
// since q was read.
func Give(home string, q Question, answer string) error {
	answer = strings.TrimSpace(answer)
	if answer == "" {
		return errors.New("the answer is empty")
	}
	return changeAnswers(home, func(all []Answer) ([]Answer, error) {
		if slices.ContainsFunc(all, func(a Answer) bool { return a.File == q.File }) {
			return nil, errors.New("that question already has an answer, which waits for a cockpit")
		}
		rec, err := readRecord(filepath.Join(home, recordsDir, filepath.FromSlash(q.File)))
		switch {
		case err != nil:
			return nil, fmt.Errorf("the question could not be read again: %w", err)
		case rec.Answer != nil:
			return nil, fmt.Errorf("that question already has an answer: %s", *rec.Answer)
		case !rec.isOpen():
			return nil, errors.New("that question is no longer open")
		case rec.Question != q.Text || !slices.Equal(rec.Options, q.Options):
			return nil, errors.New("that question reads differently now; look at it again")
		}
		return append(all, answerTo(q, answer)), nil
	})
}

func answerTo(q Question, answer string) Answer {
	options := q.Options
	if options == nil {
		options = []string{}
	}
	return Answer{File: q.File, Project: q.Project, Text: q.Text, Options: options, Answer: answer, At: time.Now().UTC()}
}

// Close settles the questions without an answer, each as it was read, and says how
// many are closed now; one that was settled meanwhile counts. What could not be
// closed is in bad, and the others are closed all the same. It writes the
// record itself, for where no cockpit runs any more, and leaves word for one that
// does: that has the question on a list of its own.
func Close(home string, qs []Question) (closed int, bad []error) {
	return closeWith(home, qs, "")
}

// Record closes q with the words the person said somewhere else, as whoever
// wrote them down. It goes to no session: a cockpit only takes it off its list,
// so that nothing reaches a session as the person's own answer.
func Record(home string, q Question, words string) error {
	words = strings.TrimSpace(words)
	if words == "" {
		return errors.New("the answer is empty")
	}
	closed, bad := closeWith(home, []Question{q}, words)
	if closed == 0 && len(bad) == 0 {
		return errors.New("that question was not closed")
	}
	return errors.Join(bad...)
}

// closeWith is Close; with words the record keeps them as the answer.
func closeWith(home string, qs []Question, words string) (closed int, bad []error) {
	err := changeAnswers(home, func(all []Answer) ([]Answer, error) {
		for _, q := range qs {
			if i := slices.IndexFunc(all, func(a Answer) bool { return a.File == q.File }); i >= 0 {
				if all[i].Closed {
					closed++
				} else {
					bad = append(bad, fmt.Errorf("%s: it already has an answer, which waits for a cockpit", q.Head()))
				}
				continue
			}
			path := filepath.Join(home, recordsDir, filepath.FromSlash(q.File))
			rec, err := readRecord(path)
			switch {
			case err != nil:
				bad = append(bad, fmt.Errorf("%s: it could not be read again: %w", q.Head(), err))
				continue
			case !rec.isOpen():
				// Its own words are settled already: those here are not kept.
				if words != "" {
					bad = append(bad, fmt.Errorf("%s: it is not open any more", q.Head()))
					continue
				}
				closed++
				continue
			case rec.Question != q.Text:
				bad = append(bad, fmt.Errorf("%s: it reads differently now; look at it again", q.Head()))
				continue
			}
			if err := dismiss(path, words); err != nil {
				bad = append(bad, fmt.Errorf("%s: %w", q.Head(), err))
				continue
			}
			a := answerTo(q, words)
			a.Closed = true
			all = append(all, a)
			closed++
		}
		return all, nil
	})
	if err != nil {
		bad = append(bad, err)
	}
	return closed, bad
}

// dismiss writes into the record what the cockpit writes for its x, or with words
// what it writes for an answer. What else is in there stays, whichever version
// wrote it.
func dismiss(path, words string) error {
	b, err := ticket.ReadAtomic(path)
	if err != nil {
		return err
	}
	var rec map[string]json.RawMessage
	if err := json.Unmarshal(b, &rec); err != nil {
		return err
	}
	now, err := json.Marshal(time.Now().UTC())
	if err != nil {
		return err
	}
	rec["answered"], rec["settled"] = now, json.RawMessage(`"`+dismissed+`"`)
	if words != "" {
		answer, err := json.Marshal(words)
		if err != nil {
			return err
		}
		rec["answer"], rec["settled"] = answer, json.RawMessage(`"answered"`)
	}
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(rec); err != nil {
		return err
	}
	return ticket.WriteAtomicPrivate(path, out.Bytes())
}

// Taken forgets the answer to the question in file: a cockpit has dealt with it.
func Taken(home, file string) error {
	return changeAnswers(home, func(all []Answer) ([]Answer, error) {
		return slices.DeleteFunc(all, func(a Answer) bool { return a.File == file }), nil
	})
}

func readAnswers(home string) ([]Answer, error) {
	b, err := ticket.ReadAtomic(filepath.Join(home, answersFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var all []Answer
	if err := json.Unmarshal(b, &all); err != nil {
		return nil, fmt.Errorf("%s: %w", answersFile, err)
	}
	return all, nil
}

// changeAnswers is one read-modify-write of the answers under their lock. A file
// that cannot be read is left alone: it may hold somebody's answer.
func changeAnswers(home string, change func([]Answer) ([]Answer, error)) error {
	if home == "" {
		return errors.New("jaira's directory in the home directory is not known")
	}
	// jaira's directory can be a shared board's own .jaira/ (JAIRA_HOME).
	if err := ticket.KeepOutOfGit(filepath.Join(home, recordsDir), 0o700); err != nil {
		return err
	}
	unlock, err := ticket.LockFile(filepath.Join(home, answersFile+".lock"))
	if err != nil {
		return err
	}
	defer unlock()
	all, err := readAnswers(home)
	if err != nil {
		return err
	}
	all, err = change(all)
	if err != nil {
		return err
	}
	path := filepath.Join(home, answersFile)
	if len(all) == 0 {
		// Gone, so that a cockpit has nothing to read at every look.
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	b, err := json.MarshalIndent(all, "", "  ")
	if err != nil {
		return err
	}
	return ticket.WriteAtomicPrivate(path, append(b, '\n'))
}
