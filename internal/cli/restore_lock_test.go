package cli

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
)

// A ticket somebody else is writing is busy, not missing: restore must not
// answer with the exit code for a file that is not in the archive.
func TestRestoreOfABusyTicketIsNoNotFound(t *testing.T) {
	dir, id := syncoutFixture(t)
	if out, err := runCLI(t, dir, "archive", id); err != nil {
		t.Fatalf("archive: %v\n%s", err, out)
	}
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	unlock, err := s.LockTicket(id)
	if err != nil {
		t.Fatal(err)
	}
	unlock()
	// A lock nobody renews, so that the wait ends after lockTimeout.
	lock := filepath.Join(s.RepoStateDir(), "locks", id+".lock")
	if err := os.WriteFile(lock, []byte("1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	filed, err := filepath.Glob(filepath.Join(s.ArchiveDir(), "*.md"))
	if err != nil || len(filed) != 1 {
		t.Fatalf("archive holds %v, %v", filed, err)
	}
	_, err = runCLI(t, dir, "restore", filepath.Base(filed[0]))
	var ce *codedError
	if !errors.Is(err, ticket.ErrLockTimeout) || errors.As(err, &ce) {
		t.Errorf("got %v", err)
	}
	if _, err := os.Stat(filed[0]); err != nil {
		t.Errorf("the refused restore moved the file: %v", err)
	}
}
