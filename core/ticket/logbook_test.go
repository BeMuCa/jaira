package ticket

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// syncTestStore builds a fresh store with one ticket, and returns the store
// and the ticket's id.
func syncTestStore(t *testing.T) (s *Store, id string) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(dir, "home"))
	s, err := At(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	tk, err := s.Create(map[string]string{
		FieldID:     NewID(time.Now()),
		FieldTitle:  "t",
		FieldStatus: "backlog",
	}, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	return s, tk.ID
}

func TestLogbookMovesTicketIntoDatedFolder(t *testing.T) {
	s, id := syncTestStore(t)
	tk, err := s.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	base := filepath.Base(tk.Path)

	dst, err := s.Logbook(id, "as-20260823")
	if err != nil {
		t.Fatalf("Logbook: %v", err)
	}
	if dst != filepath.Join(s.LogbookDir(), "as-20260823", base) {
		t.Errorf("Logbook() = %q, want the file under %s", dst, filepath.Join(s.LogbookDir(), "as-20260823"))
	}
	if _, err := os.Stat(tk.Path); !os.IsNotExist(err) {
		t.Errorf("original ticket path %q still exists after Sync", tk.Path)
	}
	if _, err := os.Stat(dst); err != nil {
		t.Errorf("synced file not found at %q: %v", dst, err)
	}
}

func TestLogbookRefusesNameCollision(t *testing.T) {
	s, id := syncTestStore(t)
	tk, err := s.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	base := filepath.Base(tk.Path)

	dst, err := s.Logbook(id, "as-20260823")
	if err != nil {
		t.Fatalf("Logbook: %v", err)
	}
	// Recreate a ticket with the same filename so a second sync into the same
	// folder collides.
	if err := os.MkdirAll(s.TicketsDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.TicketsDir(), base), []byte("---\nid: "+id+"\ntitle: t\nstatus: backlog\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := s.Logbook(id, "as-20260823"); err == nil {
		t.Fatal("expected Sync to refuse a name collision, got nil error")
	} else if !strings.Contains(err.Error(), base) {
		t.Errorf("collision error %q does not name the file %q", err, base)
	}
	// The first sync's file is untouched by the refused second attempt.
	if _, err := os.Stat(dst); err != nil {
		t.Errorf("first synced file disappeared after a refused second sync: %v", err)
	}
}

func TestRestoreFindsArchivedTicket(t *testing.T) {
	s, id := syncTestStore(t)
	dst, err := s.Archive(id)
	if err != nil {
		t.Fatalf("Archive: %v", err)
	}
	base := filepath.Base(dst)

	restored, err := s.Restore(base)
	if err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if restored != filepath.Join(s.TicketsDir(), base) {
		t.Errorf("Restore() = %q, want it back under %s", restored, s.TicketsDir())
	}
}

func TestRestoreFindsLoggedTicket(t *testing.T) {
	s, id := syncTestStore(t)
	dst, err := s.Logbook(id, "as-20260823")
	if err != nil {
		t.Fatalf("Logbook: %v", err)
	}
	base := filepath.Base(dst)

	restored, err := s.Restore(base)
	if err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if restored != filepath.Join(s.TicketsDir(), base) {
		t.Errorf("Restore() = %q, want it back under %s", restored, s.TicketsDir())
	}
}

func TestRestoreOfUnknownNameNamesBothPlaces(t *testing.T) {
	s, _ := syncTestStore(t)
	_, err := s.Restore("nope.md")
	if err == nil {
		t.Fatal("expected Restore of an unknown name to fail")
	}
	if !strings.Contains(err.Error(), "archive") || !strings.Contains(err.Error(), "logbook") {
		t.Errorf("Restore error %q does not name both the archive and the logbook as possible places", err)
	}
}

func TestRestoreAmbiguousAcrossLogbookFoldersIsRefused(t *testing.T) {
	s, id := syncTestStore(t)
	tk, err := s.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	base := filepath.Base(tk.Path)

	dst, err := s.Logbook(id, "as-20260823")
	if err != nil {
		t.Fatalf("Logbook: %v", err)
	}
	// Place a second file with the same base name in a different sync folder,
	// so Restore has two candidates and must refuse rather than guess.
	otherDir := filepath.Join(s.LogbookDir(), "amr-20260824")
	if err := os.MkdirAll(otherDir, 0o755); err != nil {
		t.Fatal(err)
	}
	otherPath := filepath.Join(otherDir, base)
	data, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(otherPath, data, 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := s.Restore(base); err == nil {
		t.Fatal("expected Restore to refuse when the name matches two sync folders")
	} else if !strings.Contains(err.Error(), "as-20260823") || !strings.Contains(err.Error(), "amr-20260824") {
		t.Errorf("ambiguous-restore error %q does not name both folders", err)
	}
}

// TestRestoreCannotEscapeStore asserts a traversal attempt in the name
// argument cannot walk Restore anywhere outside the store: only the base name
// is ever used to build a path, in the archive lookup as well as the sync
// lookup.
func TestRestoreCannotEscapeStore(t *testing.T) {
	s, _ := syncTestStore(t)
	if _, err := s.Restore("../../etc/passwd"); err == nil {
		t.Fatal("expected Restore(\"../../etc/passwd\") to fail rather than escape the store")
	}
}

// TestPathsAndListIgnoreLogbookDir asserts a populated .jaira/sync/ is invisible
// to Paths (and therefore List and core/validate): a synced ticket is not a
// board ticket.
func TestPathsAndListIgnoreLogbookDir(t *testing.T) {
	s, id := syncTestStore(t)
	if _, err := s.Logbook(id, "as-20260823"); err != nil {
		t.Fatalf("Logbook: %v", err)
	}

	paths, err := s.Paths()
	if err != nil {
		t.Fatalf("Paths: %v", err)
	}
	if len(paths) != 0 {
		t.Errorf("Paths() = %v after the only ticket was logged off the board, want empty", paths)
	}

	all, err := s.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(all) != 0 {
		t.Errorf("List() = %v after the only ticket was logged off the board, want empty", all)
	}
}

// TestRestoreFindsTicketInLegacySyncFolder covers the folder name the logbook
// had before it was called one: a board written by an earlier build has
// .jaira/sync/<who>-<date>/, and restore must still find a ticket there.
// Nothing writes that folder any more, so the test builds it by hand.
func TestRestoreFindsTicketInLegacySyncFolder(t *testing.T) {
	s, id := syncTestStore(t)
	tk, err := s.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	legacy := filepath.Join(s.dir(), legacyLogbookSubdir, "as-20260823")
	if err := os.MkdirAll(legacy, 0o755); err != nil {
		t.Fatal(err)
	}
	base := filepath.Base(tk.Path)
	if err := os.Rename(tk.Path, filepath.Join(legacy, base)); err != nil {
		t.Fatal(err)
	}

	restored, err := s.Restore(base)
	if err != nil {
		t.Fatalf("Restore from the legacy sync folder: %v", err)
	}
	if restored != filepath.Join(s.TicketsDir(), base) {
		t.Errorf("Restore() = %q, want it back under %s", restored, s.TicketsDir())
	}
}

// TestLoggedPerDayReadsTheFolderNames covers the launcher's activity count:
// per day from the folder names alone, today last, the old folder name
// included, and anything outside the window or without a date ignored.
func TestLoggedPerDayReadsTheFolderNames(t *testing.T) {
	s, _ := syncTestStore(t)
	now := time.Now()
	day := func(ago int) string { return now.AddDate(0, 0, -ago).Format("20060102") }
	mk := func(sub, folder string, n int) {
		dir := filepath.Join(s.dir(), sub, folder)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for i := 0; i < n; i++ {
			if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("%d.md", i)), nil, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	mk(LogbookSubdir, "bc-"+day(0), 2)
	mk(LogbookSubdir, "xy-"+day(0), 1)
	mk(legacyLogbookSubdir, "as-"+day(3), 1)
	mk(LogbookSubdir, "bc-"+day(7), 9)
	mk(LogbookSubdir, "nodate", 9)

	got := s.LoggedPerDay(now, 7)
	want := []int{0, 0, 0, 1, 0, 0, 3}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("LoggedPerDay = %v, want %v", got, want)
	}
}

// TestLoggedSinceReadsTheWindowNewestFirst covers what the board shows under
// its terminal lane: the tickets of the last days days, newest folder first,
// the old folder name included, nothing older, nothing undated, and nothing
// at all for a window of zero.
func TestLoggedSinceReadsTheWindowNewestFirst(t *testing.T) {
	s, _ := syncTestStore(t)
	now := time.Now()
	day := func(ago int) string { return now.AddDate(0, 0, -ago).Format("20060102") }
	file := func(folder, title string) {
		t.Helper()
		tk, err := s.Create(map[string]string{FieldID: NewID(time.Now()), FieldTitle: title, FieldStatus: "done"}, nil, "")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.Logbook(tk.ID, folder); err != nil {
			t.Fatal(err)
		}
	}
	file("as-"+day(5), "five days ago")
	file("as-"+day(0), "today")
	file("as-"+day(40), "too old")
	file("nodate", "undated")
	// One folder where an older build left it, under the logbook's old name.
	file("bc-"+day(2), "two days ago")
	legacy := filepath.Join(s.dir(), legacyLogbookSubdir)
	if err := os.MkdirAll(legacy, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(s.LogbookDir(), "bc-"+day(2)), filepath.Join(legacy, "bc-"+day(2))); err != nil {
		t.Fatal(err)
	}

	var got []string
	for _, l := range s.LoggedSince(now, 28) {
		got = append(got, l.Ticket.Title)
	}
	if want := []string{"today", "two days ago", "five days ago"}; fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("LoggedSince(28) = %q, want %q", got, want)
	}
	if n := len(s.LoggedSince(now, 3)); n != 2 {
		t.Errorf("LoggedSince(3) read %d tickets, want today's and the one from two days ago", n)
	}
	if l := s.LoggedSince(now, 0); l != nil {
		t.Errorf("LoggedSince(0) = %v, want nothing", l)
	}
}

// One ticket can lie in the logbook twice: two people filed it and merged, or
// a file was copied by hand. The window shows it once, and as the file
// LoadAnywhere opens, unless that one is not shown at all.
func TestLoggedSinceShowsATicketFiledTwiceOnce(t *testing.T) {
	now := time.Now()
	day := func(ago int) string { return now.AddDate(0, 0, -ago).Format("20060102") }
	// IDs start with a digit, so "#" sorts before the named file, "copy" after.
	const named, before, after = "", "# copy of ", "copy of "
	// hand: a name no reference resolves, so LoadAnywhere cannot say.
	const hand = "my-"
	// anywhere: the file LoadAnywhere gives is shown, else copies[want].
	const anywhere = -1
	type copyOf struct {
		sub, folder, prefix string
		broken              bool
	}
	log := func(folder, prefix string) copyOf { return copyOf{LogbookSubdir, folder, prefix, false} }
	cases := []struct {
		name   string
		copies []copyOf
		want   int
	}{
		{"two folders", []copyOf{log("aa-"+day(1), named), log("bb-"+day(0), named)}, anywhere},
		{"later folder, earlier day", []copyOf{log("aa-"+day(0), named), log("zz-"+day(1), named)}, anywhere},
		{"hand copy read first", []copyOf{log("aa-"+day(0), before), log("aa-"+day(0), named)}, anywhere},
		{"hand copy read last", []copyOf{log("aa-"+day(0), named), log("aa-"+day(0), after)}, anywhere},
		{"hand copy in a later folder", []copyOf{log("aa-"+day(1), named), log("bb-"+day(0), after)}, anywhere},
		{"old folder name", []copyOf{log("zz-"+day(0), named), {legacyLogbookSubdir, "aa-" + day(0), named, false}}, anywhere},
		{"other copy too old", []copyOf{log("aa-"+day(0), named), log("zz-"+day(40), named)}, 0},
		{"other copy undated", []copyOf{log("aa-"+day(0), named), log("nodate", named)}, 0},
		{"other copy broken", []copyOf{log("aa-"+day(0), named), {LogbookSubdir, "zz-" + day(0), named, true}}, 0},
		{"only hand copies, two folders", []copyOf{log("aa-"+day(0), after), log("zz-"+day(0), after)}, anywhere},
		{"hand-named, two folders", []copyOf{log("aa-"+day(0), hand), log("zz-"+day(0), hand)}, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, _ := syncTestStore(t)
			id := NewID(now)
			var paths []string
			for _, f := range c.copies {
				dir := filepath.Join(s.dir(), f.sub, f.folder)
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
				body := "---\nid: " + id + "\ntitle: t\nstatus: done\n---\n"
				if f.broken {
					body = "---\nid: [\n"
				}
				path := filepath.Join(dir, f.prefix+id+"-t.md")
				if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
					t.Fatal(err)
				}
				paths = append(paths, path)
			}
			var want string
			if c.want != anywhere {
				want = paths[c.want]
			} else {
				var err error
				if _, want, err = s.LoadAnywhere(id); err != nil {
					t.Fatal(err)
				}
			}

			got := s.LoggedSince(now, 28)
			if len(got) != 1 {
				t.Fatalf("LoggedSince read %d entries, want the ticket once", len(got))
			}
			if got[0].Ticket.Path != want {
				t.Errorf("LoggedSince shows %s, want %s", got[0].Ticket.Path, want)
			}
			if wantDay, _ := LogbookFolderDay(filepath.Base(filepath.Dir(want)), now.Location()); !got[0].Day.Equal(wantDay) {
				t.Errorf("Day = %v, want the shown file's folder day %v", got[0].Day, wantDay)
			}
		})
	}
}

