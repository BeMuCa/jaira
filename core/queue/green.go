package queue

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
)

// Record is how a check ended: what the next one of the same command, commit
// and environment relies on instead of running again.
type Record struct {
	Commit  string    `json:"commit"`
	Exit    int       `json:"exit"`
	At      time.Time `json:"at"`
	Machine string    `json:"machine"`
}

// maxRecords bounds the file: every commit has records of its own.
const maxRecords = 500

func recordsPath(dir string) string { return filepath.Join(dir, "runs.json") }

// readRecords never fails: what nobody can read is run again.
func readRecords(dir string) map[string]Record {
	var all map[string]Record
	if b, err := ticket.ReadAtomic(recordsPath(dir)); err == nil {
		if json.Unmarshal(b, &all) != nil {
			all = nil
		}
	}
	if all == nil {
		all = map[string]Record{}
	}
	return all
}

// LastRun is how the check with that key ended last.
func LastRun(dir, key string) (Record, bool) {
	r, ok := readRecords(dir)[key]
	return r, ok
}

// Keep writes down how the check with that key ended, over what was there. The
// key stands for the command, which may carry a password and is not kept; a
// short one can be guessed from it, so the file is for its owner only.
func Keep(dir, key string, r Record) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return rewrite(dir, func() func() error {
		all := readRecords(dir)
		all[key] = r
		for len(all) > maxRecords {
			oldest := ""
			for k, v := range all {
				if oldest == "" || v.At.Before(all[oldest].At) {
					oldest = k
				}
			}
			delete(all, oldest)
		}
		return func() error {
			b, err := json.MarshalIndent(all, "", "  ")
			if err != nil {
				return err
			}
			return ticket.WriteAtomicPrivate(recordsPath(dir), append(b, '\n'))
		}
	})
}
