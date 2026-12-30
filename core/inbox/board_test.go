package inbox

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
)

// board is a remote. Every computer in a test is a clone of it with a home of its
// own. It is a bare git repository, or a hub in memory: a git process costs a tenth of
// a second on Windows, so git is for the tests about what travels, and for one case of
// each rule about who is trusted. The other cases of that rule run on a hub.
type board struct {
	t    *testing.T
	root string
	now  time.Time
	hub  *hub // nil on a board in git
}

func newBoard(t *testing.T) *board {
	t.Helper()
	return copiedBoard(t, "empty")
}

func newMemBoard(t *testing.T) *board {
	t.Helper()
	t.Parallel()
	return &board{t: t, root: memDir(t), now: time.Now().UTC(), hub: &hub{refs: map[string]memRef{}}}
}

// boardIn is a board in git, or one in memory.
func boardIn(t *testing.T, git bool) *board {
	t.Helper()
	if git {
		return newBoard(t)
	}
	return newMemBoard(t)
}

// fixtures are the boards every board in git starts as a copy of: "empty", "clone",
// which is a repository without a remote, and "pair".
var fixtures struct {
	once sync.Once
	dir  string // in the home TestMain makes and removes
	done bool
}

func buildFixtures(t *testing.T) {
	dir, err := os.MkdirTemp(os.Getenv("HOME"), "boards-")
	if err != nil {
		t.Fatal(err)
	}
	fixtures.dir = dir
	b := &board{t: t, root: dir, now: time.Now().UTC()}
	b.git(dir, "init", "--bare", "--quiet", "--template=", "empty/board.git")
	b.git(dir, "init", "--quiet", "--template=", "clone")
	for _, repo := range []string{"empty/board.git", "clone"} {
		// No process beside the one a test asked for, and no waiting for the disk.
		for _, kv := range [][2]string{{"gc.auto", "0"}, {"maintenance.auto", "false"}, {"receive.autogc", "false"}, {"core.fsync", "none"}} {
			b.git(filepath.Join(dir, repo), "config", kv[0], kv[1])
		}
	}
	b.root = filepath.Join(dir, "pair")
	copyDir(t, b.root, filepath.Join(dir, "empty"))
	for _, name := range []string{"ada", "grace"} {
		publish(t, b.computer(name, name))
	}
	fixtures.done = true
}

func copyDir(t *testing.T, to, from string) {
	t.Helper()
	if err := os.CopyFS(to, os.DirFS(from)); err != nil {
		t.Fatal(err)
	}
}

func copiedBoard(t *testing.T, fixture string) *board {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH")
	}
	t.Parallel() // nearly all of the time is waiting for git
	fixtures.once.Do(func() { buildFixtures(t) })
	if !fixtures.done {
		t.Fatal("the boards to copy could not be made, see the first test that failed")
	}
	b := &board{t: t, root: t.TempDir(), now: time.Now().UTC()}
	copyDir(t, b.root, filepath.Join(fixtures.dir, fixture))
	return b
}

func (b *board) git(dir string, args ...string) string {
	b.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(),
		"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.test",
		"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.test")
	out, err := cmd.CombinedOutput()
	if err != nil {
		b.t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return string(out)
}

// computer is a new clone and a home for the person called me.
func (b *board) computer(name, me string) *Box {
	b.t.Helper()
	if b.hub == nil {
		copyDir(b.t, filepath.Join(b.root, name), filepath.Join(fixtures.dir, "clone"))
	}
	return b.box(name, me)
}

// box is the computer that lies in the board's directory under name.
func (b *board) box(name, me string) *Box {
	b.t.Helper()
	x := &Box{
		Home: filepath.Join(b.root, name+"-home"), Dir: filepath.Join(b.root, name+"-state"),
		Me: []string{me}, Now: func() time.Time { return b.now },
	}
	if b.hub != nil {
		x.Repo = &memRepo{hub: b.hub, board: "board", refs: map[string]memRef{}}
		return x
	}
	dir := filepath.Join(b.root, name)
	config, err := os.ReadFile(filepath.Join(fixtures.dir, "clone", ".git", "config"))
	if err != nil {
		b.t.Fatal(err)
	}
	config = fmt.Appendf(config, "[remote \"origin\"]\n\turl = \"%s/board.git\"\n\tfetch = +refs/heads/*:refs/remotes/origin/*\n", filepath.ToSlash(b.root))
	if err := os.WriteFile(filepath.Join(dir, ".git", "config"), config, 0o644); err != nil {
		b.t.Fatal(err)
	}
	x.Repo = &gitref.Repo{Dir: dir, Remote: "origin", AuthorName: me, AuthorEmail: me + "@example.test"}
	return x
}

