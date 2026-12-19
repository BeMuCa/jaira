package web

import (
	"regexp"
	"testing"
)

func TestRepoKey(t *testing.T) {
	shape := regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*-[0-9a-f]{6}$`)
	for _, c := range []struct {
		path, slug string
	}{
		{"/home/ada/code/jaira", "jaira"},
		{"/home/ada/code/My App", "my-app"},
		{"/srv/Repo_With.Dots", "repo-with-dots"},
		{`C:\Users\Ada\Code\Jaira`, "jaira"},
		{`C:\Users\Ada\My Repo\`, "my-repo"},
		{"/home/ada/code/ünï", "n"},
		{"/", "repo"},
		{"", "repo"},
	} {
		got := RepoKey(c.path)
		if !shape.MatchString(got) || got[:len(got)-7] != c.slug {
			t.Errorf("RepoKey(%q) = %q; want slug %q plus six hex digits", c.path, got, c.slug)
		}
		if again := RepoKey(c.path); again != got {
			t.Errorf("RepoKey(%q) is not stable: %q then %q", c.path, got, again)
		}
	}
	if a, b := RepoKey("/work/a/app"), RepoKey("/work/b/app"); a == b {
		t.Errorf("two directories called app share the key %q", a)
	}
}
