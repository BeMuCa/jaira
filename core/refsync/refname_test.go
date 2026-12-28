package refsync_test

import (
	"bytes"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/milestone"
	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/ticket"
)

// rawRef puts a commit on a milestone ref whose tree has one entry called
// file, whatever file is: git mktree would refuse some of them.
func rawRef(t *testing.T, s side, key, file, content string) {
	t.Helper()
	if runtime.GOOS == "windows" && (key == "aux" || strings.ContainsAny(key, `|:*?"<>`)) {
		t.Skipf("git on Windows cannot hold the ref %q as a file", key)
	}
	git := func(stdin []byte, args ...string) string {
		cmd := exec.Command("git", append([]string{"-C", s.dir}, args...)...)
		cmd.Stdin = bytes.NewReader(stdin)
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
		return strings.TrimSpace(string(out))
	}
	blob, err := hex.DecodeString(git([]byte(content), "hash-object", "-w", "--stdin"))
	if err != nil {
		t.Fatal(err)
	}
	tree := git(append([]byte("100644 "+file+"\x00"), blob...), "hash-object", "-t", "tree", "--literally", "-w", "--stdin")
	ref := "refs/jaira/milestones/" + key
	args := []string{"commit-tree", tree, "-m", "x"}
	if tip, err := s.syncer.Repo.MilestoneSHA(key); err == nil {
		args = append(args, "-p", tip)
	}
	git(nil, "update-ref", ref, git(nil, args...))
	git(nil, "push", "--quiet", "--force", "origin", ref)
}

