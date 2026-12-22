package role

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// reposRig is a reapRig whose board names a second repository, sub, a clone
// inside the main checkout with its origin on gitlab. The ticket's code is on
// feat/ab12cd there, in a worktree of its own; the board's branch holds nothing.
type reposRig struct {
	*reapRig
	tmp, sub, subwt string
	base, tip       string // sub's default branch, and the ticket's branch there
}

func newReposRig(t *testing.T) *reposRig {
	t.Helper()
	r := &reposRig{reapRig: newReapRig(t)}
	r.tmp = filepath.Dir(r.closed)
	bin := filepath.Join(r.tmp, "bin")
	// 'gh|glab api graphql' answers what answer/<folder it runs in> holds and
	// logs the folder and the query; every other gh call goes to the rig's.
	if err := os.Rename(filepath.Join(bin, "gh"), filepath.Join(bin, "gh-rig")); err != nil {
		t.Fatal(err)
	}
	for name, other := range map[string]string{"gh": `exec "` + bin + `/gh-rig" "$@"`, "glab": `echo "unexpected glab $*" >&2; exit 1`} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(`#!/usr/bin/env bash
if [ "$1 $2" = "api graphql" ]; then
  n="$(basename "$PWD")"
  echo "$n $*" >> "`+r.tmp+`/asked"
  cat "`+r.tmp+`/answer/$n" || { echo "connection refused" >&2; exit 1; }
  exit 0
fi
`+other+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	r.sub = filepath.Join(r.repo, "sub")
	r.subwt = filepath.Join(r.tmp, "src", ".worktrees", "sub-ab12cd")
	r.newRepo(t, r.sub, "git@gitlab.example.com:group/team/sub.git")
	r.base = r.git(t, r.sub, "rev-parse", "main")
	r.git(t, r.sub, "worktree", "add", "-q", "-b", "feat/ab12cd", r.subwt)
	r.git(t, r.subwt, "commit", "-q", "--allow-empty", "-m", "feat(AB12CD): the work")
	r.tip = r.git(t, r.subwt, "rev-parse", "HEAD")

	r.git(t, r.repo, "update-ref", "refs/remotes/origin/master", "master")
	r.git(t, r.repo, "remote", "add", "up", "git@github.com:upstream/jaira.git")
	r.git(t, r.repo, "update-ref", "refs/remotes/up/master", "master")
	// Without it .jaira is no board, and 'jaira roles list' fails.
	r.write(t, filepath.Join(r.repo, ".jaira", "tickets", ".keep"), "")
	r.write(t, filepath.Join(r.repo, ".jaira", "repos"), "sub\n")
	r.write(t, r.shown, `{"status":"done"}`)
	r.answer(t, "jaira")
	r.answer(t, "sub", "merged "+r.tip)
	return r
}

func (r *reposRig) newRepo(t *testing.T, dir, origin string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	r.git(t, dir, "init", "-q", "-b", "main")
	r.git(t, dir, "config", "user.email", "t@example.com")
	r.git(t, dir, "config", "user.name", "t")
	r.git(t, dir, "remote", "add", "origin", origin)
	r.write(t, filepath.Join(dir, "code"), "one\n")
	r.git(t, dir, "add", "code")
	r.git(t, dir, "commit", "-q", "-m", "one")
	r.git(t, dir, "update-ref", "refs/remotes/origin/main", "main")
}

// answer sets what the forge says in the repository folder name about
// feat/ab12cd: '<state> <sha>' each. Another branch's entry is always there.
func (r *reposRig) answer(t *testing.T, name string, prs ...string) {
	t.Helper()
	nodes := []string{`{"state":"opened","sha":"` + strings.Repeat("e", 40) + `","branch":"feat/ab12cd-2"}`}
	for _, p := range prs {
		state, sha, _ := strings.Cut(p, " ")
		nodes = append(nodes, `{"state":"`+state+`","sha":"`+sha+`","branch":"feat/ab12cd"}`)
	}
	r.write(t, filepath.Join(r.tmp, "answer", name), `{"data":{"r":{"a0":{"nodes":[`+strings.Join(nodes, ",")+`]}}}}`)
}

func (r *reposRig) commit(t *testing.T, dir string) string {
	t.Helper()
	r.git(t, dir, "commit", "-q", "--allow-empty", "-m", "feat(AB12CD): more")
	return r.git(t, dir, "rev-parse", "HEAD")
}

// kept runs reap.sh and wants the line, and everything of the ticket in place.
func (r *reposRig) kept(t *testing.T, want string) {
	t.Helper()
	out := r.run(t, r.repo, "reap.sh")
	if !strings.Contains(out, want) {
		t.Errorf("want %q, got:\n%s", want, out)
	}
	if r.closedTabs() != "" || len(r.records(t)) != 2 {
		t.Errorf("a tab was closed: %q, records %v\n%s", r.closedTabs(), r.records(t), out)
	}
	for _, d := range []string{r.wt, r.sub} {
		if _, err := os.Stat(d); err != nil {
			t.Errorf("%s went: %v\n%s", d, err, out)
		}
	}
}

// cloneInside puts a clone of sub into the ticket's worktree, where the
// board ignores the path and git status says nothing about it.
func (r *reposRig) cloneInside(t *testing.T) string {
	t.Helper()
	r.write(t, filepath.Join(r.repo, ".git", "info", "exclude"), "/deep/\n")
	in := filepath.Join(r.wt, "deep", "sub")
	r.git(t, r.repo, "clone", "-q", "-b", "feat/ab12cd", r.sub, in)
	r.git(t, in, "config", "user.email", "t@example.com")
	r.git(t, in, "config", "user.name", "t")
	return in
}

func (r *reposRig) reaped(t *testing.T) string {
	t.Helper()
	out := r.run(t, r.repo, "reap.sh")
	for _, d := range []string{r.wt, r.subwt} {
		if _, err := os.Stat(d); !os.IsNotExist(err) {
			t.Errorf("%s still there (%v):\n%s", d, err, out)
		}
	}
	for _, d := range []string{r.repo, r.sub} {
		if b := r.git(t, d, "branch", "--list", "feat/ab12cd"); b != "" {
			t.Errorf("branch still in %s: %q\n%s", d, b, out)
		}
	}
	if r.closedTabs() != "tp1\ntp2" || len(r.records(t)) != 0 {
		t.Errorf("closed %q, records %v\n%s", r.closedTabs(), r.records(t), out)
	}
	return out
}

// Merged in the repository the board names, nothing in the board's own: the
// ticket goes, and --dry-run says whose merge counted. The merges cost one
// call per repository, however many tickets there are.
func TestReapCountsAMergeInANamedRepository(t *testing.T) {
	t.Parallel()
	r := newReposRig(t)
	r.run(t, r.repo, "spawn.sh", "ef34gh", "EF34GH", "worker", r.repo)

	out := r.run(t, r.repo, "reap.sh", "--dry-run")
	for _, want := range []string{"merged AB12CD: sub\n", "would close AB12CD/worker p1", "would remove " + r.subwt,
		"would delete branch feat/ab12cd in sub", "would remove " + r.wt,
		"waiting EF34GH: feat/ef34gh has no merged pull request in any repository"} {
		if !strings.Contains(out, want) {
			t.Errorf("--dry-run lacks %q:\n%s", want, out)
		}
	}
	b, err := os.ReadFile(filepath.Join(r.tmp, "asked"))
	if err != nil {
		t.Fatal(err)
	}
	asked := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(asked) != 2 {
		t.Errorf("want one call per repository, got %d:\n%s", len(asked), b)
	}
	for _, want := range []string{`project(fullPath:"group/team/sub")`, `sourceBranches:["feat/ab12cd","feat/ef34gh"]`,
		`repository(owner:"upstream",name:"jaira")`, `headRefName:"feat/ab12cd",states:OPEN`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("the calls lack %q:\n%s", want, b)
		}
	}
	if _, err := os.Stat(r.subwt); err != nil {
		t.Fatalf("--dry-run removed something: %v", err)
	}
	if out := r.run(t, r.repo, "reap.sh"); strings.Contains(out, "merged AB12CD") {
		t.Errorf("the merged line belongs to --dry-run:\n%s", out)
	}
	if _, err := os.Stat(r.subwt); !os.IsNotExist(err) {
		t.Errorf("worktree in sub still there (%v)", err)
	}
}

