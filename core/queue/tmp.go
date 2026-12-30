package queue

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// A run's folder is <root>/run-*, beside it <name>.lock, locked while the run
// lasts: a folder whose lock can be had was left by a killed one.
const lockSuffix = ".lock"

// TempDir makes a temporary folder for one run, on disk, and returns what
// points its command there, and what removes it again. Many runs would
// otherwise share /tmp, which is often memory and fills up for all of them.
// env is empty, and nothing is made, when the caller has set a temporary folder
// of their own. remove is never nil. queueDir is the folder of the line.
func TempDir(queueDir string) (env []string, remove func(), err error) {
	none := func() {}
	for _, name := range tempVars {
		if v := os.Getenv(name); v != "" && !usualTemp(v) {
			return nil, none, nil
		}
	}
	root, err := tempRoot(queueDir)
	if err != nil {
		return nil, none, err
	}
	if err := os.MkdirAll(queueDir, 0o755); err != nil {
		return nil, none, err
	}
	// Under the registry lock, so that nobody sweeps a folder between its
	// making and its locking.
	unlock, _, err := registry(queueDir)
	if err != nil {
		return nil, none, err
	}
	left := leftovers(root)
	dir, held, err := makeRunDir(root)
	unlock()
	// Outside the lock: a big folder takes long to remove.
	for _, l := range left {
		l()
	}
	if err != nil {
		return nil, none, err
	}
	for _, name := range tempVars {
		env = append(env, name+"="+dir)
	}
	return env, func() { discard(dir, held) }, nil
}

func makeRunDir(root string) (string, *os.File, error) {
	f, err := os.CreateTemp(root, "run-*"+lockSuffix)
	if err != nil {
		return "", nil, err
	}
	dir := strings.TrimSuffix(f.Name(), lockSuffix)
	if _, err = tryLock(f); err == nil {
		err = os.Mkdir(dir, 0o700)
	}
	if err != nil {
		f.Close()
		os.Remove(f.Name())
		return "", nil, err
	}
	return dir, f, nil
}

// leftovers takes the locks of the folders whose run is gone, and returns what
// removes each.
func leftovers(root string) (remove []func()) {
	locks, _ := filepath.Glob(filepath.Join(root, "run-*"+lockSuffix))
	for _, path := range locks {
		f, err := os.OpenFile(path, os.O_RDWR, 0)
		if err != nil {
			continue
		}
		if ok, err := tryLock(f); err != nil || !ok {
			f.Close()
			continue
		}
		remove = append(remove, func() { discard(strings.TrimSuffix(path, lockSuffix), f) })
	}
	return remove
}

// discard removes a run's folder and then its lock file. What cannot be removed
// keeps the lock file, so a later run tries again.
func discard(dir string, lock *os.File) {
	// Read-only folders, as Go's module cache has them, would keep their files.
	// WalkDir follows no link, and a link is not changed either.
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		switch {
		case d == nil || d.Type()&fs.ModeSymlink != 0:
		case d.IsDir():
			_ = os.Chmod(path, 0o700)
		}
		return nil
	})
	err := os.RemoveAll(dir)
	lock.Close()
	if err == nil {
		os.Remove(lock.Name())
	}
}
