package queue

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestRecords(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(recordsPath(dir), []byte("{broken"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := LastRun(dir, "a"); ok {
		t.Error("a broken file has a record")
	}
	now := time.Now()
	var all sync.WaitGroup
	for i := range 20 { // none of those written at once gets lost
		all.Go(func() {
			if err := Keep(dir, fmt.Sprint(i), Record{Commit: "c", Exit: i, At: now}); err != nil {
				t.Error(err)
			}
		})
	}
	all.Wait()
	for i := range 20 {
		if r, ok := LastRun(dir, fmt.Sprint(i)); !ok || r.Exit != i {
			t.Errorf("%d: %+v, %v", i, r, ok)
		}
	}
	for _, f := range []string{recordsPath(dir), filepath.Join(dir, "loads.json")} {
		if err := readKnown(dir).write(dir); err != nil {
			t.Fatal(err)
		}
		if fi, err := os.Stat(f); err != nil || runtime.GOOS != "windows" && fi.Mode().Perm() != 0o600 {
			t.Errorf("%s: %v, %v; others can read it", f, fi, err)
		}
	}
	full := map[string]Record{}
	for i := range maxRecords {
		full[fmt.Sprint(i)] = Record{At: now.Add(time.Duration(i) * time.Second)}
	}
	writeAll(t, dir, full)
	if err := Keep(dir, "new", Record{At: now.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if _, ok := LastRun(dir, "0"); ok || len(readRecords(dir)) != maxRecords {
		t.Errorf("the oldest stays, %d records", len(readRecords(dir)))
	}
}

func writeAll(t *testing.T, dir string, all map[string]Record) {
	t.Helper()
	b, err := json.Marshal(all)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(recordsPath(dir), b, 0o644); err != nil {
		t.Fatal(err)
	}
}