// FiledMilestone answers "is a milestone of this name filed", and it has to
// look wherever Restore looks: a milestone in the folder the logbook had before
// it was called one can still be brought back. A walk over LogbookDir alone
// misses it.
func TestFiledMilestoneFindsBothLogbookFolders(t *testing.T) {
	s, _ := syncTestStore(t)
	for _, sub := range []string{LogbookSubdir, legacyLogbookSubdir} {
		dir := filepath.Join(s.dir(), sub, "as-20260823", MilestonesSubdir)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		name := "round-" + sub
		if err := os.WriteFile(filepath.Join(dir, name+".md"), []byte("---\nstatus: filed\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		where, file, filed := s.FiledMilestone(func(base string) bool { return base == name })
		if !filed {
			t.Fatalf("FiledMilestone(%q) did not find it under %s", name, sub)
		}
		if file != name+".md" {
			t.Errorf("FiledMilestone(%q) file = %q", name, file)
		}
		if want := filepath.Join(DirName, sub, "as-20260823", MilestonesSubdir); where != want {
			t.Errorf("FiledMilestone(%q) = %q, want %q", name, where, want)
		}
	}
	if _, _, filed := s.FiledMilestone(func(base string) bool { return base == "never-planned" }); filed {
		t.Error("FiledMilestone found a milestone nobody filed")
	}
}
