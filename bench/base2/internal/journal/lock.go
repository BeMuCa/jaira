package journal

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// LockFile is the name of the lock in the data directory.
const LockFile = "LOCK"

// ErrLocked is returned when another process uses the data directory.
var ErrLocked = errors.New("data directory is in use")

// Lock is the exclusive right to use a data directory. The kernel gives it back
// when the process ends, however it ends, so a leftover LOCK file is harmless.
type Lock struct {
	file *os.File
}

// Acquire takes the lock of dir or returns an error wrapping ErrLocked.
func Acquire(dir string) (*Lock, error) {
	f, err := os.OpenFile(filepath.Join(dir, LockFile), os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		defer f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, fmt.Errorf("%w%s", ErrLocked, holder(f))
		}
		return nil, fmt.Errorf("lock %s: %w", dir, err)
	}
	if err := f.Truncate(0); err != nil {
		f.Close()
		return nil, err
	}
	if _, err := fmt.Fprintf(f, "%d\n", os.Getpid()); err != nil {
		f.Close()
		return nil, err
	}
	return &Lock{file: f}, nil
}

// holder names the process in the lock file, for the error message only.
func holder(f *os.File) string {
	buf := make([]byte, 32)
	n, _ := f.ReadAt(buf, 0)
	pid := strings.TrimSpace(string(buf[:n]))
	if pid == "" {
		return ""
	}
	return " by process " + pid
}

// Release gives the lock back.
func (l *Lock) Release() error { return l.file.Close() }
