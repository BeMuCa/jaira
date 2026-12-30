package gitref

import (
	"os"
	"path/filepath"
	"testing"
)

// Only a history that is not there answers "not known"; a git that fails is an error.
func TestPeopleSinceTellsARewriteFromAFailure(t *testing.T) {
	dir := t.TempDir()
	r := &Repo{Dir: dir, Remote: "origin", AuthorName: "a", AuthorEmail: "a@example.test"}
	git := func(args ...string) string {
		t.Helper()
		out, err := r.value(args...)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	git("init", "-q")
	commit := func(content string, parent ...string) string {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, PeopleFile), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		git("add", PeopleFile)
		c := git(append([]string{"commit-tree", git("write-tree"), "-m", "x"}, parent...)...)
		git("update-ref", PeopleRef, c)
		return c
	}
	if _, _, known, err := r.PeopleSince("0123456789012345678901234567890123456789"); known || err != nil {
		t.Errorf("no ref: %v, %v", known, err)
	}
	one := commit("one")
	if now, files, known, err := r.PeopleSince(one); now != one || len(files) != 0 || !known || err != nil {
		t.Errorf("nothing new: %s, %q, %v, %v", now, files, known, err)
	}
	three := commit("three", "-p", commit("two", "-p", one))
	if now, files, known, err := r.PeopleSince(one); now != three || len(files) != 2 || string(files[0])+string(files[1]) != "threetwo" || !known || err != nil {
		t.Errorf("two more: %s, %q, %v, %v", now, files, known, err)
	}
	commit("three")
	if _, _, known, err := r.PeopleSince(one); known || err != nil {
		t.Errorf("rewritten: %v, %v", known, err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".git", "config"), []byte("[broken"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, known, err := r.PeopleSince(one); known || err == nil {
		t.Errorf("a git that fails: %v, %v, want an error", known, err)
	}
}
