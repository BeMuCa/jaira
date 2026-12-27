package gitref

import "testing"

// What the big hosts print for a push by somebody who may only read, and what
// must not be taken for it.
func TestDenied(t *testing.T) {
	for _, c := range []struct{ name, stderr, want string }{
		{"GitHub over HTTPS", "remote: Permission to o/r.git denied to ada.\nfatal: unable to access 'https://github.com/o/r.git/': The requested URL returned error: 403", "Permission to o/r.git denied to ada."},
		{"GitHub over SSH", "ERROR: Permission to o/r.git denied to ada.\nfatal: Could not read from remote repository.", "ERROR: Permission to o/r.git denied to ada."},
		{"a read-only deploy key", "ERROR: The key you are authenticating with has been marked as read only.\nfatal: Could not read from remote repository.", "ERROR: The key you are authenticating with has been marked as read only."},
		{"GitLab", "remote: You are not allowed to push code to this project.\nfatal: unable to access 'https://g/r.git/': The requested URL returned error: 403", "You are not allowed to push code to this project."},
		{"no network", "fatal: unable to access 'https://github.com/o/r.git/': Could not resolve host: github.com", ""},
		{"a locked ssh agent", "git@github.com: Permission denied (publickey).\nfatal: Could not read from remote repository.", ""},
		{"a lost race in a repository named for it", "To https://h/write access/permission to push.git\n ! [rejected] a -> b (stale info)\nerror: failed to push some refs to 'h'", ""},
	} {
		if got := denied(c.stderr); got != c.want {
			t.Errorf("%s: %q; want %q", c.name, got, c.want)
		}
	}
}

// Which failed fetches are redone: the ones another fetch in the clone got in the
// way of, and no others.
func TestMetAnother(t *testing.T) {
	for _, c := range []struct {
		name, stderr string
		want         bool
	}{
		{"a ref that moved", "error: cannot lock ref 'refs/jaira/people': is at 1a but expected 2b\n", true},
		{"an object being written, on Windows", "error: unable to write file .git/objects/d4/4446158d130494cccd39b4e8b64355e286d0ed: Permission denied\nfatal: unpack-objects failed\n", true},
		{"a full disk", "error: unable to write file .git/objects/d4/4446158d130494cccd39b4e8b64355e286d0ed: No space left on device\n", false},
		{"a locked ssh agent", "git@github.com: Permission denied (publickey).\nfatal: Could not read from remote repository.\n", false},
	} {
		if got := metAnother(c.stderr); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}