func TestReapWithNamedRepositoriesReaps(t *testing.T) {
	t.Parallel()
	for name, setup := range map[string]func(t *testing.T, r *reposRig){
		"merged there": func(t *testing.T, r *reposRig) {},
		"merged in both": func(t *testing.T, r *reposRig) {
			r.answer(t, "jaira", "MERGED "+r.commit(t, r.wt))
		},
		"merged only in the board's": func(t *testing.T, r *reposRig) {
			r.answer(t, "jaira", "MERGED "+r.commit(t, r.wt))
			r.answer(t, "sub")
			r.git(t, r.sub, "update-ref", "refs/remotes/origin/main", r.tip)
		},
		"an older merge under a newer one": func(t *testing.T, r *reposRig) {
			r.answer(t, "sub", "merged "+r.tip, "merged "+r.base)
		},
		// Ignored there, or the ticket's worktree would count it as uncommitted.
		"a worktree inside the ticket's own": func(t *testing.T, r *reposRig) {
			r.write(t, filepath.Join(r.repo, ".git", "info", "exclude"), "/sub/\n")
			in := filepath.Join(r.wt, "sub")
			r.git(t, r.sub, "worktree", "move", r.subwt, in)
		},
		// Git keeps it registered, and with it the branch.
		"its folder there deleted by hand": func(t *testing.T, r *reposRig) {
			if err := os.RemoveAll(r.subwt); err != nil {
				t.Fatal(err)
			}
		},
		"a clone inside the ticket's worktree, all of it merged": func(t *testing.T, r *reposRig) { r.cloneInside(t) },
		"no pull requests, and the landed branch there deleted by hand": func(t *testing.T, r *reposRig) {
			r.noneOnBase(t)
			r.git(t, r.repo, "update-ref", "refs/remotes/up/master", "master")
			r.git(t, r.sub, "update-ref", "refs/remotes/origin/main", r.tip)
			r.git(t, r.sub, "worktree", "remove", r.subwt)
			r.git(t, r.sub, "branch", "-D", "feat/ab12cd")
		},
		"no pull requests on the board": func(t *testing.T, r *reposRig) {
			r.noneOnBase(t)
			r.git(t, r.repo, "update-ref", "refs/remotes/up/master", "master")
			r.git(t, r.sub, "update-ref", "refs/remotes/origin/main", r.tip)
			r.write(t, filepath.Join(r.tmp, "answer", "sub"), "")
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newReposRig(t)
			setup(t, r)
			r.reaped(t)
		})
	}
}

