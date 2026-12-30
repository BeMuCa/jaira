package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/settings"
)

func TestSetWorkerLimitKeepsOtherSettings(t *testing.T) {
	home := t.TempDir()
	t.Setenv("JAIRA_HOME", home)
	path := filepath.Join(home, "settings.json")
	if err := os.WriteFile(path, []byte(`{"remote": "upstream", "Custom": 1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := setWorkerLimit(3); err != nil {
		t.Fatal(err)
	}
	if limit, why := settings.WorkerLimit(); limit != 3 || why != "" {
		t.Fatalf("WorkerLimit() = %d, %q; want 3", limit, why)
	}
	b, _ := os.ReadFile(path)
	if !strings.Contains(string(b), `"remote": "upstream"`) || !strings.Contains(string(b), `"max-workers": 3`) {
		t.Fatalf("settings file lost a value:\n%s", b)
	}
	if err := setWorkerLimit(0); err == nil {
		t.Fatal("setWorkerLimit(0) accepted a limit below one")
	}
}

func TestPairCodeSameOnBothSides(t *testing.T) {
	a, b := "AAAA-BBBB-CCCC-DDDD-EEEE", "1111-2222-3333-4444-5555"
	c1, c2 := pairCode(a, b), pairCode(b, a)
	if c1 != c2 {
		t.Fatalf("pairCode is not symmetric: %s vs %s", c1, c2)
	}
	if other := pairCode(a, "9999-2222-3333-4444-5555"); other == c1 {
		t.Fatalf("a different key gives the same code %s", c1)
	}
	if !regexp.MustCompile(`^[0-9A-F]{5}-[0-9A-F]{5} [0-9A-F]{5}-[0-9A-F]{5}$`).MatchString(c1) {
		t.Fatalf("code %q is not two halves", c1)
	}
}

func TestWorkerSetupIsPersonOnly(t *testing.T) {
	was := atATerminal
	t.Cleanup(func() { atATerminal = was })
	for _, k := range []string{"JAIRA_SESSION_ID", "CLAUDE_SESSION_ID", "CLAUDECODE"} {
		t.Setenv(k, "")
	}
	atATerminal = func() bool { return false }
	if err := requirePerson("worker setup"); err == nil {
		t.Fatal("setup accepted a run without a terminal")
	}
	atATerminal = func() bool { return true }
	if err := requirePerson("worker setup"); err != nil {
		t.Fatalf("a terminal of a person was refused: %v", err)
	}
	t.Setenv("CLAUDECODE", "1")
	if err := requirePerson("worker setup"); err == nil {
		t.Fatal("setup accepted a run inside an agent session")
	}
}

// A limit below one is a wrong value (exit 2), not a failure.
func TestWorkerMaxZeroIsAUsageError(t *testing.T) {
	t.Setenv("JAIRA_HOME", t.TempDir())
	typedAtTerminal(t, true)
	for _, k := range []string{"JAIRA_SESSION_ID", "CLAUDE_SESSION_ID", "CLAUDECODE"} {
		t.Setenv(k, "")
	}
	if _, err := runCLI(t, t.TempDir(), "worker", "max", "0"); exitCode(err) != ExitUsage {
		t.Errorf("got %d: %v", exitCode(err), err)
	}
}
