package refsync

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// A clone does not bring refs/jaira/*, and most tickets live only there. Until
// this clone has fetched them once, what it shows may be a part of the board.
//
// Whether it has is kept in the clone's own .git directory. Not in ~/.jaira: the
// state there is found by path, and a second clone at the path of a removed one
// would take over its answer. Not read off the refs either: a clone that never
// reached the remote has some as soon as it has sent a ticket of its own.
const (
	// notFetched: no fetch has worked, and FirstFetch has not tried yet.
	notFetched = "not fetched"
	// firstFailed: FirstFetch has tried. It does not do so again.
	firstFailed = "failed"
	// hasFetched: a fetch has worked, whoever started it.
	hasFetched = "fetched"
)

// ErrNotFetched means this clone has never fetched the board's refs, so
// tickets may be missing here.
var ErrNotFetched = errors.New("this clone has not fetched the tickets yet")

// fetchMark is the file that says it, "" where git names no directory for it.
func (y *Syncer) fetchMark() string {
	y.RepoState()
	if y.commonDir == "" {
		return ""
	}
	return filepath.Join(y.commonDir, "jaira", "first-fetch")
}

// readFetchMark is what the mark says about the remote this board uses now, ""
// when it says nothing: refs of one remote are not those of another.
func (y *Syncer) readFetchMark() string {
	b, err := os.ReadFile(y.fetchMark())
	if err != nil {
		return ""
	}
	state, remote, _ := strings.Cut(strings.TrimSpace(string(b)), "\t")
	if remote != y.Repo.RemoteName() {
		return ""
	}
	return state
}

func (y *Syncer) writeFetchMark(state string) error {
	path := y.fetchMark()
	if path == "" {
		return os.ErrNotExist
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	// Renamed into place: a reader beside this one never sees half of it.
	f, err := os.CreateTemp(filepath.Dir(path), "first-fetch-*")
	if err != nil {
		return err
	}
	_, err = f.WriteString(state + "\t" + y.Repo.RemoteName() + "\n")
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(f.Name(), path)
	}
	if err != nil {
		os.Remove(f.Name())
	}
	return err
}

// markFetched runs after every fetch that worked.
func (y *Syncer) markFetched() {
	if y.Store != nil && y.readFetchMark() != hasFetched {
		_ = y.writeFetchMark(hasFetched) // the next fetch tries again
	}
}

// NeverFetched reports whether tickets may be missing here because this clone
// has never fetched them. It asks no network, and git only once in a clone.
func (y *Syncer) NeverFetched() bool {
	if y == nil || y.Store == nil || y.Usable() != nil {
		return false
	}
	switch y.readFetchMark() {
	case hasFetched:
		return false
	case "":
		// Made before there was a mark, or by a git that was told to bring these
		// refs: they are here.
		if y.Repo.HasRefs() {
			_ = y.writeFetchMark(hasFetched)
			return false
		}
		_ = y.writeFetchMark(notFetched)
	}
	return true
}

// FirstFetch fetches the refs when this clone never has, and waits for it no
// longer than limit. It tries once in a clone: after that an unreachable remote
// costs no command any time, and the fetches in the background go on trying.
//
// tried reports that this call asked the remote. err is nil when nothing is
// missing, otherwise what the fetch failed on or, without one, ErrNotFetched.
func (y *Syncer) FirstFetch(limit time.Duration) (tried bool, err error) {
	if !y.NeverFetched() {
		return false, nil
	}
	// Where no mark can be kept, every command would ask the remote again.
	if y.readFetchMark() != notFetched {
		return false, ErrNotFetched
	}
	release, ok := y.HoldFetch(limit)
	defer release()
	// Another one may have fetched, or failed to, while this one waited.
	switch state := y.readFetchMark(); {
	case state == hasFetched:
		return false, nil
	case state != notFetched:
		return false, ErrNotFetched
	case !ok:
		// The fetch that runs has used up the wait; the next command has none.
		_ = y.writeFetchMark(firstFailed)
		return false, ErrNotFetched
	}
	r := *y.Repo
	r.Limit = limit
	if err := r.Fetch(); err != nil {
		_ = y.writeFetchMark(firstFailed)
		return true, err
	}
	return true, nil
}
