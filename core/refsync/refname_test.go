package refsync_test

import (
	"bytes"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/milestone"
	"github.com/BeMuCa/jaira/core/ticket"
)

// rawRef puts a commit on a milestone ref whose tree has one entry called
// file, whatever file is: git mktree would refuse some of them.
func rawRef(t *testing.T, s side, key, file, content string) {
	t.Helper()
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

// A ref whose file name is more than a name writes nothing and removes
// nothing, and the fetch names it once and goes on to the others.
func TestAFileNameThatIsNotPlainIsPassedOver(t *testing.T) {
	mark := "---\nstatus: filed\nrenamed-to: other\n---\n"
	for _, c := range []struct{ name, key, file, content string }{
		{"write, slash", "K3F9QZ", "../a-K3F9QZ.md", body},
		{"write, below", "K3F9QZ", "sub/a-K3F9QZ.md", body},
		{"write, absolute", "K3F9QZ", "/a-K3F9QZ.md", body},
		{"write, backslash", "K3F9QZ", `..\a-K3F9QZ.md`, body},
		{"write, drive", "K3F9QZ", "C:a-K3F9QZ.md", body},
		{"write, control character", "K3F9QZ", "a\n-K3F9QZ.md", body},
		{"write, old name", "a", "../a.md", body},
		{"remove, slash", "victim", "../victim.md", mark},
		{"remove, backslash", "victim", `..\victim.md`, mark},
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
			putRef(t, ada, "B4C5D6", "good-B4C5D6.md", body)
			if err := grace.syncer.Repo.Fetch(); err != nil {
				t.Fatal(err)
			}
			got, err := grace.syncer.FetchMilestones(grace.store)
			if err != nil {
				t.Fatal(err)
			}
			if len(got.Skipped) != 1 || !strings.HasPrefix(got.Skipped[0], c.key+" ") {
				t.Errorf("skipped %q, want %s once", got.Skipped, c.key)
			}
			if len(got.Wrote) != 1 || got.Wrote[0] != "good" {
				t.Errorf("wrote %v, want the other milestone", got.Wrote)
			}
			good := filepath.Join(milestone.Dir(grace.store.Root), "good-B4C5D6.md")
			after := tree(t, grace.dir)
			if after[good] == "" {
				t.Error("the other milestone is not on disk")
			}
			delete(after, good)
			sameTree(t, before, after)
		})
	}
}

// The write of a milestone command, which reads the ref on its own, passes such
// a ref over as well.
func TestACatchUpPassesOverAFileNameThatIsNotPlain(t *testing.T) {
	ada, grace, _ := twoSides(t)
	putRef(t, ada, "K3F9QZ", "a-K3F9QZ.md", body)
	incoming(t, ada, grace)
	before := tree(t, grace.dir)
	rawRef(t, ada, "K3F9QZ", `..\a-K3F9QZ.md`, body+"newer\n")
	if err := grace.syncer.Repo.Fetch(); err != nil {
		t.Fatal(err)
	}
	if err := grace.syncer.CatchUpMilestones(grace.store.Root); err != nil {
		t.Fatal(err)
	}
	sameTree(t, before, tree(t, grace.dir))
}

// A milestone command does not write over a ref this clone could not read: what
// it holds is a teammate's newer version.
func TestAnEditDoesNotOverwriteARefThatWasPassedOver(t *testing.T) {
	ada, grace, _ := twoSides(t)
	putRef(t, ada, "K3F9QZ", "a-K3F9QZ.md", body)
	incoming(t, ada, grace)
	rawRef(t, ada, "K3F9QZ", "Q4: launch-K3F9QZ.md", body+"theirs\n")
	if err := grace.syncer.Repo.Fetch(); err != nil {
		t.Fatal(err)
	}
	_, err := milestone.Edit(grace.store.Root, grace.store, grace.syncer, "a", func(m *milestone.Milestone) error {
		m.SetGoal("mine")
		return nil
	})
	if !errors.Is(err, gitref.ErrMilestoneFile) {
		t.Errorf("err = %v", err)
	}
	// Nor does the edit stay behind in the file, where nothing would know that
	// it was made on an older state.
	if b, _ := os.ReadFile(filepath.Join(milestone.Dir(grace.store.Root), "a-K3F9QZ.md")); string(b) != body {
		t.Errorf("the refused edit is in the file: %q", b)
	}
	if _, ok := grace.syncer.Box.PendingMilestone("K3F9QZ"); ok {
		t.Error("a write over the ref is queued")
	}
	if got := diskFiles(t, grace); got != "a-K3F9QZ.md" {
		t.Errorf("disk has %s", got)
	}
}

