package queue

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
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
		if v := os.Getenv(name); v != "" && !usualTemp(v) && !endedRun(v, tempRoots(queueDir)) {
			return nil, none, nil
		}
	}
	root, err := tempRoot(queueDir)
	if err != nil {
		return nil, none, err
	}
	for _, l := range leftovers(root) {
		l()
	}
	dir, held, err := makeRunDir(root)
	if err != nil {
		return nil, none, err
	}
	for _, name := range tempVars {
		env = append(env, name+"="+dir)
	}
	return env, func() { discard(dir, held) }, nil
}

// endedRun says that v is the folder of an earlier run, gone with it: what such
// a run left running still has it, and nobody chose it.
func endedRun(v string, roots []string) bool {
	v = filepath.Clean(v)
	_, err := os.Stat(v)
	return os.IsNotExist(err) && slices.Contains(roots, filepath.Dir(v)) && strings.HasPrefix(filepath.Base(v), "run-")
}

// makeRunDir makes a folder and locks its file first, so that nobody takes it
// for a leftover. Another run may sweep the lock file before it is locked.
func makeRunDir(root string) (string, *os.File, error) {
	for {
		f, err := os.CreateTemp(root, "run-*"+lockSuffix)
		if err != nil {
			return "", nil, err
		}
		ok, err := tryLock(f)
		if err == nil && (!ok || !same(f, f.Name())) {
			f.Close()
			continue
		}
		dir := strings.TrimSuffix(f.Name(), lockSuffix)
		if err == nil {
			err = os.Mkdir(dir, 0o700)
		}
		if err != nil {
			f.Close()
			os.Remove(f.Name())
			return "", nil, err
		}
		return dir, f, nil
	}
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
	if err != nil {
		lock.Close()
		return
	}
	// While it is still locked, or one who has just made it could lock it in
	// between and lose it. Windows removes no open file, so there it goes after,
	// and stays when its maker has it open.
	gone := os.Remove(lock.Name())
	lock.Close()
	if gone != nil {
		os.Remove(lock.Name())
	}
}
