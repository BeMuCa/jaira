package gitrepo

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// shell runs git in dir and returns its trimmed output.
func shell(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// featureRig makes a bare remote and a clone of it, both with a feature branch
// at one commit, then pushes one more commit to that branch from a second
// clone. The first clone's local feature branch is therefore behind its remote.
// It returns the first clone and the remote.
func featureRig(t *testing.T) (clone, remote string) {
	t.Helper()
	if !Available() {
		t.Skip("git is not on PATH")
	}
	root := t.TempDir()
	remote = filepath.Join(root, "remote.git")
	shell(t, root, "init", "-q", "--bare", remote)

	clone = filepath.Join(root, "clone")
	shell(t, root, "init", "-q", clone)
	shell(t, clone, "config", "user.email", "t@example.com")
	shell(t, clone, "config", "user.name", "T")
	shell(t, clone, "remote", "add", "origin", remote)
	commit(t, clone, "base.txt")
	shell(t, clone, "branch", "feat")
	shell(t, clone, "push", "-q", "origin", "HEAD", "feat")

	other := filepath.Join(root, "other")
	shell(t, root, "clone", "-q", remote, other)
	shell(t, other, "config", "user.email", "o@example.com")
	shell(t, other, "config", "user.name", "O")
	shell(t, other, "checkout", "-q", "feat")
	commit(t, other, "moved.txt")
	shell(t, other, "push", "-q", "origin", "feat")
	return clone, remote
}

// commit writes name into dir and commits it with the name as the message.
func commit(t *testing.T, dir, name string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(name+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	shell(t, dir, "add", name)
	shell(t, dir, "commit", "-q", "-m", name)
}

func TestAddWorktreeFastForwardsALocalBranchBehindItsRemote(t *testing.T) {
	clone, remote := featureRig(t)
	want := shell(t, remote, "rev-parse", "feat")
	wt := filepath.Join(filepath.Dir(clone), "wt")

	if err := (&Repo{Dir: clone}).AddWorktree(wt, "origin", "feat"); err != nil {
		t.Fatalf("AddWorktree: %v", err)
	}
	if got := shell(t, clone, "rev-parse", "refs/heads/feat"); got != want {
		t.Errorf("local feat at %s, want the remote's %s", got, want)
	}
	if got := shell(t, wt, "rev-parse", "HEAD"); got != want {
		t.Errorf("worktree HEAD at %s, want the remote's %s", got, want)
	}
}

func TestAddWorktreeRefusesADivergedLocalBranch(t *testing.T) {
	clone, _ := featureRig(t)
	// A commit of its own on the local feature branch, so it has diverged.
	shell(t, clone, "checkout", "-q", "feat")
	commit(t, clone, "local.txt")
	shell(t, clone, "checkout", "-q", "-")
	before := shell(t, clone, "rev-parse", "refs/heads/feat")
	wt := filepath.Join(filepath.Dir(clone), "wt")

	err := (&Repo{Dir: clone}).AddWorktree(wt, "origin", "feat")
	if err == nil || !strings.Contains(err.Error(), "diverged") {
		t.Fatalf("AddWorktree on a diverged branch: err %v, want a refusal that says diverged", err)
	}
	if _, statErr := os.Stat(wt); !os.IsNotExist(statErr) {
		t.Errorf("worktree %s was made for a diverged branch", wt)
	}
	if got := shell(t, clone, "rev-parse", "refs/heads/feat"); got != before {
		t.Errorf("local feat moved from %s to %s on a refusal", before, got)
	}
}

func TestAddWorktreeRefusesABranchCheckedOutElsewhere(t *testing.T) {
	clone, _ := featureRig(t)
	shell(t, clone, "checkout", "-q", "feat")
	before := shell(t, clone, "rev-parse", "refs/heads/feat")
	wt := filepath.Join(filepath.Dir(clone), "wt")

	if err := (&Repo{Dir: clone}).AddWorktree(wt, "origin", "feat"); err == nil {
		t.Fatal("AddWorktree of a branch checked out here returned nil, want an error")
	}
	if got := shell(t, clone, "rev-parse", "refs/heads/feat"); got != before {
		t.Errorf("checked-out feat moved from %s to %s", before, got)
	}
	if _, err := os.Stat(wt); err == nil {
		t.Errorf("worktree %s was made for a branch checked out elsewhere", wt)
	}
}

// A handover-branch comes from the ticket ref, so it is a value anyone may have
// written. One that git would read as an option runs nothing: no fetch, no
// upload-pack, no worktree.
func TestAddWorktreeRefusesABranchNameThatIsAnOptionAndRunsNothing(t *testing.T) {
	clone, _ := featureRig(t)
	marker := filepath.Join(filepath.Dir(clone), "ran")
	wt := filepath.Join(filepath.Dir(clone), "wt")

	err := (&Repo{Dir: clone}).AddWorktree(wt, "origin", "--upload-pack=touch "+marker)
	if err == nil || !strings.Contains(err.Error(), "is not a branch name") {
		t.Fatalf("AddWorktree with an option-shaped branch: err %v, want a refusal that says it is not a branch name", err)
	}
	if _, statErr := os.Stat(marker); statErr == nil {
		t.Errorf("the option-shaped branch ran its command: %s exists", marker)
	}
	if _, statErr := os.Stat(wt); statErr == nil {
		t.Errorf("worktree %s was made for a branch name that is not one", wt)
	}
}

func TestAddWorktreeRefusesAStringThatIsNoBranchName(t *testing.T) {
	clone, _ := featureRig(t)
	wt := filepath.Join(filepath.Dir(clone), "wt")

	for _, name := range []string{"feat..x", "bad name", "feat.lock"} {
		err := (&Repo{Dir: clone}).AddWorktree(wt, "origin", name)
		if err == nil || !strings.Contains(err.Error(), "is not a branch name") {
			t.Errorf("AddWorktree(%q): err %v, want a refusal that says it is not a branch name", name, err)
		}
	}
	if _, statErr := os.Stat(wt); statErr == nil {
		t.Errorf("worktree %s was made for a name that is not a branch", wt)
	}
}
