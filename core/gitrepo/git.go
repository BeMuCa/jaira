// Package gitrepo is a thin wrapper over the system git binary.
//
// Shelling out to real git is deliberate. A reimplementation (go-git and
// friends) would produce diffs that differ in formatting and rename detection
// from what the reviewer sees when they run git themselves, and linking a C
// library would reintroduce the runtime dependency this tool exists without.
// Requiring git on PATH costs nothing: without a repository there is nothing for
// jaira to operate on.
package gitrepo

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BeMuCa/jaira/core/agentfile"
	"github.com/BeMuCa/jaira/core/ticket"
)

// Repo is a git working tree.
type Repo struct {
	Dir string
	// Revs, when set, are the revision arguments a ticket's commits and hunt
	// are read from in place of HEAD, say "--remotes". There is no working tree
	// to look at then, and a commit scoped to other tickets is left out.
	Revs []string
}

// ErrNoGit means the git binary is unavailable.
var ErrNoGit = errors.New("gitrepo: git is not available on PATH")

// Available reports whether git can be used at all.
func Available() bool {
	_, err := exec.LookPath("git")
	return err == nil
}

// run treats any non-zero exit status as a failure. No exit status is
// negative, so noTolerance tolerates none of them.
func (r *Repo) run(args ...string) (string, error) {
	return r.runTolerating(noTolerance, args...)
}

const noTolerance = -1

// IsRepo reports whether Dir is inside a git working tree.
func (r *Repo) IsRepo() bool {
	out, err := r.run("rev-parse", "--is-inside-work-tree")
	return err == nil && strings.TrimSpace(out) == "true"
}

// Tracks reports whether git tracks at least one file under path, relative to
// Dir. Outside a repository, or without git, nothing is tracked.
func (r *Repo) Tracks(path string) bool {
	out, err := r.run("ls-files", "--", path)
	return err == nil && strings.TrimSpace(out) != ""
}

// NotTracked says git positively has the file at path, relative to Dir, out of
// its index, ignored or not. Any failure to ask is false.
func (r *Repo) NotTracked(path string) bool {
	out, err := r.run("ls-files", "--others", "-z", "--", path)
	return err == nil && out != ""
}

// Untracked lists the files under path, relative to Dir, that git neither
// tracks nor ignores; none outside a repository or without git.
func (r *Repo) Untracked(path string) []string { return r.lsFiles(path, "--others") }

// Holds lists the files under path, relative to Dir, that git tracks or 'git
// add' would: whatever keeps a file out of git, it is not among them.
func (r *Repo) Holds(path string) []string { return r.lsFiles(path, "--others", "--cached") }

func (r *Repo) lsFiles(path string, which ...string) []string {
	// -z: git quotes a path with an umlaut otherwise.
	out, _ := r.run(append(append([]string{"ls-files", "--exclude-standard", "-z"}, which...), "--", path)...)
	return strings.FieldsFunc(out, func(c rune) bool { return c == 0 })
}

// Root returns the working tree root.
func (r *Repo) Root() (string, error) {
	out, err := r.run("rev-parse", "--show-toplevel")
	return strings.TrimSpace(out), err
}

// Commit describes one commit for display on a ticket.
type Commit struct {
	SHA     string `json:"sha"`
	Short   string `json:"short"`
	Subject string `json:"subject"`
	Author  string `json:"author"`
	Date    string `json:"date"`
}

// Commits resolves metadata for the SHAs recorded on a ticket. Unknown SHAs are
// returned with empty metadata rather than dropped, so a ticket referencing a
// commit from an unfetched branch still shows what it claims.
func (r *Repo) Commits(shas []string) ([]Commit, error) {
	out := make([]Commit, 0, len(shas))
	for _, sha := range shas {
		if strings.TrimSpace(sha) == "" {
			continue
		}
		if !IsSHA(sha) {
			out = append(out, Commit{SHA: sha, Short: ShortSHA(sha)})
			continue
		}
		line, err := r.run("show", "-s", "--format=%H%x1f%h%x1f%s%x1f%an%x1f%aI", sha)
		if err != nil {
			out = append(out, Commit{SHA: sha, Short: ShortSHA(sha)})
			continue
		}
		parts := strings.Split(strings.TrimSpace(line), "\x1f")
		if len(parts) < 5 {
			out = append(out, Commit{SHA: sha, Short: ShortSHA(sha)})
			continue
		}
		out = append(out, Commit{SHA: parts[0], Short: parts[1], Subject: parts[2], Author: parts[3], Date: parts[4]})
	}
	return out, nil
}

