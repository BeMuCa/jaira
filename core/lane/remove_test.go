package lane

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
)

// Remove deletes the file that holds the lane, whatever its name, and never a
// file that holds another lane.
func TestRemoveDeletesTheFileThatHoldsTheLane(t *testing.T) {
	for _, tc := range []struct {
		name    string
		files   map[string]string // file name -> lane id
		gone    string            // file Remove deletes; "" when it refuses
		refused []string          // names the refusal carries
	}{
		{"other file name", map[string]string{"my.md": "review", "human.md": "human"}, "my.md", nil},
		{"id.md holds another lane", map[string]string{"my.md": "review", "review.md": "human"}, "my.md", nil},
		{"two files, one id", map[string]string{"a-copy.md": "review", "review.md": "review", "human.md": "human"}, "", []string{"a-copy.md", "review.md"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			dir := ProjectLanesDir(root)
			if err := os.MkdirAll(filepath.Join(root, ticket.DirName, "tickets"), 0o755); err != nil {
				t.Fatal(err)
			}
			for f, id := range tc.files {
				writeLane(t, dir, f, "---\nid: "+id+"\nname: "+id+"\n---\nprompt\n")
			}
			writeLane(t, dir, orderFileName, "human\nreview\n")
			rule := NewTicketsPath(root, "")
			const open = "human: goal\nreview: goal\n"
			writeLane(t, filepath.Dir(rule), filepath.Base(rule), open)
			store, err := ticket.At(root)
			if err != nil {
				t.Fatal(err)
			}
			set, err := Load(root)
			if err != nil {
				t.Fatal(err)
			}

			path, err := Remove(root, set, store, "review")
			if tc.gone == "" {
				if !errors.Is(err, ErrManyLaneFiles) {
					t.Fatalf("Remove = %q, %v, want ErrManyLaneFiles", path, err)
				}
				for _, n := range tc.refused {
					if !strings.Contains(err.Error(), n) {
						t.Errorf("refusal %q does not name %s", err, n)
					}
				}
				if strings.Contains(err.Error(), "cannot be removed") {
					t.Errorf("refusal %q reads as an occupied lane", err)
				}
				if b, _ := os.ReadFile(rule); string(b) != open {
					t.Errorf("new-tickets changed: %q", b)
				}
				if b, _ := os.ReadFile(orderPath(root)); string(b) != "human\nreview\n" {
					t.Errorf("order file changed: %q", b)
				}
			} else if err != nil || path != filepath.Join(dir, tc.gone) {
				t.Fatalf("Remove = %q, %v, want %s", path, err, tc.gone)
			}

			for f := range tc.files {
				_, err := os.Stat(filepath.Join(dir, f))
				if gone := os.IsNotExist(err); gone != (f == tc.gone) {
					t.Errorf("%s gone = %v", f, gone)
				}
			}
			after, err := Load(root)
			if err != nil {
				t.Fatal(err)
			}
			if _, ok := after.Get("review"); ok != (tc.gone == "") {
				t.Errorf("review on the board = %v", ok)
			}
			if _, ok := after.Get("human"); !ok {
				t.Error("human lane is gone")
			}
		})
	}
}

// The folder name is not a pattern: a remove in x[1] must not reach into x1.
func TestRemoveReadsItsOwnFolderWhateverItsNameIs(t *testing.T) {
	parent := t.TempDir()
	file := func(project string) string {
		return filepath.Join(ProjectLanesDir(filepath.Join(parent, project)), "review.md")
	}
	for _, project := range []string{"x1", "x[1]"} {
		if err := os.MkdirAll(filepath.Join(parent, project, ticket.DirName, "tickets"), 0o755); err != nil {
			t.Fatal(err)
		}
		writeLane(t, filepath.Dir(file(project)), "review.md", "---\nid: review\nname: Review\n---\nprompt\n")
	}
	root := filepath.Join(parent, "x[1]")
	store, err := ticket.At(root)
	if err != nil {
		t.Fatal(err)
	}
	set, err := Load(filepath.Join(parent, "x1"))
	if err != nil {
		t.Fatal(err)
	}

	if path, err := Remove(root, set, store, "review"); err != nil || path != file("x[1]") {
		t.Fatalf("Remove = %q, %v, want %s", path, err, file("x[1]"))
	}
	if _, err := os.Stat(file("x1")); err != nil {
		t.Errorf("the other project's lane is gone: %v", err)
	}
	if _, err := os.Stat(file("x[1]")); !os.IsNotExist(err) {
		t.Errorf("this project's lane is still there: %v", err)
	}
}