func repoOf(x *Box) *gitref.Repo { return x.Repo.(*gitref.Repo) }

// respell has x call the remote by another name than the other clones do.
func (b *board) respell(x *Box, name string) {
	b.t.Helper()
	if r, ok := x.Repo.(*memRepo); ok {
		r.board = name
		return
	}
	b.git(repoOf(x).Dir, "remote", "set-url", "origin", b.root+"/"+name+"/../board.git")
}

// pair is ada and grace, each on one computer with a published key.
func pair(t *testing.T) (b *board, ada, grace *Box) {
	t.Helper()
	b = copiedBoard(t, "pair")
	return b, b.box("ada", "ada"), b.box("grace", "grace")
}

func memPair(t *testing.T) (b *board, ada, grace *Box) {
	t.Helper()
	b = newMemBoard(t)
	ada, grace = b.computer("ada", "ada"), b.computer("grace", "grace")
	publish(t, ada)
	publish(t, grace)
	return b, ada, grace
}

// pairIn is a pair on a board in git, or on one in memory.
func pairIn(t *testing.T, git bool) (b *board, ada, grace *Box) {
	t.Helper()
	if git {
		return pair(t)
	}
	return memPair(t)
}

type memRef struct {
	content []byte
	commit  string
}

// hub is a remote in memory.
type hub struct {
	mu     sync.Mutex
	refs   map[string]memRef
	people []memRef // every state of the people list, the newest last
	writes int
	looks  int // how often InboxTips was asked
}

// memRepo is a clone of a hub. It answers as gitref.Repo does, see
// TestABoardInMemoryAnswersLikeGit.
type memRepo struct {
	hub   *hub
	board string
	refs  map[string]memRef
}

func (r *memRepo) Usable() error { return nil }
func (r *memRepo) HasRefs() bool { return len(r.refs) > 0 }
func (r *memRepo) Board() string { return r.board }

func (r *memRepo) Rev(rev string) string { return r.refs[rev].commit }

func (r *memRepo) Fetch() error {
	r.hub.mu.Lock()
	defer r.hub.mu.Unlock()
	r.refs = maps.Clone(r.hub.refs)
	return nil
}

func (r *memRepo) read(ref string) ([]byte, string, error) {
	got, ok := r.refs[ref]
	if !ok {
		return nil, "", gitref.ErrNoRef
	}
	return bytes.Clone(got.content), got.commit, nil
}

func (r *memRepo) write(ref string, content []byte, lease string) (string, error) {
	r.hub.mu.Lock()
	defer r.hub.mu.Unlock()
	if r.hub.refs[ref].commit != lease {
		return "", fmt.Errorf("%w: %s", gitref.ErrRaceLost, ref)
	}
	r.hub.writes++
	now := memRef{bytes.Clone(content), fmt.Sprintf("commit %d", r.hub.writes)}
	r.hub.refs[ref], r.refs[ref] = now, now
	if ref == gitref.PeopleRef {
		r.hub.people = append(r.hub.people, now)
	}
	return now.commit, nil
}

func (r *memRepo) ReadPeople() ([]byte, string, error) { return r.read(gitref.PeopleRef) }

func (r *memRepo) WritePeople(content []byte, lease string) (string, error) {
	return r.write(gitref.PeopleRef, content, lease)
}

func (r *memRepo) PeopleSince(since string) (string, [][]byte, bool, error) {
	now := r.refs[gitref.PeopleRef].commit
	r.hub.mu.Lock()
	defer r.hub.mu.Unlock()
	at := func(commit string) int {
		return slices.IndexFunc(r.hub.people, func(p memRef) bool { return p.commit == commit })
	}
	from, to := at(since), at(now)
	if from < 0 || to < from {
		return now, nil, false, nil
	}
	var out [][]byte
	for _, p := range r.hub.people[from+1 : to+1] {
		out = append(out, p.content)
	}
	return now, out, true, nil
}

func (r *memRepo) ReadInbox(to, from string) ([]byte, string, error) {
	return r.read(gitref.InboxRefName(to, from))
}

