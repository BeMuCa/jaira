package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
)

// withTestingAgents adopts the shipped testing lane, a reader, and sets its
// agents key by writing the board's own lane file, as a person would.
func withTestingAgents(t *testing.T, line string) (dir, h string) {
	t.Helper()
	dir, h = newModeTicket(t)
	if out, err := runCLI(t, dir, "lanes", "add", "testing"); err != nil {
		t.Fatalf("lanes add testing: %v\n%s", err, out)
	}
	if line == "" {
		return dir, h
	}
	path := filepath.Join(dir, ticket.DirName, "lanes", "testing.md")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	changed := strings.Replace(string(raw), "max-rounds: 3\n", "max-rounds: 3\n"+line+"\n", 1)
	if changed == string(raw) {
		t.Fatal("fixture did not carry max-rounds")
	}
	if err := os.WriteFile(path, []byte(changed), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir, h
}

// show --for-lane carries agents: 1 when the lane says nothing, and the number
// the lane file names otherwise. The text brief names it only above 1.
func TestShowForLaneCarriesAgents(t *testing.T) {
	dir, h := withTestingAgents(t, "")
	if got := jsonCLI(t, dir, "show", h, "--for-lane", "testing")["agents"]; got != float64(1) {
		t.Errorf("no key: agents %v, want 1", got)
	}
	if plain, _ := runCLI(t, dir, "show", h, "--for-lane", "testing"); strings.Contains(plain, "agents:") {
		t.Errorf("a lane with one agent names it in the brief:\n%s", plain)
	}

	dir, h = withTestingAgents(t, "agents: 3")
	if got := jsonCLI(t, dir, "show", h, "--for-lane", "testing")["agents"]; got != float64(3) {
		t.Errorf("agents: 3: agents %v, want 3", got)
	}
	plain, _ := runCLI(t, dir, "show", h, "--for-lane", "testing")
	if !strings.Contains(plain, "agents: 3") {
		t.Errorf("agents above 1 is not named in the brief:\n%s", plain)
	}
	if !strings.Contains(plain, "one after another") || !strings.Contains(plain, "in parallel") {
		t.Errorf("the brief does not say how N agents run on a lane that changes code and one that reads:\n%s", plain)
	}
}

// lanes show names agents only above 1, and its JSON always carries it.
func TestLanesShowCarriesAgents(t *testing.T) {
	dir, _ := withTestingAgents(t, "")
	if got := jsonCLI(t, dir, "lanes", "show", "testing")["agents"]; got != float64(1) {
		t.Errorf("no key: agents %v, want 1", got)
	}
	if out, _ := runCLI(t, dir, "lanes", "show", "testing"); strings.Contains(out, "Agents:") {
		t.Errorf("a lane with one agent names it:\n%s", out)
	}

	dir, _ = withTestingAgents(t, "agents: 4")
	if got := jsonCLI(t, dir, "lanes", "show", "testing")["agents"]; got != float64(4) {
		t.Errorf("agents: 4: agents %v, want 4", got)
	}
	if out, _ := runCLI(t, dir, "lanes", "show", "testing"); !strings.Contains(out, "Agents:      4") || !strings.Contains(out, "one after another") {
		t.Errorf("agents above 1 is not named by lanes show:\n%s", out)
	}
}
