package lane

import (
	"bytes"
	"fmt"
	"os"
	"strconv"

	"github.com/BeMuCa/jaira/core/ticket"
)

// SetTier writes tier as the model-tier of l's lane file. Only that line of
// the frontmatter changes; the prompt and every other key stay as written.
func SetTier(l *Lane, tier string) error {
	return tune(l, func(d *ticket.Doc) error { return d.SetScalar("model-tier", tier) })
}

// SetAgents writes n as the agents of l's lane file. 1 removes the key: absent
// means 1, so stepping up and back down leaves the file as it was.
func SetAgents(l *Lane, n int) error {
	return tune(l, func(d *ticket.Doc) error {
		if n == 1 {
			return d.Remove("agents")
		}
		return d.SetRaw("agents", strconv.Itoa(n))
	})
}

// tune applies one frontmatter change to l's lane file. The result is parsed
// before it is written, so a file the loader would refuse — and with it a lane
// that vanishes from the board — never reaches the disk.
func tune(l *Lane, change func(*ticket.Doc) error) error {
	if l.Builtin {
		return fmt.Errorf("lane %s has no file on this board to write to", l.ID)
	}
	if !l.Agentic {
		return fmt.Errorf("lane %s has no agent step: there is no tier and no agent count to set", l.ID)
	}
	// Two boards open on one repository may set the same lane at once; without
	// the lock the second write carries the file as it was before the first.
	unlock, err := ticket.LockFile(l.Source + ".lock")
	if err != nil {
		return err
	}
	defer unlock()
	before, err := os.ReadFile(l.Source)
	if err != nil {
		return err
	}
	d, err := ticket.ParseDoc(before)
	if err != nil {
		return fmt.Errorf("lane %s: %w", l.Source, err)
	}
	if err := change(d); err != nil {
		return fmt.Errorf("lane %s: %w", l.Source, err)
	}
	after := d.Bytes()
	if bytes.Equal(before, after) {
		return nil
	}
	if _, err := parse(after, l.Source, false); err != nil {
		return err
	}
	return ticket.WriteAtomic(l.Source, after)
}
