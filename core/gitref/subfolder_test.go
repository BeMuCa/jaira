package gitref_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/BeMuCa/jaira/core/gitref"
)

// inSub is the clone with its board in a subfolder.
func inSub(t *testing.T, r *gitref.Repo) *gitref.Repo {
	t.Helper()
	sub := *r
	sub.Dir = filepath.Join(r.Dir, "sub")
	if err := os.MkdirAll(sub.Dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return &sub
}

// Only a commit with an empty tree is a deletion, wherever git runs: not a
// ticket, and not a commit, or the tree of one, that is not there to be read.
func TestOnlyAnEmptyTreeIsADeletion(t *testing.T) {
	top, _ := twoClones(t)
	for name, r := range map[string]*gitref.Repo{"top": top, "subfolder": inSub(t, top)} {
		t.Run(name, func(t *testing.T) {
			kept, err := r.WriteLocal("01"+name, []byte(ticket), gitref.Local{}, "")
			if err != nil {
				t.Fatal(err)
			}
			l, err := r.Local("01" + name)
			if err != nil {
				t.Fatal(err)
			}
			deleted, err := r.WriteLocal("01"+name, nil, l, "")
			if err != nil {
				t.Fatal(err)
			}
			broken, err := r.WriteLocal("02"+name, []byte("the tree of "+name), gitref.Local{}, "")
			if err != nil {
				t.Fatal(err)
			}
			tree := r.TreeOf(broken)
			if err := os.Remove(filepath.Join(top.Dir, ".git", "objects", tree[:2], tree[2:])); err != nil {
				t.Fatal(err)
			}
			for _, c := range []struct {
				what, sha string
				want      bool
			}{
				{"a ticket", kept, false},
				{"a deletion", deleted, true},
				{"a commit whose tree is missing", broken, false},
				{"a missing commit", "1234567890123456789012345678901234567890", false},
				{"no commit", "", false},
			} {
				if got := r.IsDeletion(c.sha); got != c.want {
					t.Errorf("%s: %v, want %v", c.what, got, c.want)
				}
			}
		})
	}
}

func TestAMilestoneIsReadFromASubfolder(t *testing.T) {
	top, _ := twoClones(t)
	r := inSub(t, top)
	sha, err := r.WriteMilestone("ABC123", "q4-ABC123.md", []byte(milestoneFile), "")
	if err != nil {
		t.Fatal(err)
	}
	if file, got, _, err := r.ReadMilestone("ABC123"); err != nil || file != "q4-ABC123.md" || string(got) != milestoneFile {
		t.Errorf("read = %q, %q, %v", file, got, err)
	}
	if file, got, err := r.ReadMilestoneFileAt(sha); err != nil || file != "q4-ABC123.md" || string(got) != milestoneFile {
		t.Errorf("read at commit = %q, %q, %v", file, got, err)
	}
}
