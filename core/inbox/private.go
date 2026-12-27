package inbox

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/BeMuCa/jaira/core/ticket"
)

// PrivateDir is where the secret key and the readable copy of the messages lie, in
// jaira's per-user directory. That one can be a shared board's own .jaira/, when
// the repository is the home directory or JAIRA_HOME names it.
const PrivateDir = "private"

// keepOutOfGit makes dir and has git ignore all that is in it, whichever
// repository it lies in.
func keepOutOfGit(dir string, mode os.FileMode) error {
	if err := os.MkdirAll(dir, mode); err != nil {
		return err
	}
	path := filepath.Join(dir, ".gitignore")
	if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return ticket.WriteAtomic(path, []byte("*\n"))
}

func makePrivate(home string) error { return keepOutOfGit(filepath.Join(home, PrivateDir), 0o700) }

// private is the path of a file in PrivateDir. One that still lies where it was
// kept before that directory is moved there.
func private(home, file string) (string, error) {
	path, old := filepath.Join(home, file), filepath.Join(home, filepath.Base(file))
	if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
		return path, err
	}
	if _, err := os.Lstat(old); err != nil {
		return path, nil // none yet
	}
	if err := makePrivate(home); err != nil {
		return "", err
	}
	if err := os.Rename(old, path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", err // not there any more: another process has moved it
	}
	return path, nil
}
