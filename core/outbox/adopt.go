package outbox

import (
	"encoding/json"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BeMuCa/jaira/core/ticket"
)

// Adopt moves the state in from into to: one working tree's state directory
// under the symlink an older build knew the tree by, and the one it has now.
//
// Both may hold something, and the tree had one set of ticket and milestone
// files all along. So the rules are those of one outbox: the newer write of a
// ticket stands on the older one's lease (see Queue), except that the older text
// is kept, because the file may have been replaced in between without this box
// being asked. An epic or a road has no file, so mergeEpic unites two edits of
// one.
// Beside the outbox a stamp or a session is the newer file's, and a file with a
// record per ticket or task is united.
//
// Every step writes to before it removes from, so a run that dies halfway is
// finished by the next. The folder of refused versions stays: messages and
// tracks name files in it by their path.
func Adopt(from, to string, mergeEpic func(older, newer Entry) []byte) error {
	if from == "" || from == to {
		return nil
	}
	if _, err := os.Stat(from); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	old, box := &Box{Dir: filepath.Join(from, "outbox")}, &Box{Dir: filepath.Join(to, "outbox")}
	files, err := old.files()
	if err != nil {
		return err
	}
	if len(files) > 0 {
		if err := box.adopt(old, mergeEpic); err != nil {
			return err
		}
	}
	adoptFiles(from, to)
	return nil
}

// boxDirs are the folders of a box Adopt empties, beside pastDir, whose files
// have no extension.
var boxDirs = []string{string(KindTicket), milestoneDir, string(KindMilestone), string(KindEpic), string(KindRoad), trackDir}

// files lists every write, track and list of past states of the box.
func (b *Box) files() ([]string, error) {
	var out []string
	for _, d := range append([]string{"", pastDir}, boxDirs...) {
		dir := filepath.Join(b.Dir, d)
		entries, err := os.ReadDir(dir)
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		for _, e := range entries {
			if !e.IsDir() && (d == pastDir || strings.HasSuffix(e.Name(), ".json")) {
				out = append(out, filepath.Join(dir, e.Name()))
			}
		}
	}
	return out, nil
}

