//go:build !windows

package queue

import (
	"errors"
	"os"
	"syscall"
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

func waitLock(f *os.File) error { return flock(f, syscall.LOCK_EX) }

func flock(f *os.File, how int) error {
	for {
		// Go's own signals interrupt a call that waits.
		if err := syscall.Flock(int(f.Fd()), how); err != syscall.EINTR {
			return err
		}
	}
}
