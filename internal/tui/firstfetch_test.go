package tui

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A board opened in a fresh clone shows every ticket once its own fetch is
// through, and until one has worked it says that some may be missing. So does
// the launcher, which fetches nothing itself.
func TestABoardInAFreshCloneShowsAllOrSaysSo(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH")
	}
	const missing, launcher = "tickets may be missing", "not fetched yet"
	root := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(root, "home"))
	bare := filepath.Join(root, "board.git")
	run(t, root, "git", "init", "--bare", "--quiet", bare)
	ada, adaSync := refClone(t, root, bare, "ada")
	createTicket(t, ada, "seen by all", "backlog", "")
	if _, err := adaSync.Flush(); err != nil {
		t.Fatal(err)
	}
	bob, _ := refClone(t, root, bare, "bob")
	if err := os.Rename(bare, bare+".away"); err != nil {
		t.Fatal(err)
	}

	home := func() string {
		h := &Home{width: 120, height: 40, entries: []HomeEntry{describe(bob.Root, catalogue(t), true)}}
		return h.render()
	}
	m, err := New(bob)
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height = 160, 40
	m.Update(fetchRefs(m.refSync)())
	m.Update(tickMsg{})
	if out := m.render(); !strings.Contains(out, missing) || strings.Contains(out, "seen by all") {
		t.Errorf("without the remote the board does not say it:\n%s", out)
	}
	if out := home(); !strings.Contains(out, launcher) {
		t.Errorf("the launcher does not say it:\n%s", out)
	}

	if err := os.Rename(bare+".away", bare); err != nil {
		t.Fatal(err)
	}
	m.Update(fetchRefs(m.refSync)())
	if out := m.render(); strings.Contains(out, missing) || !strings.Contains(out, "seen by all") {
		t.Errorf("after a fetch that worked:\n%s", out)
	}
	if out := home(); strings.Contains(out, launcher) {
		t.Errorf("the launcher still says it:\n%s", out)
	}
}