// codeOnly is the pathspec that keeps ticket files out of Diff and WorktreeDiff:
// the whole repository, minus every place a ticket file lives — on the board,
// filed in the logbook, rejected into the archive. A filed ticket carries the
// same outcome and notes as one on the board, and a commit that filed it can
// be in a ticket's commit list by the file's history alone. ",top" anchors
// each exclusion at the repository root so it holds whatever directory Dir is.
var codeOnly = []string{
	":/",
	":(exclude,top).jaira/tickets",
	":(exclude,top).jaira/logbook",
	":(exclude,top).jaira/archive",
}

// pathspec returns args, then "--", then codeOnly.
func pathspec(args ...string) []string {
	return append(append(args, "--"), codeOnly...)
}

// Diff returns the combined patch for a set of commits, scoped to those commits
// rather than to the working tree — a reviewer is judging what the ticket
// shipped, not whatever happens to be uncommitted right now.
//
// The second return names the shas git could not show: rebased away,
// cherry-picked elsewhere, or on a branch this clone never fetched. They stay
// in the patch as a placeholder line, but a caller counting commits would
// otherwise report them as diffs it had shown — the same fraction-reported-whole
// failure this package was fixed for. There is no error return because there is
// no failure: an unshowable sha is an outcome, not a broken repository.
//
// Ticket files (codeOnly) are left out for the reason WorktreeDiff leaves them
// out, and one
// more: the ticket file rides in the same commits as the code, so its patch
// carries the implementer's outcome and notes — and a lane that declares it
// does not take them (review reads goal, definition-of-done and diff only, so
// it judges the code without the author's account of it) would read them in
// the diff all the same. A commit that touched nothing but its ticket file
// therefore leaves no text here at all — it carried no code to judge — while
// it is still counted in the commits the caller names.
func (r *Repo) Diff(shas []string) (string, []string) {
	var b strings.Builder
	var unavailable []string
	for _, sha := range shas {
		if strings.TrimSpace(sha) == "" {
			continue
		}
		if name, _, ok := ForeignCommit(sha); ok {
			// Recorded from a second repository: real, only not in this one.
			b.WriteString(fmt.Sprintf("commit %s\n  (in repository %s, not this one)\n\n", sha, name))
			unavailable = append(unavailable, sha)
			continue
		}
		if !IsSHA(sha) {
			b.WriteString(fmt.Sprintf("commit %s\n  (not a commit id)\n\n", sha))
			unavailable = append(unavailable, sha)
			continue
		}
		out, err := r.run(pathspec("show", "--patch", "--stat", "--format=commit %H%n%s%n", sha)...)
		if err != nil {
			b.WriteString(fmt.Sprintf("commit %s\n  (not available locally)\n\n", sha))
			unavailable = append(unavailable, sha)
			continue
		}
		if out == "" {
			// Only the ticket file changed; see above.
			continue
		}
		b.WriteString(out)
		b.WriteString("\n")
	}
	return b.String(), unavailable
}

// Stat returns the per-file summary for a set of commits.
func (r *Repo) Stat(shas []string) (string, error) {
	if len(shas) == 0 {
		return "", nil
	}
	var b strings.Builder
	for _, sha := range shas {
		if !IsSHA(sha) {
			continue
		}
		out, err := r.run("show", "--stat=200", "--format=", sha)
		if err != nil {
			continue
		}
		b.WriteString(strings.TrimRight(out, "\n"))
		b.WriteString("\n")
	}
	return b.String(), nil
}

// HeadSHA returns the current commit.
func (r *Repo) HeadSHA() (string, error) {
	out, err := r.run("rev-parse", "HEAD")
	return strings.TrimSpace(out), err
}

