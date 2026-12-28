package outbox

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
)

// track is what this working tree knows about one ticket's file beyond the
// write that is waiting: which states the file has been in here, as digests, and
// whether the remote refused the last one.
type track struct {
	// Held are the last states this tree's file was written in, oldest first.
	// A ref that holds one of them was written from here, and the file has
	// moved on from it since.
	Held []string `json:"held,omitempty"`
	// Refused is the file holding the version a teammate's write beat, while
	// the ticket's file here still is that version.
	Refused string `json:"refused,omitempty"`
	// Lost is the digest of the last entry that left the queue refused, until the
	// next one is queued. Another send that had listed it reads its fate here:
	// neither the ref nor the mark above can say it, both move on.
	Lost string `json:"lost,omitempty"`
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

// hold records content as the file's state now. It ends a refusal: a write is
// queued only after the freshness check let it pass, and a pull has just put
// the ref's version there, so the file is no longer the one that lost.
func (t *track) hold(content []byte) {
	t.Refused = ""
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

// HeldBefore reports whether this tree's file was in the state now before it was
// in the state content. Held alone is not enough for a write taken over from a
// second outbox: the ref may hold what this tree wrote after it.
func (b *Box) HeldBefore(id string, now, content []byte) bool {
	held := b.track(id).Held
	i := slices.Index(held, digest(now))
	return i >= 0 && i < slices.Index(held, digest(content))
}

// Refuse keeps the version of a ticket the remote refused because somebody
// else had written it, and marks the ticket until ClearRefused. It returns the
// file the version is kept in. The mark is on the ticket and not on those
// bytes: a line added by hand or a checkout with other line endings does not
// make the file any less a version that lost.
func (b *Box) Refuse(id string, content []byte) (string, error) {
	path, err := b.Keep(id, content)
	if err != nil {
		return "", err
	}
	return path, b.editTrack(id, func(t *track) { t.Refused = path })
}

// Keep writes content to a file of its own beside the queue. A refused write
// leaves the queue, and may have been the only copy.
func (b *Box) Keep(id string, content []byte) (string, error) {
	dir := filepath.Join(b.Dir, "refused")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, id+"-"+time.Now().UTC().Format("20060102T150405.000000000")+".md")
	return path, ticket.WriteAtomic(path, content)
}

// Refused is the file the ticket's refused version is kept in, "" when no
// refusal is open.
func (b *Box) Refused(id string) string { return b.track(id).Refused }

// RefusedIDs lists the tickets with a refusal open.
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

// Lost reports whether the last entry of the ticket to leave the queue was this
// one, refused.
func (b *Box) Lost(id string, op Op, content []byte) bool {
	return b.track(id).Lost == lostDigest(op, content)
}

func lostDigest(op Op, content []byte) string {
	return digest(append([]byte(op+"\n"), content...))
}

// ClearRefused ends a refusal of a ticket whose file has no version to take
// over. The kept version stays where it is.
func (b *Box) ClearRefused(id string) error {
	return b.editTrack(id, func(t *track) { t.Refused = "" })
}

func digest(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}
