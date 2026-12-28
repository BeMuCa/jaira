package boardwatch

import (
	"os"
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
