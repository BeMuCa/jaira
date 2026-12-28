// Package boardwatch tells from file events that a board changed, whichever
// program changed it: a ticket file, or a ref of the clone.
//
// It sees nothing on some file systems (a Windows drive mounted into WSL2, a
// network drive), so whoever uses it also rereads the board now and then.
package boardwatch

import (
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/fsnotify/fsnotify"

	"github.com/BeMuCa/jaira/core/gitwt"
	"github.com/BeMuCa/jaira/core/ticket"
)

// settle is how long a burst collects: a git pull touches many files at once,
// and is one logical change.
const settle = 200 * time.Millisecond

// rearmEvery is how often a look finds that there is another folder than the one
// watched: it was missing, was removed and made anew, or a folder above it was
// moved away.
const rearmEvery = 2 * time.Second

// Watch sends the names of the files that changed, a burst as one list, until
// stop is called; then it closes the channel. An empty name stands for files
// nobody knows: events were lost. It watches the tickets and the refs of s, and
// the files right in dirs.
func Watch(s *ticket.Store, dirs ...string) (changes <-chan []string, stop func(), err error) {
	// Buffered, because the loop below adds watches itself, and on Windows an Add
	// waits for the goroutine that delivers the events.
	w, err := fsnotify.NewBufferedWatcher(4096)
	if err != nil {
		return nil, nil, err
	}
	dirs = append([]string{s.TicketsDir()}, dirs...)
	for _, d := range dirs {
		_ = w.Add(d)
	}
	refs := watchRefs(w, s.CommonGitDir(), gitwt.Dir(s.WorkTree()))
	ch := make(chan []string, 1)
	go collect(w, dirs, refs, ch)
	return ch, func() { _ = w.Close() }, nil
}

func collect(w *fsnotify.Watcher, dirs []string, refs *refWatcher, ch chan<- []string) {
	defer close(ch)
	pending := map[string]struct{}{}
	debounce := time.NewTimer(time.Hour)
	defer debounce.Stop()
	folders := map[string]os.FileInfo{}
	for _, d := range dirs {
		folders[d] = folder(d)
	}
	folders[refs.common] = folder(refs.common)
	rearm := time.NewTicker(rearmEvery)
	defer rearm.Stop()
	note := func(name string) {
		if len(pending) == 0 {
			debounce.Reset(settle)
		}
		pending[name] = struct{}{}
	}
	for {
		select {
		case ev, ok := <-w.Events:
			if !ok {
				return
			}
			if !slices.Contains(dirs, filepath.Dir(ev.Name)) && !refs.moved(ev) {
				continue
			}
			note(ev.Name)
		case <-rearm.C:
			watched := w.WatchList()
			for _, d := range dirs {
				now := folder(d)
				isWatched := slices.Contains(watched, d)
				if isWatched && os.SameFile(folders[d], now) {
					continue
				}
				if isWatched {
					_ = w.Remove(d) // it is on the old one
				}
				if w.Add(d) != nil {
					continue
				}
				folders[d] = now
				// What happened in it until now had no event.
				note("")
			}
			now := folder(refs.common)
			if now == nil || slices.Contains(watched, refs.common) && os.SameFile(folders[refs.common], now) {
				continue
			}
			// Another project lies there, and every watch in it is on the old one.
			for _, d := range watched {
				if !slices.Contains(dirs, d) {
					_ = w.Remove(d)
				}
			}
			if w.Add(refs.common) != nil {
				continue // no watch to be had: telling of it each time would never end
			}
			refs = watchRefs(w, refs.common, refs.own)
			folders[refs.common] = now
			note("")
		case <-debounce.C:
			if len(pending) == 0 {
				continue
			}
			paths := make([]string, 0, len(pending))
			for p := range pending {
				paths = append(paths, p)
			}
			select {
			case ch <- paths:
				pending = map[string]struct{}{}
			default:
				// The last list has not been taken yet. Keep these names and try
				// again, rather than dropping the change.
				debounce.Reset(settle)
			}
		case _, ok := <-w.Errors:
			if !ok {
				return
			}
			// Events were lost, and nobody knows of which files.
			note("")
		}
	}
}

// folder is what lies at dir now, nil for nothing.
func folder(dir string) os.FileInfo {
	fi, err := os.Stat(dir)
	if err != nil {
		return nil
	}
	// Windows looks up which file it is only when asked, by its path.
	os.SameFile(fi, fi)
	return fi
}
