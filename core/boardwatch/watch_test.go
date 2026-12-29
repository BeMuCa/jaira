package boardwatch

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
)

// The tickets folder is followed when it is missing at first, and when a checkout
// removes it and makes it again, or it is moved away and replaced.
func TestWatchFollowsAFolderThatComesAndGoes(t *testing.T) {
	root := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(root, "home"))
	s, err := ticket.At(root)
	if err != nil {
		t.Fatal(err)
	}
	changes, stop, err := Watch(s)
	if err != nil {
		t.Skip("no file watcher on this platform")
	}
	write := func() {
		t.Helper()
		if err := os.WriteFile(filepath.Join(s.TicketsDir(), "a.md"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	quiet := func() {
		for {
			select {
			case <-changes:
			case <-time.After(3 * settle):
				return
			}
		}
	}
	for i, when := range []string{"missing at first", "made again", "replaced"} {
		if err := os.MkdirAll(s.TicketsDir(), 0o755); err != nil {
			t.Fatal(err)
		}
		select {
		case <-changes:
		case <-time.After(10 * time.Second):
			t.Fatalf("%s: nobody was told that the folder is there", when)
		}
		quiet()
		write()
		select {
		case <-changes:
		case <-time.After(10 * time.Second):
			t.Fatalf("%s: a write in it was not told", when)
		}
		board := filepath.Dir(s.TicketsDir())
		if i == 1 {
			// At once, so that no look sees it missing.
			if err := os.Rename(board, board+".old"); err != nil {
				t.Skipf("a watched folder cannot be moved here: %v", err)
			}
			continue
		}
		if err := os.RemoveAll(board); err != nil {
			t.Fatal(err)
		}
		quiet()
	}
	stop()
	for range changes {
	}
}

// Another clone put in the place of the project is followed as well, its refs
// included.
func TestWatchFollowsAReplacedProject(t *testing.T) {
	base := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(base, "home"))
	root := filepath.Join(base, "p")
	git := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	for _, dir := range []string{root, root + "2"} {
		git("init", "--quiet", dir)
		git("-C", dir, "-c", "user.name=ada", "-c", "user.email=ada@example.test", "commit", "--quiet", "--allow-empty", "-m", "init")
	}
	s, err := ticket.At(root)
	if err != nil {
		t.Fatal(err)
	}
	changes, stop, err := Watch(s)
	if err != nil {
		t.Skip("no file watcher on this platform")
	}
	defer stop()
	told := func(what string) {
		t.Helper()
		select {
		case <-changes:
		case <-time.After(10 * time.Second):
			t.Fatalf("%s was not told", what)
		}
		for {
			select {
			case <-changes:
			case <-time.After(3 * settle):
				return
			}
		}
	}
	git("-C", root, "update-ref", "refs/jaira/tickets/a", "HEAD")
	told("a ref")
	if err := os.Rename(root, root+".old"); err != nil {
		t.Skipf("a watched folder cannot be moved here: %v", err)
	}
	if err := os.Rename(root+"2", root); err != nil {
		t.Fatal(err)
	}
	time.Sleep(rearmEvery + settle)
	told("the other project")
	git("-C", root, "update-ref", "refs/jaira/tickets/b", "HEAD")
	told("a ref of the other project")
}
