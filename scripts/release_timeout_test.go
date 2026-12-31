package scripts_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// internal/cli runs longer than go test's default 10m per package, so a
// release workflow that runs go test has to raise the limit.
func TestReleaseWorkflowsRaiseTheTestTimeout(t *testing.T) {
	for _, name := range []string{"release-notes.yaml", "release-tag.yaml", "release.yaml"} {
		data, err := os.ReadFile(filepath.Join("..", ".github", "workflows", name))
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(string(data), "\n") {
			code := strings.TrimSpace(line)
			if !strings.HasPrefix(code, "#") && strings.Contains(code, "go test") && !strings.Contains(code, "-timeout") {
				t.Errorf("%s: go test without -timeout: %s", name, code)
			}
		}
	}
}
