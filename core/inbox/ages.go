package inbox

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
)

// AgesFile is how long this clone has seen each message on its ref, in the
// repository's state directory.
const AgesFile = "message-ages.json"

// maxStep is the most a message ages between two fetches.
const maxStep = 7 * 24 * time.Hour

// ages decides when a message has been on its ref too long. Every computer of
// both sides may delete there, and any of their clocks may be wrong, so no time
// written by another computer counts, and no jump of this one's clock: only the
// time between this clone's own fetches, at most maxStep for each.
type ages struct {
	Last time.Time                `json:"last"`
	Of   map[string]time.Duration `json:"ages"`
}

// ages reads the record. One that is missing or damaged starts anew: the
// messages stay longer, and none is lost.
func (b *Box) ages() (ages, error) {
	var a ages
	raw, err := ticket.ReadAtomic(filepath.Join(b.Dir, AgesFile))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return a, err
	}
	if err != nil || json.Unmarshal(raw, &a) != nil || a.Of == nil {
		a = ages{Of: map[string]time.Duration{}}
	}
	return a, nil
}

// grow adds the time since the last fetch to every message still on a ref and
// drops the others from the record.
func (b *Box) grow(got *Received) (ages, error) {
	if err := os.MkdirAll(b.Dir, 0o755); err != nil {
		return ages{}, err
	}
	path := filepath.Join(b.Dir, AgesFile)
	unlock, err := ticket.LockFile(path + ".lock")
	if err != nil {
		return ages{}, err
	}
	defer unlock()
	old, err := b.ages()
	if err != nil {
		return old, err
	}
	now := b.now().UTC()
	step := min(max(now.Sub(old.Last), 0), maxStep)
	next, changed := ages{Last: now, Of: map[string]time.Duration{}}, false
	for _, p := range got.pairs {
		for _, line := range splitLines(p.content) {
			e, ok := parseEnvelope(line)
			if !ok {
				continue
			}
			key := e.key(p.to, p.from)
			age, seen := old.Of[key]
			if seen {
				age += step
			}
			changed = changed || !seen
			next.Of[key] = age
		}
	}
	// A board fetches every few seconds; an hour is exact enough to write down.
	if !changed && len(next.Of) == len(old.Of) && now.Sub(old.Last).Abs() < time.Hour {
		return next, nil
	}
	raw, err := json.Marshal(next)
	if err != nil {
		return next, err
	}
	return next, ticket.WriteAtomicPrivate(path, append(raw, '\n'))
}