// Branch returns the checked-out branch's short name, or "" on a detached
// HEAD or outside a repository.
func (r *Repo) Branch() string {
	out, err := r.run("symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// FirstAuthor is the author name of the oldest commit touching path, which
// is the commit that created it: who made a board, read off its lanes
// directory. "" when nothing under path is committed yet, outside a
// repository, or without git.
func (r *Repo) FirstAuthor(path string) string {
	out, err := r.run("log", "--reverse", "--format=%an", "--", path)
	if err != nil {
		return ""
	}
	first, _, _ := strings.Cut(out, "\n")
	return strings.TrimSpace(first)
}

// IsSHA reports whether s is a commit id: 4 to 64 hex digits. The shas these
// functions take come from a ticket's hand-editable commits: field, and a git
// argument is an option when it starts with a dash — "--output=<path>" in that
// field would make 'git show' write over a file. Only an id is handed to git.
func IsSHA(s string) bool {
	if len(s) < 4 || len(s) > 64 {
		return false
	}
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
			return false
		}
	}
	return true
}

// ShortSHA is a commit id as a person reads it.
func ShortSHA(s string) string {
	if len(s) > 7 {
		return s[:7]
	}
	return s
}

// runTolerating runs git and accepts one non-zero exit status as a normal
// result. `git diff --no-index` reports "the files differ" as exit 1, which is
// the whole point of calling it, so run — which tolerates nothing — would turn
// every untracked file into an error. Every call in this package goes through
// here; run is this with nothing tolerated.
func (r *Repo) runTolerating(code int, args ...string) (string, error) {
	if !Available() {
		return "", ErrNoGit
	}
	cmd := exec.Command("git", append([]string{"-C", r.Dir}, args...)...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	if err == nil {
		return out.String(), nil
	}
	// Exited() is not belt and braces: a git killed by a signal has no exit
	// status and ExitCode reports that as -1, which would otherwise match a
	// caller that tolerates nothing and hand back a truncated result as a
	// success.
	var ee *exec.ExitError
	if errors.As(err, &ee) && ee.Exited() && ee.ExitCode() == code {
		return out.String(), nil
	}
	msg := strings.TrimSpace(errb.String())
	if msg == "" {
		msg = err.Error()
	}
	return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), msg)
}

// WorktreeDiff returns the patch for work that is not committed yet: every
// tracked change against HEAD, staged or not, followed by every untracked file
// in full.
//
// A lane judges what is in front of it, and on a conversational ticket — where
// the lane's work stays uncommitted until the lane ends — that is the
// worktree and not the commits. The rule "a lane that changed no code commits
// nothing" leaves work lying there on an autonomous board too, so this is not
// a conversational-mode special case. Telling the reviewer to go and look for
// it by hand is the same hand instruction this file's Diff comment exists to
// have removed.
//
// .jaira/tickets is excluded on purpose: the worker rewrites the ticket file
// with every 'jaira dod' and every 'jaira note', so including it would bury
// the few lines of code under the ticket's own prose — prose the payload
// already carries as goal, definition-of-done and notes. ",top" anchors the
// exclusion at the repository root so it holds whatever directory Dir is.
func (r *Repo) WorktreeDiff() (string, error) {
	var b strings.Builder
	tracked, err := r.run(pathspec("-c", "core.quotePath=false", "diff", "HEAD", "--patch", "--stat")...)
	if err != nil {
		return "", err
	}
	b.WriteString(tracked)
	// -z is not a convenience, and neither is the core.quotePath=false above
	// it and on the call below. Without it git quotes any path that is not
	// plain ASCII — "\303\204nderung.txt" for a file with an umlaut — and the
	// --no-index call below then looks for a file of that literal name, does
	// not find it, and says so with exit 1, the very code tolerated here as
	// "the files differ". The file would drop out of the patch in silence
	// while the payload still claims to carry the worktree: the fragment
	// reported as the whole that this package exists to have ended. -z turns
	// the quoting off on the way in and settles paths with spaces in them at
	// the same time; core.quotePath=false turns it off on the way out, so the
	// patch a reviewer reads names the file rather than its escape sequence.
	others, err := r.run(pathspec("ls-files", "--others", "--exclude-standard", "-z")...)
	if err != nil {
		return "", err
	}
	for _, path := range strings.Split(others, "\x00") {
		if path == "" {
			continue
		}
		// git diff alone is blind to a file the index has never seen, and a
		// new test or a new package is the common shape of a change, not a
		// corner case. --no-index is what sees it without 'git add -N', which
		// would write to an index another session may be holding.
		out, err := r.runTolerating(1, "-c", "core.quotePath=false", "diff", "--no-index", "--", "/dev/null", path)
		if err != nil {
			return "", err
		}
		// Exit 1 carries two meanings here — "the files differ", which is the
		// expected one, and "the path could not be read". Only the second
		// produces no patch, and a file that exists with bytes in it always
		// produces one, so an empty patch beside a non-empty file is that
		// second meaning wearing the first one's exit code. Reporting it is
		// what keeps the caller from labelling a worktree it never saw.
		if out == "" {
			if info, statErr := os.Stat(filepath.Join(r.Dir, path)); statErr != nil || info.Size() > 0 {
				return "", fmt.Errorf("git diff --no-index -- /dev/null %s: no patch for an unreadable or non-empty file", path)
			}
		}
		b.WriteString(out)
	}
	return b.String(), nil
}

