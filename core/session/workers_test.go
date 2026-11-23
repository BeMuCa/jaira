package session

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/ticket"
)

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.invalid",
		"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.invalid")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// A worker in a linked worktree of the same repository is found from the main
// checkout, and names the directory of the tree it runs in.
func TestLoadAllFindsAWorkerInAnotherWorkingTree(t *testing.T) {
	t.Setenv("JAIRA_HOME", t.TempDir())
	main := t.TempDir()
	gitIn(t, main, "init", "-q")
	gitIn(t, main, "commit", "-q", "--allow-empty", "-m", "init")
	linked := filepath.Join(t.TempDir(), "jAIra-3adc5s")
	gitIn(t, main, "worktree", "add", "-q", "-b", "feat/3adc5s", linked)

	mainStore, err := ticket.At(main)
	if err != nil {
		t.Fatal(err)
	}
	linkedStore, err := ticket.At(linked)
	if err != nil {
		t.Fatal(err)
	}
	if err := Save(mainStore, Session{ID: "own-1", TicketID: "01M8598PS8874B3B45M73ADC5S", UpdatedAt: "2026-11-24T10:00:00Z"}); err != nil {
		t.Fatal(err)
	}
	if err := Save(linkedStore, Session{ID: "other-1", TicketID: "01M8598PS8874B3B45M73ADC5S", Model: "opus", UpdatedAt: "2026-11-24T10:05:00Z"}); err != nil {
		t.Fatal(err)
	}

	trees, err := gitrepo.Worktrees(main)
	if err != nil {
		t.Fatal(err)
	}
	// The main tree named twice must not count its session twice.
	got := LoadAll(mainStore, append(trees, main))
	if len(got) != 2 {
		t.Fatalf("LoadAll = %d workers, want 2: %+v", len(got), got)
	}
	if got[0].ID != "other-1" || got[0].Tree == "" || filepath.Base(got[0].Tree) != "jAIra-3adc5s" {
		t.Errorf("first worker = %+v, want other-1 in the linked tree", got[0])
	}
	if got[0].Model != "opus" {
		t.Errorf("model = %q, want opus", got[0].Model)
	}
	if got[1].ID != "own-1" || got[1].Tree != main {
		t.Errorf("second worker = %+v, want own-1 in the main tree", got[1])
	}
}

// Outside a repository git cannot list worktrees: the board keeps its own
// sessions and nothing fails.
func TestLoadAllWithoutGitKeepsOwnWorkers(t *testing.T) {
	t.Setenv("JAIRA_HOME", t.TempDir())
	dir := t.TempDir()
	store, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := Save(store, Session{ID: "own-1", TicketID: "01M8598PS8874B3B45M73ADC5S"}); err != nil {
		t.Fatal(err)
	}
	got := LoadAll(store, nil)
	if len(got) != 1 || got[0].ID != "own-1" || got[0].Tree != dir {
		t.Fatalf("LoadAll = %+v, want own-1 in %s", got, dir)
	}
}

// A board that sits in a subdirectory of its working tree keeps its sessions
// under that subdirectory, so the same subdirectory of another tree holds that
// tree's copy of the board.
func TestLoadAllFindsAWorkerOfABoardInASubdirectory(t *testing.T) {
	t.Setenv("JAIRA_HOME", t.TempDir())
	main := t.TempDir()
	gitIn(t, main, "init", "-q")
	gitIn(t, main, "commit", "-q", "--allow-empty", "-m", "init")
	linked := filepath.Join(t.TempDir(), "jAIra-3adc5s")
	gitIn(t, main, "worktree", "add", "-q", "-b", "feat/3adc5s", linked)
	for _, d := range []string{main, linked} {
		if err := os.MkdirAll(filepath.Join(d, "sub"), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	mainStore, err := ticket.At(filepath.Join(main, "sub"))
	if err != nil {
		t.Fatal(err)
	}
	linkedStore, err := ticket.At(filepath.Join(linked, "sub"))
	if err != nil {
		t.Fatal(err)
	}
	if err := Save(linkedStore, Session{ID: "other-1", TicketID: "01M8598PS8874B3B45M73ADC5S", UpdatedAt: "2026-11-24T10:05:00Z"}); err != nil {
		t.Fatal(err)
	}
	trees, err := gitrepo.Worktrees(main)
	if err != nil {
		t.Fatal(err)
	}
	got := LoadAll(mainStore, trees)
	if len(got) != 1 || got[0].ID != "other-1" || got[0].Tree != linked || got[0].Root != filepath.Join(linked, "sub") {
		t.Fatalf("LoadAll = %+v, want other-1 in tree %s, board %s", got, linked, filepath.Join(linked, "sub"))
	}
}
