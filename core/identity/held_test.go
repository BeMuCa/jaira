package identity

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

// Held never holds a name that only the people list gives: not the one of the entry
// that carries this computer's id, and not its aliases.
func TestHeldIsWhatThisComputerKnowsItself(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	t.Setenv("JAIRA_HOME", home)
	t.Setenv("JAIRA_USER", "")
	for _, args := range [][]string{{"init", "-q"}, {"config", "user.name", "Grace H"}, {"config", "user.email", "grace@example.test"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	if err := SetMachineName("grace"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "identity"), []byte("# mine\ngh\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, want := Held(dir), []string{"Grace H", "grace", "grace@example.test", "gh"}; !slices.Equal(got, want) {
		t.Errorf("Held = %q, want %q", got, want)
	}
	t.Setenv("JAIRA_USER", "eve")
	if got := Held(dir); !slices.Equal(got, []string{"eve"}) {
		t.Errorf("under JAIRA_USER Held = %q, want that name only", got)
	}
}
