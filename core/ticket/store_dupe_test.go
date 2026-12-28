package ticket

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// One clone logs a finished ticket while another still has it on the board.
// Merging those branches keeps both paths, and the ticket then lives twice —
// closed in the logbook, open on the board. The old duplicate check could not
// see this, because it only compared ids inside tickets/.
func TestATicketOnTheBoardAndInTheLogbookIsReported(t *testing.T) {
	root := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(root, "home"))
	s, err := At(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	id := NewID(time.Now())
	doc := "---\nid: " + id + "\ntitle: two copies\nstatus: done\n---\n\n# two copies\n"
	if err := WriteAtomic(filepath.Join(s.TicketsDir(), Filename(id, "two copies")), []byte(doc)); err != nil {
		t.Fatal(err)
	}

	// Clean board: no complaint yet.
	if _, err := s.List(); err != nil {
		t.Fatalf("a single copy was reported as a problem: %v", err)
	}

	// The same ticket, also filed away by somebody else's branch.
	folder := filepath.Join(s.LogbookDir(), "grace-20260910")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := WriteAtomic(filepath.Join(folder, Filename(id, "two copies")), []byte(doc)); err != nil {
		t.Fatal(err)
	}

	_, err = s.List()
	if err == nil {
		t.Fatal("a ticket that is both on the board and in the logbook was not reported")
	}
	var pe *PartialError
	if !errors.As(err, &pe) {
		t.Fatalf("unexpected error type: %v", err)
	}
	joined := strings.Join(pe.Problems, "\n")
	if !strings.Contains(joined, "filed away") || !strings.Contains(joined, Handle(id)) {
		t.Errorf("the report does not name the ticket and both places:\n%s", joined)
	}
	// And it says the person decides, because guessing would sometimes reopen
	// finished work.
	if !strings.Contains(joined, "only you can say which") {
		t.Errorf("the report decides for the user:\n%s", joined)
	}
}

// The archive counts the same way: a ticket cannot be abandoned and open at
// once.
func TestATicketOnTheBoardAndInTheArchiveIsReported(t *testing.T) {
	root := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(root, "home"))
	s, _ := At(root)
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	id := NewID(time.Now())
	doc := "---\nid: " + id + "\ntitle: abandoned twice\nstatus: backlog\n---\n\n# abandoned twice\n"
	if err := WriteAtomic(filepath.Join(s.TicketsDir(), Filename(id, "abandoned twice")), []byte(doc)); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(s.ArchiveDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := WriteAtomic(filepath.Join(s.ArchiveDir(), Filename(id, "abandoned twice")), []byte(doc)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.List(); err == nil {
		t.Fatal("a ticket on the board and in the archive was not reported")
	}
}

// 8PSE04: a board file no newer than its filed copy is a copy left behind —
// pulled here before the ticket was filed elsewhere, the filing merged in
// since. The board leaves it off and shows the filed ticket; only a board
// copy written after the filing is still put to the person.
func TestABoardCopyLeftBehindItsFiledCopyIsOffTheBoard(t *testing.T) {
	const filedAt = "2026-11-30T10:00:00Z"
	cases := []struct {
		name      string
		boardAt   string
		boardBody string // "" means the filed body
		crlf      bool
		leftover  bool
	}{
		{name: "older", boardAt: "2026-11-29T10:00:00Z", boardBody: "older state", leftover: true},
		{name: "same stamp, same bytes", boardAt: filedAt, leftover: true},
		{name: "same stamp, same bytes but CRLF", boardAt: filedAt, crlf: true, leftover: true},
		{name: "same stamp, other bytes", boardAt: filedAt, boardBody: "written beside it"},
		{name: "newer", boardAt: "2026-11-30T11:00:00Z", boardBody: "written after the filing"},
		{name: "no stamp", boardAt: "", boardBody: "older state"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			t.Setenv("JAIRA_HOME", filepath.Join(root, "home"))
			s, _ := At(root)
			if _, err := s.Init(); err != nil {
				t.Fatal(err)
			}
			id := NewID(time.Now())
			doc := func(at, body string) string {
				stamp := ""
				if at != "" {
					stamp = "updated-at: " + at + "\n"
				}
				return "---\nid: " + id + "\ntitle: left behind\nstatus: done\n" + stamp + "---\n\n# left behind\n\n" + body + "\n"
			}
			filed := doc(filedAt, "filed state")
			board := filed
			if c.boardBody != "" || c.boardAt != filedAt {
				board = doc(c.boardAt, c.boardBody)
			}
			if c.crlf {
				board = strings.ReplaceAll(board, "\n", "\r\n")
			}
			if err := WriteAtomic(filepath.Join(s.TicketsDir(), Filename(id, "left behind")), []byte(board)); err != nil {
				t.Fatal(err)
			}
			folder := filepath.Join(s.LogbookDir(), "grace-20261130")
			if err := os.MkdirAll(folder, 0o755); err != nil {
				t.Fatal(err)
			}
			filedPath := filepath.Join(folder, Filename(id, "left behind"))
			if err := WriteAtomic(filedPath, []byte(filed)); err != nil {
				t.Fatal(err)
			}

			listed, err := s.List()
			onBoard := false
			for _, tk := range listed {
				onBoard = onBoard || tk.ID == id
			}
			_, path, lerr := s.LoadAnywhere(Handle(id))
			if lerr != nil {
				t.Fatalf("LoadAnywhere: %v", lerr)
			}
			if c.leftover {
				if err != nil || onBoard {
					t.Errorf("a copy left behind is still on the board (on board %v, err %v)", onBoard, err)
				}
				if path != filedPath {
					t.Errorf("show reads %s, want the filed copy %s", path, filedPath)
				}
				return
			}
			var pe *PartialError
			if !errors.As(err, &pe) || !strings.Contains(strings.Join(pe.Problems, "\n"), "only you can say which") {
				t.Errorf("a board copy that may hold work was not put to the person: %v", err)
			}
			if !onBoard || path == filedPath {
				t.Errorf("a board copy that may hold work was taken off (on board %v, show reads %s)", onBoard, path)
			}
		})
	}
}

