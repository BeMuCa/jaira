package gitrepo

import (
	"os"
	"path/filepath"
	"strings"
)

// TextDiff is the patch that turns before into after, headed as a change of
// the file at path (slash-separated), "" when they are equal. Neither text has
// to be a file or known to git.
func TextDiff(path string, before, after []byte) (string, error) {
	tmp, err := os.MkdirTemp("", "jaira-diff-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	for side, b := range map[string][]byte{"a": before, "b": after} {
		p := filepath.Join(tmp, side, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(p, b, 0o600); err != nil {
			return "", err
		}
	}
	// The directories stand in for git's own a/ and b/, hence --no-prefix.
	// The rest shuts out what the person's git config does to a patch.
	r := &Repo{Dir: tmp}
	return r.runTolerating(1, "-c", "core.quotePath=false", "-c", "core.autocrlf=false", "diff", "--no-index",
		"-U3", "--inter-hunk-context=0", "--no-prefix", "--no-ext-diff", "--no-textconv", "--text", "--no-color", "--", "a/"+path, "b/"+path)
}

// Locate splits file into the root of the working tree it lies in and its
// slash-separated path from there, the way a patch names it. ok is false where
// git knows no such tree.
func Locate(file string) (root, path string, ok bool) {
	r := &Repo{Dir: filepath.Dir(file)}
	prefix, err := r.run("rev-parse", "--show-prefix")
	if err != nil {
		return "", "", false
	}
	if root, err = r.run("rev-parse", "--show-toplevel"); err != nil {
		return "", "", false
	}
	// Only git's own line end: a directory's name may end in a space.
	const eol = "\r\n"
	return strings.TrimRight(root, eol), strings.TrimRight(prefix, eol) + filepath.Base(file), true
}
