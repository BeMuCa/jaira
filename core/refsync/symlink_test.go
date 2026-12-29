package refsync_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/epic"
	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

// linked is s's working tree entered through a symlink.
func linked(t *testing.T, s side) side {
	t.Helper()
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(s.dir, link); err != nil {
		t.Skipf("no symlinks here: %v", err)
	}
	return at(t, link)
}

func at(t *testing.T, dir string) side {
	t.Helper()
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	s.Actor = "bob"
	y := refsync.New(s, "origin", "bob")
	s.Recorder = y
	return side{store: s, syncer: y, dir: dir}
}

// olderBuild is s as a build that keyed the state by the spelling used it.
func olderBuild(t *testing.T, s side) side {
	t.Helper()
	old := s.store.OldStateDir()
	if old == "" {
		t.Fatal("the tree has no second spelling")
	}
	s.syncer.Box = &outbox.Box{Dir: filepath.Join(old, "outbox")}
	return s
}

// queueEdit queues s's last state with old replaced by text, leased on the ref as it
// stands: what a box that knows nothing of the other one does.
func queueEdit(t *testing.T, s side, id, old, text string) {
	t.Helper()
	// An older build has its last write in the file, sent, refused or waiting.
	was := ""
	for _, ref := range []string{"refs/jaira-local/tickets/", "refs/jaira-local/refused/"} {
		cmd := exec.Command("git", "-C", s.dir, "show", ref+id+":"+id+".md")
		if b, err := cmd.Output(); err == nil && strings.Contains(string(b), old) {
			was = string(b)
		}
	}
	if was == "" {
		t.Fatalf("no state here says %q", old)
	}
	tip, err := s.syncer.Repo.SHA(id)
	if err != nil {
		t.Fatal(err)
	}
	b := strings.Replace(was, old, text, 1)
	if err := s.syncer.Box.Queue(id, outbox.OpWrite, []byte(b), tip, "bob"); err != nil {
		t.Fatal(err)
	}
}

func hasAdas(t *testing.T, remote, id string) {
	t.Helper()
	if !strings.Contains(onRemote(t, remote, id), "ada's context") {
		t.Error("ada's change is gone from the remote")
	}
}

// kept reports whether a queued or a refused version of the ticket holds text.
func kept(t *testing.T, box *outbox.Box, id, text string) bool {
	t.Helper()
	if e, ok := box.Pending(id); ok && strings.Contains(e.Content, text) {
		return true
	}
	files, err := filepath.Glob(filepath.Join(box.Dir, "refused", id+"-*.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if b, err := os.ReadFile(f); err == nil && strings.Contains(string(b), text) {
			return true
		}
	}
	return false
}

func TestAWriteWaitsInOneOutboxUnderBothSpellings(t *testing.T) {
	_, wt, id, _ := twoTrees(t)
	link := linked(t, wt)
	if link.store.StateDir() != wt.store.StateDir() {
		t.Fatalf("two state dirs:\n%s\n%s", link.store.StateDir(), wt.store.StateDir())
	}
	setGoal(t, link, id, "through the link")
	if _, ok := wt.syncer.Pending(id); !ok {
		t.Error("the write is not waiting under the real path")
	}
}

func TestAWriteAfterARefusalUnderTheOtherSpellingGoesOnTop(t *testing.T) {
	_, wt, id, remote := twoTrees(t)
	link := linked(t, wt)
	conflict(t, remote, link, id)
	setGoal(t, wt, id, "repeated")
	flushSent(t, wt)
	hasAdas(t, remote, id)
}

// The refusal lies in the outbox an older build left, and the repeated write
// waits in the other, whichever way round: it is judged, not sent.
func TestARefusalInOneOutboxHoldsTheWriteWaitingInTheOther(t *testing.T) {
	for _, refusedInOld := range []bool{true, false} {
		_, wt, id, remote := twoTrees(t)
		link := olderBuild(t, linked(t, wt))
		first, second := link, wt
		if !refusedInOld {
			first, second = wt, link
		}
		conflict(t, remote, first, id)
		// Queued past the freshness check, which lets the write through only
		// while both writes fall into one second.
		queueEdit(t, second, id, "bob's second", "repeated")

		now := at(t, link.dir)
		got, err := now.syncer.Flush()
		if err != nil || len(got) != 1 || got[0].Outcome != outbox.Rejected {
			t.Fatalf("refused in old %v: want a refusal, got %+v, %v", refusedInOld, got, err)
		}
		hasAdas(t, remote, id)
		if !kept(t, now.syncer.Box, id, "repeated") {
			t.Error("the refused text is gone")
		}
		if b, err := os.ReadFile(got[0].Kept); err != nil || !strings.Contains(string(b), "repeated") {
			t.Errorf("the refusal names %q: %v", got[0].Kept, err)
		}
	}
}

