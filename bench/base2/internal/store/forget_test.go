package store_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"toolshed/internal/journal"
	"toolshed/internal/model"
	"toolshed/internal/store"
	"toolshed/internal/testlib"
)

// read returns the files of a data directory that hold records.
func read(t *testing.T, dir string) map[string][]byte {
	t.Helper()
	files := map[string][]byte{}
	for _, name := range []string{journal.FileName, store.SnapshotFile} {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		files[name] = raw
	}
	return files
}

// wantGone checks that no file in dir contains one of the texts.
func wantGone(t *testing.T, dir string, texts ...string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		raw, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		for _, text := range texts {
			if bytes.Contains(raw, []byte(text)) {
				t.Errorf("%s still contains %q", entry.Name(), text)
			}
		}
	}
}

// twoMembers is a library with one member in the snapshot and one in the
// journal, both with a returned loan.
func twoMembers(t *testing.T) *testlib.Library {
	t.Helper()
	lib := testlib.New(t, "2026-03-02T09:00:00Z")
	saw := lib.Item(t, model.Item{Name: "Saw", Copies: 2})
	add := func(name, email, phone string) {
		t.Helper()
		m, err := lib.Desk.AddMember(model.Member{Name: name, Email: email, Phone: phone})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := lib.Desk.Return(lib.Lend(t, saw, m.ID)); err != nil {
			t.Fatal(err)
		}
	}
	add("Ada Brandt", "ada@example.org", "030 5550101")
	if err := lib.Store.Compact(lib.Clock.Now()); err != nil {
		t.Fatal(err)
	}
	add("Bela Moreno", "bela@example.org", "030 5550102")
	return lib
}

func TestForgetReachesEveryFile(t *testing.T) {
	lib := twoMembers(t)
	for _, id := range []string{"M-0001", "M-0002"} {
		if _, err := lib.Desk.Forget(id); err != nil {
			t.Fatal(err)
		}
	}
	wantGone(t, lib.Dir, "Ada", "ada@", "5550101", "Bela", "bela@", "5550102")
	lib.Item(t, model.Item{Name: "Drill"})
	before := state(t, lib.Store)
	lib.Reopen(t)
	if after := state(t, lib.Store); fmt.Sprint(after) != fmt.Sprint(before) {
		t.Errorf("after reopen\n%+v\nwant\n%+v", after, before)
	}
	if found := lib.Store.Verify(); len(found) != 0 {
		t.Errorf("problems: %q", found)
	}
	for _, id := range []string{"L-00001", "L-00002"} {
		if l, _ := lib.Store.Loan(id, lib.Desk.Today()); l.MemberName != "former member" || !l.MemberForgotten {
			t.Errorf("%s: %+v", id, l)
		}
	}
}

// TestForgetIsFinishedAfterACrash starts with every mixture of old and new files
// that can be left when the program is killed after the event was written.
func TestForgetIsFinishedAfterACrash(t *testing.T) {
	lib := twoMembers(t)
	old := read(t, lib.Dir)
	for _, id := range []string{"M-0001", "M-0002"} {
		if _, err := lib.Desk.Forget(id); err != nil {
			t.Fatal(err)
		}
	}
	done := read(t, lib.Dir)
	want := state(t, lib.Store)
	// The events alone, appended to the journal as it was.
	kept := bytes.Count(old[journal.FileName], []byte("\n"))
	added := bytes.Join(bytes.SplitAfter(done[journal.FileName], []byte("\n"))[kept:], nil)
	old[journal.FileName] = append(old[journal.FileName], added...)

	for i := range 4 {
		files := map[string][]byte{journal.FileName: old[journal.FileName], store.SnapshotFile: old[store.SnapshotFile]}
		if i&1 != 0 {
			files[journal.FileName] = done[journal.FileName]
		}
		if i&2 != 0 {
			files[store.SnapshotFile] = done[store.SnapshotFile]
		}
		files[".snapshot.json-123"] = old[store.SnapshotFile][:200]
		dir := t.TempDir()
		for name, raw := range files {
			if err := os.WriteFile(filepath.Join(dir, name), raw, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		st, err := store.Open(dir, func(msg string) { t.Error(msg) })
		if err != nil {
			t.Fatal(err)
		}
		if got := state(t, st); fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("mixture %d\n%+v\nwant\n%+v", i, got, want)
		}
		if found := st.Verify(); len(found) != 0 {
			t.Errorf("mixture %d: %q", i, found)
		}
		if err := st.Close(); err != nil {
			t.Fatal(err)
		}
		wantGone(t, dir, "Ada", "ada@", "5550101", "Bela", "bela@", "5550102")
	}
}
