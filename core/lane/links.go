package lane

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BeMuCa/jaira/core/ticket"
)

// noLinks refuses a lane file or board directory to copy that is not itself a
// regular file or a directory, and one below .jaira or the catalogue that is
// reached through a link. A link in a repository is a colleague's to point
// anywhere, and a copy made through it would put a private file where it gets
// committed. The catalogue directory itself may be a link: its owner made it.
func noLinks(p string) error {
	abs, err := filepath.Abs(p)
	if err != nil {
		return err
	}
	chain := []string{abs}
	for q := filepath.Dir(abs); q != UserLanesDir() && q != UserBoardsDir() && filepath.Base(q) != ticket.DirName; q = filepath.Dir(q) {
		if q == filepath.Dir(q) {
			chain = chain[:1] // neither a repository's nor the catalogue's
			break
		}
		chain = append(chain, q)
	}
	for i, q := range chain {
		fi, err := os.Lstat(q)
		if err != nil {
			return err
		}
		if !fi.IsDir() && (i > 0 || !fi.Mode().IsRegular()) {
			return fmt.Errorf("%s is a link or another special file, not a regular one; jaira does not copy it", q)
		}
	}
	return nil
}

// noLinksInBoard is noLinks for a board directory and every file of it that
// a copy takes along.
func noLinksInBoard(dir string) error {
	if err := noLinks(dir); err != nil {
		return err
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*.md"))
	for _, name := range []string{orderFileName, descriptionFileName, newTicketsFileName} {
		files = append(files, filepath.Join(dir, name))
	}
	for _, f := range files {
		if err := noLinks(f); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

// copyBytes is Bytes for a lane that is copied somewhere else.
func copyBytes(l *Lane) ([]byte, error) {
	if !l.Builtin {
		if err := noLinks(l.Source); err != nil {
			return nil, err
		}
	}
	return Bytes(l)
}
