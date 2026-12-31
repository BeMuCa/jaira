package lane

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Only a person's own text under a built-in's id is passed over unsaid by
// 'jaira lanes add': a copy of the shipped file, an older shipped version and a
// lane with its own id are not named.
func TestShadowedNamesAnEditedCopyOfABuiltin(t *testing.T) {
	shippedNow, err := ShippedVersion("testing")
	if err != nil {
		t.Fatal(err)
	}
	older, err := os.ReadFile(filepath.Join("testdata", "testing-catalogue-2fb8f177.md"))
	if err != nil {
		t.Fatal(err)
	}
	edited := strings.Replace(string(shippedNow), "description:", "description: mine,", 1)
	for name, c := range map[string]struct {
		body  string
		named bool
	}{
		"edited":  {edited, true},
		"current": {string(shippedNow), false},
		"older":   {string(older), false},
		"own id":  {strings.Replace(edited, "id: testing", "id: my-testing", 1), false},
	} {
		dir := t.TempDir()
		t.Setenv("JAIRA_LANES_DIR", dir)
		file := filepath.Join(dir, "mine.md")
		if err := os.WriteFile(file, []byte(c.body), 0o644); err != nil {
			t.Fatal(err)
		}
		got := Shadowed()
		if c.named != (len(got) == 1 && strings.Contains(got[0], file)) || !c.named && len(got) != 0 {
			t.Errorf("%s: Shadowed() = %q, named want %v", name, got, c.named)
		}
		if c.named && (len(Shadowed("testing")) != 1 || len(Shadowed("critique")) != 0) {
			t.Errorf("%s: Shadowed by id answers for the wrong lane", name)
		}
	}
}
