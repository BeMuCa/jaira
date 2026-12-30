//go:build !windows

package queue

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

// tryLock takes the lock on f, or says that somebody else has it. It is gone
// when f is closed, by hand or by the kernel with the process.
func tryLock(f *os.File) (bool, error) {
	err := flock(f, syscall.LOCK_EX|syscall.LOCK_NB)
	if errors.Is(err, syscall.EWOULDBLOCK) {
		return false, nil
	}
	return err == nil, err
}

// staleAfter is how long the same holder may have registry.lock before it is
// taken for stuck and the lock taken from it. Every holder needs it for
// moments; one that was stopped there (Ctrl-Z, kill -STOP) would stop the
// whole line until somebody woke it.
var staleAfter = 5 * time.Second

// registry takes the lock every look at the entries happens under. still says
// whether it is the lock still: false for one that was held up so long that
// somebody else took it away.
func registry(dir string) (unlock func(), still func() bool, err error) {
	path := filepath.Join(dir, "registry.lock")
	var holder string
	since := time.Now()
	for {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
		if err != nil {
			return nil, nil, err
		}
		ok, err := tryLock(f)
		if err != nil {
			f.Close()
			return nil, nil, fmt.Errorf("%s: %w", path, err)
		}
		if ok {
			// One taken away between the open and the lock is nobody's.
			if !same(f, path) {
				f.Close()
				continue
			}
			// Who holds it now, for those who wait to tell one holder from the next.
			_, _ = f.WriteAt(fmt.Appendf(nil, "%020d %020d\n", os.Getpid(), time.Now().UnixNano()), 0)
			return func() { f.Close() }, func() bool { return same(f, path) }, nil
		}
		b, _ := os.ReadFile(path)
		if string(b) != holder {
			holder, since = string(b), time.Now()
		} else if time.Since(since) >= staleAfter {
			takeAway(path, f, holder)
			since = time.Now()
		}
		f.Close()
		time.Sleep(5 * time.Millisecond)
	}
}

// same says that path is still the file f has open.
func same(f *os.File, path string) bool {
	a, errA := f.Stat()
	b, errB := os.Stat(path)
	return errA == nil && errB == nil && os.SameFile(a, b)
}

// takeAway removes the lock file f that holder has had for too long, so that the
// next look makes a new one. One at a time, or the second would remove the new
// one of the first.
func takeAway(path string, f *os.File, holder string) {
	g, err := os.OpenFile(path+".stale", os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return
	}
	defer g.Close()
	if ok, err := tryLock(g); err != nil || !ok {
		return
	}
	if b, err := os.ReadFile(path); err == nil && string(b) == holder && same(f, path) {
		_ = os.Remove(path)
	}
}

func flock(f *os.File, how int) error {
	for {
		// Go's own signals interrupt a call that waits.
		if err := syscall.Flock(int(f.Fd()), how); err != syscall.EINTR {
			return err
		}
	}
}