// Whatever may still be work, in any of the repositories, keeps the ticket.
func TestReapWithNamedRepositoriesKeeps(t *testing.T) {
	t.Parallel()
	repos := func(body string) func(t *testing.T, r *reposRig) {
		return func(t *testing.T, r *reposRig) { r.write(t, filepath.Join(r.repo, ".jaira", "repos"), body) }
	}
	raw := func(body string) func(t *testing.T, r *reposRig) {
		return func(t *testing.T, r *reposRig) { r.write(t, filepath.Join(r.tmp, "answer", "sub"), body) }
	}
	const subwt = "<sub's worktree>"
	for name, c := range map[string]struct {
		setup func(t *testing.T, r *reposRig)
		why   string
	}{
		"merged nowhere": {func(t *testing.T, r *reposRig) { r.answer(t, "sub") },
			"waiting AB12CD: feat/ab12cd has no merged pull request in any repository of .jaira/repos"},
		"open there, merged in the board's": {func(t *testing.T, r *reposRig) {
			r.answer(t, "jaira", "MERGED "+r.git(t, r.wt, "rev-parse", "HEAD"))
			r.answer(t, "sub", "opened "+r.tip)
		}, "waiting AB12CD: sub: feat/ab12cd has an open pull request"},
		"open again after a merge": {func(t *testing.T, r *reposRig) { r.answer(t, "sub", "opened "+r.tip, "merged "+r.tip) },
			"waiting AB12CD: sub: feat/ab12cd has an open pull request"},
		"open in the board's": {func(t *testing.T, r *reposRig) { r.answer(t, "jaira", "OPEN "+r.tip) },
			"waiting AB12CD: jaira: feat/ab12cd has an open pull request"},
		"commits past the merge there": {func(t *testing.T, r *reposRig) { r.commit(t, r.subwt) },
			"kept AB12CD: sub: feat/ab12cd is not at the merged head"},
		"own commits in the board's": {func(t *testing.T, r *reposRig) { r.commit(t, r.wt) },
			"kept AB12CD: jaira: feat/ab12cd has commits that were never merged"},
		"own commits there, merged in the board's": {func(t *testing.T, r *reposRig) {
			r.answer(t, "jaira", "MERGED "+r.git(t, r.wt, "rev-parse", "HEAD"))
			r.answer(t, "sub")
		}, "kept AB12CD: sub: feat/ab12cd has commits that were never merged"},
		"given back": {func(t *testing.T, r *reposRig) { r.write(t, r.shown, `{"status":"in-progress"}`) },
			"kept AB12CD: the ticket is in in-progress, not done"},
		"uncommitted there": {func(t *testing.T, r *reposRig) { r.write(t, filepath.Join(r.subwt, "code"), "two\n") },
			"kept AB12CD: " + subwt + " has uncommitted changes: code"},
		"detached there": {func(t *testing.T, r *reposRig) { r.git(t, r.subwt, "checkout", "-q", "--detach") },
			"kept AB12CD: " + subwt + " has a detached HEAD"},
		"busy there": {func(t *testing.T, r *reposRig) {
			r.write(t, filepath.Join(r.git(t, r.subwt, "rev-parse", "--absolute-git-dir"), "jaira-busy"), "render\n")
		}, "kept AB12CD: busy: render"},
		"uncommitted in the clone itself": {func(t *testing.T, r *reposRig) {
			r.git(t, r.sub, "worktree", "remove", r.subwt)
			r.git(t, r.sub, "checkout", "-q", "feat/ab12cd")
			r.write(t, filepath.Join(r.sub, "code"), "two\n")
		}, "/sub has uncommitted changes: code"},
		"a clone inside, uncommitted": {func(t *testing.T, r *reposRig) {
			r.write(t, filepath.Join(r.cloneInside(t), "code"), "two\n")
		}, "/deep/sub has uncommitted changes: code"},
		"a clone inside, not pushed": {func(t *testing.T, r *reposRig) { r.commit(t, r.cloneInside(t)) },
			"/deep/sub holds commits or stashes that are on no remote"},
		"a clone inside, a stash": {func(t *testing.T, r *reposRig) {
			in := r.cloneInside(t)
			r.write(t, filepath.Join(in, "code"), "two\n")
			r.git(t, in, "stash", "-q")
		}, "/deep/sub holds commits or stashes that are on no remote"},
		"a clone inside, pushed past the merge": {func(t *testing.T, r *reposRig) {
			in := r.cloneInside(t)
			r.git(t, in, "update-ref", "refs/remotes/origin/feat/ab12cd", r.commit(t, in))
		}, "/deep/sub: feat/ab12cd is not at a merged head"},
		"not there": {repos("sub\ngone\n"), "kept AB12CD: gone: "},
		"no .git of its own": {func(t *testing.T, r *reposRig) {
			r.write(t, filepath.Join(r.repo, "plain", "x"), "x\n")
			repos("sub\nplain\n")(t, r)
		}, "is no git repository of its own"},
		"file unreadable": {func(t *testing.T, r *reposRig) {
			p := filepath.Join(r.repo, ".jaira", "repos")
			if err := os.Remove(p); err != nil {
				t.Fatal(err)
			}
			r.write(t, filepath.Join(p, "x"), "")
		}, "repos cannot be read"},
		"forge does not answer": {func(t *testing.T, r *reposRig) {
			if err := os.Remove(filepath.Join(r.tmp, "answer", "sub")); err != nil {
				t.Fatal(err)
			}
		}, "kept AB12CD: sub: asking gitlab failed: connection refused"},
		"the board's forge does not answer": {func(t *testing.T, r *reposRig) { r.write(t, r.merged+".gh-down", "") },
			"kept AB12CD: jaira: gh repo view did not answer"},
		"forge does not know it": {raw(`{"data":{"r":null}}`), "kept AB12CD: sub: gitlab does not know group/team/sub"},
		"an error in the answer": {raw(`{"data":{"r":{"m":null}},"errors":[{"message":"timeout"}]}`), "kept AB12CD: sub: gitlab answered with an error"},
		"no answer at all":       {raw(""), "kept AB12CD: sub: gitlab does not know"},
		"another shape": {raw(`{"data":{"r":{"m":{"nodes":[{"state":"opened","sha":null,"branch":"feat/ab12cd"}]}}}}`),
			"kept AB12CD: sub: cannot read what gitlab answered"},
		"more than one page": {raw(`{"data":{"r":{"m":{"pageInfo":{"hasNextPage":true},"nodes":[]}}}}`),
			"kept AB12CD: sub: gitlab has more than 100"},
		"unknown forge": {func(t *testing.T, r *reposRig) {
			r.git(t, r.sub, "remote", "set-url", "origin", "git@code.example.com:group/sub.git")
		}, "kept AB12CD: sub: cannot tell the forge from origin"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newReposRig(t)
			c.setup(t, r)
			r.kept(t, strings.ReplaceAll(c.why, subwt, r.subwt))
		})
	}
}

