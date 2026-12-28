package journal

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"toolshed/internal/fsutil"
)

// Forget erases the personal data of forgotten members from the events. It is
// the only thing that ever changes a line of the journal; see docs/journal.md
// for the order of the steps. The new file replaces the old one in one step, and
// the numbers of the events stay. Without anything to erase the file is not
// touched, so it does no harm to call it again.
func (j *Journal) Forget(forgotten map[string]bool) error {
	raw := make([]byte, j.size)
	if _, err := j.file.ReadAt(raw, 0); err != nil && err != io.EOF {
		return err
	}
	var out bytes.Buffer
	changed := false
	for text := range bytes.Lines(raw) {
		ev, err := parseLine(text)
		if err != nil {
			return err
		}
		ev, erased, err := ev.Forget(forgotten)
		if err != nil {
			return err
		}
		if !erased {
			out.Write(text)
			continue
		}
		changed = true
		line, err := json.Marshal(ev)
		if err != nil {
			return fmt.Errorf("encode event: %w", err)
		}
		out.Write(append(line, '\n'))
	}
	if !changed {
		return nil
	}
	err := fsutil.WriteFile(j.path, out.Bytes(), 0o644)
	// Even after an error the new file may be in place already.
	return errors.Join(err, j.reopen())
}

// reopen goes on with the file that is at the path of the journal now. If that
// fails, the closed file makes every later Append fail as well.
func (j *Journal) reopen() error {
	j.file.Close()
	f, err := os.OpenFile(j.path, os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return err
	}
	j.file, j.size = f, info.Size()
	return nil
}
