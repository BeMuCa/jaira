//go:build !windows

package queue

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
)

var tempVars = []string{"TMPDIR"}

// usualTemp says that v is the temporary folder the system hands out, and no
// choice of anybody's: /tmp, and on macOS the user's one under /var/folders.
func usualTemp(v string) bool {
	v = filepath.Clean(v)
	if runtime.GOOS == "darwin" && (strings.HasPrefix(v, "/var/folders/") || strings.HasPrefix(v, "/private/var/folders/")) && filepath.Base(v) == "T" {
		return true
	}
	a, errA := os.Stat(v)
	b, errB := os.Stat("/tmp")
	return v == "/tmp" || errA == nil && errB == nil && os.SameFile(a, b)
}

// tempRoots are the folders runs' folders are made in, the first that works.
// Nothing is made to name them.
func tempRoots(queueDir string) []string {
	return []string{fmt.Sprintf("/var/tmp/jaira-%d", os.Getuid()), filepath.Join(filepath.Dir(queueDir), "tmp")}
}

// tempRoot is where the folders of this user's runs are made: under /var/tmp,
// which is kept on disk, or beside the queue where that is not so.
func tempRoot(queueDir string) (string, error) {
	shared, own := tempRoots(queueDir)[0], tempRoots(queueDir)[1]
	if !inMemory("/var/tmp") && ownDir(shared) {
		return shared, nil
	}
	if err := os.MkdirAll(own, 0o700); err != nil {
		return "", err
	}
	if inMemory(own) {
		return "", fmt.Errorf("both /var/tmp and %s are in memory", own)
	}
	return own, nil
}

// ownDir makes dir and says that it is a folder of this user's that nobody else
// writes to: /var/tmp is everybody's, and what is found there is removed.
func ownDir(dir string) bool {
	_ = os.Mkdir(dir, 0o700)
	i, err := os.Lstat(dir)
	//wintrap:ok the file is built without Windows
	if err != nil || !i.IsDir() || i.Mode().Perm()&0o022 != 0 {
		return false
	}
	st, ok := i.Sys().(*syscall.Stat_t)
	return ok && int(st.Uid) == os.Getuid()
}