// What an older build wrote under the old name is not merged into a milestone
// whose own ref is passed over, and its file stays for the next fetch.
func TestAnOldEditWaitsWhileTheIDRefIsPassedOver(t *testing.T) {
	ada, grace, _ := twoSides(t)
	id := milestone.LegacyID("q4")
	putDisk(t, grace, "q4-"+id+".md", body)
	putDisk(t, grace, "q4.md", body+"\n- 01M2GGKMFB1XXK7V8AFW0YGWX1\n")
	rawRef(t, ada, id, "Q4: launch-"+id+".md", body)
	putRef(t, ada, "q4", "q4.md", body+"\n- 01M2GGKMFB1XXK7V8AFW0YGWX2\n")
	if err := grace.syncer.Repo.Fetch(); err != nil {
		t.Fatal(err)
	}
	before := tree(t, grace.dir)
	if _, err := grace.syncer.FetchMilestones(grace.store); err != nil {
		t.Fatal(err)
	}
	sameTree(t, before, tree(t, grace.dir))
}

// A ref keyed by an old name speaks for <name>.md and for no other file.
func TestAnOldNameRefSpeaksForItsOwnFileOnly(t *testing.T) {
	ada, grace, _ := twoSides(t)
	putDisk(t, grace, "mine-M7P2RT.md", body)
	putDisk(t, grace, "q6.md", body)
	putRef(t, ada, "q5", "mine-M7P2RT.md", "---\nstatus: filed\nrenamed-to: q7\n---\n")
	putRef(t, ada, "q6", "q6.md", "---\nstatus: filed\nrenamed-to: q7\n---\n")
	incoming(t, ada, grace)
	if got := diskFiles(t, grace); got != "mine-M7P2RT.md" {
		t.Errorf("disk has %s", got)
	}
}

// One old file whose ID file is a link out of the board stays, and holds up
// neither the move of the others nor a milestone command.
func TestALinkedMilestoneDoesNotHoldUpTheOthers(t *testing.T) {
	ada, grace, _ := twoSides(t)
	outside := filepath.Join(t.TempDir(), "outside.md")
	if err := os.WriteFile(outside, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	linked := "q4-" + milestone.LegacyID("q4") + ".md"
	symlink(t, outside, filepath.Join(milestone.Dir(grace.store.Root), linked))
	putDisk(t, grace, "q4.md", body+"\n- 01M2GGKMFB1XXK7V8AFW0YGWX1\n")
	putDisk(t, grace, "zz.md", body)
	putRef(t, ada, "q4", "q4.md", body+"\n- 01M2GGKMFB1XXK7V8AFW0YGWX2\n") // passed over twice, told once
	if err := grace.syncer.Repo.Fetch(); err != nil {
		t.Fatal(err)
	}
	got, err := grace.syncer.FetchMilestones(grace.store)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Skipped) != 1 || !strings.HasPrefix(got.Skipped[0], "q4 ") || len(got.Moved) != 1 {
		t.Errorf("skipped %q moved %v", got.Skipped, got.Moved)
	}
	if _, err := milestone.Edit(grace.store.Root, grace.store, grace.syncer, "zz", func(m *milestone.Milestone) error {
		m.SetGoal("mine")
		return nil
	}); err != nil {
		t.Errorf("edit of another milestone: %v", err)
	}
	if want := "q4.md"; !strings.Contains(diskFiles(t, grace), want) {
		t.Errorf("%s is gone", want)
	}
	if b, _ := os.ReadFile(outside); string(b) != body {
		t.Errorf("the file outside says %q", b)
	}
}

