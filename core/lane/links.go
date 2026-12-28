package lane

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BeMuCa/jaira/core/ticket"
)

// noLinks refuses a lane file or board directory to copy that is not itself a
// regular file or a directory, or that is reached through a link. A link in a
// repository is a colleague's to point anywhere, and a copy made through it
// would put a private file where it gets committed.
func noLinks(p string) error {
	fi, err := os.Lstat(p)
	if err != nil {
		return err
	}
	if !fi.IsDir() && !fi.Mode().IsRegular() {
		return linkError(p)
	}
	return noLinkedDirs(filepath.Dir(p))
}

// noLinkTarget is noLinks for the place a lane is copied to, where nothing has
// to be yet: written through a link, the copy would land outside.
func noLinkTarget(p string) error {
	if _, err := os.Lstat(p); os.IsNotExist(err) {
		return noLinkedDirs(filepath.Dir(p))
	}
	return noLinks(p)
}

// noLinkedDirs refuses dir when it or a directory above it is a link, up to
// the repository's .jaira or the catalogue. Those two may be links themselves:
// their owner made them. The .jaira furthest up counts, for a colleague can
// commit another one below it. A directory not there yet is none.
func noLinkedDirs(dir string) error {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	catalogue := func(q string) bool {
		for _, c := range []string{UserLanesDir(), UserBoardsDir()} {
			// Empty without a home directory, which Abs would make the working one.
			if abs, err := filepath.Abs(c); c != "" && err == nil && abs == q {
				return true
			}
		}
		return false
	}
	var chain []string
	end := 0 // how much of chain is below a .jaira
	for q := abs; q != filepath.Dir(q); q = filepath.Dir(q) {
		if catalogue(q) {
			end = len(chain)
			break
		}
		if filepath.Base(q) == ticket.DirName {
			end = len(chain)
		}
		chain = append(chain, q)
	}
	for _, q := range chain[:end] {
		fi, err := os.Lstat(q)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if !fi.IsDir() {
			return linkError(q)
		}
	}
	return nil
}

func linkError(p string) error {
	return fmt.Errorf("%s is a link or another special file, not a regular one; jaira does not copy through it", p)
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