// PWAF22 on Berk's board: a commit changed the filed ticket without restamping
// it, so the copy left behind on the board carries the same updated-at and
// other bytes. Those bytes are a state the filed file held earlier in git,
// and that makes the board copy a leftover too.
func TestABoardCopyTheFiledFileHeldInGitIsOffTheBoard(t *testing.T) {
	root := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(root, "home"))
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", root, "-c", "user.name=t", "-c", "user.email=t@example.invalid"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "-q")
	s, _ := At(root)
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	id := NewID(time.Now())
	doc := func(body string) []byte {
		return []byte("---\nid: " + id + "\ntitle: restamped\nstatus: done\nupdated-at: 2026-10-16T13:17:29Z\n---\n\n# restamped\n\n" + body + "\n")
	}
	folder := filepath.Join(s.LogbookDir(), "grace-20261016")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	filed := filepath.Join(folder, Filename(id, "restamped"))
	if err := WriteAtomic(filed, doc("names another project")); err != nil {
		t.Fatal(err)
	}
	git("add", "-f", filed)
	git("commit", "-qm", "filed")
	if err := WriteAtomic(filed, doc("names nothing")); err != nil {
		t.Fatal(err)
	}
	git("commit", "-qam", "drop the name")
	board := filepath.Join(s.TicketsDir(), Filename(id, "restamped"))
	if err := WriteAtomic(board, doc("names another project")); err != nil {
		t.Fatal(err)
	}

	listed, err := s.List()
	if err != nil {
		t.Fatalf("the copy left behind was reported: %v", err)
	}
	for _, tk := range listed {
		if tk.ID == id {
			t.Fatal("the copy left behind is still on the board")
		}
	}

	// Bytes the filed file never held stay a question for the person.
	if err := WriteAtomic(board, doc("written here, never filed")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.List(); err == nil {
		t.Fatal("a board copy the filed file never held was taken off without a word")
	}
}

