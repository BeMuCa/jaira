package selfupdate

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Commands started together see one old cache, and one of them refreshes it.
// The same holds for a cache from the future, of a clock that ran ahead.
func TestOneOfManyRefreshes(t *testing.T) {
	for name, at := range map[string]time.Duration{"old": -2 * MaxAge, "from the future": 1000 * time.Hour} {
		for round := range 25 {
			t.Setenv("JAIRA_HOME", t.TempDir())
			if err := Write(Check{CheckedAt: time.Now().Add(at), Latest: "v1.2.3"}); err != nil {
				t.Fatal(err)
			}
			var started atomic.Int32
			var all sync.WaitGroup
			for range 8 {
				all.Add(1)
				go func() {
					defer all.Done()
					if claimRefresh() {
						started.Add(1)
					}
				}()
			}
			all.Wait()
			if n := started.Load(); n != 1 {
				t.Fatalf("%s, round %d: %d refreshes", name, round, n)
			}
			if c, _ := Read(); c.Latest != "v1.2.3" {
				t.Fatalf("%s: latest %q", name, c.Latest)
			}
		}
	}
}
