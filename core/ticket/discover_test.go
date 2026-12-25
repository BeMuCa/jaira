package ticket_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
)

func mkTickets(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, ticket.DirName, ticket.TicketsSubdir), 0o755); err != nil {
		t.Fatal(err)
	}
}

func realPath(t *testing.T, p string) string {
	t.Helper()
	r, err := filepath.EvalSymlinks(p)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// TestDiscoverInLinkedWorktree covers which board a command run inside a
// linked worktree opens, one case per shape the worktree and its main checkout
// can have.
func TestDiscoverInLinkedWorktree(t *testing.T) {
	cases := []struct {
		name      string
		mainBoard string // where the main checkout's board sits, relative; "-" none
		treeBoard string // where the worktree's own board sits, relative; "-" none; "+" a .jaira git checked out without its empty tickets directory
		from      string // where in the worktree the command runs
		want      string // "main", "tree" or "none", plus the relative board root
		wantRel   string
	}{
		{"no board in the worktree: the main checkout's", "", "-", "", "main", ""},
		{"from a subdirectory of the worktree", "", "-", "a/b", "main", ""},
		{"board in a subdirectory of the main checkout", "sub", "-", "sub/deeper", "main", "sub"},
		{"the worktree's own board wins", "", "", "", "tree", ""},
		{"the worktree's own board wins from below", "", "", "a", "tree", ""},
		{"neither has a board", "-", "-", "", "none", ""},
		// The main checkout keeps the board's machine-local lanes and
		// milestones; only what rides with the branch is the worktree's.
		{"a committed .jaira without its tickets directory: the main checkout's", "", "+", "", "main", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			main, tree := clonePair(t)
			if c.mainBoard != "-" {
				mkTickets(t, filepath.Join(main, c.mainBoard))
			}
			switch c.treeBoard {
			case "-":
			case "+":
				if err := os.MkdirAll(filepath.Join(tree, ticket.DirName, "logbook"), 0o755); err != nil {
					t.Fatal(err)
				}
			default:
				mkTickets(t, filepath.Join(tree, c.treeBoard))
			}
			from := filepath.Join(tree, c.from)
			if err := os.MkdirAll(from, 0o755); err != nil {
				t.Fatal(err)
			}
			s, err := ticket.Discover(from)
			if c.want == "none" {
				if !errors.Is(err, ticket.ErrNoStore) {
					t.Fatalf("got %v, %v; want ErrNoStore", s, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			base := main
			if c.want == "tree" {
				base = tree
			}
			if got, want := realPath(t, s.Root), realPath(t, filepath.Join(base, c.wantRel)); got != want {
				t.Fatalf("Root = %q, want %q", got, want)
			}
			// Git is asked from the board's own place in the worktree, never
			// from the subdirectory the command ran in: paths under .jaira are
			// matched relative to it.
			if got, want := realPath(t, s.WorkTree()), realPath(t, filepath.Join(tree, c.wantRel)); got != want {
				t.Fatalf("WorkTree = %q, want %q", got, want)
			}
			// A logbook file rides with the branch: into the worktree when it
			// carries .jaira, onto the board's own root otherwise.
			logbookBase := base
			if c.treeBoard != "-" {
				logbookBase = tree
			}
			if got, want := realPath(t, filepath.Dir(s.LogbookDir())), realPath(t, filepath.Join(logbookBase, c.wantRel, ticket.DirName)); got != want {
				t.Fatalf("LogbookDir under %q, want %q", got, want)
			}
		})
	}
}

func markShared(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, ticket.DirName, "lanes"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ticket.DirName, ".gitattributes"), []byte("tickets/*.md merge=jaira\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// A clone of a shared board without a ticket has no tickets directory. It is
// the board all the same, nearer than one further up; ~/.jaira with its lanes
// never is.
func TestDiscoverAClonedBoardWithoutTickets(t *testing.T) {
	outer := t.TempDir()
	mkTickets(t, outer)
	clone := filepath.Join(outer, "clone")
	markShared(t, clone)
	below := filepath.Join(clone, "src")
	if err := os.MkdirAll(below, 0o755); err != nil {
		t.Fatal(err)
	}
	s, err := ticket.Discover(below)
	if err != nil {
		t.Fatal(err)
	}
	if realPath(t, s.Root) != realPath(t, clone) {
		t.Fatalf("Root = %q, want the clone", s.Root)
	}
	// Reading makes no tickets directory; both ways to a store read it as empty.
	at, err := ticket.At(clone)
	if err != nil {
		t.Fatal(err)
	}
	for _, st := range []*ticket.Store{s, at} {
		if got, err := st.List(); err != nil || len(got) != 0 {
			t.Errorf("List = %v, %v; want empty", got, err)
		}
	}
	if _, err := os.Stat(at.TicketsDir()); !os.IsNotExist(err) {
		t.Errorf("reading made the tickets directory (%v)", err)
	}

	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, ticket.DirName, "lanes"), 0o755); err != nil {
		t.Fatal(err)
	}
	if ticket.HasBoard(home) {
		t.Error("a .jaira with nothing but lanes is taken for a board")
	}
}

// A worktree of a shared board carries .jaira without tickets/ as a clone
// does, but its tickets are on the main checkout's board.
func TestDiscoverSharedWorktreeWithoutTicketsUsesMain(t *testing.T) {
	for _, mainHasTickets := range []bool{true, false} {
		main, tree := clonePair(t)
		markShared(t, main)
		markShared(t, tree)
		if mainHasTickets {
			mkTickets(t, main)
		}
		s, err := ticket.Discover(tree)
		if err != nil {
			t.Fatal(err)
		}
		if realPath(t, s.Root) != realPath(t, main) || realPath(t, s.WorkTree()) != realPath(t, tree) {
			t.Errorf("Root = %q, WorkTree = %q; want %q, %q", s.Root, s.WorkTree(), main, tree)
		}
		if _, err := os.Stat(filepath.Join(tree, ticket.DirName, ticket.TicketsSubdir)); !os.IsNotExist(err) {
			t.Errorf("Discover made a tickets directory in the worktree (%v)", err)
		}
	}
}

// Reading in a worktree whose main checkout has no board yet does not tie the
// worktree to a board of its own: once the main checkout has one, it is used.
func TestDiscoverSharedWorktreeFollowsMainOnceItHasABoard(t *testing.T) {
	main, tree := clonePair(t)
	markShared(t, tree)
	s, err := ticket.Discover(tree)
	if err != nil {
		t.Fatal(err)
	}
	if realPath(t, s.Root) != realPath(t, tree) {
		t.Fatalf("Root = %q, want the worktree while main has no board", s.Root)
	}
	if _, err := s.List(); err != nil {
		t.Fatal(err)
	}
	mkTickets(t, main)
	if s, err = ticket.Discover(tree); err != nil || realPath(t, s.Root) != realPath(t, main) {
		t.Fatalf("Discover = %v, %v; want the main checkout's board", s, err)
	}
}

// A board above the main checkout belongs to no repository; a worktree
// elsewhere does not borrow it, as it would have no copy of its place to ask
// git from.
func TestDiscoverIgnoresBoardAboveMainCheckout(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH")
	}
	base := t.TempDir()
	outer := filepath.Join(base, "outer")
	main := filepath.Join(outer, "repo")
	if err := os.MkdirAll(main, 0o755); err != nil {
		t.Fatal(err)
	}
	mkTickets(t, outer)
	git(t, main, "init")
	git(t, main, "-c", "user.email=t@t", "-c", "user.name=t", "commit", "--allow-empty", "-m", "root")
	tree := filepath.Join(base, "elsewhere", "wt")
	git(t, main, "worktree", "add", "-b", "side", tree)
	if s, err := ticket.Discover(tree); !errors.Is(err, ticket.ErrNoStore) {
		t.Fatalf("got %v, %v; want ErrNoStore", s, err)
	}
}