// leftoverBoard is a board whose file for one ticket is left behind its
// logbook copy: stamped an hour before the filing.
func leftoverBoard(t *testing.T) (s *Store, id, board, filed string) {
	t.Helper()
	root := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(root, "home"))
	s, _ = At(root)
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	id = NewID(time.Now())
	board = filepath.Join(s.TicketsDir(), Filename(id, "leftover"))
	if err := WriteAtomic(board, []byte(stampedDoc(id, "2026-11-30T09:00:00Z", "pulled here"))); err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(s.LogbookDir(), "grace-20261130")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	filed = filepath.Join(folder, Filename(id, "leftover"))
	if err := WriteAtomic(filed, []byte(stampedDoc(id, "2026-11-30T10:00:00Z", "filed"))); err != nil {
		t.Fatal(err)
	}
	return s, id, board, filed
}

func stampedDoc(id, at, body string) string {
	return "---\nid: " + id + "\ntitle: leftover\nstatus: done\nupdated-at: " + at + "\n---\n\n# leftover\n\n" + body + "\n"
}

// 8PSE04 hunt: show reads the filed copy of a left-behind ticket, so a write
// that went to the hidden board file instead would land where nobody looks,
// restamp it and bring the card back with the duplicate warning. Every write
// is refused and names the filed copy; the file stays as it was.
func TestAWriteToACopyLeftBehindIsRefused(t *testing.T) {
	s, id, board, filed := leftoverBoard(t)
	before, _ := os.ReadFile(board)
	_, err := s.Mutate(Handle(id), func(tk *Ticket) error { return nil })
	if !errors.Is(err, ErrLeftBehind) {
		t.Fatalf("a write to a copy left behind was not refused as left behind: %v", err)
	}
	if !strings.Contains(err.Error(), filepath.Base(filepath.Dir(filed))) || !strings.Contains(err.Error(), board) {
		t.Errorf("the refusal does not name where the ticket is filed and the file to remove: %v", err)
	}
	if after, _ := os.ReadFile(board); string(after) != string(before) {
		t.Error("the refused write changed the board file")
	}
	tk, err := s.Load(Handle(id))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Writable(tk.ID); !errors.Is(err, ErrLeftBehind) {
		t.Errorf("the freshness check every move and filing runs lets a copy left behind through: %v", err)
	}
}

// 8PSE04 hunt: with several copies of one ticket, each is judged by itself.
// Two board files with one id: the one left behind goes, the one written
// after the filing stays and is put to the person.
func TestEachBoardCopyOfOneTicketIsJudgedByItself(t *testing.T) {
	s, id, _, _ := leftoverBoard(t)
	newer := filepath.Join(s.TicketsDir(), Filename(id, "leftover written later"))
	if err := WriteAtomic(newer, []byte(stampedDoc(id, "2026-11-30T11:00:00Z", "written after the filing"))); err != nil {
		t.Fatal(err)
	}
	listed, err := s.List()
	var paths []string
	for _, tk := range listed {
		if tk.ID == id {
			paths = append(paths, tk.Path)
		}
	}
	if len(paths) != 1 || paths[0] != newer {
		t.Errorf("on the board: %v, want only the copy written after the filing %s", paths, newer)
	}
	var pe *PartialError
	if !errors.As(err, &pe) || !strings.Contains(strings.Join(pe.Problems, "\n"), filepath.Base(newer)+" and also filed away") {
		t.Errorf("the copy written after the filing was not put to the person: %v", err)
	}
}

// 8PSE04 hunt: filed twice — in the archive with an older stamp than the
// board copy, in the logbook with a newer one. The board copy is behind a
// filing and off the board, and no warning says it is on it.
func TestACopyBehindOneOfTwoFilingsIsOffTheBoardWithoutAWarning(t *testing.T) {
	s, id, _, _ := leftoverBoard(t)
	if err := os.MkdirAll(s.ArchiveDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := WriteAtomic(filepath.Join(s.ArchiveDir(), Filename(id, "leftover")), []byte(stampedDoc(id, "2026-11-29T10:00:00Z", "archived first"))); err != nil {
		t.Fatal(err)
	}
	listed, err := s.List()
	for _, tk := range listed {
		if tk.ID == id {
			t.Error("the copy left behind is on the board")
		}
	}
	var pe *PartialError
	if errors.As(err, &pe) && strings.Contains(strings.Join(pe.Problems, "\n"), "is on the board as") {
		t.Errorf("a warning says the ticket is on the board while the board does not show it: %v", err)
	}
}
