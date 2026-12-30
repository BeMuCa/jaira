package lane

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// renamed moves the board's done.md to other names, each holding the doorway.
func renamed(t *testing.T, donePath string, names ...string) []string {
	t.Helper()
	if err := os.Remove(donePath); err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, n := range names {
		p := filepath.Join(filepath.Dir(donePath), n)
		if err := os.WriteFile(p, []byte(doneDoorway), 0o644); err != nil {
			t.Fatal(err)
		}
		out = append(out, p)
	}
	return out
}

func TestCorrectionFindsALaneFileByContent(t *testing.T) {
	root, donePath := oldBoard(t, doneDoorway)
	mine := renamed(t, donePath, "zz-finished.md")[0]
	applyCorrections(root)
	got, err := os.ReadFile(mine)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(got), "logbook-on-entry") {
		t.Errorf("the renamed file was not corrected:\n%s", got)
	}
}

func TestCorrectionNamesBothFilesOfOneLane(t *testing.T) {
	root, donePath := oldBoard(t, doneDoorway)
	files := renamed(t, donePath, "a.md", "b.md")
	said := hears(t)
	applyCorrections(root)
	_, report := said()
	for _, p := range files {
		if !strings.Contains(report, p) {
			t.Errorf("report does not name %s: %q", p, report)
		}
		if got, _ := os.ReadFile(p); string(got) != doneDoorway {
			t.Errorf("%s was changed", p)
		}
	}
	if ids, _ := readIDList(correctionsPath(root)); len(ids) != 0 {
		t.Errorf("an unrun correction was marked: %v", ids)
	}
}

func TestMigrationFindsALaneFileByContent(t *testing.T) {
	for name, files := range map[string][]string{"one": {"zz-finished.md"}, "two": {"a.md", "b.md"}} {
		t.Run(name, func(t *testing.T) {
			root, donePath := oldBoard(t, doneDoorway)
			mine := renamed(t, donePath, files...)
			// The mark of a legacy directory: no order file.
			if err := os.Remove(orderPath(root)); err != nil {
				t.Fatal(err)
			}
			warnings := strings.Join(migrateLegacy(root), "\n")
			if _, err := os.Stat(donePath); !os.IsNotExist(err) {
				t.Errorf("a second done.md was written: %v", err)
			}
			for _, p := range mine {
				if named := strings.Contains(warnings, p); named != (len(mine) > 1) {
					t.Errorf("%s named = %v in %q", p, named, warnings)
				}
			}
		})
	}
}
