package cli

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/settings"
)

// A worker learns which tests to run from the lane's payload, and a role
// without a lane from 'roles list': the board's .jaira/tests, the whole suite
// without it. A wrong value is named in both, and by 'validate'.
func TestLanePayloadAndRolesListCarryTheBoardsTestsRule(t *testing.T) {
	t.Setenv("JAIRA_HOME", t.TempDir())
	dir := lanesTestProject(t)
	h := fmt.Sprint(jsonCLI(t, dir, "create", "Export", "--goal", "g", "--context", "c", "--dod", "d")["handle"])
	always := []string{"make scan"}
	if err := os.WriteFile(settings.BoardTestsAlwaysPath(dir), []byte("make scan\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		file, mode, source string
		warned             bool
	}{
		{"", settings.TestsAll, "the default", false},
		{"affected\n", settings.TestsAffected, "from .jaira/tests", false},
		{"afected\n", settings.TestsAll, `"afected"`, true},
	} {
		if c.file != "" {
			if err := os.WriteFile(settings.BoardTestsPath(dir), []byte(c.file), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		for _, args := range [][]string{{"show", h, "--for-lane", "in-progress"}, {"show", h, "--for-lane", "review"}, {"roles", "list"}} {
			p := jsonCLI(t, dir, args...)
			if p["tests"] != c.mode || p["tests_rule"] != settings.TestsRule(c.mode, always, "") || !strings.Contains(fmt.Sprint(p["tests_source"]), c.source) {
				t.Errorf("file %q, %v: tests=%v rule=%v source=%v", c.file, args, p["tests"], p["tests_rule"], p["tests_source"])
			}
			out, err := runCLI(t, dir, args...)
			if err != nil || !strings.Contains(out, "tests: "+c.mode) {
				t.Errorf("file %q, %v as text does not say tests: %s: %v\n%s", c.file, args, c.mode, err, out)
			}
		}
		out, err := runCLI(t, dir, "--json", "validate")
		if err != nil || strings.Contains(out, "bad_tests") != c.warned {
			t.Errorf("file %q: validate warned=%v, want %v: %v\n%s", c.file, !c.warned, c.warned, err, out)
		}
	}
}
