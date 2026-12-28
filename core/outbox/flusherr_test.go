package outbox

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/BeMuCa/jaira/core/gitref"
)

// refuser refuses the delete and takes the outbox lock away while doing so.
type refuser struct {
	Sender
	dir string
}

func (r refuser) Delete(string, string) error {
	lock := filepath.Join(r.dir, ".lock")
	_ = os.Remove(lock)
	if err := os.Mkdir(lock, 0o755); err != nil {
		return err
	}
	return gitref.ErrRaceLost
}

// A refused delete is reported even when its entry cannot be settled.
func TestFlushReportsARefusedDeleteItCannotSettle(t *testing.T) {
	b := &Box{Dir: t.TempDir()}
	if err := b.Queue("01AAAAAAAAAAAAAAAAAAAAAAAA", OpDelete, nil, "abc", "ada"); err != nil {
		t.Fatal(err)
	}
	results, err := b.Flush(refuser{dir: b.Dir})
	if err == nil {
		t.Fatal("the lock failure is not returned")
	}
	if len(results) != 1 || results[0].Outcome != Rejected {
		t.Errorf("results with the error: %+v", results)
	}
}
