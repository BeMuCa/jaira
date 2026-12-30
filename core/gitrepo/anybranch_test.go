package gitrepo

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
)

const anyBranchID = "01KZTT3XZ2YQBX93TTSR7BVRCT"

// CommitsOnAnyBranch over the ways the commits of a ticket can lie. Every case
// starts on master with one commit; build returns the shas it wants, oldest
// first.
func TestCommitsOnAnyBranch(t *testing.T) {
	handle := ticket.Handle(anyBranchID)
	type repoT struct {
		git    func(args ...string) string
		commit func(name, message string) string
		write  func(name, content string) // and stage
	}
	cases := []struct {
		name     string
		build    func(r repoT, tk *ticket.Ticket) []string
		here     bool
		branches []string
	}{
		{"nothing names it", func(r repoT, tk *ticket.Ticket) []string { return nil }, false, nil},
		{"jaira's snapshot branch lists it", func(r repoT, tk *ticket.Ticket) []string {
			r.git("checkout", "-q", "-b", "jaira/board")
			r.commit("board/"+anyBranchID+".md", "board: 1 ticket(s), +1\n\nadded   "+anyBranchID)
			r.git("checkout", "-q", "master")
			return nil
		}, false, nil},
		{"branch of another ticket", func(r repoT, tk *ticket.Ticket) []string {
			r.git("checkout", "-q", "-b", "feat/other")
			a := r.commit("a", "feat("+handle+"): a")
			r.commit("b", "feat(ZZZZZ9): b")
			c := r.commit("c", "fix(ZZZZZ9, "+handle+"): both")
			r.git("checkout", "-q", "master")
			return []string{a, c}
		}, false, []string{"feat/other"}},
		{"only a remote branch", func(r repoT, tk *ticket.Ticket) []string {
			r.git("checkout", "-q", "-b", "tmp")
			a := r.commit("a", "feat("+handle+"): a")
			r.git("update-ref", "refs/remotes/origin/feat/other", a)
			r.git("symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/feat/other")
			r.git("checkout", "-q", "master")
			r.git("branch", "-q", "-D", "tmp")
			return []string{a}
		}, false, []string{"origin/feat/other"}},
		{"local and remote of one branch, another cut from its middle", func(r repoT, tk *ticket.Ticket) []string {
			r.git("checkout", "-q", "-b", "feat/other")
			a := r.commit("a", "feat("+handle+"): a")
			r.git("branch", "feat/cut")
			b := r.commit("b", "feat("+handle+"): b")
			r.git("update-ref", "refs/remotes/origin/feat/other", b)
			r.git("checkout", "-q", "feat/cut")
			r.commit("z", "feat(ZZZZZ9): newest tip")
			r.git("checkout", "-q", "master")
			return []string{a, b}
		}, false, []string{"feat/other"}},
		{"two branches", func(r repoT, tk *ticket.Ticket) []string {
			r.git("checkout", "-q", "-b", "feat/one")
			a := r.commit("a", "feat("+handle+"): a")
			r.git("checkout", "-q", "-b", "feat/two", "master")
			b := r.commit("b", "feat("+handle+"): b")
			r.git("checkout", "-q", "master")
			return []string{a, b}
		}, false, []string{"feat/two", "feat/one"}},
		{"part here, part on a branch", func(r repoT, tk *ticket.Ticket) []string {
			a := r.commit("a", "feat("+handle+"): a")
			r.git("checkout", "-q", "-b", "feat/other")
			b := r.commit("b", "fix("+handle+"): b")
			r.git("checkout", "-q", "master")
			return []string{a, b}
		}, true, []string{"feat/other"}},
		{"rebased copy here", func(r repoT, tk *ticket.Ticket) []string {
			r.git("checkout", "-q", "-b", "feat/other")
			r.commit("a", "feat("+handle+"): a")
			r.git("checkout", "-q", "master")
			r.commit("m", "unrelated")
			r.git("cherry-pick", "feat/other")
			return []string{r.git("rev-parse", "HEAD")}
		}, true, nil},
		{"rebased copy on a second branch, the old one recorded", func(r repoT, tk *ticket.Ticket) []string {
			r.git("checkout", "-q", "-b", "feat/old")
			tk.Commits = []string{r.commit("a", "feat("+handle+"): a")}
			r.git("checkout", "-q", "-b", "feat/new", "master")
			r.commit("m", "unrelated")
			r.git("cherry-pick", "feat/old")
			r.git("checkout", "-q", "master")
			return []string{r.git("rev-parse", "feat/new")}
		}, false, []string{"feat/new"}},
		{"a merge of the branch", func(r repoT, tk *ticket.Ticket) []string {
			r.git("checkout", "-q", "-b", "feat/other")
			a := r.commit("a", "feat("+handle+"): a")
			r.git("checkout", "-q", "-b", "round", "master")
			r.git("merge", "-q", "--no-ff", "-m", "Merge: feat("+handle+"): a", "feat/other")
			r.git("branch", "-q", "-D", "feat/other")
			r.git("checkout", "-q", "master")
			return []string{a}
		}, false, []string{"round"}},
		{"named in passing", func(r repoT, tk *ticket.Ticket) []string {
			r.git("checkout", "-q", "-b", "feat/other")
			r.commit("a", "feat(ZZZZZ9): undo what "+handle+" did")
			r.commit("b", "feat(ZZZZZ9): b\n\nfollows "+handle)
			c := r.commit("c", "a subject without a ticket\n\nfor "+handle)
			r.git("checkout", "-q", "master")
			return []string{c}
		}, false, []string{"feat/other"}},
		{"two of one second and subject, one of them copied", func(r repoT, tk *ticket.Ticket) []string {
			r.git("checkout", "-q", "-b", "feat/old")
			r.commit("a", "feat("+handle+"): a")
			r.write("b", "b\n")
			r.git("commit", "-q", "-C", "HEAD")
			second := r.git("rev-parse", "HEAD")
			r.git("checkout", "-q", "-b", "feat/new", "master")
			r.commit("m", "unrelated")
			r.git("cherry-pick", "feat/old~1")
			r.git("checkout", "-q", "master")
			return []string{second, r.git("rev-parse", "feat/new")}
		}, false, []string{"feat/new", "feat/old"}},
		{"the same second and subject on two branches", func(r repoT, tk *ticket.Ticket) []string {
			r.git("checkout", "-q", "-b", "feat/one")
			a := r.commit("a", "feat("+handle+"): a")
			r.git("checkout", "-q", "-b", "feat/two", "master")
			r.write("b", "b\n")
			r.git("commit", "-q", "-C", "feat/one")
			r.git("checkout", "-q", "master")
			return []string{a, r.git("rev-parse", "feat/two")}
		}, false, []string{"feat/two", "feat/one"}},
		{"one line added at two places in one second, on one branch and on two", func(r repoT, tk *ticket.Ticket) []string {
			r.write("f", "1\n2\n3\n4\n5\n6\n7\n8\n9\n")
			r.git("commit", "-q", "-m", "f")
			r.git("checkout", "-q", "-b", "feat/one")
			r.write("f", "x\n1\n2\n3\n4\n5\n6\n7\n8\n9\n")
			r.git("commit", "-q", "-m", "feat("+handle+"): a", "--date", "2026-01-01T10:00:00Z")
			a := r.git("rev-parse", "HEAD")
			r.write("f", "x\n1\n2\n3\n4\n5\n6\n7\n8\n9\nx\n")
			r.git("commit", "-q", "-C", "HEAD")
			b := r.git("rev-parse", "HEAD")
			r.git("checkout", "-q", "-b", "feat/two", "master")
			r.write("f", "1\n2\n3\n4\nx\n5\n6\n7\n8\n9\n")
			r.git("commit", "-q", "-C", "feat/one")
			c := r.git("rev-parse", "HEAD")
			r.git("checkout", "-q", "master")
			return []string{a, b, c}
		}, false, []string{"feat/two", "feat/one"}},
		{"a copy whose lines moved", func(r repoT, tk *ticket.Ticket) []string {
			r.write("f", "1\n2\n3\n4\n5\n6\n7\n8\n")
			r.git("commit", "-q", "-m", "f")
			r.git("checkout", "-q", "-b", "feat/old")
			r.write("f", "1\n2\n3\n4\n5\n6\n7\nnew\n")
			r.git("commit", "-q", "-m", "feat("+handle+"): a")
			r.git("checkout", "-q", "master")
			r.write("f", "0\n0\n1\n2\n3\n4\n5\n6\n7\n8\n")
			r.git("commit", "-q", "-m", "g")
			r.git("cherry-pick", "feat/old")
			return []string{r.git("rev-parse", "HEAD")}
		}, true, nil},
		{"theirs by full id, and by a ticket file only that branch has", func(r repoT, tk *ticket.Ticket) []string {
			r.git("checkout", "-q", "-b", "feat/other")
			r.commit("a", "feat(01KZTT3XZ2YQBX93TTSRZZZZZ9): a\n\nlike "+handle)
			r.commit(".jaira/tickets/01KZTT3XZ2YQBX93TTSRYYYYY8-t.md", "feat(YYYYY8): b\n\nlike "+handle)
			r.commit("c", "feat(XXXXX7): c\n\nlike "+handle)
			r.commit(".jaira/tickets/01KZTT3XZ2YQBX93TTSRXXXXX7-t.md", "the ticket file comes later")
			r.git("checkout", "-q", "master")
			return nil
		}, false, nil},
		{"scopes that claim it for nobody else", func(r repoT, tk *ticket.Ticket) []string {
			var want []string
			for _, subject := range []string{
				"docs(README): a\n\nfor " + handle,
				"fix(SHA256): b\n\nfor " + handle,
				"fix(ZZZZZ9, " + strings.ToLower(handle) + "): small letters",
				"fix(ZZZZZ9," + anyBranchID + "): full id",
			} {
				want = append(want, r.commit(fmt.Sprintf("f%d", len(want)), subject))
			}
			r.commit("z", "fix(zzzzz9): theirs\n\nlike "+handle)
			return want
		}, true, nil},
		{"full id on a branch", func(r repoT, tk *ticket.Ticket) []string {
			r.git("checkout", "-q", "-b", "feat/other")
			a := r.commit("a", "feat("+anyBranchID+"): a")
			r.git("checkout", "-q", "master")
			return []string{a}
		}, false, []string{"feat/other"}},
		{"recorded, abbreviated, and one git cannot show", func(r repoT, tk *ticket.Ticket) []string {
			a := r.commit("a", "feat("+handle+"): a")
			b := r.commit("b", "names nothing")
			gone := strings.Repeat("0123456789", 4)
			tk.Commits = []string{a[:12], strings.ToUpper(b[:12]), gone, "api@" + gone}
			return []string{a, b, gone, "api@" + gone}
		}, true, nil},
		{"a newer copy on a branch of the older of two here", func(r repoT, tk *ticket.Ticket) []string {
			a := r.commit("a", "feat("+handle+"): a")
			b := r.commit("b", "feat("+handle+"): b")
			r.git("checkout", "-q", "-b", "release/1", "master~2")
			r.git("cherry-pick", a)
			r.git("checkout", "-q", "master")
			return []string{a, b}
		}, true, nil},
		{"a file named HEAD", func(r repoT, tk *ticket.Ticket) []string {
			a := r.commit("HEAD", "feat("+handle+"): a")
			return []string{a}
		}, true, nil},
		{"an id written in small letters", func(r repoT, tk *ticket.Ticket) []string {
			tk.ID = strings.ToLower(tk.ID)
			r.git("update-ref", "refs/jaira/tickets/"+anyBranchID, "HEAD")
			return []string{r.commit("a", "feat("+handle+"): a")}
		}, true, nil},
		{"HEAD without a commit", func(r repoT, tk *ticket.Ticket) []string {
			a := r.commit("a", "feat("+handle+"): a")
			r.git("checkout", "-q", "--orphan", "fresh")
			return []string{a}
		}, false, []string{"master"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir, repo := fixtureRepo(t)
			when := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
			r := repoT{
				git: func(args ...string) string {
					t.Helper()
					// Each call has its own committer time: the order never rests on a tie.
					when = when.Add(time.Hour)
					cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
					cmd.Env = append(os.Environ(), "GIT_COMMITTER_DATE="+when.Format(time.RFC3339))
					out, err := cmd.CombinedOutput()
					if err != nil {
						t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
					}
					return strings.TrimSpace(string(out))
				},
				commit: func(name, message string) string {
					t.Helper()
					when = when.Add(time.Hour)
					return fixtureCommit(t, dir, map[string]string{name: name + "\n"}, message, when)
				},
			}
			r.write = func(name, content string) {
				t.Helper()
				if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
				r.git("add", name)
			}
			r.commit("base", "base")
			r.git("branch", "-M", "master")
			r.git("update-ref", "refs/jaira/tickets/01KZTT3XZ2YQBX93TTSRZZZZZ9", "HEAD") // the other ticket of this board
			tk := &ticket.Ticket{ID: anyBranchID}
			want := c.build(r, tk)
			got, err := repo.CommitsOnAnyBranch(tk)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got.SHAs, want) || got.Here != c.here || !slices.Equal(got.Branches, c.branches) {
				t.Errorf("got %+v, want %v here=%v branches=%v", got, want, c.here, c.branches)
			}
		})
	}
}

