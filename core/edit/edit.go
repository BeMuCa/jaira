// Package edit is the one place a ticket's content is written. The CLI, the
// terminal board and the web board each had their own copy of the rules a
// write has to obey — which fields may be set, how a tag is spelled, what a
// checklist item may hold, who may claim — and a rule changed in one was
// still wrong in the other two. Every rule now sits here, one function per
// write, and the callers keep what is genuinely theirs: flags, prompts,
// wording of the success line, plugin hooks.
//
// A refusal is a *Refusal. It carries the reason and the kind of refusal, so
// the CLI maps it to the exit code and reason it always printed and the web
// adapter maps it to a status, with neither parsing a message.
package edit

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/ticket"
)

// Kind is what sort of no a Refusal is.
type Kind int

const (
	// Usage: the request is malformed or names something that cannot be.
	Usage Kind = iota
	// Invalid: well formed, and refused by a rule of the board.
	Invalid
	// NotFound: it names something that is not there.
	NotFound
	// Failed: the write could not be made, nobody's input is wrong.
	Failed
)

// Refusal is a write that was refused. Nothing was written.
type Refusal struct {
	Reason  string
	Kind    Kind
	Message string
}

func (e *Refusal) Error() string { return e.Message }

func refuse(kind Kind, reason, format string, args ...any) error {
	return &Refusal{Reason: reason, Kind: kind, Message: fmt.Sprintf(format, args...)}
}

// BoardLanes is lane.LoadBoard for a write: a board name that is malformed or
// has nothing behind it is a usage refusal.
func BoardLanes(s *ticket.Store, board string) (*lane.Set, error) {
	if _, err := lane.NormalizeBoard(board); err != nil {
		return nil, refuse(Usage, "usage", "%v", err)
	}
	lanes, err := lane.LoadBoard(s.Root, board)
	if errors.Is(err, lane.ErrNoSuchBoard) {
		return nil, refuse(Usage, "no_such_board", "%v", err)
	}
	return lanes, err
}

// Writable refuses a ticket in a lane this installation does not have: it is
// read-only, and that has to hold for every mutation path. Enforcing it only in
// `move` would leave the rule true in name and false in practice. It returns
// the lanes of the ticket's board.
func Writable(s *ticket.Store, t *ticket.Ticket) (*lane.Set, error) {
	lanes, err := BoardLanes(s, t.Board)
	if err != nil {
		return nil, err
	}
	if _, known := lanes.Get(t.Status); !known && t.Status != "" {
		return nil, refuse(Invalid, "unknown_lane",
			"%s sits in unrecognized lane %q and is read-only; install that lane file first",
			ticket.Handle(t.ID), t.Status)
	}
	return lanes, nil
}

// foldCR folds CRLF and a lone CR to LF, as the file layer does.
var foldCR = strings.NewReplacer("\r\n", "\n", "\r", "\n")

// CleanText is the one check on every text a write takes: it refuses what a
// ticket file cannot hold — NUL and the control characters other than tab and
// newline — and folds CRLF and a lone CR to LF, as the file layer does, so a text pasted from a browser or a Windows
// editor is stored as one form. what names the text in the refusal.
func CleanText(what, text string) (string, error) {
	text = foldCR.Replace(text)
	for _, r := range text {
		if r != '\t' && r != '\n' && unicode.IsControl(r) {
			return "", refuse(Usage, "bad_text", "%s holds %U, which a ticket file cannot hold", what, r)
		}
	}
	return text, nil
}

// StripControl drops what CleanText refuses — NUL and the control characters
// other than tab and newline — for a caller holding text a person typed or
// pasted that must not be thrown away for a stray escape code in it. CR is
// folded to LF first, as CleanText does, so line breaks survive.
func StripControl(text string) string {
	return strings.Map(func(r rune) rune {
		if r != '\t' && r != '\n' && unicode.IsControl(r) {
			return -1
		}
		return r
	}, foldCR.Replace(text))
}

// CheckMode is the one rule for a mode: empty or conversational. It returns
// the form to store.
func CheckMode(v string) (string, error) {
	canon, ok := ticket.CanonicalMode(v)
	if !ok {
		return "", refuse(Usage, "bad_mode", "mode is %q or empty, got %q", ticket.ModeConversational, v)
	}
	return canon, nil
}

// lineBreak is a line break with the blank space around it.
var lineBreak = regexp.MustCompile(`[ \t]*\n\s*`)

// CleanLine is CleanText for a slot that is one line of the file — a title, a
// definition-of-done item. A line break inside one would start the next line of
// the body as something else: a second, already ticked item, a new section. It
// is folded to one space, as rewording an item already does, so a text pasted
// from a textarea is kept whole and cannot add structure.
func CleanLine(what, text string) (string, error) {
	text, err := CleanText(what, text)
	if err != nil {
		return "", err
	}
	return foldLine(text), nil
}

func foldLine(text string) string { return lineBreak.ReplaceAllString(strings.TrimSpace(text), " ") }

// CleanNote is CleanText for a note. A note may run over several lines, but
// none after the first may read as a heading, a checklist item or another note: that
// would rewrite the ticket's structure, and the gate counts such an item.
func CleanNote(what, text string) (string, error) {
	text, err := CleanText(what, text)
	if err != nil {
		return "", err
	}
	// The first line follows the note's head on the same line, where it can
	// never start one; only the continuation lines can forge structure.
	_, rest, _ := strings.Cut(text, "\n")
	for _, line := range strings.Split(rest, "\n") {
		if ticket.ReadsAsStructure(line) {
			return "", refuse(Usage, "bad_text", "%s holds a line that starts like a heading, a checklist item or a note (%q); rephrase it", what, strings.TrimSpace(line))
		}
	}
	return text, nil
}

// ResolveRef turns a handle, a prefix, or a full id into the full id of a
// ticket that exists — on the board, on a ref, or filed away. A reference
// that resolves to nothing is refused rather than written: a dead link is
// worse than no link, because it looks like a trail exists.
func ResolveRef(s *ticket.Store, ref string) (string, error) {
	t, _, err := s.LoadAnywhere(ref)
	if err != nil {
		return "", refuse(Invalid, "no_such_ticket",
			"%q does not name a ticket here, so the link would point at nothing", ref)
	}
	return t.ID, nil
}

// ResolveBlocker is ResolveRef for a blocked-by entry, which may also be a pull
// request: pr#12, any case, is written as pr#12 and waits for that pull
// request's merge. A malformed one is refused rather than looked up as a
// ticket, so "pr#12a" says what is wrong with it instead of "no such ticket".
func ResolveBlocker(s *ticket.Store, ref string) (string, error) {
	n, isPR, err := ticket.ParsePRRef(ref)
	if isPR {
		if err != nil {
			return "", refuse(Invalid, "bad_pr_ref", "%v", err)
		}
		return ticket.FormatPRRef(n), nil
	}
	return ResolveRef(s, ref)
}

// ResolveAll is ResolveRef for several, refusing the whole call if one of them
// names nothing.
func ResolveAll(s *ticket.Store, refs []string) ([]string, error) {
	var out []string
	for _, a := range refs {
		id, err := ResolveRef(s, a)
		if err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, nil
}
