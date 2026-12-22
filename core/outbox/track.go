package outbox

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BeMuCa/jaira/core/ticket"
)

// track is what this working tree knows about one ticket's file beyond the
// write that is waiting: which states the file has been in here, and which one
// the remote refused. Digests, not contents: they are only ever compared.
type track struct {
	// Held are the last states this tree's file was written in, oldest first.
	// A ref that holds one of them was written from here, and the file has
	// moved on from it since.
	Held []string `json:"held,omitempty"`
	// Refused is the state a teammate's write beat.
	Refused string `json:"refused,omitempty"`
}

// heldMax is how many states are kept. The ref can only be behind by the
// writes one race spans, which is a handful.
const heldMax = 20

// trackDir is a folder of its own beside the kinds' folders, so List never
// takes a track for a queued write.
const trackDir = "tracks"

func (b *Box) trackPath(id string) string { return filepath.Join(b.Dir, trackDir, id+".json") }

func (b *Box) track(id string) track {
	var tr track
	if data, err := os.ReadFile(b.trackPath(id)); err == nil {
		_ = json.Unmarshal(data, &tr)
	}
	return tr
}

func (b *Box) editTrack(id string, edit func(*track)) error {
	unlock, err := b.lock()
	if err != nil {
		return err
	}
	defer unlock()
	return b.editTrackLocked(id, edit)
}

func (b *Box) editTrackLocked(id string, edit func(*track)) error {
	tr := b.track(id)
	edit(&tr)
	data, err := json.Marshal(tr)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(b.Dir, trackDir), 0o755); err != nil {
		return err
	}
	return ticket.WriteAtomic(b.trackPath(id), append(data, '\n'))
}

func (t *track) hold(content []byte) {
	d := digest(content)
	t.Held = append(slices.DeleteFunc(t.Held, func(h string) bool { return h == d }), d)
	if n := len(t.Held) - heldMax; n > 0 {
		t.Held = t.Held[n:]
	}
}

// Hold records a state this tree's ticket file was put in without going
// through the queue: a pull writes the ref itself. Queue records its own.
func (b *Box) Hold(id string, content []byte) error {
	return b.editTrack(id, func(t *track) { t.hold(content) })
}

// Held reports whether content is a state this tree's file has been in.
func (b *Box) Held(id string, content []byte) bool {
	return slices.Contains(b.track(id).Held, digest(content))
}

// Refuse records that the remote refused content because somebody else had
// written the ticket.
func (b *Box) Refuse(id string, content []byte) error {
	return b.editTrack(id, func(t *track) { t.Refused = digest(content) })
}

// Refused reports whether content is the state the remote last refused.
func (b *Box) Refused(id string, content []byte) bool {
	return b.track(id).Refused == digest(content)
}

// RefusedIDs lists the tickets with a refused state on record.
func (b *Box) RefusedIDs() []string {
	entries, err := os.ReadDir(filepath.Join(b.Dir, trackDir))
	if err != nil {
		return nil
	}
	var ids []string
	for _, e := range entries {
		if id, ok := strings.CutSuffix(e.Name(), ".json"); ok && b.track(id).Refused != "" {
			ids = append(ids, id)
		}
	}
	return ids
}

// ClearRefused forgets the refused state of a ticket.
func (b *Box) ClearRefused(id string) error {
	return b.editTrack(id, func(t *track) { t.Refused = "" })
}

func digest(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}
