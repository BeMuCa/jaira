package tui

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
)

// refReadEvery is how long the board goes without asking git for the refs when
// no event says one moved: the net under the watcher, which sees nothing on some
// file systems (a Windows drive mounted into WSL2, a network drive). The tick
// before the 30th second asks, so a change shows after 30 seconds at the latest.
const refReadEvery = 30*time.Second - tickEvery

// refWatcher tells from file events that a ref of the clone or the HEAD of this
// working tree moved, whichever program moved it.
//
// All of refs/ is watched and not only jaira's own part: the diff and the commit
// list of the open ticket come from the branches. Watching the folders alone is
// not enough either. 'git pack-refs' and 'git gc' delete the folders they empty,
// and the watches on them with it, so the parents are watched to see a folder
// come back; and they move the refs into packed-refs, which lies beside refs/
// and is replaced by a rename, so its folder is watched and not the file.
type refWatcher struct {
	w      *fsnotify.Watcher
	common string // the .git folder every working tree of the clone shares
	own    string // the git folder of this working tree, where its HEAD is
}

// watchRefs subscribes to the refs under the shared .git folder and to the HEAD
// in the working tree's own: the open ticket's commits are looked up from it. A folder that
// cannot be watched is left out: refReadEvery covers it.
func watchRefs(w *fsnotify.Watcher, common, own string) *refWatcher {
	r := &refWatcher{w: w, common: common, own: own}
	if common == "" {
		return r
	}
	_ = w.Add(common)
	if own != "" {
		_ = w.Add(own)
		r.add(filepath.Join(own, "reftable")) // a linked worktree's HEAD in that format
	}
	r.add(filepath.Join(common, "refs"))
	r.add(filepath.Join(common, "reftable")) // where git keeps refs in that format
	return r
}

// add watches dir and every folder below it. Each folder is watched before it is
// read, so one made in between is found by the read or reported as an event.
func (r *refWatcher) add(dir string) {
	if r.w.Add(dir) != nil {
		return
	}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if e.IsDir() {
			r.add(filepath.Join(dir, e.Name()))
		}
	}
}

// moved reports whether ev may have moved a ref, and watches a folder that is
// new. Most of what happens in .git itself (index, FETCH_HEAD) is no ref,
// and a lock file is one that is still being written.
func (r *refWatcher) moved(ev fsnotify.Event) bool {
	if r.common == "" || ev.Op == fsnotify.Chmod || strings.HasSuffix(ev.Name, ".lock") {
		return false
	}
	if dir := filepath.Dir(ev.Name); dir == r.common || dir == r.own {
		switch filepath.Base(ev.Name) {
		case "HEAD", "packed-refs", "refs", "reftable":
		default:
			return false
		}
	}
	if ev.Has(fsnotify.Create) {
		if fi, err := os.Lstat(ev.Name); err == nil && fi.IsDir() {
			r.add(ev.Name)
		}
	}
	return true
}