func TestAnOldOutboxIsTakenOver(t *testing.T) {
	_, wt, id, remote := twoTrees(t)
	link := olderBuild(t, linked(t, wt))
	setGoal(t, link, id, "waiting")
	stamp := filepath.Join(link.store.OldStateDir(), "sessions", "s1.json")
	if err := os.MkdirAll(filepath.Dir(stamp), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stamp, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	now := at(t, link.dir)
	if _, err := os.Stat(filepath.Join(wt.store.SessionsDir(), "s1.json")); err != nil {
		t.Errorf("the session was left behind: %v", err)
	}
	if _, ok := link.syncer.Pending(id); ok {
		t.Error("the write is still in the old outbox")
	}
	flushSent(t, now)
	if !strings.Contains(onRemote(t, remote, id), "waiting") {
		t.Error("the waiting write was not sent")
	}
}

// Both outboxes hold a write of the one file: the newer goes out and carries the
// older. After a teammate's write it is refused, although only the older one's
// lease says so.
func TestTwoWritesOfOneTicketBecomeOne(t *testing.T) {
	for _, oldFirst := range []bool{true, false} {
		for _, raced := range []bool{false, true} {
			_, wt, id, remote := twoTrees(t)
			link := olderBuild(t, linked(t, wt))
			first, second := link, wt
			if !oldFirst {
				first, second = wt, link
			}
			setGoal(t, first, id, "earlier")
			if raced {
				elsewhere(t, remote, id)
			}
			queueEdit(t, second, id, "earlier", "later")

			now := at(t, link.dir)
			want := outbox.Sent
			if raced {
				want = outbox.Rejected
			}
			got, err := now.syncer.Flush()
			if err != nil || len(got) != 1 || got[0].Outcome != want {
				t.Fatalf("old first %v, raced %v: got %+v, %v", oldFirst, raced, got, err)
			}
			if raced {
				hasAdas(t, remote, id)
			} else if !strings.Contains(onRemote(t, remote, id), "later") {
				t.Error("the older write went out")
			}
			if !kept(t, now.syncer.Box, id, "earlier") {
				t.Error("the older text is gone")
			}
		}
	}
}

// The tree wrote on and sent through the other spelling while a write waited in
// the old outbox. Sent now it would take the newer state off the ref.
func TestAWriteTheTreeHasMovedOnFromIsNotSentOverTheNewerOne(t *testing.T) {
	for _, op := range []outbox.Op{outbox.OpWrite, outbox.OpDelete} {
		for _, waitsInOld := range []bool{true, false} {
			_, wt, id, remote := twoTrees(t)
			link := olderBuild(t, linked(t, wt))
			waits, sent := link, wt
			if !waitsInOld {
				waits, sent = wt, link
			}
			tip, err := waits.syncer.Repo.SHA(id)
			if err != nil {
				t.Fatal(err)
			}
			if op == outbox.OpWrite {
				setGoal(t, waits, id, "earlier")
			} else if err := waits.syncer.Box.Queue(id, op, nil, tip, "bob"); err != nil {
				t.Fatal(err)
			}
			time.Sleep(20 * time.Millisecond) // a track's age orders the states
			setGoal(t, sent, id, "later")
			// Sent past Flush, which would take the other outbox over first.
			e, _ := sent.syncer.Pending(id)
			if _, err := sent.syncer.Repo.Write(id, []byte(e.Content), e.Lease); err != nil {
				t.Fatal(err)
			}
			if err := sent.syncer.Box.Drop(id); err != nil {
				t.Fatal(err)
			}

			// The earlier write goes along in the history, below the newer one. A
			// delete has no such place and is told.
			want := outbox.Rejected
			if op == outbox.OpWrite {
				want = outbox.Sent
			}
			now := at(t, link.dir)
			if got, err := now.syncer.Flush(); err != nil || len(got) != 1 || got[0].Outcome != want {
				t.Fatalf("%s, in old %v: want it %s, got %+v, %v", op, waitsInOld, want, got, err)
			}
			if !strings.Contains(onRemote(t, remote, id), "later") {
				t.Errorf("%s, in old %v: the older write went over the newer one", op, waitsInOld)
			}
			if op == outbox.OpWrite && !strings.Contains(run(t, remote, "git", "log", "-m", "-p", gitref.RefName(id)), "goal: earlier") {
				t.Error("the older text is gone")
			}
		}
	}
}

func TestTwoEditsOfOneEpicAreUnited(t *testing.T) {
	_, wt, id, _ := twoTrees(t)
	link := olderBuild(t, linked(t, wt))
	other := ticket.NewID(time.Now())
	edit := func(s side, member string) {
		e := epic.FromBytes("feature", []byte("# Feature\n"))
		e.Add(member)
		if err := s.syncer.RecordEpic("feature", e.Bytes()); err != nil {
			t.Fatal(err)
		}
	}
	edit(link, id)
	edit(wt, other)
	now := at(t, link.dir)
	flushSent(t, now)
	b, _, err := now.syncer.Repo.ReadEpic("feature")
	if err != nil {
		t.Fatal(err)
	}
	if e := epic.FromBytes("feature", b); !e.Has(id) || !e.Has(other) {
		t.Errorf("a member is gone:\n%s", b)
	}
}

// A command in the main checkout finds a write waiting under the old key through
// its mark, sends it, and leaves no mark that would keep every command sending.
func TestAMarkUnderTheOldKeyIsFollowedAndRemoved(t *testing.T) {
	main, wt, id, remote := twoTrees(t)
	link := olderBuild(t, linked(t, wt))
	setGoal(t, link, id, "waiting")
	dir := filepath.Join(main.syncer.RepoState(), "waiting")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	mark := filepath.Join(dir, filepath.Base(link.store.OldStateDir()))
	if err := os.WriteFile(mark, []byte(link.dir+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, others, err := main.syncer.FlushAll(); err != nil || others != nil {
		t.Fatal(err, others)
	}
	if !strings.Contains(onRemote(t, remote, id), "waiting") {
		t.Error("the waiting write was not sent")
	}
	if main.syncer.Waiting() {
		t.Error("the mark outlived the queue")
	}
}

// A write that waits in a tree entered through a symlink is still found once the
// tree is gone and the symlink leads nowhere.
func TestAWriteOfARemovedTreeIsFoundWhateverItWasEnteredThrough(t *testing.T) {
	main, wt, id, remote := twoTrees(t)
	link := linked(t, wt)
	setGoal(t, link, id, "waiting")
	url := strings.TrimSpace(run(t, main.dir, "git", "remote", "get-url", "origin"))
	run(t, main.dir, "git", "remote", "set-url", "origin", filepath.Join(main.dir, "nowhere"))
	_, _ = link.syncer.Flush() // leaves the mark
	run(t, main.dir, "git", "remote", "set-url", "origin", url)
	if err := os.RemoveAll(wt.dir); err != nil {
		t.Fatal(err)
	}
	if _, others, err := main.syncer.FlushAll(); err != nil || others != nil {
		t.Fatal(err, others)
	}
	if !strings.Contains(onRemote(t, remote, id), "waiting") {
		t.Error("the waiting write was not sent")
	}
}

// A file with a record per ticket or task is united, the newer record standing; a
// stamp is the newer file's.
func TestFilesBesideTheOutboxAreTakenOver(t *testing.T) {
	const old, now = `{"by_task_id":{"1":"A","2":"old"},"by_hash":null,"last_digest":"old"}`, `{"by_task_id":{"2":"B"},"by_hash":{"h":"B"},"last_digest":"new"}`
	for name, tc := range map[string]struct{ file, old, now, want string }{
		"task map":      {"sessions/task-map.json", old, now, `{"by_hash":{"h":"B"},"by_task_id":{"1":"A","2":"B"},"last_digest":"new"}`},
		"seen refs":     {"refs-seen.json", `{"x":"1","y":"1"}`, `{"y":"2"}`, `{"x":"1","y":"2"}`},
		"one side only": {"refs-seen.json", `{"x":"1"}`, "", `{"x":"1"}`},
		"older torn":    {"refs-seen.json", `{"x"`, `{"y":"2"}`, `{"y":"2"}`},
		"newer torn":    {"sessions/task-map.json", `{"x":"1"}`, `{"y"`, `{"x":"1"}`},
		"session":       {"sessions/s.json", `{"id":"s","ticket_id":"T"}`, `{"id":"s"}`, `{"id":"s"}`},
		"stamp":         {"version", "1", "2", "2"},
	} {
		for _, oldIsNewer := range []bool{false, true} {
			t.Run(name, func(t *testing.T) {
				from, to := t.TempDir(), t.TempDir()
				older, newer := from, to
				if oldIsNewer {
					older, newer = to, from
				}
				for dir, text := range map[string]string{older: tc.old, newer: tc.now} {
					path := filepath.Join(dir, filepath.FromSlash(tc.file))
					if text == "" {
						continue
					}
					if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
						t.Fatal(err)
					}
					if dir == older {
						past := time.Now().Add(-time.Hour)
						if err := os.Chtimes(path, past, past); err != nil {
							t.Fatal(err)
						}
					}
				}
				if err := outbox.Adopt(from, to, nil); err != nil {
					t.Fatal(err)
				}
				b, err := os.ReadFile(filepath.Join(to, filepath.FromSlash(tc.file)))
				if err != nil {
					t.Fatal(err)
				}
				if got := strings.Join(strings.Fields(string(b)), ""); got != tc.want {
					t.Errorf("got %s, want %s", got, tc.want)
				}
				if _, err := os.Stat(filepath.Join(from, filepath.FromSlash(tc.file))); !os.IsNotExist(err) {
					t.Errorf("the old file is still there: %v", err)
				}
			})
		}
	}
}

func TestTakingOverAtOnceOrAgainLosesNothing(t *testing.T) {
	_, wt, id, _ := twoTrees(t)
	link := olderBuild(t, linked(t, wt))
	setGoal(t, link, id, "waiting")
	path := filepath.Join(link.syncer.Box.Dir, "tickets", id+".json")
	entry, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if err := outbox.Adopt(link.store.OldStateDir(), wt.store.StateDir(), nil); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if e, ok := wt.syncer.Pending(id); !ok || !strings.Contains(e.Content, "waiting") {
		t.Fatalf("the write is gone: %+v", e)
	}
	// A run that died after filing the write and before removing it.
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, entry, 0o644); err != nil {
		t.Fatal(err)
	}
	now := at(t, link.dir)
	if l, err := now.syncer.Box.List(); err != nil || len(l) != 1 {
		t.Fatalf("want the one write, got %+v, %v", l, err)
	}
	flushSent(t, now)
	if _, err := now.syncer.Repo.SHA(id); err != nil {
		t.Fatalf("%s: %v", gitref.RefName(id), err)
	}
}

// A run that died between any two steps of taking over a delete does not read
// the delete's own track as something that speaks against it.
func TestADeleteTakenOverInTwoRunsIsStillSent(t *testing.T) {
	for name, left := range map[string][]string{
		"before the track": {"tickets", "tracks"},
		"before the entry": {"tickets"},
	} {
		t.Run(name, func(t *testing.T) {
			_, wt, id, _ := twoTrees(t)
			link := olderBuild(t, linked(t, wt))
			setGoal(t, link, id, "mine")
			if err := link.syncer.Box.Drop(id); err != nil {
				t.Fatal(err)
			}
			tip, err := link.syncer.Repo.SHA(id)
			if err != nil {
				t.Fatal(err)
			}
			if err := link.syncer.Box.Queue(id, outbox.OpDelete, nil, tip, "bob"); err != nil {
				t.Fatal(err)
			}
			files := map[string][]byte{}
			for _, d := range left {
				path := filepath.Join(link.syncer.Box.Dir, d, id+".json")
				if files[path], err = os.ReadFile(path); err != nil {
					t.Fatal(err)
				}
			}
			if err := outbox.Adopt(link.store.OldStateDir(), wt.store.StateDir(), nil); err != nil {
				t.Fatal(err)
			}
			for path, b := range files {
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, b, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			flushSent(t, at(t, link.dir))
		})
	}
}

// locked takes the rights off path until the test ends.
func locked(t *testing.T, path string) {
	t.Helper()
	if runtime.GOOS == "windows" || os.Getuid() == 0 {
		t.Skip("file modes do not keep this user out")
	}
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, fi.Mode()) })
}