// HuntState is what a bug hunt at one commit says about the code now.
type HuntState int

const (
	// HuntCovers: nothing the ticket committed since touched what it read,
	// and nothing it read is changed and not committed.
	HuntCovers HuntState = iota
	// HuntStale: a commit of the ticket since then touched what it read, or
	// this checkout does not descend from the hunt's commit.
	HuntStale
	// HuntUnknown: no commit since, but a file it read is changed and not
	// committed. Whether the hunt saw that change git cannot tell — the hunt
	// may have read the change before it was committed — so this is neither covered nor stale.
	HuntUnknown
)

// HuntCoverage compares commits only, never clocks: a hunt is stale when a
// commit since then that names the ticket and is no merge touched the paths
// it read. Every commit of a ticket names it (the house rule its commit list
// is built from), so master merged into the branch — work other people
// reviewed — does not count, on the branch or after it was merged; what a
// merge's conflict resolution wrote does not either. The limit of that rule:
// a commit of this ticket that does not name it is not seen. A commit that is
// no ancestor of HEAD — the hunt ran on a branch this checkout does not have
// — reads as stale. Board data — everything under .jaira/ but the lane
// prompts — never counts: a tag, a milestone or a pulled ticket changes no
// code. Neither does an uncommitted AGENTS.md or CLAUDE.md in which only
// jaira's own block differs: jaira rewrites it by itself after an update. Paths are relative to the repository root; none, or one that is
// neither in commit nor on disk (a file list split at a space inside a
// name), means all code (codeOnly).
func (r *Repo) HuntCoverage(commit, ticketID string, paths []string) (HuntState, error) {
	if !ticket.ValidID(ticketID) {
		return HuntStale, fmt.Errorf("gitrepo: %q is no ticket id", ticketID)
	}
	// Without git or outside a repository git cannot answer at all: an
	// error, which a caller reads as unknown — never as a stale hunt.
	if _, err := r.run("rev-parse", "--verify", "--quiet", "HEAD^{commit}"); err != nil {
		return HuntUnknown, fmt.Errorf("gitrepo: cannot read HEAD: %w", err)
	}
	tips := r.Revs
	if len(tips) == 0 {
		tips = []string{"HEAD"}
	}
	// A commit this repository does not have — rebased away and
	// force-pushed, seen from a fresh clone — is as far from HEAD as one
	// that is no ancestor: the hunt read code this checkout does not hold.
	if _, err := r.run("rev-parse", "--verify", "--quiet", commit+"^{commit}"); err != nil {
		return HuntStale, nil
	}
	// Nothing listed means one of the tips reaches it.
	if out, err := r.run(append([]string{"rev-list", "-1", commit, "--not"}, tips...)...); err != nil || strings.TrimSpace(out) != "" {
		return HuntStale, nil
	}
	specs, err := r.huntedSpecs(commit, paths)
	if err != nil {
		return HuntStale, err
	}
	args := append([]string{"--no-merges", "--extended-regexp", "--regexp-ignore-case", "--grep=" + namesTicket(ticketID)}, tips...)
	later, err := r.ticketLog(ticketID, append(append(args, "^"+commit, "--"), specs...)...)
	if err != nil {
		return HuntStale, err
	}
	if len(later) > 0 {
		own, err := r.run(append(append([]string{"-c", "core.quotePath=false", "show", "--format=", "--name-only", "-z"}, later...), append([]string{"--"}, specs...)...)...)
		if err != nil || r.anyCode(own) {
			return HuntStale, err
		}
	}
	if len(r.Revs) > 0 {
		return HuntCovers, nil
	}
	// Named from the repository root whatever diff.relative says.
	changed, err := r.run(append([]string{"-c", "core.quotePath=false", "-c", "diff.relative=false", "diff", "--name-only", "-z", "HEAD", "--"}, specs...)...)
	if err != nil {
		return HuntStale, err
	}
	others, err := r.run(append([]string{"-c", "core.quotePath=false", "ls-files", "--others", "--exclude-standard", "--full-name", "-z", "--"}, specs...)...)
	if err != nil {
		return HuntStale, err
	}
	if r.anyCode(r.withoutOwnBlocks(changed)) || r.anyCode(others) {
		return HuntUnknown, nil
	}
	return HuntCovers, nil
}