// How people write the file: comments, blank lines, CRLF, spaces, a line
// twice, the board itself, no newline at the end. Every spelling reads as the
// same one repository, plus one whose path has a space.
func TestReapReadsTheReposFile(t *testing.T) {
	t.Parallel()
	r := newReposRig(t)
	r.newRepo(t, filepath.Join(r.repo, "my sub"), "ssh://git@gitlab.example.com:2222/group/my-sub.git")
	r.answer(t, "my sub")
	r.write(t, filepath.Join(r.repo, ".jaira", "repos"), "# code\r\n\r\n  sub \r\nsub/\n./sub\n.\n\nmy sub")
	r.reaped(t)
	b, err := os.ReadFile(filepath.Join(r.tmp, "asked"))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(b), "\n"); n != 3 || !strings.Contains(string(b), `fullPath:"group/my-sub"`) {
		t.Errorf("want jaira, sub and 'my sub' asked once each, got %d:\n%s", n, b)
	}
}

// A host that names no forge: jaira.forge of the repository itself, else of
// the board's.
func TestReapTakesTheBoardsForgeForAnUnknownHost(t *testing.T) {
	t.Parallel()
	r := newReposRig(t)
	r.git(t, r.sub, "remote", "set-url", "origin", "https://code.example.com/group/sub.git/")
	r.git(t, r.repo, "config", "jaira.forge", "github")
	r.kept(t, "kept AB12CD: sub: gh repo view did not answer")
	r.git(t, r.sub, "config", "jaira.forge", "gitlab")
	r.reaped(t)
}