// A collection that cannot be read now is neither replaced nor removed.
func TestAnUnreadableCollectionIsLeftForTheNextRun(t *testing.T) {
	for _, blocked := range []int{0, 1} {
		dirs := []string{t.TempDir(), t.TempDir()}
		for i, d := range dirs {
			if err := os.WriteFile(filepath.Join(d, "refs-seen.json"), fmt.Appendf(nil, `{"side":"%d"}`, i), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		path := filepath.Join(dirs[blocked], "refs-seen.json")
		locked(t, path)
		if err := outbox.Adopt(dirs[0], dirs[1], nil); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, 0o644); err != nil {
			t.Fatalf("blocked %d: %v", blocked, err)
		}
		for i, d := range dirs {
			if b, err := os.ReadFile(filepath.Join(d, "refs-seen.json")); err != nil || string(b) != fmt.Sprintf(`{"side":"%d"}`, i) {
				t.Errorf("blocked %d: side %d is %q, %v", blocked, i, b, err)
			}
		}
	}
}

// A refusal that cannot be read is not a refusal that is not there.
func TestAnUnreadableOldOutboxHoldsEveryWrite(t *testing.T) {
	for _, part := range []string{"", "tracks", "tracks/%s.json"} {
		t.Run(part, func(t *testing.T) {
			_, wt, id, remote := twoTrees(t)
			link := olderBuild(t, linked(t, wt))
			conflict(t, remote, link, id)
			queueEdit(t, wt, id, "bob's second", "repeated")
			path := filepath.Join(link.syncer.Box.Dir, filepath.FromSlash(strings.Replace(part, "%s", id, 1)))
			locked(t, path)

			now := at(t, link.dir)
			if _, err := now.syncer.Flush(); err == nil || !strings.Contains(err.Error(), "taking over") {
				t.Errorf("want an error that says why, got %v", err)
			}
			hasAdas(t, remote, id)
			if err := os.Chmod(path, 0o755); err != nil {
				t.Fatal(err)
			}
			if got, err := now.syncer.Flush(); err != nil || len(got) != 1 || got[0].Outcome != outbox.Rejected {
				t.Errorf("readable again: want a refusal, got %+v, %v", got, err)
			}
			hasAdas(t, remote, id)
		})
	}
}

// A tree whose old outbox cannot be read keeps its own writes and nobody else's,
// whichever tree the command runs in, and is named once.
func TestATreeThatCannotSendHoldsNoOtherOne(t *testing.T) {
	for _, from := range []string{"main", "the broken tree"} {
		t.Run(from, func(t *testing.T) {
			main, wt, id, remote := twoTrees(t)
			dir := filepath.Join(filepath.Dir(main.dir), "zz") // its mark is read after wt's
			run(t, main.dir, "git", "worktree", "add", "--quiet", "-b", "feat/z", dir)
			later := at(t, dir)
			if _, err := later.store.Init(); err != nil {
				t.Fatal(err)
			}
			link := olderBuild(t, linked(t, wt))
			setGoal(t, link, id, "waiting")
			theirs := create(t, later, "theirs")

			markWaiting(t, main, link.store.OldStateDir(), link.dir)
			markWaiting(t, main, later.store.StateDir(), dir)
			broken := filepath.Join(main.syncer.RepoState(), "waiting", filepath.Base(link.store.OldStateDir()))
			locked(t, link.syncer.Box.Dir)

			s := main
			if from != "main" {
				s = at(t, link.dir)
			}
			got, others, err := s.syncer.FlushAll()
			if len(got) != 1 || got[0].ID != theirs || got[0].Outcome != outbox.Sent {
				t.Errorf("want the third tree's write sent, got %+v", got)
			}
			onRemote(t, remote, theirs)
			failed, quiet := others, err
			if from != "main" {
				failed, quiet = err, others
			}
			if failed == nil || strings.Count(failed.Error(), "taking over") != 1 || quiet != nil {
				t.Errorf("want the broken tree named once, got others %v, own %v", others, err)
			}
			if _, err := os.Stat(broken); err != nil {
				t.Errorf("the mark of the write that still waits is gone: %v", err)
			}
		})
	}
}

// A tree marked under both keys has its old outbox taken over before anything of
// it is sent, whichever mark is read first and whichever tree sends; where that
// fails, nothing of it goes out.
func TestATreeMarkedUnderBothKeysIsTakenOverBeforeItIsSent(t *testing.T) {
	for _, name := range []string{"aa", "zz"} { // before and after "wt"
		for _, from := range []string{"main", "wt"} {
			for _, broken := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s from %s, broken %v", name, from, broken), func(t *testing.T) {
					main, wt, id, remote := twoTrees(t)
					path := filepath.Join(t.TempDir(), name)
					if err := os.Symlink(wt.dir, path); err != nil {
						t.Skipf("no symlinks here: %v", err)
					}
					link := olderBuild(t, at(t, path))
					conflict(t, remote, link, id)
					queueEdit(t, wt, id, "bob's second", "repeated")
					markWaiting(t, main, link.store.OldStateDir(), link.dir)
					markWaiting(t, main, wt.store.StateDir(), wt.dir)
					if broken {
						locked(t, filepath.Join(link.syncer.Box.Dir, "tracks"))
					}

					s := main
					if from == "wt" {
						s = wt
					}
					got, others, err := s.syncer.FlushAll()
					hasAdas(t, remote, id)
					if failed := errors.Join(others, err); broken != (failed != nil) || (broken && strings.Count(failed.Error(), "taking over") != 1) {
						t.Errorf("want the tree named once if broken, got others %v, own %v", others, err)
					}
					if !broken && (len(got) != 1 || got[0].Outcome != outbox.Rejected) {
						t.Errorf("want one refusal, got %+v", got)
					}
				})
			}
		}
	}
}