// withoutOwnBlocks is git's NUL-separated list of changed files without the
// board's agent instruction files in which only jaira's own block changed.
func (r *Repo) withoutOwnBlocks(list string) string {
	own := r.agentFilePaths()
	var rest []string
	for _, p := range strings.Split(list, "\x00") {
		if !slices.Contains(own, p) || !r.onlyBlockChanged(p) {
			rest = append(rest, p)
		}
	}
	return strings.Join(rest, "\x00")
}

// agentFilePaths are the board's agent instruction files as git names them,
// from the repository root. jaira writes the block through a symlink, and git
// then lists the file the link leads to, so that is the one named here.
func (r *Repo) agentFilePaths() []string {
	root, err := r.Root()
	if err != nil {
		return nil
	}
	if root, err = filepath.EvalSymlinks(root); err != nil {
		return nil
	}
	var paths []string
	for _, name := range agentfile.Names {
		file, err := filepath.EvalSymlinks(filepath.Join(r.Dir, name))
		if err != nil {
			continue
		}
		if file, err = filepath.Abs(file); err != nil {
			continue
		}
		if rel, err := filepath.Rel(root, file); err == nil {
			paths = append(paths, filepath.ToSlash(rel))
		}
	}
	return paths
}

// onlyBlockChanged reports that path, from the repository root, differs from
// HEAD in nothing but jaira's own block. Anything git cannot answer reads as
// no.
func (r *Repo) onlyBlockChanged(path string) bool {
	spec := ":(top,literal)" + path
	// Says something when the file was deleted, or its mode or type changed.
	summary, err := r.run("-c", "diff.relative=false", "diff", "--summary", "HEAD", "--", spec)
	if err != nil || strings.TrimSpace(summary) != "" {
		return false
	}
	// Both sides are read off one diff that shows the whole file, not off the
	// disk: git leaves out line endings that differ only by core.autocrlf or
	// .gitattributes, and a comparison of its own would call those a change.
	// patchSides needs the leading space diff.suppressBlankEmpty takes away.
	patch, err := r.run("-c", "diff.relative=false", "-c", "diff.suppressBlankEmpty=false", "diff", "--no-ext-diff", "--no-textconv", "--no-color", "--unified=1000000", "HEAD", "--", spec)
	if err != nil {
		return false
	}
	return agentfile.SameOutsideBlock(patchSides(patch))
}

// patchSides are the old and the new text of a one-file patch whose context
// spans the whole file; both empty when it has no hunk, as for a binary file.
func patchSides(patch string) (before, after string) {
	_, hunk, _ := strings.Cut(patch, "\n@@ ")
	_, hunk, _ = strings.Cut(hunk, "\n") // the rest of the hunk header
	var last byte
	for _, line := range strings.SplitAfter(hunk, "\n") {
		if line == "" {
			continue
		}
		mark, text := line[0], line[1:]
		if mark == '\\' { // "\ No newline at end of file", of the line above
			if last != '+' {
				before = strings.TrimSuffix(before, "\n")
			}
			if last != '-' {
				after = strings.TrimSuffix(after, "\n")
			}
			continue
		}
		if mark != '+' {
			before += text
		}
		if mark != '-' {
			after += text
		}
		last = mark
	}
	return before, after
}