// A file that names nothing is no file: the board's repository is asked per
// ticket, as before, and the lines are the same.
func TestReapWithAnEmptyReposFileIsAsBefore(t *testing.T) {
	t.Parallel()
	r := newReposRig(t)
	repos := filepath.Join(r.repo, ".jaira", "repos")
	r.mergedAt(t, r.git(t, r.wt, "rev-parse", "HEAD"))
	r.write(t, repos, "# none yet\n")
	with := r.run(t, r.repo, "reap.sh", "--dry-run")
	if err := os.Remove(repos); err != nil {
		t.Fatal(err)
	}
	without := r.run(t, r.repo, "reap.sh", "--dry-run")
	want := "would close AB12CD/worker p1\nwould close AB12CD/review p2\nwould remove " + r.wt + "\nwould delete branch feat/ab12cd\n"
	if with != want || without != want {
		t.Errorf("want:\n%s\nempty file:\n%s\nno file:\n%s", want, with, without)
	}
	if _, err := os.Stat(filepath.Join(r.tmp, "asked")); !os.IsNotExist(err) {
		t.Errorf("without repositories nothing is asked through graphql (%v)", err)
	}
}

// Each forge is asked on origin's own host: without one named, glab falls back
// to gitlab.com and gh to github.com, where another project may have the name.
func TestReapAsksTheForgeOfOriginsHost(t *testing.T) {
	t.Parallel()
	for origin, want := range map[string]string{
		"git@gitlab.example.com:group/sub.git":            `--hostname gitlab.example.com -f query={r:project(fullPath:"group/sub")`,
		"gitlab.example.com:group/sub":                    `--hostname gitlab.example.com -f query={r:project(fullPath:"group/sub")`,
		"ssh://git@gitlab.example.com:2222/group/sub.git": `--hostname gitlab.example.com -f query={r:project(fullPath:"group/sub")`,
		"ssh://gitlab.example.com:2222/group/sub.git":     `--hostname gitlab.example.com -f query={r:project(fullPath:"group/sub")`,
		"https://me@gitlab.example.com:8443/a/b/sub.git/": `--hostname gitlab.example.com:8443 -f query={r:project(fullPath:"a/b/sub")`,
		"git@gitlab.example.com:group/2048":               `--hostname gitlab.example.com -f query={r:project(fullPath:"group/2048")`,
	} {
		t.Run(origin, func(t *testing.T) {
			t.Parallel()
			r := newReposRig(t)
			r.git(t, r.sub, "remote", "set-url", "origin", origin)
			r.run(t, r.repo, "reap.sh", "--dry-run")
			b, err := os.ReadFile(filepath.Join(r.tmp, "asked"))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(b), want) || !strings.Contains(string(b), "--hostname ghe.example.com") {
				t.Errorf("want %q and the board's own host, got:\n%s", want, b)
			}
		})
	}
}

