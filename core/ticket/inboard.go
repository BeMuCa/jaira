package ticket

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
)

// ErrOutsideBoard means a file jaira was about to write lies outside .jaira
// once the symlinks on the way to it are followed.
var ErrOutsideBoard = errors.New("leads out of " + DirName)

// InBoard refuses a path under root's .jaira that a symlink takes out of it:
// the file itself or the directory it lies in. WriteAtomic follows a link on
// purpose, so whoever writes what came from a remote asks here first. A .jaira
// that is a link itself is where the board is, and is fine. What does not
// exist yet leads nowhere.
func InBoard(root, path string) error {
	board, err := filepath.EvalSymlinks(filepath.Join(root, DirName))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, p := range []string{filepath.Dir(path), path} {
		real, err := filepath.EvalSymlinks(p)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if rel, err := filepath.Rel(board, real); err != nil || !filepath.IsLocal(rel) {
			return fmt.Errorf("%s %w", path, ErrOutsideBoard)
		}
	}
	return nil
}