// anyCode reports a path in git's NUL-separated list that is no board data.
// git names paths from the repository root, and a board may live in a
// subdirectory of it (init and share support that), so its .jaira/ is
// matched below the board's own prefix; a path outside the board's
// directory is code.
func (r *Repo) anyCode(list string) bool { return len(r.codeIn(list)) > 0 }

// codeIn is git's NUL-separated list of paths without the board data in it.
func (r *Repo) codeIn(list string) []string {
	prefix := r.boardPrefix()
	var code []string
	for _, p := range strings.Split(list, "\x00") {
		if p = strings.TrimSpace(p); p != "" && isCode(prefix, p) {
			code = append(code, p)
		}
	}
	return code
}

// boardPrefix is the board's directory below the repository root, "" at it.
func (r *Repo) boardPrefix() string {
	prefix, _ := r.run("rev-parse", "--show-prefix")
	return strings.TrimSpace(prefix)
}

// isCode reports one path that is no data of the board at prefix.
func isCode(prefix, p string) bool {
	rel, inBoard := strings.CutPrefix(p, prefix)
	return !inBoard || !isBoardData(rel)
}

// isBoardData reports a path under .jaira/ that is no rule of the board: tickets,
// tags, milestones, settings — what the board writes, not code. Lane prompts
// are today's board's in .jaira/lanes/ and a named board's in
// .jaira/boards/<name>/lanes/ (core/lane boardLanesDir).
func isBoardData(p string) bool {
	rest, ok := strings.CutPrefix(p, ".jaira/")
	if !ok {
		return false
	}
	if rest == "lanes/corrections" { // jaira's own record of what it corrected
		return true
	}
	if strings.HasPrefix(rest, "lanes/") || rest == "bugfix" { // what a lane does, and what the short path allows
		return false
	}
	if board, ok := strings.CutPrefix(rest, "boards/"); ok {
		if _, file, ok := strings.Cut(board, "/"); ok && strings.HasPrefix(file, "lanes/") {
			return false
		}
	}
	return true
}

// huntedSpecs turns a hunt's file list into pathspecs: each one literal, or
// all code when the list is empty or names a path that is neither in commit
// nor on disk — a list a reader cannot trust is not narrowed by.
func (r *Repo) huntedSpecs(commit string, paths []string) ([]string, error) {
	if len(paths) == 0 {
		return codeOnly, nil
	}
	root, err := r.Root()
	if err != nil {
		return nil, err
	}
	listed, err := r.run(append([]string{"-c", "core.quotePath=false", "ls-tree", "-r", "--name-only", "--full-tree", "-z", commit, "--"}, paths...)...)
	if err != nil {
		return nil, err
	}
	known := map[string]bool{}
	for _, p := range strings.Split(listed, "\x00") {
		known[p] = true
	}
	specs := make([]string, 0, len(paths))
	for _, p := range paths {
		if !known[p] {
			if len(r.Revs) > 0 {
				return codeOnly, nil
			}
			if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(p))); err != nil {
				return codeOnly, nil
			}
		}
		specs = append(specs, ":(top,literal)"+p)
	}
	return specs, nil
}

// Dirty reports whether a tracked file has a change, staged or not. Untracked
// files do not count: a handover commits only what git already tracks.
func (r *Repo) Dirty() (bool, error) {
	out, err := r.run("status", "--porcelain", "--untracked-files=no")
	return strings.TrimSpace(out) != "", err
}

// CommitTracked stages the changes to tracked files and commits them. It is the
// one place a handover turns uncommitted work into a commit the receiver can
// check out. Untracked files stay out: the handover pushes this commit, so a
// file git was never told about (a scratch credentials file, say) must not
// travel with it.
func (r *Repo) CommitTracked(message string) error {
	if _, err := r.run("add", "-u"); err != nil {
		return err
	}
	_, err := r.run("commit", "--quiet", "-m", message)
	return err
}

// Push sends branch to remote and sets it as the branch's upstream. It fails
// when the remote refuses, and nothing about the local branch changes then.
func (r *Repo) Push(remote, branch string) error {
	_, err := r.run("push", "--quiet", "-u", remote, branch)
	return err
}

