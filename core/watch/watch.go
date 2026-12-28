// Package watch is the file watcher of the web board: it names the files that
// changed in a few directories, a burst at a time. The terminal board has its
// own in internal/tui, which also watches the refs.
package watch

import (
	"time"

	"github.com/fsnotify/fsnotify"
)

// Debounce is how long a burst of events is collected before it is sent as
// one list: a git pull touches many files at once, and a reader that re-reads
// per event would thrash for one logical change.
const Debounce = 200 * time.Millisecond

// Watch subscribes to changes in dirs. Each value on the channel is the list
// of paths one burst touched. The channel holds one list; while the reader has
// not taken it, further names are kept and sent with the next one, so nothing
// is dropped. closeFn stops the watcher and the goroutine behind it, and may
// be called more than once.
//
// A watcher that cannot be had is not fatal: the caller's periodic rescan
// already keeps its view correct, so err only says it will be less immediate.
// The channel is still usable then — it never carries anything — and closeFn
// is a no-op.
func Watch(dirs ...string) (changes <-chan []string, closeFn func(), err error) {
	ch := make(chan []string, 1)
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return ch, func() {}, err
	}
	for _, d := range dirs {
		_ = w.Add(d) // a directory that is not there yet is the rescan's to find
	}
	go func() {
		pending := map[string]struct{}{}
		debounce := time.NewTimer(time.Hour)
		defer debounce.Stop()
		for {
			select {
			case ev, ok := <-w.Events:
				if !ok {
					return
				}
				if len(pending) == 0 {
					debounce.Reset(Debounce)
				}
				pending[ev.Name] = struct{}{}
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
					// The reader has not taken the last list yet. Keep these
					// names and try again, rather than dropping the change.
					debounce.Reset(Debounce)
				}
			case _, ok := <-w.Errors:
				if !ok {
					return
				}
			}
		}
	}()
	return ch, func() { _ = w.Close() }, nil
}
