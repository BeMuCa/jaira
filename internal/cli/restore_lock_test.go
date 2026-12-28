package cli

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
)

// A ticket that cannot be locked, because somebody is writing it or the lock
// cannot be made, is there all the same: restore must not answer with the exit
// code for a file that is not in the archive.
func TestRestoreOfATicketItCannotLockIsNoNotFound(t *testing.T) {
	for name, block := range map[string]func(lock string) error{
		// A lock nobody renews, so that the wait ends after lockTimeout.
		"busy": func(lock string) error { return os.WriteFile(lock, []byte("1\n"), 0o644) },
		"no lock directory": func(lock string) error {
			if err := os.RemoveAll(filepath.Dir(lock)); err != nil {
				return err
			}
			return os.WriteFile(filepath.Dir(lock), nil, 0o644)
		},
	} {
		t.Run(name, func(t *testing.T) {
			dir, id := syncoutFixture(t)
			if out, err := runCLI(t, dir, "archive", id); err != nil {
				t.Fatalf("archive: %v\n%s", err, out)
			}
			s, err := ticket.At(dir)
			if err != nil {
				t.Fatal(err)
			}
			if err := block(filepath.Join(s.RepoStateDir(), "locks", id+".lock")); err != nil {
				t.Fatal(err)
			}
			filed, err := filepath.Glob(filepath.Join(s.ArchiveDir(), "*.md"))
			if err != nil || len(filed) != 1 {
				t.Fatalf("archive holds %v, %v", filed, err)
			}
			_, err = runCLI(t, dir, "restore", filepath.Base(filed[0]))
			var ce *codedError
			if !errors.Is(err, ticket.ErrNotLocked) || errors.As(err, &ce) {
				t.Errorf("got %v", err)
			}
			if _, err := os.Stat(filed[0]); err != nil {
				t.Errorf("the refused restore moved the file: %v", err)
			}
		})
	}
}
