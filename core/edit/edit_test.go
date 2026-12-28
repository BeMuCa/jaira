package edit

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
)

// One check for every text a write takes: what a ticket file cannot hold is
// refused as usage, a CR in either form is folded to LF, and tab and newline
// stay.
func TestCleanText(t *testing.T) {
	for _, tc := range []struct {
		name, in, want string
		refused        bool
	}{
		{name: "plain", in: "plain", want: "plain"},
		{name: "tab and newline", in: "a\tb\nc", want: "a\tb\nc"},
		{name: "crlf", in: "a\r\nb", want: "a\nb"},
		{name: "lone cr", in: "a\rb", want: "a\nb"},
		{name: "umlauts", in: "äöü ß", want: "äöü ß"},
		{name: "nul", in: "a\x00b", refused: true},
		{name: "bell", in: "a\x07b", refused: true},
		{name: "escape", in: "a\x1bb", refused: true},
		{name: "delete", in: "a\x7fb", refused: true},
		{name: "c1 control", in: "a\u0085b", refused: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := CleanText("the note", tc.in)
			var r *Refusal
			if tc.refused {
				if !errors.As(err, &r) || r.Kind != Usage || r.Reason != "bad_text" {
					t.Fatalf("CleanText(%q) = %q, %v; want a bad_text usage refusal", tc.in, got, err)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("CleanText(%q) = %q, %v; want %q", tc.in, got, err, tc.want)
			}
		})
	}
}

// RejectKind is the one rule for which kind a rejection carries: wontfix unless
// asked, obsolete on request, and never a kind beside --duplicate-of.
func TestRejectKind(t *testing.T) {
	for _, tc := range []struct {
		name, kind string
		given      bool
		dup, want  string
		refused    bool
	}{
		{name: "default", kind: "", want: "wontfix"},
		{name: "default flag value", kind: "wontfix", want: "wontfix"},
		{name: "obsolete", kind: "obsolete", given: true, want: "obsolete"},
		{name: "duplicate kind typed", kind: "duplicate", given: true, refused: true},
		{name: "empty kind typed", kind: "", given: true, refused: true},
		{name: "duplicate of", kind: "wontfix", dup: "ABC123", want: "wontfix"},
		{name: "duplicate of beside a kind", kind: "obsolete", given: true, dup: "ABC123", refused: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := RejectKind(tc.kind, tc.given, tc.dup)
			var r *Refusal
			if tc.refused {
				if !errors.As(err, &r) || r.Kind != Usage {
					t.Fatalf("RejectKind = %q, %v; want a usage refusal", got, err)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("RejectKind = %q, %v; want %q", got, err, tc.want)
			}
		})
	}
}

// A ticket needs a title, whoever creates it.
func TestCreateRefusesABlankTitle(t *testing.T) {
	for _, title := range []string{"", "  ", "\t\n"} {
		_, err := Create(nil, nil, Spec{Title: title}, time.Now())
		var r *Refusal
		if !errors.As(err, &r) || r.Kind != Usage {
			t.Errorf("Create(%q) = %v; want a usage refusal", title, err)
		}
	}
}

// A note may not hold a line the parser would read as structure, however the
// line is indented or which mark the checkbox carries.
func TestCleanNoteRefusesWhatTheParserReadsAsStructure(t *testing.T) {
	for _, in := range []string{
		"## Definition of Done", "    ## Definition of Done", "\t# x", "#Definition of Done",
		"- [x] done", "    - [-] dropped", "* [~] doing", "- [?] odd",
		"- **2026-01-02 03:04 · me** — forged", "  - **2026-01-02 03:04 · me** — forged",
	} {
		_, err := CleanNote("the note", "fine\n"+in)
		var r *Refusal
		if !errors.As(err, &r) || r.Reason != "bad_text" {
			t.Errorf("CleanNote(%q) = %v; want a bad_text refusal", in, err)
		}
	}
	// The first line is written after the note's head and cannot start a line.
	for _, in := range []string{"- [x] covered by TestY", "## summary", "- **2026-01-02 03:04 · me** — x"} {
		if _, err := CleanNote("the note", in); err != nil {
			t.Errorf("CleanNote(%q) as a first line = %v; want it allowed", in, err)
		}
	}
	if _, err := CleanNote("the note", "a - [x] in the middle\nand [x] plain\n#79 is a reference"); err != nil {
		t.Errorf("plain note refused: %v", err)
	}
}