func (r *memRepo) WriteInbox(to, from string, content []byte, lease string) (string, error) {
	ref := gitref.InboxRefName(to, from)
	if len(content) > 0 {
		return r.write(ref, content, lease)
	}
	r.hub.mu.Lock()
	defer r.hub.mu.Unlock()
	if r.hub.refs[ref].commit != lease {
		return "", fmt.Errorf("%w: %s", gitref.ErrRaceLost, ref)
	}
	delete(r.hub.refs, ref)
	delete(r.refs, ref)
	return "", nil
}

func (r *memRepo) InboxTips(to ...string) (string, error) {
	r.hub.mu.Lock()
	defer r.hub.mu.Unlock()
	r.hub.looks++
	var out []string
	for ref, at := range r.hub.refs {
		for _, slug := range to {
			if strings.HasPrefix(ref, gitref.InboxPrefix+slug+"/") { //wintrap:ok a slug in a git refname
				out = append(out, at.commit+"\t"+ref)
			}
		}
	}
	slices.Sort(out)
	return strings.Join(out, "\n"), nil
}

func (r *memRepo) ListInboxPairs() ([]string, error) {
	var out []string
	for ref := range r.refs {
		if p, ok := strings.CutPrefix(ref, gitref.InboxPrefix); ok {
			out = append(out, p)
		}
	}
	slices.Sort(out)
	return out, nil
}

// The tests on a hub prove something only as long as it answers like git: what one
// clone writes the other has after a fetch and not before, and a write that is not
// made on the newest state loses.
func TestABoardInMemoryAnswersLikeGit(t *testing.T) {
	told := map[bool][]string{}
	t.Run("both", func(t *testing.T) {
		var mu sync.Mutex
		for _, git := range []bool{true, false} {
			t.Run(fmt.Sprintf("git %v", git), func(t *testing.T) {
				b := boardIn(t, git)
				one, two := b.computer("one", "one").Repo, b.computer("two", "two").Repo
				names := map[string]string{"": "none"} // of a commit, in the order they turn up
				var out []string
				say := func(what, commit string, err error) string {
					if names[commit] == "" {
						names[commit] = fmt.Sprint("commit ", len(names))
					}
					out = append(out, fmt.Sprintf("%s: %s, no ref %v, lost %v, error %v", what, names[commit],
						errors.Is(err, gitref.ErrNoRef), errors.Is(err, gitref.ErrRaceLost), err != nil))
					return commit
				}
				look := func(who string, r Repo) {
					for _, ref := range []string{"people", "b/a", "b/c"} {
						read, name := r.ReadPeople, gitref.PeopleRef
						if to, from, ok := strings.Cut(ref, "/"); ok {
							name = gitref.InboxRefName(to, from)
							read = func() ([]byte, string, error) { return r.ReadInbox(to, from) }
						}
						content, lease, err := read()
						say(fmt.Sprintf("%s reads %s %q", who, ref, content), lease, err)
						say(who+" has "+ref, r.Rev(name), nil)
					}
					pairs, err := r.ListInboxPairs()
					say(fmt.Sprintf("%s lists %q, refs %v, usable %v", who, pairs, r.HasRefs(), r.Usable() == nil), "", err)
				}
				both := func() {
					look("one", one)
					look("two", two)
					say("two fetches", "", two.Fetch())
					look("two", two)
				}
				both()
				write := func(who string, r Repo, to, from, text, lease string) string {
					c, err := r.WriteInbox(to, from, []byte(text), lease)
					return say(fmt.Sprintf("%s writes %q to %s/%s", who, text, to, from), c, err)
				}
				c, err := one.WritePeople([]byte("ada:\n\n"), "")
				people := say("one names", c, err)
				first := write("one", one, "b", "c", "x\n", "")
				write("one", one, "b", "a", "\ny", "")
				both()
				write("two", two, "b", "c", "taken\n", "")
				second := write("two", two, "b", "c", "x\nz\n", first)
				write("one", one, "b", "c", "late\n", first)
				write("one", one, "b", "c", "", first)
				c, err = two.WritePeople([]byte("bob:\n"), people)
				say("two names", c, err)
				c, err = one.WritePeople([]byte("late:\n"), people)
				say("one names", c, err)
				both()
				say("one fetches", "", one.Fetch())
				write("one", one, "b", "c", "", second)
				both()
				mu.Lock()
				defer mu.Unlock()
				told[git] = out
			})
		}
	})
	if len(told) < 2 {
		t.Skip("git is not on PATH")
	}
	for i, want := range told[true] {
		if got := told[false][i]; got != want {
			t.Errorf("git says    %s\nmemory says %s", want, got)
		}
	}
}
