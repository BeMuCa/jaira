package refsync

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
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
	// firstTrying: FirstFetch is at it. With nobody holding the fetch lock it was
	// killed over it, and that was the one try.
	firstTrying = "trying"
	// firstFailed: FirstFetch has tried. It does not do so again.
	firstFailed = "failed"
	// hasFetched: a fetch has worked, whoever started it.
	hasFetched = "fetched"
	// otherRemote is never written, see readFetchMark.
	otherRemote = "other"
)

// fetchMarks is the order a mark goes through, never back.
var fetchMarks = []string{notFetched, firstTrying, firstFailed, hasFetched}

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

// readFetchMark is what the mark says, "" when there is none. A mark about
// another remote than the one this board uses is otherRemote: refs of one are
// not those of the other. It goes by the remote's name, which a process fetches
// from as long as it lives; its url can change while a fetch runs.
func (y *Syncer) readFetchMark() string {
	b, err := ticket.ReadAtomic(y.fetchMark())
	if err != nil {
		return ""
	}
	state, remote, _ := strings.Cut(strings.TrimSpace(string(b)), "\t")
	if remote != y.Repo.RemoteName() {
		return otherRemote
	}
	return state
}

// setFetchMark writes the mark, or leaves one that is as far already: whoever
// failed beside a fetch that worked, or looked before it was through, does not
// take that back. An error means that no mark can be kept here.
func (y *Syncer) setFetchMark(state string) error {
	path := y.fetchMark()
	if path == "" {
		return os.ErrNotExist
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	unlock, err := ticket.LockFile(path + ".lock")
	if err != nil {
		return err
	}
	defer unlock()
	if slices.Index(fetchMarks, y.readFetchMark()) >= slices.Index(fetchMarks, state) {
		return nil
	}
	return ticket.WriteAtomic(path, []byte(state+"\t"+y.Repo.RemoteName()+"\n"))
}

// markFetched runs after every fetch that worked.
func (y *Syncer) markFetched() {
	if y.Store != nil && y.readFetchMark() != hasFetched {
		_ = y.setFetchMark(hasFetched) // the next fetch tries again
	}
}

// NeverFetched reports whether tickets may be missing here because this clone
// has never fetched them. It asks no network, and git only once in a clone.
func (y *Syncer) NeverFetched() bool {
	if y == nil || y.Store == nil || y.Usable() != nil {
		return false
	}
	state := y.readFetchMark()
	switch {
	case state == hasFetched:
		return false
	case state != "" && state != otherRemote:
	case !y.Repo.HasRefs():
		state = notFetched
	case state == "":
		// Fetched before there was a mark.
		_ = y.setFetchMark(hasFetched)
		return false
	default:
		// These refs are of the remote used before. A clone that has some asks
		// no network on its own command: it says so until a fetch has worked.
		state = firstFailed
	}
	if y.setFetchMark(state) != nil {
		// No fetch could end the line here, so the refs have to say it.
		return !y.Repo.HasRefs()
	}
	return y.readFetchMark() != hasFetched // a fetch beside this may have worked by now
}

// FirstFetch fetches the refs when this clone never has, and waits for it no
// longer than limit. It tries once in a clone: after that an unreachable remote
// costs no command any time, and the fetches in the background go on trying.
//
// came reports that the refs came in while this call ran. err is nil when nothing is
// missing, otherwise what the fetch failed on or, without one, ErrNotFetched.
func (y *Syncer) FirstFetch(limit time.Duration) (came bool, err error) {
	if !y.NeverFetched() {
		return false, nil
	}
	// Where no mark can be kept, every command would ask the remote again.
	if state := y.readFetchMark(); state != notFetched && state != firstTrying {
		return y.fetchedBeside(ErrNotFetched)
	}
	until := time.Now().Add(limit)
	release, ok := y.HoldFetch(limit)
	defer release()
	// Not ok: the fetch that runs has used up the wait, the next command has none.
	// Otherwise another one may have fetched while this one waited, or failed to.
	if !ok || y.readFetchMark() != notFetched || y.setFetchMark(firstTrying) != nil {
		_ = y.setFetchMark(firstFailed)
		return y.fetchedBeside(ErrNotFetched)
	}
	r := *y.Repo
	r.Until = until
	if err := r.Fetch(); err != nil {
		_ = y.setFetchMark(firstFailed)
		return y.fetchedBeside(err)
	}
	return true, nil
}

// fetchedBeside is FirstFetch's answer when its own try failed: another fetch,
// 'jaira fetch' say, may have worked meanwhile.
func (y *Syncer) fetchedBeside(why error) (came bool, err error) {
	if y.readFetchMark() == hasFetched {
		return true, nil
	}
	return false, why
}
