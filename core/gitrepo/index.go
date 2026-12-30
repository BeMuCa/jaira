package gitrepo

import (
	"path/filepath"
	"strings"

	"github.com/BeMuCa/jaira/core/ticket"
)

// Staged lists the files under path, relative to Dir, that the next commit adds
// or changes.
func (r *Repo) Staged(path string) []string {
	return r.names("diff", "--cached", "--name-only", "--diff-filter=d", "--no-renames", "--relative", "-z", "--", path)
}

// StagesOutside reports whether the next commit changes anything outside path,
// which is relative to Dir.
func (r *Repo) StagesOutside(path string) bool {
	return len(r.names("diff", "--cached", "--name-only", "--no-renames", "-z", "--", ":(top)", ":(exclude)"+path)) > 0
}

// Merging reports whether the next commit is a merge that waits to be committed.
func (r *Repo) Merging() bool {
	_, err := r.run("rev-parse", "--quiet", "--verify", "MERGE_HEAD")
	return err == nil
}

// InHead lists the files under path, relative to Dir, that the last commit added,
// changed or removed.
func (r *Repo) InHead(path string) []string {
	return r.names("diff-tree", "--root", "--no-commit-id", "--name-only", "--no-renames", "--relative", "-r", "-z", "HEAD", "--", path)
}

func (r *Repo) names(args ...string) []string {
	out, err := r.run(args...)
	if err != nil {
		return nil
	}
	return strings.FieldsFunc(out, func(c rune) bool { return c == 0 })
}

// Stage puts a file as it is on disk into the next commit.
func (r *Repo) Stage(path string) error {
	_, err := r.run("--literal-pathspecs", "add", "--", path)
	return err
}

// Unindex takes a file out of the next commit; one git never had is no error.
func (r *Repo) Unindex(path string) error {
	_, err := r.run("--literal-pathspecs", "rm", "--cached", "--quiet", "--force", "--ignore-unmatch", "--", path)
	return err
}

// Unstage sets the files, relative to Dir, back to what the last commit has in
// the index. The files on disk stay.
func (r *Repo) Unstage(files []string) error {
	if len(files) == 0 {
		return nil
	}
	_, err := r.run(append([]string{"--literal-pathspecs", "reset", "-q", "HEAD", "--"}, files...)...)
	return err
}

// Prefix is Dir as seen from the top of the working tree, with slashes: "sub/",
// or "" for the top itself.
func (r *Repo) Prefix() (string, error) {
	out, err := r.run("rev-parse", "--show-prefix")
	return strings.TrimRight(out, "\r\n"), err
}

// HooksDir is where git looks for this clone's hooks. own is false when
// core.hooksPath points it somewhere else than into the clone's git directory: a
// folder of the repository, or one that every repository of the machine shares.
func (r *Repo) HooksDir() (dir string, own bool, err error) {
	out, err := r.run("rev-parse", "--git-path", "hooks")
	if err != nil {
		return "", false, err
	}
	if dir = strings.TrimRight(out, "\r\n"); !filepath.IsAbs(dir) {
		dir = filepath.Join(r.Dir, dir)
	}
	return dir, sameDir(filepath.Dir(dir), ticket.CommonGitDir(r.Dir)), nil
}

func sameDir(a, b string) bool {
	if r, err := filepath.EvalSymlinks(a); err == nil {
		a = r
	}
	if r, err := filepath.EvalSymlinks(b); err == nil {
		b = r
	}
	return a != "" && filepath.Clean(a) == filepath.Clean(b)
}