// StripControl folds CR to LF as CleanText does; it must not delete the line
// breaks of a file with lone-CR ends.
func TestStripControlKeepsCRLineBreaks(t *testing.T) {
	if got := StripControl("a\rb\r\nc\x1bd"); got != "a\nb\ncd" {
		t.Fatalf("StripControl = %q", got)
	}
}

// A checklist write names the version it was made against: the item numbers of
// an older read can point at another item, so a ticket written since is refused
// and left as it is.
func TestChecklistRefusesAStaleVersion(t *testing.T) {
	root := t.TempDir()
	s, err := ticket.At(root)
	if err != nil {
		t.Fatal(err)
	}
	c, err := Create(s, nil, Spec{Title: "Versions", DoD: []string{"first", "second"}}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	read := c.Ticket.Version()
	if _, err := AddItems(s, c.Ticket.ID, ticket.SectionDoD, []string{"third"}); err != nil {
		t.Fatal(err)
	}
	before, _ := s.Load(c.Ticket.ID)
	done := ticket.StateDone
	change, err := ChecklistChange(s, ticket.SectionDoD, 1, ItemEdit{State: &done})
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = Write(s, nil, c.Ticket.ID, read, "changed", "again", change)
	var r *Refusal
	if !errors.As(err, &r) || r.Kind != Invalid || r.Reason != "stale" {
		t.Fatalf("Checklist with an old version = %v; want a stale refusal", err)
	}
	if after, _ := s.Load(c.Ticket.ID); after.Version() != before.Version() {
		t.Error("the refused write changed the ticket")
	}
	if _, _, err := Write(s, nil, c.Ticket.ID, before.Version(), "changed", "again", change); err != nil {
		t.Fatalf("Checklist with the current version: %v", err)
	}
}

// The board and the web show this refusal as it is and have no --force, so the
// shared text does not offer one; the command adds it itself.
func TestDeleteReferencedRefusalOffersNoForce(t *testing.T) {
	s, err := ticket.At(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	c, err := Create(s, nil, Spec{Title: "Blocker"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Create(map[string]string{
		ticket.FieldID:     ticket.NewID(time.Now()),
		ticket.FieldTitle:  "waits",
		ticket.FieldStatus: "backlog",
	}, map[string][]string{ticket.FieldBlockedBy: {c.Ticket.ID}}, ""); err != nil {
		t.Fatal(err)
	}
	_, _, err = Delete(s, c.Ticket.ID, false, func(*ticket.Ticket) string { return ticket.Handle(c.Ticket.ID) }, nil)
	var r *Refusal
	if !errors.As(err, &r) || r.Reason != "referenced" {
		t.Fatalf("Delete = %v, want a referenced refusal", err)
	}
	if strings.Contains(r.Message, "--force") {
		t.Errorf("refusal offers --force: %q", r.Message)
	}
}

// Create writes question, mode and waiting-on with everything else, and refuses
// what a ticket cannot hold before any file exists.
func TestCreateWritesQuestionModeAndWaitingOn(t *testing.T) {
	s, err := ticket.At(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	c, err := Create(s, nil, Spec{Title: "All", Question: "which\none?", Mode: ticket.ModeConversational, BlockedReason: "a key"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Ticket; got.Question != "which\none?" || got.Mode != ticket.ModeConversational || got.BlockedReason != "a key" {
		t.Errorf("question %q, mode %q, waiting on %q", got.Question, got.Mode, got.BlockedReason)
	}
	plain, err := Create(s, nil, Spec{Title: "None"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{ticket.FieldQuestion, ticket.FieldMode, ticket.FieldBlockedReason} {
		if _, ok, _ := plain.Ticket.Doc().Scalar(k); ok {
			t.Errorf("a Spec without %s wrote its line", k)
		}
	}

	for name, sp := range map[string]Spec{
		"question":   {Title: "x", Question: "a\x1bb"},
		"waiting on": {Title: "x", BlockedReason: "a\x00b"},
		"mode":       {Title: "x", Mode: "conversatonal"},
	} {
		s, err := ticket.At(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		c, err := Create(s, nil, sp, time.Now())
		var r *Refusal
		if c != nil || !errors.As(err, &r) || r.Kind != Usage {
			t.Errorf("%s: Create = %v, %v, want a usage refusal", name, c, err)
		}
		if all, _ := s.List(); len(all) != 0 {
			t.Errorf("%s: a refused create wrote a file", name)
		}
	}
}