// The commits of a rebased branch share one second; they still come back in the
// order they were made, every time.
func TestCommitsOnAnyBranchKeepsTheOrderOfOneSecond(t *testing.T) {
	dir, repo := fixtureRepo(t)
	when := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	base := fixtureCommit(t, dir, map[string]string{"base": "x"}, "base", when)
	var want []string
	for _, n := range []string{"a", "b", "c", "d", "e", "f"} {
		want = append(want, fixtureCommit(t, dir, map[string]string{n: n}, "feat("+ticket.Handle(anyBranchID)+"): "+n, when.Add(time.Hour)))
	}
	// All on HEAD, half of them on a branch on top of HEAD, all on another branch.
	for where, next := range []string{want[2], base, base} {
		if got, err := repo.CommitsOnAnyBranch(&ticket.Ticket{ID: anyBranchID}); err != nil || !slices.Equal(got.SHAs, want) {
			t.Errorf("round %d: got %v, %v, want %v", where, got.SHAs, err, want)
		}
		if out, err := exec.Command("git", "-C", dir, "checkout", "-q", "-B", "here", next).CombinedOutput(); err != nil {
			t.Fatalf("checkout: %v\n%s", err, out)
		}
	}
}

// What is written onto a ticket stays what HEAD reaches: CommitsForTicket does
// not see a branch that is not checked out, and CommitsOnAnyBranch does.
func TestCommitsForTicketStaysOnHEAD(t *testing.T) {
	dir, repo := fixtureRepo(t)
	when := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	base := fixtureCommit(t, dir, map[string]string{"base": "x"}, "base", when)
	away := fixtureCommit(t, dir, map[string]string{"a": "a"}, "feat("+ticket.Handle(anyBranchID)+"): a", when.Add(time.Hour))
	if out, err := exec.Command("git", "-C", dir, "checkout", "-q", "-b", "here", base).CombinedOutput(); err != nil {
		t.Fatalf("checkout: %v\n%s", err, out)
	}
	if shas, err := repo.CommitsForTicket("", anyBranchID); err != nil || len(shas) != 0 {
		t.Errorf("CommitsForTicket = %v, %v, want nothing from another branch", shas, err)
	}
	if got, err := repo.CommitsOnAnyBranch(&ticket.Ticket{ID: anyBranchID}); err != nil || !slices.Equal(got.SHAs, []string{away}) {
		t.Errorf("CommitsOnAnyBranch = %+v, %v, want %s", got, err, away)
	}
}
