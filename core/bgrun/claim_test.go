package bgrun

import (
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Commands started together see one old stamp, and one of them starts the run.
func TestOneOfManyStartsTheRun(t *testing.T) {
	for round := range 50 {
		task := Task{Stamp: filepath.Join(t.TempDir(), "task.json"), Every: time.Hour}
		var started atomic.Int32
		var all sync.WaitGroup
		for range 8 {
			all.Add(1)
			go func() {
				defer all.Done()
				if task.claim() {
					started.Add(1)
				}
			}()
		}
		all.Wait()
		if n := started.Load(); n != 1 {
			t.Fatalf("round %d: %d runs", round, n)
		}
	}
}

// A clock that ran ahead once leaves a stamp in the future, which must not stop
// the task until then.
func TestAStampFromTheFutureIsDue(t *testing.T) {
	task := Task{Stamp: filepath.Join(t.TempDir(), "task.json"), Every: time.Hour}
	if err := task.Write(Mark{RanAt: time.Now().Add(1000 * time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if !task.claim() {
		t.Error("not due")
	}
	if task.claim() {
		t.Error("due again")
	}
}