// Under none a run that could not finish is taken up by the next one: the
// branch in sub is still there to tell that the work landed.
func TestReapOnANoneBoardComesBackWithNamedRepositories(t *testing.T) {
	t.Parallel()
	r := newReposRig(t)
	r.noneOnBase(t)
	r.git(t, r.repo, "update-ref", "refs/remotes/up/master", "master")
	r.git(t, r.sub, "update-ref", "refs/remotes/origin/main", r.tip)
	r.git(t, r.repo, "worktree", "lock", r.wt)
	if out := r.run(t, r.repo, "reap.sh"); !strings.Contains(out, "removing "+r.wt+" failed") || strings.Contains(out, "deleted branch") {
		t.Fatalf("a locked worktree, want it kept and no branch deleted:\n%s", out)
	}
	r.git(t, r.repo, "worktree", "unlock", r.wt)
	if err := os.Remove(r.closed); err != nil { // the stub closes a tab as often as it is asked
		t.Fatal(err)
	}
	r.reaped(t)
}

// An entry of jaira/panes/ that is no file is passed over, wherever it sorts.
func TestReapPassesOverAnEntryThatIsNoRecord(t *testing.T) {
	t.Parallel()
	r := newReapRig(t)
	if err := os.Mkdir(filepath.Join(r.repo, ".git", "jaira", "panes", "zz"), 0o755); err != nil {
		t.Fatal(err)
	}
	if out := r.run(t, r.repo, "reap.sh"); !strings.Contains(out, "waiting AB12CD") {
		t.Errorf("want the ticket's line, got:\n%s", out)
	}
}
