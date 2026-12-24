package bgrun

import (
	"errors"
	"os"
	"path/filepath"
	"time"
)

// errHeld is tryLock's answer when another process holds the lock.
var errHeld = errors.New("bgrun: lock is held")

// Hold takes the lock at path, waiting up to wait for another holder, and
// reports whether it got it. release is never nil and may be called twice.
//
// After atMost the lock is given up although the work goes on: a run that hangs
// for ever, in a git call on a dead connection, must not keep every later one
// from starting.
//
// It is a lock of the operating system on an open file, not a file whose
// existence means "taken": it is gone with its process however that dies, so
// no age has to be guessed at which a slow run counts as dead. A file system
// without such locks answers ok, because a run too many is better than none.
func Hold(path string, wait, atMost time.Duration) (release func(), ok bool) {
	none := func() {}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return none, true
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return none, true
	}
	for deadline := time.Now().Add(wait); ; time.Sleep(20 * time.Millisecond) {
		err := tryLock(f)
		if err == nil {
			// The file stays: removing it would let a third process lock a new
			// one beside a second that has the old one open.
			giveUp := time.AfterFunc(atMost, func() { f.Close() })
			return func() { giveUp.Stop(); f.Close() }, true
		}
		if !errors.Is(err, errHeld) {
			f.Close()
			return none, true
		}
		if !time.Now().Before(deadline) {
			f.Close()
			return none, false
		}
	}
}

// Held reports whether somebody holds the lock at path right now. It takes the
// lock for an instant to find out, so whoever takes it to run gives Hold a
// moment to wait.
func Held(path string) bool {
	release, ok := Hold(path, 0, time.Minute)
	release()
	return !ok
}
