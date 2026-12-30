//go:build !windows

package queue

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A holder that does not let go, as one that was stopped, holds the others up
// for staleAfter; one that does not know of it says so afterwards.
func TestRegistryIsTakenFromAStuckHolder(t *testing.T) {
	defer func(d time.Duration) { staleAfter = d }(staleAfter)
	staleAfter = 200 * time.Millisecond
	dir := t.TempDir()
	unlock, still, err := registry(dir)
	if err != nil || !still() {
		t.Fatal(err)
	}
	defer unlock()
	began := time.Now()
	got := make(chan struct{})
	for range 8 {
		go func() {
			u, _, err := registry(dir)
			if err != nil {
				t.Error(err)
			} else {
				u()
			}
			got <- struct{}{}
		}()
	}
	for range 8 {
		select {
		case <-got:
		case <-time.After(20 * time.Second):
			t.Fatal("still waiting")
		}
	}
	if waited := time.Since(began); waited < staleAfter {
		t.Errorf("taken after %v", waited)
	}
	if still() {
		t.Error("the stuck one still takes it for its own")
	}
}

// Holders that take turns are not stuck, however long somebody waits.
func TestRegistryIsNotTakenFromHoldersThatChange(t *testing.T) {
	defer func(d time.Duration) { staleAfter = d }(staleAfter)
	staleAfter = 300 * time.Millisecond
	dir := t.TempDir()
	f, err := os.OpenFile(filepath.Join(dir, "registry.lock"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if ok, err := tryLock(f); err != nil || !ok {
		t.Fatal(ok, err)
	}
	got := make(chan struct{})
	go func() {
		u, _, err := registry(dir)
		if err == nil {
			u()
		}
		close(got)
	}()
	for i := range 20 {
		time.Sleep(50 * time.Millisecond)
		_, _ = f.WriteAt(fmt.Appendf(nil, "%041d\n", i), 0)
	}
	select {
	case <-got:
		t.Error("taken from a line that moves")
	default:
	}
	f.Close()
	<-got
}

// What was read before the lock was taken away is not written over what was
// written since: the change is made again.
func TestRewriteStartsAgainWhenTheLockWasTaken(t *testing.T) {
	dir := t.TempDir()
	rounds, written := 0, 0
	err := rewrite(dir, func() func() error {
		rounds++
		if rounds == 1 {
			if err := os.Remove(filepath.Join(dir, "registry.lock")); err != nil {
				t.Fatal(err)
			}
		}
		round := rounds
		return func() error { written = round; return nil }
	})
	if err != nil || rounds != 2 || written != 2 {
		t.Errorf("%d rounds, wrote that of round %d, %v", rounds, written, err)
	}
}