// RemoteBranches lists the branches remote has as last fetched, by bare name.
func (r *Repo) RemoteBranches(remote string) []string {
	out, err := r.run("for-each-ref", "--format=%(refname:lstrip=3)", "refs/remotes/"+remote+"/")
	if err != nil {
		return nil
	}
	var names []string
	for _, n := range strings.Split(strings.TrimSpace(out), "\n") {
		if n = strings.TrimSpace(n); n != "" && n != "HEAD" {
			names = append(names, n)
		}
	}
	return names
}

// CheckedOut reports whether some worktree of this repository has branch
// checked out. git refuses a second checkout of one branch, so a new worktree
// for it can only be made when this is false.
func (r *Repo) CheckedOut(branch string) bool {
	out, err := r.run("worktree", "list", "--porcelain")
	return err == nil && strings.Contains(out, "\nbranch refs/heads/"+branch+"\n")
}

// AddWorktree fetches branch from remote and checks it out in a new worktree
// at path. A local branch of that name is brought up to the remote's first when
// it is behind, and used as it is when it is ahead; a local branch that has
// diverged is refused, and no worktree is made. Without a local branch of that
// name, one is created to track the remote's. A branch that is checked out in
// some worktree already is refused before anything moves, so no caller can
// move a checked-out branch under its worktree.
func (r *Repo) AddWorktree(path, remote, branch string) error {
	if err := r.CheckBranch(branch); err != nil {
		return err
	}
	if r.CheckedOut(branch) {
		return fmt.Errorf("branch %s is already checked out in a worktree, so no worktree was made for it", branch)
	}
	if _, err := r.run("fetch", "--quiet", "--", remote, branch); err != nil {
		return err
	}
	if _, err := r.run("show-ref", "--verify", "--quiet", "refs/heads/"+branch); err == nil {
		if err := r.fastForward(branch, remote+"/"+branch); err != nil {
			return err
		}
		_, err = r.run("worktree", "add", "--", path, branch)
		return err
	}
	_, err := r.run("worktree", "add", "--track", "-b", branch, "--", path, remote+"/"+branch)
	return err
}

// CheckBranch refuses a name that is not a branch name: one git would read as an
// option, or that check-ref-format --branch rejects. A caller checks before it
// runs any git command with the name.
func (r *Repo) CheckBranch(name string) error {
	if !strings.HasPrefix(name, "-") {
		if _, err := r.run("check-ref-format", "--branch", name); err == nil {
			return nil
		}
	}
	return fmt.Errorf("branch %q is not a branch name; nothing was checked out", name)
}

// fastForward moves the local branch to upstream when the local branch is an
// ancestor of it. A local branch that is ahead of upstream is left as it is; one
// that has diverged from it is refused, and nothing is moved.
func (r *Repo) fastForward(branch, upstream string) error {
	localOut, err := r.run("rev-parse", "refs/heads/"+branch)
	if err != nil {
		return err
	}
	upstreamOut, err := r.run("rev-parse", upstream)
	if err != nil {
		return err
	}
	local, remote := strings.TrimSpace(localOut), strings.TrimSpace(upstreamOut)
	baseOut, baseErr := r.run("merge-base", local, remote)
	base := strings.TrimSpace(baseOut)
	switch {
	case baseErr != nil || (base != local && base != remote):
		return fmt.Errorf("local branch %s has diverged from %s, so no worktree was made; move or delete the local branch and pull again", branch, upstream)
	case base == local && local != remote:
		_, err := r.run("update-ref", "refs/heads/"+branch, remote, local)
		return err
	}
	return nil
}

// Author is who wrote a commit, as git records it.
type Author struct{ Name, Email string }

// RecentAuthors lists the author of every commit since the given git date (for
// example "30.days"), one entry per commit. A repository with no history has no
// authors, and that is an answer, not an error.
func (r *Repo) RecentAuthors(since string) []Author {
	out, err := r.run("log", "--since="+since, "--format=%an%x1f%ae")
	if err != nil || strings.TrimSpace(out) == "" {
		return nil
	}
	var authors []Author
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		name, email, _ := strings.Cut(line, "\x1f")
		authors = append(authors, Author{Name: name, Email: email})
	}
	return authors
}
