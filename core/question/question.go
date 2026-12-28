// Package question reads the questions the cockpit put to the person in a chat,
// and keeps an answer given on the board until a cockpit takes it. The list of
// open questions itself is in Claude Code's store, which nothing here reaches:
// what jaira reads are the records the cockpit leaves, a file each (recordOf in
// its asks.ts). Both the records and the answers may hold what is private: they
// stay in jaira's per-user directory and go onto no ref.
package question

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/gitwt"
	"github.com/BeMuCa/jaira/core/ticket"
)

const (
	recordsDir = "questions"
	// answersFile lies among the records, whose names all have a "-".
	answersFile = recordsDir + "/answers.json"
)

// answeredFor is how long an answered question about a ticket is still read, so
// that the ticket's own question field does not ask it again while the session
// that asked has yet to clear it. As long as the cockpit lists it (ANSWERED_MS).
const answeredFor = 24 * time.Hour

// Question is one open question, or one answered just now.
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
	// IsAnswered says that the person answered it: the answer waits for a cockpit,
	// or one took it less than answeredFor ago.
	IsAnswered bool
	// Answered is when a cockpit took the answer, zero before that.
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
}

func (r record) isJustAnswered() bool {
	return r.Answer != nil && r.Answered != nil && r.Ticket != "" && time.Since(*r.Answered) < answeredFor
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
// was answered just now (IsAnswered), the one asked last first. A file that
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
		if !rec.isOpen() && !rec.isJustAnswered() {
			r.settled[path] = true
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
			Text: rec.Question, Options: rec.Options, Recommended: rec.Recommended,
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
	File    string    `json:"file"`
	Project string    `json:"project"`
	Text    string    `json:"question"`
	Options []string  `json:"options"`
	Answer  string    `json:"answer"`
	At      time.Time `json:"at"`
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
		options := q.Options
		if options == nil {
			options = []string{}
		}
		return append(all, Answer{File: q.File, Project: q.Project, Text: q.Text, Options: options, Answer: answer, At: time.Now().UTC()}), nil
	})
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
		// Gone, so that a cockpit has nothing to read every ten seconds.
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
