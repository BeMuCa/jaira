//go:build windows

package queue

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

// tryLock takes the lock on f, or says that somebody else has it. It is gone
// when f is closed, by hand or by the system with the process.
func tryLock(f *os.File) (bool, error) {
	err := lock(f, windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY)
	if errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
		return false, nil
	}
	return err == nil, err
}

// registry takes the lock every look at the entries happens under. Nobody is
// suspended here, so nobody has it for long and still is always true.
func registry(dir string) (unlock func(), still func() bool, err error) {
	path := filepath.Join(dir, "registry.lock")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, nil, err
	}
	if err := lock(f, windows.LOCKFILE_EXCLUSIVE_LOCK); err != nil {
		f.Close()
		return nil, nil, fmt.Errorf("%s: %w", path, err)
	}
	return func() { f.Close() }, func() bool { return true }, nil
}

// lock locks one byte far behind the end of the file: Windows keeps everybody
// else from reading a locked range, and the entries are read while locked.
func lock(f *os.File, flags uint32) error {
	return windows.LockFileEx(windows.Handle(f.Fd()), flags, 0, 1, 0, &windows.Overlapped{OffsetHigh: 1 << 30})
}
