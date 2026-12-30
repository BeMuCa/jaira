package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/lane"
)

func TestLanesUseFindsTheLaneFileByContent(t *testing.T) {
	t.Setenv("JAIRA_LANES_DIR", t.TempDir())
	dir := t.TempDir()
	if err := exec.Command("git", "init", "-q", dir).Run(); err != nil {
		t.Fatal(err)
	}
	if _, err := runCLI(t, dir, "init"); err != nil {
		t.Fatal(err)
	}
	lanes := lane.ProjectLanesDir(dir)
	plain, mine := filepath.Join(lanes, "review.md"), filepath.Join(lanes, "zz-mine.md")
	shipped, err := os.ReadFile(plain)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(plain, mine); err != nil {
		t.Fatal(err)
	}

	if _, err := runCLI(t, dir, "lanes", "use", "review"); err == nil || !strings.Contains(err.Error(), "zz-mine.md") {
		t.Errorf("without --force the refusal must name the file, got %v", err)
	}
	if _, err := runCLI(t, dir, "lanes", "use", "review", "--force"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(plain); !os.IsNotExist(err) {
		t.Errorf("a second file was written: %v", err)
	}

	if err := os.WriteFile(plain, shipped, 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = runCLI(t, dir, "lanes", "use", "review", "--force")
	if err == nil || !strings.Contains(err.Error(), "zz-mine.md") || !strings.Contains(err.Error(), "review.md") {
		t.Errorf("two files must both be named, got %v", err)
	}

	// review.md holds another lane now: not to be overwritten.
	other := strings.Replace(string(shipped), "id: review", "id: somebody-else", 1)
	if err := os.WriteFile(plain, []byte(other), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(mine); err != nil {
		t.Fatal(err)
	}
	if _, err := runCLI(t, dir, "lanes", "use", "review", "--force"); err == nil {
		t.Error("a file holding another lane was overwritten")
	}
	if got, _ := os.ReadFile(plain); string(got) != other {
		t.Error("review.md changed")
	}
}
