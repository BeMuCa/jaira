package refsync

import (
	"errors"
	"os"
	"path/filepath"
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
	// firstFailed: FirstFetch has tried. It does not do so again.
	firstFailed = "failed"
	// hasFetched: a fetch has worked, whoever started it.
	hasFetched = "fetched"
	// otherRemote is never written, see readFetchMark.
	otherRemote = "other"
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

// readFetchMark is what the mark says, "" when there is none. A mark about
// another repository than the one behind the remote now is otherRemote: refs of
// one are not those of the other.
func (y *Syncer) readFetchMark() string {
	b, err := ticket.ReadAtomic(y.fetchMark())
	if err != nil {
		return ""
	}
	state, board, _ := strings.Cut(strings.TrimSpace(string(b)), "\t")
	y.boardMu.Lock()
	defer y.boardMu.Unlock()
	if board != y.board {
		y.board = y.Repo.Board()
	}
	if board != y.board {
		return otherRemote
	}
	return state
}

// setFetchMark writes the mark. That a fetch has worked stays: whoever failed
// beside it, or looked before it was through, does not take it back.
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
	if y.readFetchMark() == hasFetched {
		return nil
	}
	y.boardMu.Lock()
	defer y.boardMu.Unlock()
	return ticket.WriteAtomic(path, []byte(state+"\t"+y.board+"\n"))
}

// markFetched runs after every fetch that worked. git has read the remote's url
// for it, so the name is asked again too.
func (y *Syncer) markFetched() {
	if y.Store == nil || y.Usable() != nil {
		return
	}
	board := y.Repo.Board()
	y.boardMu.Lock()
	y.board = board
	y.boardMu.Unlock()
	if y.readFetchMark() != hasFetched {
		_ = y.setFetchMark(hasFetched) // the next fetch tries again
	}
}

// NeverFetched reports whether tickets may be missing here because this clone
// has never fetched them. It asks no network, and git only once in a clone.
func (y *Syncer) NeverFetched() bool {
	if y == nil || y.Store == nil || y.Usable() != nil {
		return false
	}
	switch state := y.readFetchMark(); state {
	case hasFetched:
		return false
	case "", otherRemote:
		switch {
		case !y.Repo.HasRefs():
			_ = y.setFetchMark(notFetched)
		case state == "":
			// Fetched before there was a mark.
			_ = y.setFetchMark(hasFetched)
			return false
		default:
			// These refs are of the remote used before. A clone that has some asks
			// no network on its own command: it says so until a fetch has worked.
			_ = y.setFetchMark(firstFailed)
		}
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
	if y.readFetchMark() != notFetched {
		return false, ErrNotFetched
	}
	until := time.Now().Add(limit)
	release, ok := y.HoldFetch(limit)
	defer release()
	// Another one may have fetched, or failed to, while this one waited.
	switch state := y.readFetchMark(); {
	case state == hasFetched:
		return true, nil
	case state != notFetched:
		return false, ErrNotFetched
	case !ok:
		// The fetch that runs has used up the wait; the next command has none.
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
