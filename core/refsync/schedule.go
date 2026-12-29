package refsync

import (
	"path/filepath"
	"time"

	"github.com/BeMuCa/jaira/core/bgrun"
)

// DefaultFetchEvery is how often the refs are brought up to date in the
// background.
//
// Ten minutes, and the case it exists for decides the number: somebody who
// only uses the CLI and only reads — jaira list, next, show — never fetches at
// all, because reading must never wait for a remote. Without this, a ticket
// assigned to them does not exist until they happen to type 'jaira fetch'.
const DefaultFetchEvery = 10 * time.Minute

// FetchDisableEnv switches the background fetch off, and is also the recursion
// guard handed to the spawned child.
const FetchDisableEnv = "JAIRA_NO_FETCH"

// FetchTask is the background job: fetch the ticket refs when the last fetch is
// older than every.
//
// Everything careful about running it in the background lives in core/bgrun,
// shared with the snapshot, so the stamp-before-run rule and the recursion
// guard exist once rather than once per task.
func FetchTask(stateDir, boardRoot string, every time.Duration) bgrun.Task {
	if every <= 0 {
		every = DefaultFetchEvery
	}
	return bgrun.Task{
		Stamp:      filepath.Join(stateDir, "fetch.json"),
		Lock:       fetchLock(stateDir),
		DisableEnv: FetchDisableEnv,
		Args:       []string{"fetch", "--json", "--background"},
		Dir:        boardRoot,
		Every:      every,
	}
}

// FetchDisabled reports whether fetching by itself is switched off for this
// process.
func FetchDisabled() bool { return bgrun.Task{DisableEnv: FetchDisableEnv}.Disabled() }

// fetchLock is held by the one background fetch a repository runs at a time.
// stateDir is the repository's (RepoState), so every worktree of a clone, the
// board and 'jaira web' meet at the same file.
func fetchLock(stateDir string) string { return filepath.Join(stateDir, "fetch.lock") }

// fetchHeldFor is how long a background fetch counts as running at most. One on
// a loaded machine takes under a minute; it is below DefaultFetchEvery, so one
// that hangs costs no later one its turn.
const fetchHeldFor = 5 * time.Minute

// HoldFetch marks a background fetch of this repository as running until
// release is called, or for fetchHeldFor. ok is false when another one still ran after wait.
func (y *Syncer) HoldFetch(wait time.Duration) (release func(), ok bool) {
	if y == nil || y.Store == nil || y.Usable() != nil {
		return func() {}, true
	}
	return bgrun.Hold(fetchLock(y.RepoState()), wait, fetchHeldFor)
}

// ResendEvery is the least time between two background attempts to send what
// is waiting. The first command after a failed send always tries; this only
// keeps a machine that stays offline from starting a git process per command.
const ResendEvery = 10 * time.Second

// SpawnResend starts a detached fetch, which sends before it reads, when a
// write of any working tree of this clone is waiting. A command that only
// reads calls it, so such a command never waits for the network itself.
func (y *Syncer) SpawnResend(stateDir, boardRoot string) {
	if !y.Waiting() {
		return
	}
	t := FetchTask(stateDir, boardRoot, ResendEvery)
	t.Stamp = filepath.Join(stateDir, "resend.json")
	t.Spawn()
}

// SpawnFetch starts a detached fetch if one is due, and never waits for it.
//
// boardRoot is not optional: the child inherits this process's working
// directory and knows nothing of a -C flag, so without it a fetch spawned from
// 'jaira -C somewhere list' would refresh whatever board the shell is standing
// in — or none at all.
func (y *Syncer) SpawnFetch(stateDir, boardRoot string, every time.Duration) {
	if y == nil || y.Usable() != nil {
		return
	}
	FetchTask(stateDir, boardRoot, every).Spawn()
}