// readable fails on the first file that cannot be read. Everything else in this
// package takes such a file for one that is not there, and here that would drop
// a refusal.
func (b *Box) readable() error {
	files, err := b.files()
	for _, f := range files {
		if _, err := os.ReadFile(f); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return err
}

func (b *Box) adopt(old *Box, mergeEpic func(older, newer Entry) []byte) error {
	// Always in this order, old before new, so two processes cannot block each
	// other. Nothing else takes both.
	unlockOld, err := old.lock()
	if err != nil {
		return err
	}
	defer unlockOld()
	unlock, err := b.lock()
	if err != nil {
		return err
	}
	defer unlock()

	for _, side := range []*Box{old, b} {
		if err := side.readable(); err != nil {
			return err
		}
	}
	entries, err := old.List()
	if err != nil {
		return err
	}
	mine, err := b.List()
	if err != nil {
		return err
	}
	for _, e := range mine {
		if was, ok := old.Pending(e.ID); ok && e.Kind == KindTicket && sameWrite(was, e) {
			continue // filed here by a run that died before it took the track
		}
		if !e.Contested && old.contests(e) {
			e.Contested = true
			if err := b.writeEntry(e); err != nil {
				return err
			}
		}
	}
	for _, e := range entries {
		e.Contested = e.Contested || b.contests(e)
		if err := b.adoptEntry(e, mergeEpic); err != nil {
			return err
		}
		// The track before the entry goes: left behind alone it would read as
		// what the other box knows against this very write.
		if e.Kind == KindTicket {
			if err := b.adoptTrack(old, e.ID); err != nil {
				return err
			}
		}
		if err := old.dropKind(e.Kind, e.ID); err != nil {
			return err
		}
	}
	// The tracks of tickets with no write waiting there.
	tracks, err := os.ReadDir(filepath.Join(old.Dir, trackDir))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	for _, de := range tracks {
		if id, ok := strings.CutSuffix(de.Name(), ".json"); ok {
			if err := b.adoptTrack(old, id); err != nil {
				return err
			}
		}
	}
	if err := b.adoptPast(old); err != nil {
		return err
	}
	for _, d := range append([]string{pastDir}, boxDirs...) {
		_ = os.Remove(filepath.Join(old.Dir, d)) // only when empty
	}
	return nil
}

// adoptPast unites the states the tree has moved on from (Remember): each is as
// old whichever box was told. The caller holds both locks.
func (b *Box) adoptPast(old *Box) error {
	files, err := os.ReadDir(filepath.Join(old.Dir, pastDir))
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, f := range files {
		was, now := old.past(f.Name()), b.past(f.Name())
		was = slices.DeleteFunc(was, func(d string) bool { return slices.Contains(now, d) })
		if err := b.writePast(f.Name(), append(was, now...)); err != nil {
			return err
		}
		if err := os.Remove(filepath.Join(old.Dir, pastDir, f.Name())); err != nil {
			return err
		}
	}
	return nil
}

// contests reports whether what this box knows of a ticket speaks against a
// write waiting in the tree's other one: a refusal, and for a delete anything at
// all, because the ticket may have been written here again after it.
func (b *Box) contests(e Entry) bool {
	if e.Kind != KindTicket {
		return false
	}
	return b.Refused(e.ID) != "" || e.Op == OpDelete && modTime(b.trackPath(e.ID)) != 0
}

// adoptEntry files one write of the other outbox here. The caller holds the lock.
func (b *Box) adoptEntry(e Entry, mergeEpic func(older, newer Entry) []byte) error {
	cur, both := b.pendingKind(e.Kind, e.ID)
	if !both {
		return b.writeEntry(e)
	}
	if sameWrite(cur, e) {
		return nil
	}
	older, newer := e, cur
	if cur.UpdatedAt.Before(e.UpdatedAt) {
		older, newer = cur, e
	}
	if e.Kind == KindEpic || e.Kind == KindRoad {
		newer.Content, newer.Lease = string(mergeEpic(older, newer)), older.Lease
		return b.writeEntry(newer)
	}
	if older.Op == OpWrite && older.Content != newer.Content {
		if _, err := b.Keep(older.ID, []byte(older.Content)); err != nil {
			return err
		}
	}
	first := older
	if newer.QueuedAt.Before(older.QueuedAt) {
		first = newer
	}
	newer.Lease, newer.Base, newer.QueuedAt = first.Lease, first.Base, first.QueuedAt
	// The older text is not put into Over: whether the newer write was built on
	// it is not known, and taken for its base it would undo what only it holds.
	newer.Merged = newer.Merged || older.Merged
	if newer.Migration == nil && newer.Lease == "" {
		newer.Migration = older.Migration
	}
	newer.Contested = newer.Contested || older.Contested
	return b.writeEntry(newer)
}

// adoptTrack unites what both boxes know about one ticket's file. The caller
// holds both locks.
func (b *Box) adoptTrack(old *Box, id string) error {
	if modTime(old.trackPath(id)) == 0 {
		return nil
	}
	was, now := old.track(id), b.track(id)
	first, last := was.Held, now.Held
	if modTime(old.trackPath(id)) > modTime(b.trackPath(id)) {
		first, last = last, first
	}
	err := b.editTrackLocked(id, func(t *track) {
		t.Held = slices.DeleteFunc(slices.Clone(first), func(h string) bool { return slices.Contains(last, h) })
		t.Held = append(t.Held, last...)
		if n := len(t.Held) - heldMax; n > 0 {
			t.Held = t.Held[n:]
		}
		// The names end in the time of the refusal.
		if filepath.Base(was.Refused) > filepath.Base(t.Refused) {
			t.Refused = was.Refused
		}
	})
	if err != nil {
		return err
	}
	return os.Remove(old.trackPath(id))
}

func modTime(path string) int64 {
	fi, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return fi.ModTime().UnixNano()
}

// adoptFiles moves everything beside the outbox and the locks. What cannot be
// moved now, a log a running server holds open on Windows, stays for the next
// command: no unsent write depends on it.
func adoptFiles(from, to string) {
	var dirs []string
	_ = filepath.WalkDir(from, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, err := filepath.Rel(from, path)
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if rel == "outbox" || rel == "locks" {
				return fs.SkipDir
			}
			dirs = append(dirs, path)
			return nil
		}
		dst := filepath.Join(to, rel)
		if slices.Contains(collections, filepath.ToSlash(rel)) {
			unite(path, dst)
			return nil
		}
		if modTime(dst) >= modTime(path) {
			_ = os.Remove(path)
		} else if os.MkdirAll(filepath.Dir(dst), 0o755) == nil {
			_ = os.Rename(path, dst)
		}
		return nil
	})
	for _, d := range slices.Backward(dirs) {
		_ = os.Remove(d) // only when empty
	}
}

// collections are the files beside the outbox that hold one record per ticket or
// task, so that neither side's may stand for both.
var collections = []string{"refs-seen.json", ticket.SessionsSubdir + "/task-map.json"}

// unite moves the records in path to dst, keeping the newer file's where both
// have one. A file that is missing or torn has none, and the other one stands; one
// that cannot be read now leaves both as they are, for the next command.
func unite(path, dst string) {
	from, okFrom, errFrom := records(path)
	to, okTo, errTo := records(dst)
	if errFrom != nil || errTo != nil {
		return
	}
	if okFrom && okTo {
		if modTime(path) > modTime(dst) {
			from, to = to, from
		}
		b, err := json.MarshalIndent(uniteMaps(from, to), "", "  ")
		if err != nil || ticket.WriteAtomic(dst, append(b, '\n')) != nil {
			return
		}
	} else if okFrom {
		if os.MkdirAll(filepath.Dir(dst), 0o755) == nil {
			_ = os.Rename(path, dst)
		}
		return
	}
	_ = os.Remove(path)
}

// records reads a collection. ok is false when it is missing or torn.
func records(path string) (m map[string]any, ok bool, err error) {
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	ok = json.Unmarshal(b, &m) == nil
	return m, ok, nil
}

func uniteMaps(older, newer map[string]any) map[string]any {
	out := maps.Clone(older)
	if out == nil {
		out = map[string]any{}
	}
	for k, v := range newer {
		o, both := out[k].(map[string]any)
		if n, ok := v.(map[string]any); ok && both {
			v = uniteMaps(o, n)
		} else if v == nil && out[k] != nil {
			continue
		}
		out[k] = v
	}
	return out
}