// A remote that fails for one tree fails for all: it is asked and told once.
func TestAFailingRemoteIsToldOnce(t *testing.T) {
	main, wt, id, _ := twoTrees(t)
	setGoal(t, wt, id, "waiting")
	markWaiting(t, main, wt.store.StateDir(), wt.dir)
	markWaiting(t, main, main.store.StateDir(), main.dir)
	create(t, main, "mine")
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	run(t, main.dir, "git", "remote", "set-url", "origin", srv.URL+"/gone.git")
	if _, others, err := main.syncer.FlushAll(); err == nil || others != nil {
		t.Errorf("want one failure, got others %v, own %v", others, err)
	}
}

// markWaiting leaves the mark a tree with that state directory leaves.
func markWaiting(t *testing.T, main side, state, root string) {
	t.Helper()
	dir := filepath.Join(main.syncer.RepoState(), "waiting")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, filepath.Base(state)), []byte(root+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// What cannot be taken over may hold a refusal, so nothing is written past it.
func TestNothingIsWrittenWhileTheOldStateCannotBeTakenOver(t *testing.T) {
	_, wt, id, _ := twoTrees(t)
	link := olderBuild(t, linked(t, wt))
	setGoal(t, link, id, "waiting")
	block := wt.syncer.Box.Dir
	if err := os.RemoveAll(block); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(block, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	now := at(t, link.dir)
	write := func() error {
		_, err := now.store.Mutate(id, func(tk *ticket.Ticket) error {
			return tk.Doc().SetScalar(ticket.FieldGoal, "past it")
		})
		return err
	}
	if err := write(); err == nil || !strings.Contains(err.Error(), "taking over") {
		t.Fatalf("want a refusal that says why, got %v", err)
	}
	if err := os.Remove(block); err != nil {
		t.Fatal(err)
	}
	if err := write(); err != nil {
		t.Fatalf("the cause is gone: %v", err)
	}
}