// tree is every file under dir with its content.
func tree(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		b, err := os.ReadFile(p)
		out[p] = string(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func sameTree(t *testing.T, before, after map[string]string) {
	t.Helper()
	for p, b := range before {
		if a, ok := after[p]; !ok || a != b {
			t.Errorf("%s was changed or removed", p)
		}
	}
	for p := range after {
		if _, ok := before[p]; !ok {
			t.Errorf("%s was written", p)
		}
	}
}

// A ref whose file name is more than a name writes and removes nothing but
// the one file jaira makes of it, and the milestone is there like any other.
func TestAFileNameThatIsNotPlainGetsASafeOne(t *testing.T) {
	mark := "---\nstatus: filed\nrenamed-to: other\n---\n"
	oddFile := "a-b-c-" + milestone.LegacyID("a/b|c") + ".md"
	for _, c := range []struct{ name, key, file, content, want string }{
		{"slash", "K3F9QZ", "../a-K3F9QZ.md", body, "a-K3F9QZ.md"},
		{"below", "K3F9QZ", "sub/a-K3F9QZ.md", body, "sub-a-K3F9QZ.md"},
		{"absolute", "K3F9QZ", "/a-K3F9QZ.md", body, "a-K3F9QZ.md"},
		{"backslash", "K3F9QZ", `..\a-K3F9QZ.md`, body, "a-K3F9QZ.md"},
		{"drive", "K3F9QZ", "C:a-K3F9QZ.md", body, "C-a-K3F9QZ.md"},
		{"control character", "K3F9QZ", "a\nb-K3F9QZ.md", body, "a-b-K3F9QZ.md"},
		{"old name", "a", "../a.md", body, "a-" + milestone.LegacyID("a") + ".md"},
		{"old name that is a path", "a/b|c", "a.md", body, oddFile},
		{"mark, slash", "gone", "../victim.md", mark, ""},
		{"mark, backslash", "gone", `..\victim.md`, mark, ""},
		{"mark, another's file", "gone", "mine-M7P2RT.md", mark, ""},
		{"mark, another's file as key", "mine-M7P2RT", "mine-M7P2RT.md", mark, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			ada, grace, _ := twoSides(t)
			putDisk(t, grace, "mine-M7P2RT.md", body)
			for _, dir := range []string{grace.dir, filepath.Join(grace.dir, ticket.DirName)} {
				if err := os.WriteFile(filepath.Join(dir, "victim.md"), []byte("keep"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			before := tree(t, grace.dir)
			rawRef(t, ada, c.key, c.file, c.content)
			if err := grace.syncer.Repo.Fetch(); err != nil {
				t.Fatal(err)
			}
			for range 2 { // the second one finds nothing left to do
				if _, err := grace.syncer.FetchMilestones(grace.store); err != nil {
					t.Fatal(err)
				}
			}
			after := tree(t, grace.dir)
			if c.want != "" {
				want := filepath.Join(milestone.Dir(grace.store.Root), c.want)
				if after[want] == "" {
					t.Errorf("no %s, disk has %s", c.want, diskFiles(t, grace))
				}
				delete(after, want)
			}
			sameTree(t, before, after)
		})
	}
}

func edit(t *testing.T, s side, name string, fn func(*milestone.Milestone)) {
	t.Helper()
	if _, err := milestone.Edit(s.store.Root, s.store, s.syncer, name, func(m *milestone.Milestone) error {
		fn(m)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// refNow is the milestone file on the remote, read by a clone that fetches.
func refNow(t *testing.T, s side, key string) (file, content string) {
	t.Helper()
	if err := s.syncer.Repo.Fetch(); err != nil {
		t.Fatal(err)
	}
	file, b, _, err := s.syncer.Repo.ReadMilestone(key)
	if err != nil {
		t.Fatal(err)
	}
	return file, string(b)
}

// Such a milestone is changed and renamed like any other, and the write puts
// the safe name on its ref. A teammate's newer version is what it starts from,
// with or without a fetch in between.
func TestAMilestoneWithASafeNameIsEditedAndRenamed(t *testing.T) {
	for _, fetchFirst := range []bool{true, false} {
		ada, grace, _ := twoSides(t)
		putRef(t, ada, "K3F9QZ", "a-K3F9QZ.md", body)
		incoming(t, ada, grace)
		rawRef(t, ada, "K3F9QZ", "../Q4: launch-K3F9QZ.md", body+"theirs\n")
		if err := grace.syncer.Repo.Fetch(); err != nil {
			t.Fatal(err)
		}
		if fetchFirst {
			if _, err := grace.syncer.FetchMilestones(grace.store); err != nil {
				t.Fatal(err)
			}
		}
		edit(t, grace, "K3F9QZ", func(m *milestone.Milestone) { m.SetGoal("mine") })
		flushSent(t, grace)
		file, content := refNow(t, ada, "K3F9QZ")
		if file != "Q4- launch-K3F9QZ.md" || !strings.Contains(content, "theirs") || !strings.Contains(content, "mine") {
			t.Errorf("the ref carries %q, %q", file, content)
		}
		if _, err := milestone.Rename(grace.store.Root, grace.store, grace.syncer, "K3F9QZ", "launch"); err != nil {
			t.Fatal(err)
		}
		flushSent(t, grace)
		if file, _ := refNow(t, ada, "K3F9QZ"); file != "launch-K3F9QZ.md" || diskFiles(t, grace) != file {
			t.Errorf("after the rename the ref carries %q, disk has %s", file, diskFiles(t, grace))
		}
	}
}

// The mark an older build's rename left takes the old file away here, also
// where no other platform could hold its name.
func TestARenameMarkRemovesAnOldFileWithADeviceName(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows cannot hold the file")
	}
	ada, grace, _ := twoSides(t)
	putDisk(t, grace, "aux.md", body)
	rawRef(t, ada, "aux", "aux.md", "---\nstatus: filed\nrenamed-to: other\n---\n")
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatal(err)
	}
	got, err := grace.syncer.FetchMilestones(grace.store)
	if err != nil {
		t.Fatal(err)
	}
	if disk := diskFiles(t, grace); disk != "" || got.Renamed["aux"] != "other" {
		t.Errorf("disk has %s, renamed %v", disk, got.Renamed)
	}
}

// A ref whose file name leaves out the ID is the same case: the teammate's
// version is what an edit here starts from.
func TestARefWithoutItsIDInTheNameIsNotOverwritten(t *testing.T) {
	for file, want := range map[string]string{"b.md": "b-K3F9QZ.md", "b-M7P2RT.md": "b-M7P2RT-K3F9QZ.md"} {
		ada, grace, _ := twoSides(t)
		putRef(t, ada, "K3F9QZ", "a-K3F9QZ.md", body)
		incoming(t, ada, grace)
		rawRef(t, ada, "K3F9QZ", file, body+"theirs\n")
		incoming(t, ada, grace)
		edit(t, grace, "K3F9QZ", func(m *milestone.Milestone) { m.SetGoal("mine") })
		flushSent(t, grace)
		if got, content := refNow(t, ada, "K3F9QZ"); got != want || !strings.Contains(content, "theirs") {
			t.Errorf("%s: the ref carries %q, %q", file, got, content)
		}
	}
}

// Two people change it at once: both changes are on the ref in the end.
func TestTwoChangesOfAMilestoneWithASafeNameAreBothKept(t *testing.T) {
	ada, grace, _ := twoSides(t)
	rawRef(t, ada, "K3F9QZ", `..\a-K3F9QZ.md`, body)
	incoming(t, ada, grace)
	edit(t, grace, "a", func(m *milestone.Milestone) { m.SetGoal("mine") })
	rawRef(t, ada, "K3F9QZ", `..\b-K3F9QZ.md`, body+"- 01M2GGKMFB1XXK7V8AFW0YGWX1\n")
	for range 2 { // refused and merged, then sent
		if _, err := grace.syncer.Flush(); err != nil {
			t.Fatal(err)
		}
	}
	file, content := refNow(t, ada, "K3F9QZ")
	if file != "b-K3F9QZ.md" || !strings.Contains(content, "YGWX1") || !strings.Contains(content, "mine") {
		t.Errorf("the ref carries %q, %q", file, content)
	}
	if got := diskFiles(t, grace); got != file {
		t.Errorf("disk has %s", got)
	}
}

// A milestone from before IDs whose old name no file can have is moved to its
// ID like the others: what is taken out of it here does not come back from the
// old ref, and what an older build still writes there is merged.
func TestAnOldNameThatIsNoFileIsMovedToItsID(t *testing.T) {
	const gone, later = "01M2GGKMFB1XXK7V8AFW0YGWX1", "01M2GGKMFB1XXK7V8AFW0YGWX2"
	for _, key := range []string{"q4", "aux"} {
		t.Run(key, func(t *testing.T) {
			ada, grace, _ := twoSides(t)
			id := milestone.LegacyID(key)
			round := func() string {
				if _, err := grace.syncer.Incoming(); err != nil {
					t.Fatal(err)
				}
				if _, err := grace.syncer.FetchMilestones(grace.store); err != nil {
					t.Fatal(err)
				}
				flushSent(t, grace)
				_, content := refNow(t, ada, id)
				return content
			}
			rawRef(t, ada, key, key+".md", body+"\n- "+gone+"\n")
			round()
			edit(t, grace, id, func(m *milestone.Milestone) { m.Remove(gone) })
			if content := round(); strings.Contains(content, gone) {
				t.Errorf("the removed ticket is back: %q", content)
			}
			rawRef(t, ada, key, key+".md", body+"\n- "+gone+"\n- "+later+"\n")
			if content := round(); strings.Contains(content, gone) || !strings.Contains(content, later) {
				t.Errorf("after an older build's edit: %q", content)
			}
		})
	}
}

// A file made by hand under such a name goes out under the safe one, and gets
// it here with the next fetch; so does one from before IDs.
func TestAHandMadeFileGoesOutUnderASafeName(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows cannot hold the file")
	}
	ada, grace, _ := twoSides(t)
	old := milestone.LegacyID("Q5: old")
	putDisk(t, grace, "Q4: launch-K3F9QZ.md", body)
	putDisk(t, grace, "Q5: old.md", body)
	for range 2 {
		if _, err := grace.syncer.Incoming(); err != nil { // fetches
			t.Fatal(err)
		}
		if _, err := grace.syncer.FetchMilestones(grace.store); err != nil {
			t.Fatal(err)
		}
		flushSent(t, grace)
	}
	if file, _ := refNow(t, ada, "K3F9QZ"); file != "Q4- launch-K3F9QZ.md" {
		t.Errorf("the ref carries %q", file)
	}
	if file, _ := refNow(t, ada, old); file != "Q5- old-"+old+".md" {
		t.Errorf("the ref of the old one carries %q", file)
	}
	if got := diskFiles(t, grace); strings.Contains(got, ":") || strings.Count(got, ".md") != 2 {
		t.Errorf("disk has %s", got)
	}
}

// An old file whose milestone moved to its ID on the ref, and is not here
// under it, is merged into what the ref holds by the first command, never
// moved over it.
func TestAnOldFileIsMergedIntoItsIDRef(t *testing.T) {
	ada, grace, _ := twoSides(t)
	id := milestone.LegacyID("q4")
	putDisk(t, grace, "q4.md", body+"\n- 01M2GGKMFB1XXK7V8AFW0YGWX1\n")
	putRef(t, ada, id, "q4-"+id+".md", body+"\n- 01M2GGKMFB1XXK7V8AFW0YGWX2\n")
	if err := grace.syncer.Repo.Fetch(); err != nil {
		t.Fatal(err)
	}
	edit(t, grace, "q4", func(*milestone.Milestone) {})
	flushSent(t, grace)
	if _, content := refNow(t, ada, id); !strings.Contains(content, "YGWX1") || !strings.Contains(content, "YGWX2") {
		t.Errorf("a side is lost: %q", content)
	}
}

func symlink(t *testing.T, target, link string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("no symlinks here: %v", err)
	}
}

// A milestone file that is a link out of the board is replaced by the file
// itself, whoever writes it, and what it led to stays as it is.
func TestALinkOutOfTheBoardIsReplacedNotFollowed(t *testing.T) {
	q4 := "q4-" + milestone.LegacyID("q4") + ".md"
	for _, c := range []struct {
		name, file string
		write      func(t *testing.T, ada, grace side)
	}{
		{"fetch", "a-K3F9QZ.md", func(t *testing.T, ada, grace side) {
			putRef(t, ada, "K3F9QZ", "a-K3F9QZ.md", body+"theirs\n")
		}},
		{"command", "a-K3F9QZ.md", func(t *testing.T, ada, grace side) {
			edit(t, grace, "a", func(m *milestone.Milestone) { m.SetGoal("mine") })
		}},
		{"old name ref", q4, func(t *testing.T, ada, grace side) {
			putRef(t, ada, "q4", "q4.md", body+"\n- 01M2GGKMFB1XXK7V8AFW0YGWX1\n")
		}},
		{"old file", q4, func(t *testing.T, ada, grace side) {
			putDisk(t, grace, "q4.md", body+"\n- 01M2GGKMFB1XXK7V8AFW0YGWX1\n")
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			ada, grace, _ := twoSides(t)
			outside := filepath.Join(t.TempDir(), "outside.md")
			if err := os.WriteFile(outside, []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
			link := filepath.Join(milestone.Dir(grace.store.Root), c.file)
			symlink(t, outside, link)
			symlink(t, outside, link+".new") // no name beside it is trusted either
			c.write(t, ada, grace)
			if err := grace.syncer.Repo.Fetch(); err != nil {
				t.Fatal(err)
			}
			if _, err := grace.syncer.FetchMilestones(grace.store); err != nil {
				t.Fatal(err)
			}
			if b, _ := os.ReadFile(outside); string(b) != body {
				t.Errorf("the file outside says %q", b)
			}
			if b, _ := os.ReadFile(link); string(b) == body || diskFiles(t, grace) != c.file+","+c.file+".new" {
				t.Errorf("the milestone says %q, disk has %s", b, diskFiles(t, grace))
			}
		})
	}
}

func TestAMilestoneDirectoryThatLeadsOutOfTheBoardIsRefused(t *testing.T) {
	ada, grace, _ := twoSides(t)
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "q6.md"), []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	_ = os.Remove(milestone.Dir(grace.store.Root)) // empty, where init made one
	symlink(t, outside, milestone.Dir(grace.store.Root))
	putRef(t, ada, "K3F9QZ", "a-K3F9QZ.md", body)
	putRef(t, ada, "q6", "q6.md", "---\nstatus: filed\nrenamed-to: q7\n---\n")
	if err := grace.syncer.Repo.Fetch(); err != nil {
		t.Fatal(err)
	}
	if _, err := grace.syncer.FetchMilestones(grace.store); !errors.Is(err, ticket.ErrOutsideBoard) {
		t.Errorf("err = %v", err)
	}
	sameTree(t, map[string]string{filepath.Join(outside, "q6.md"): "keep"}, tree(t, outside))
}

// A pull that cannot write its file inside the board takes nothing.
func TestAPullDoesNotFollowALinkOutOfTheBoard(t *testing.T) {
	ada, grace, remote := twoSides(t)
	tk := create(t, ada, "Linked away")
	flushSent(t, ada)
	outside := filepath.Join(t.TempDir(), "outside.md")
	if err := os.WriteFile(outside, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	was := onRemote(t, remote, tk)
	dir := grace.store.TicketsDir()
	if err := os.RemoveAll(dir); err != nil { // the temporary clone's own, empty
		t.Fatal(err)
	}
	symlink(t, filepath.Dir(outside), dir)
	if _, err := grace.syncer.Pull(tk, true); !errors.Is(err, ticket.ErrOutsideBoard) {
		t.Errorf("err = %v", err)
	}
	if onRemote(t, remote, tk) != was {
		t.Error("the ticket was taken on the remote")
	}
	if files := tree(t, filepath.Dir(outside)); len(files) != 1 || files[outside] != "keep" {
		t.Errorf("outside holds %v", files)
	}
}

// A ref whose content says it is another ticket is no ticket of this board:
// its id would go on to name files.
func TestARefThatCarriesAnotherIDIsNoTicket(t *testing.T) {
	ada, grace, _ := twoSides(t)
	id := create(t, ada, "Real")
	flushSent(t, ada)
	content, lease, err := ada.syncer.Repo.Read(id)
	if err != nil {
		t.Fatal(err)
	}
	other := strings.Replace(string(content), id, "elsewhere/x", 1)
	if _, err := ada.syncer.Repo.Write(id, []byte(other), lease); err != nil {
		t.Fatal(err)
	}
	if err := grace.syncer.Repo.Fetch(); err != nil {
		t.Fatal(err)
	}
	extra, err := grace.syncer.Extra(nil)
	if err != nil || len(extra) != 0 {
		t.Errorf("extra = %v, %v", extra, err)
	}
	if _, err := grace.syncer.Pull(id, true); err == nil {
		t.Error("it was pulled")
	}
}

// A refused write is merged with what the ref carries, and that result obeys the
// same two rules: another ticket's content is not taken in, and no link is
// followed out of the board.
func TestAMergeOfARefusedWriteStaysInTheBoard(t *testing.T) {
	ada, grace, id, _ := bothHold(t)
	content, lease, err := grace.syncer.Repo.Read(id)
	if err != nil {
		t.Fatal(err)
	}
	other := strings.Replace(string(content), id, "elsewhere/x", 1)
	if lease, err = grace.syncer.Repo.Write(id, []byte(other), lease); err != nil {
		t.Fatal(err)
	}
	setField(t, ada, id, "goal", "X")
	offChain(t, ada, id)
	was := fileOf(t, ada, id)
	if r := one(t, ada); r.Outcome != outbox.Failed || r.Merged || fileOf(t, ada, id) != was {
		t.Errorf("another ticket's content: %+v", r)
	}

	theirs := strings.Replace(string(content), "\n---\n", "\ncontext: TEAM\n---\n", 1)
	if _, err = grace.syncer.Repo.Write(id, []byte(theirs), lease); err != nil {
		t.Fatal(err)
	}
	dir, outside := ada.store.TicketsDir(), filepath.Join(t.TempDir(), "tickets")
	if err := os.Rename(dir, outside); err != nil {
		t.Fatal(err)
	}
	symlink(t, outside, dir)
	before := tree(t, outside)
	if r := one(t, ada); !errors.Is(r.Err, ticket.ErrOutsideBoard) || r.Merged {
		t.Errorf("through a link: %+v", r)
	}
	sameTree(t, before, tree(t, outside))
}

// Names a person gave a file by hand arrive byte for byte, and so does a rename.
func TestRealMilestoneNamesArriveUnchanged(t *testing.T) {
	for _, name := range []string{"Größe & Übergabe Q4", "вехи 2027", "q4 (alt), v1.2", "...punkte", "release-0.7.3"} {
		t.Run(name, func(t *testing.T) {
			ada, grace, _ := twoSides(t)
			putRef(t, ada, "K3F9QZ", name+"-K3F9QZ.md", body)
			wrote, _, _ := incoming(t, ada, grace)
			if got := diskFiles(t, grace); got != name+"-K3F9QZ.md" || len(wrote) != 1 || wrote[0] != name {
				t.Fatalf("disk has %q, wrote %q", got, wrote)
			}
			tip, err := ada.syncer.Repo.MilestoneSHA("K3F9QZ")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := ada.syncer.Repo.WriteMilestone("K3F9QZ", name+" neu-K3F9QZ.md", []byte(body), tip); err != nil {
				t.Fatal(err)
			}
			_, _, renamed := incoming(t, ada, grace)
			if got := diskFiles(t, grace); got != name+" neu-K3F9QZ.md" || renamed[name] != name+" neu" {
				t.Errorf("after the rename disk has %q, renamed %v", got, renamed)
			}
		})
	}
}