// The catch-up before a milestone command passes such a file over too.
func TestACatchUpGoesOnPastALinkedMilestone(t *testing.T) {
	ada, grace, _ := twoSides(t)
	outside := filepath.Join(t.TempDir(), "outside.md")
	if err := os.WriteFile(outside, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	putDisk(t, grace, "b-M7P2RT.md", body)
	symlink(t, outside, filepath.Join(milestone.Dir(grace.store.Root), "a-K3F9QZ.md"))
	for _, m := range [][2]string{{"K3F9QZ", "a-K3F9QZ.md"}, {"M7P2RT", "b-M7P2RT.md"}} {
		rawRef(t, ada, m[0], m[1], body)
		rawRef(t, ada, m[0], m[1], body+"newer\n")
	}
	if err := grace.syncer.Repo.Fetch(); err != nil {
		t.Fatal(err)
	}
	if err := grace.syncer.CatchUpMilestones(grace.store.Root); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(milestone.Dir(grace.store.Root), "b-M7P2RT.md")); string(b) != body+"newer\n" {
		t.Errorf("the other one was not brought up: %q", b)
	}
	if b, _ := os.ReadFile(outside); string(b) != body {
		t.Errorf("the file outside says %q", b)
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

func TestAFetchDoesNotFollowALinkOutOfTheBoard(t *testing.T) {
	ada, grace, _ := twoSides(t)
	outside := filepath.Join(t.TempDir(), "outside.md")
	if err := os.WriteFile(outside, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	symlink(t, outside, filepath.Join(milestone.Dir(grace.store.Root), "a-K3F9QZ.md"))
	putRef(t, ada, "K3F9QZ", "a-K3F9QZ.md", body)
	putRef(t, ada, "B4C5D6", "good-B4C5D6.md", body)
	if err := grace.syncer.Repo.Fetch(); err != nil {
		t.Fatal(err)
	}
	got, err := grace.syncer.FetchMilestones(grace.store)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Skipped) != 1 || !strings.HasPrefix(got.Skipped[0], "K3F9QZ ") || len(got.Wrote) != 1 {
		t.Errorf("skipped %q wrote %v", got.Skipped, got.Wrote)
	}
	if b, _ := os.ReadFile(outside); string(b) != "keep" {
		t.Errorf("the file outside says %q", b)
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

// The same where an older build still writes the milestone's old name ref: its
// edit is not merged through the link, and the other milestones arrive.
func TestAnOldNameRefIsNotMergedThroughALinkOutOfTheBoard(t *testing.T) {
	ada, grace, _ := twoSides(t)
	outside := filepath.Join(t.TempDir(), "outside.md")
	if err := os.WriteFile(outside, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	symlink(t, outside, filepath.Join(milestone.Dir(grace.store.Root), "q4-"+milestone.LegacyID("q4")+".md"))
	putRef(t, ada, "q4", "q4.md", body+"\n- 01M2GGKMFB1XXK7V8AFW0YGWX1\n")
	putRef(t, ada, "q5", "q5.md", body)
	if err := grace.syncer.Repo.Fetch(); err != nil {
		t.Fatal(err)
	}
	got, err := grace.syncer.FetchMilestones(grace.store)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Skipped) != 1 || !strings.HasPrefix(got.Skipped[0], "q4 ") || len(got.Wrote) != 1 || got.Wrote[0] != "q5" {
		t.Errorf("skipped %q wrote %v", got.Skipped, got.Wrote)
	}
	if b, _ := os.ReadFile(outside); string(b) != body {
		t.Errorf("the file outside says %q", b)
	}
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
