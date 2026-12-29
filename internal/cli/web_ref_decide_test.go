package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/gate"
	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/move"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// A ticket that waits for a person is decided from the page wherever its file
// lies: here, on its ref alone, or in a file older than the ref.
type decidable struct {
	t          *testing.T
	ada, grace string
	id, h      string
	bare       string
	place      string
	// path is ada's old file, "" where she has none; old is what it held.
	path string
	old  []byte
	b    *writeBoard
}

const asked = "which one?"

// newDecidable is a ticket in lane ("signoff", "human" or any other), assigned
// to assignee, that reaches ada at place: "ref", "behind" or "file". grace does
// the work, so ada gets no file unless place says so.
func newDecidable(t *testing.T, place, inLane, assignee string, commit bool) *decidable {
	t.Helper()
	ada, grace := twoBoards(t)
	d := &decidable{t: t, ada: ada, grace: grace, place: place}
	d.id = createTicket(t, ada, "Decide me", "--assignee", "grace")
	d.h = ticket.Handle(d.id)
	d.bare = strings.TrimSpace(gitOut(t, ada, "remote", "get-url", "origin"))
	first := gitOut(t, ada, "show", gitref.RefName(d.id)+":"+d.id+".md")
	run := func(args ...string) {
		if out, err := runAndSend(t, grace, args...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	t.Setenv("JAIRA_USER", "grace")
	run("pull", d.id)
	run("dod", d.id, "1", "--done", "--proof", "x")
	args := []string{"move", d.id, "--to", inLane, "--force", "--what", "w", "--why", "y", "--resolves", "r"}
	if inLane == "human" {
		args = append(args, "--question", asked)
	}
	run(args...)
	run("set", d.id, "assignee="+assignee)
	t.Setenv("JAIRA_USER", "")
	if commit {
		gitRun(t, ada, "commit", "--quiet", "--allow-empty", "-m", "feat("+d.h+"): x")
	}
	if out, err := runCLI(t, ada, "fetch"); err != nil {
		t.Fatalf("fetch: %v\n%s", err, out)
	}
	switch place {
	case "behind":
		d.path = filepath.Join(ada, ".jaira", "tickets", ticket.Filename(d.id, "Decide me"))
		if err := os.MkdirAll(filepath.Dir(d.path), 0o755); err != nil {
			t.Fatal(err)
		}
		// A hand edit nobody sent: it has to survive the decision byte for byte.
		old := strings.Replace(first+"\n", "\n# Decide me\n", "\n# Decide me\n\nmy hand edit\n", 1)
		d.old = regexp.MustCompile(`(?m)^updated-at: .*$`).ReplaceAll([]byte(old), []byte("updated-at: 2026-09-10T08:00:00Z"))
		if err := os.WriteFile(d.path, d.old, 0o644); err != nil {
			t.Fatal(err)
		}
	case "file":
		if out, err := runAndSend(t, ada, "pull", d.id, "--steal"); err != nil {
			t.Fatalf("pull: %v\n%s", err, out)
		}
	}
	d.b = hubOver(t, ada)
	return d
}

// arrive sends what waits here: a write on an old file is made on the file and
// queued, as any file's.
func (d *decidable) arrive() {
	if d.place == "behind" {
		_ = webSrc(d.t, d.ada).push()
	}
}

func (d *decidable) sha() string {
	d.arrive()
	return gitOut(d.t, d.bare, "rev-parse", gitref.RefName(d.id))
}

func (d *decidable) shown() map[string]any { return d.b.want(200, "GET", "/"+d.id, ``) }

// untouched says ada's checkout has the files it had, holding what they held.
func (d *decidable) untouched() {
	d.t.Helper()
	files := ticketFiles(d.t, d.ada)
	if d.path == "" {
		if len(files) != 0 {
			d.t.Errorf("files %v; a decision on a ref brings none", files)
		}
		return
	}
	if len(files) != 1 {
		d.t.Errorf("files %v", files)
	}
	if now, _ := os.ReadFile(d.path); string(now) != string(d.old) {
		d.t.Errorf("the old file was written:\n%s", now)
	}
}

// written says a write made no file where there was none, and brought an old one
// up to a state of the ref with a copy of what only it held. A write after that
// one leaves the file, a mere copy by then, as it is.
func (d *decidable) written() {
	d.t.Helper()
	if d.path == "" {
		d.untouched()
		return
	}
	files := ticketFiles(d.t, d.ada)
	if len(files) != 1 {
		d.t.Fatalf("files %v", files)
	}
	now, _ := os.ReadFile(files[0])
	onRef := d.onRef()
	had := func(sha string) bool {
		return strings.TrimSpace(gitOut(d.t, d.bare, "show", sha+":"+d.id+".md")) == strings.TrimSpace(string(now))
	}
	if !slices.ContainsFunc(strings.Fields(gitOut(d.t, d.bare, "rev-list", gitref.RefName(d.id))), had) {
		d.t.Errorf("the file:\n%s\nthe ref:\n%s", now, onRef)
	}
	if kept := d.kept(); !slices.Contains(kept, string(d.old)) {
		d.t.Errorf("no copy of the old file among %q", kept)
	}
}

// decision is one press of the page: the path and body it sends.
func (d *decidable) decision(name string) (path, body string) {
	now := d.shown()
	v := quote(now["version"].(string))
	switch name {
	case "accept":
		return "/" + d.id + "/move", `{"to":"done","from":"signoff","shown":"","version":` + v + `}`
	case "give back":
		return "/" + d.id + "/move", `{"to":"in-progress","from":"signoff","shown":"","note":"still open","version":` + v + `}`
	case "answer":
		return "/" + d.id + "/move", `{"to":"in-progress","from":"human","note":"this one","answers":` + quote(asked) + `,"version":` + v + `}`
	case "answer stays":
		return "/" + d.id + "/notes", `{"text":"this one","from":"human","answers":` + quote(asked) + `,"version":` + v + `}`
	}
	panic(name)
}

var decisions = []struct{ name, from, to, note string }{
	{"accept", "signoff", "done", ""},
	{"give back", "signoff", "in-progress", "still open"},
	{"answer", "human", "in-progress", "this one"},
	{"answer stays", "human", "human", "this one"},
}

func TestWebDecidesATicketWithoutACurrentFile(t *testing.T) {
	assignees := []string{"ada", "grace", ""}
	n := 0
	for _, place := range []string{"ref", "behind"} {
		for _, c := range decisions {
			assignee := assignees[n%len(assignees)]
			n++
			t.Run(fmt.Sprintf("%s/%s/assignee %q", place, c.name, assignee), func(t *testing.T) {
				d := newDecidable(t, place, c.from, assignee, c.to == "done")
				var moves []string
				was := move.Moved
				move.Moved = func(_ *ticket.Store, tk *ticket.Ticket, from string, _ *lane.Set) {
					moves = append(moves, from+">"+tk.Status)
				}
				t.Cleanup(func() { move.Moved = was })
				heard := hookLog(t)
				before := d.sha()
				path, body := d.decision(c.name)
				d.b.want(200, "POST", path, body)
				after := d.sha()
				if after == before {
					t.Fatal("the ref was not written")
				}
				got := d.shown()
				if got["status"] != c.to || got["assignee"] != assignee || got["updated_by"] != "ada" {
					t.Errorf("status %v, assignee %v, by %v", got["status"], got["assignee"], got["updated_by"])
				}
				if c.note != "" && strings.Count(got["body"].(string), c.note) != 1 {
					t.Errorf("note %q in\n%s", c.note, got["body"])
				}
				if c.from == "human" && got["question"] != "" {
					t.Errorf("question %q is still open", got["question"])
				}
				if c.name == "accept" && !strings.Contains(fmt.Sprint(got["commits"]), strings.TrimSpace(gitOut(t, d.ada, "rev-parse", "HEAD"))) {
					t.Errorf("commits %v", got["commits"])
				}
				want := []string{c.from + ">" + c.to}
				if c.from == c.to {
					want = nil
				}
				if !slices.Equal(moves, want) {
					t.Errorf("moves told: %v, want %v", moves, want)
				}
				hooked := ""
				if c.from != c.to {
					hooked = "move " + d.id + " " + c.to + " ada\n"
				}
				if got := heard(); got != hooked {
					t.Errorf("hook log %q, want %q", got, hooked)
				}
				d.written()

				// The same press again, its answer lost: nothing twice.
				code, ans := d.b.call("POST", path, body)
				if code != 409 || d.sha() != after || len(moves) != len(want) {
					t.Errorf("pressed again: %d %v, ref moved %v, told %v", code, ans, d.sha() != after, moves)
				}
				if got := heard(); got != hooked {
					t.Errorf("hook ran for a refused press: %q", got)
				}
				d.written()
			})
		}
	}
}

// halfFailure is what happens to a ticket after the page read it, and the answer
// to the write pressed then.
type halfFailure struct {
	name      string
	code      int
	says      string
	meanwhile func(d *decidable)
}

var halfFailures = []halfFailure{
	{"push denied", 409, "you may only read here", func(d *decidable) { denyPushes(d.t, d.ada) }},
	{"offline", 500, "nothing was written", func(d *decidable) { gitRun(d.t, d.ada, "remote", "set-url", "origin", d.bare+"-gone") }},
	{"ref gone", 404, "no longer on the remote", func(d *decidable) { gitRun(d.t, d.bare, "update-ref", "-d", gitref.RefName(d.id)) }},
	{"rejected", 409, "rejected", func(d *decidable) {
		if out, err := runAndSend(d.t, d.grace, "reject", d.id, "--why", "no", "--force"); err != nil {
			d.t.Fatalf("%v\n%s", err, out)
		}
		if out, err := runCLI(d.t, d.ada, "fetch"); err != nil {
			d.t.Fatalf("%v\n%s", err, out)
		}
	}},
}

// waits says a failed push is no refusal: a write on an old file is on the file
// and waits, see TestWebWriteOnAnOldFileWaits.
func waits(place, failure string) bool {
	return place == "behind" && (failure == "push denied" || failure == "lost race" || failure == "offline")
}

// Whatever refuses or fails a decision leaves the ref and the file as they were
// and says why.
func TestWebDecisionThatCannotBeWrittenWritesNothing(t *testing.T) {
	for _, place := range []string{"ref", "behind"} {
		for _, c := range append([]halfFailure{
			// No commit names the ticket: the gate's own words.
			{"gate", 409, "commit", nil},
			{"written meanwhile", 409, "read it again", func(d *decidable) {
				if out, err := runAndSend(d.t, d.grace, "note", d.id, "wait"); err != nil {
					d.t.Fatalf("%v\n%s", err, out)
				}
			}},
		}, halfFailures...) {
			if waits(place, c.name) {
				continue
			}
			t.Run(place+"/"+c.name, func(t *testing.T) {
				d := newDecidable(t, place, "signoff", "grace", c.name != "gate")
				path, body := d.decision("accept")
				if c.meanwhile != nil {
					c.meanwhile(d)
				}
				before := ""
				if c.name != "ref gone" {
					before = d.sha()
				}
				code, ans := d.b.call("POST", path, body)
				said := fmt.Sprint(ans["error"], ans["refused"])
				if code != c.code || !strings.Contains(said, c.says) {
					t.Errorf("%d %s; want %d with %q", code, said, c.code, c.says)
				}
				if before != "" && d.sha() != before {
					t.Error("the ref was written")
				}
				d.untouched()
			})
		}
	}
}

// The commits of a ticket worked elsewhere are read in its own worktree; with
// none, the refusal names the branch that holds them.
func TestWebAcceptReadsTheTicketsOwnWorktree(t *testing.T) {
	for _, place := range []string{"ref", "behind"} {
		t.Run(place, func(t *testing.T) {
			d := newDecidable(t, place, "signoff", "ada", false)
			branch := "feat/" + strings.ToLower(d.h)
			gitRun(t, d.ada, "commit", "--quiet", "--allow-empty", "-m", "base")
			gitRun(t, d.ada, "branch", branch)
			tree := filepath.Join(t.TempDir(), "own")
			gitRun(t, d.ada, "worktree", "add", "--quiet", tree, branch)
			gitRun(t, tree, "commit", "--quiet", "--allow-empty", "-m", "feat("+d.h+"): work")
			sha := strings.TrimSpace(gitOut(t, tree, "rev-parse", "HEAD"))
			gitRun(t, d.ada, "worktree", "remove", "--force", tree)

			before := d.sha()
			path, body := d.decision("accept")
			ans := d.b.want(409, "POST", path, body)
			if !strings.Contains(fmt.Sprint(ans["refused"]), branch) || d.sha() != before {
				t.Errorf("without a worktree: %v", ans["refused"])
			}
			d.untouched()

			gitRun(t, d.ada, "worktree", "add", "--quiet", tree, branch)
			path, body = d.decision("accept")
			d.b.want(200, "POST", path, body)
			if got := d.shown(); got["status"] != "done" || !strings.Contains(fmt.Sprint(got["commits"]), sha) {
				t.Errorf("status %v, commits %v, want %s", got["status"], got["commits"], sha)
			}
			d.written()
		})
	}
}

// A worktree that cannot be read, still registered in git, counts as none:
// commits and hunt are looked up as without it.
func TestWebDecidesBesideAWorktreeThatCannotBeRead(t *testing.T) {
	for _, place := range []string{"ref", "behind"} {
		for _, broken := range []string{"deleted", "no repository"} {
			for _, merged := range []bool{true, false} {
				for _, press := range []string{"accept", "reject"} {
					t.Run(fmt.Sprintf("%s/%s/merged %v/%s", place, broken, merged, press), func(t *testing.T) {
						d := newDecidable(t, place, "signoff", "ada", false)
						branch := "feat/" + strings.ToLower(d.h)
						gitRun(t, d.ada, "commit", "--quiet", "--allow-empty", "-m", "base")
						tree := filepath.Join(t.TempDir(), "own")
						gitRun(t, d.ada, "worktree", "add", "--quiet", "-b", branch, tree)
						if err := os.WriteFile(filepath.Join(tree, "code.go"), []byte("package x\n"), 0o644); err != nil {
							t.Fatal(err)
						}
						gitRun(t, tree, "add", "code.go")
						gitRun(t, tree, "commit", "--quiet", "-m", "feat("+d.h+"): work")
						sha := strings.TrimSpace(gitOut(t, tree, "rev-parse", "HEAD"))
						if merged {
							gitRun(t, d.ada, "merge", "--quiet", "--ff-only", branch)
						}
						gone := tree
						if broken == "no repository" {
							gone = filepath.Join(tree, ".git")
						}
						if err := os.RemoveAll(gone); err != nil {
							t.Fatal(err)
						}
						w := webSrc(t, d.ada)
						tk, err := w.s.Load(d.id)
						if err != nil {
							t.Fatal(err)
						}
						if hunt := w.inOwnTree(gate.Env{}, nil).Hunt(tk); hunt.CodeChanged != merged {
							t.Errorf("hunt %+v", hunt)
						}

						before := d.sha()
						if press == "reject" {
							d.b.want(200, "POST", "/"+d.id+"/reject", `{"why":"no","from":"signoff","version":`+quote(d.shown()["version"].(string))+`}`)
							on := d.onRef()
							if !strings.Contains(on, "rejected-kind: wontfix") || strings.Contains(on, sha) != merged {
								t.Errorf("merged %v, sha %s:\n%s", merged, sha, on)
							}
						} else if path, body := d.decision("accept"); merged {
							d.b.want(200, "POST", path, body)
							if got := d.shown(); got["status"] != "done" || !strings.Contains(fmt.Sprint(got["commits"]), sha) {
								t.Errorf("status %v, commits %v, want %s", got["status"], got["commits"], sha)
							}
						} else {
							ans := d.b.want(409, "POST", path, body)
							if !strings.Contains(fmt.Sprint(ans["refused"]), branch) || d.sha() != before {
								t.Errorf("%v", ans["refused"])
							}
						}
						switch {
						case press == "reject":
							d.gone()
						case merged:
							d.written()
						default:
							d.untouched()
						}
					})
				}
			}
		}
	}
}

// onlyOnRemote pushes the ticket's branch and takes it off this clone.
func onlyOnRemote(t *testing.T, d *decidable, tree string) {
	gitRun(t, tree, "push", "--quiet", "origin", "HEAD")
	gitRun(t, d.ada, "worktree", "remove", "--force", tree)
	gitRun(t, d.ada, "branch", "-D", "feat/"+strings.ToLower(d.h))
}

// mergeNaming merges the ticket's branch into the served checkout with a merge
// commit that names the ticket.
func mergeNaming(t *testing.T, d *decidable) {
	branch := "feat/" + strings.ToLower(d.h)
	gitRun(t, d.ada, "merge", "--quiet", "--no-ff", "-m", "merge: "+branch+" into the milestone", branch)
}

// The hunt is owed by every checkout that holds ticket work no other one has:
// the served one, each readable worktree of the ticket and the remote-tracking
// branches.
func TestWebHuntGateOverEveryPlaceOfTheTicket(t *testing.T) {
	for _, place := range places {
		for _, c := range []struct {
			name string
			code int
			// work commits in the served checkout and the ticket's tree; hunt
			// notes a hunt at the head of dir.
			work func(t *testing.T, d *decidable, tree string, commit, merge func(string), hunt func(string))
		}{
			{"stale tree, later unhunted fix served", 409, func(_ *testing.T, d *decidable, tree string, commit, merge func(string), hunt func(string)) {
				commit(tree)
				hunt(tree)
				merge(tree)
				commit(d.ada)
			}},
			{"hunted served, tree behind it", 200, func(_ *testing.T, d *decidable, tree string, commit, merge func(string), hunt func(string)) {
				commit(tree)
				merge(tree)
				commit(d.ada)
				hunt(d.ada)
			}},
			{"deleted tree beside a second with unhunted code", 409, func(t *testing.T, d *decidable, tree string, commit, _ func(string), _ func(string)) {
				second := filepath.Join(t.TempDir(), "second")
				gitRun(t, d.ada, "worktree", "add", "--quiet", "-b", "review/feat/"+strings.ToLower(d.h), second)
				commit(second)
				if err := os.RemoveAll(tree); err != nil {
					t.Fatal(err)
				}
			}},
			{"partly merged, more hunted work on the branch", 200, func(_ *testing.T, _ *decidable, tree string, commit, merge func(string), hunt func(string)) {
				commit(tree)
				merge(tree)
				commit(tree)
				hunt(tree)
			}},
			{"named merge, then a hunted fix on the branch", 200, func(t *testing.T, d *decidable, tree string, commit, _ func(string), hunt func(string)) {
				commit(tree)
				hunt(tree)
				mergeNaming(t, d)
				commit(tree)
				hunt(tree)
			}},
			{"named merge, then an unhunted fix on the branch", 409, func(t *testing.T, d *decidable, tree string, commit, _ func(string), hunt func(string)) {
				commit(tree)
				hunt(tree)
				mergeNaming(t, d)
				commit(tree)
			}},
			{"tree without the ticket file, unhunted", 409, func(_ *testing.T, _ *decidable, tree string, commit, _ func(string), _ func(string)) {
				commit(tree)
			}},
			{"tree hunted at its head", 200, func(_ *testing.T, _ *decidable, tree string, commit, _ func(string), hunt func(string)) {
				commit(tree)
				hunt(tree)
			}},
			{"deleted tree, merged, unhunted", 409, func(t *testing.T, _ *decidable, tree string, commit, merge func(string), _ func(string)) {
				commit(tree)
				merge(tree)
				if err := os.RemoveAll(tree); err != nil {
					t.Fatal(err)
				}
			}},
			// The branch is in no place: there is no code to hunt.
			{"deleted tree, branch only", 200, func(t *testing.T, _ *decidable, tree string, commit, _ func(string), _ func(string)) {
				commit(tree)
				if err := os.RemoveAll(tree); err != nil {
					t.Fatal(err)
				}
			}},
			{"unhunted code only on the remote", 409, func(t *testing.T, d *decidable, tree string, commit, _ func(string), _ func(string)) {
				commit(tree)
				onlyOnRemote(t, d, tree)
			}},
			{"hunted code only on the remote", 200, func(t *testing.T, d *decidable, tree string, commit, _ func(string), hunt func(string)) {
				commit(tree)
				hunt(tree)
				onlyOnRemote(t, d, tree)
			}},
			{"rebased, hunted and not pushed, the old copy on the remote", 200, func(t *testing.T, d *decidable, tree string, commit, _ func(string), hunt func(string)) {
				commit(tree)
				gitRun(t, tree, "push", "--quiet", "origin", "HEAD")
				gitRun(t, d.ada, "commit", "--quiet", "--allow-empty", "-m", "moved on")
				gitRun(t, tree, "rebase", "--quiet", strings.TrimSpace(gitOut(t, d.ada, "rev-parse", "HEAD")))
				hunt(tree)
			}},
			{"pushed, amended, hunted and not pushed", 409, func(t *testing.T, _ *decidable, tree string, commit, _ func(string), hunt func(string)) {
				commit(tree)
				gitRun(t, tree, "push", "--quiet", "origin", "HEAD")
				if err := os.WriteFile(filepath.Join(tree, "code.go"), []byte("package x // amended\n"), 0o644); err != nil {
					t.Fatal(err)
				}
				gitRun(t, tree, "commit", "--quiet", "--all", "--amend", "--no-edit")
				hunt(tree)
			}},
		} {
			t.Run(place+"/"+c.name, func(t *testing.T) {
				d := newDecidable(t, place, "review", "grace", false)
				grace := func(args ...string) {
					t.Setenv("JAIRA_USER", "grace")
					if out, err := runAndSend(t, d.grace, args...); err != nil {
						t.Fatalf("%v: %v\n%s", args, err, out)
					}
					t.Setenv("JAIRA_USER", "")
				}
				ada := func(args ...string) {
					if out, err := runCLI(t, d.ada, args...); err != nil {
						t.Fatalf("%v: %v\n%s", args, err, out)
					}
				}
				// A current file is written here, by ada who holds it.
				writer := grace
				if place == "file" {
					writer = ada
				}
				writer("set", d.id, "review-summary=s", "review-gaps=none", "review-verdict=accept", "review-check=c")
				writer("set", d.id, "assignee=ada")
				ada("fetch")
				ada("lanes", "add", "testing")
				branch := "feat/" + strings.ToLower(d.h)
				gitRun(t, d.ada, "commit", "--quiet", "--allow-empty", "-m", "base")
				tree := filepath.Join(t.TempDir(), "own")
				gitRun(t, d.ada, "worktree", "add", "--quiet", "-b", branch, tree)
				n := 0
				commit := func(dir string) {
					n++
					if err := os.WriteFile(filepath.Join(dir, "code.go"), []byte(fmt.Sprintf("package x // %d\n", n)), 0o644); err != nil {
						t.Fatal(err)
					}
					gitRun(t, dir, "add", "code.go")
					gitRun(t, dir, "commit", "--quiet", "-m", "fix("+d.h+"): work")
				}
				merge := func(string) { gitRun(t, d.ada, "merge", "--quiet", "--ff-only", branch) }
				hunt := func(dir string) {
					writer("note", d.id, "bughunt: done at "+strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))+" - 0 findings; files: code.go")
					ada("fetch")
				}
				c.work(t, d, tree, commit, merge, hunt)

				before := d.held()
				code, ans := d.b.call("POST", "/"+d.id+"/move",
					`{"to":"signoff","from":"review","shown":"","version":`+quote(d.shown()["version"].(string))+`}`)
				if code != c.code || strings.Contains(fmt.Sprint(ans["refused"]), "needs_bughunt") != (c.code == 409) {
					t.Errorf("%d %v; want %d", code, ans, c.code)
				}
				if strings.Contains(c.name, "amended") && !strings.Contains(fmt.Sprint(ans["refused"]), "push the hunted branch, then press again") {
					t.Errorf("%v", ans["refused"])
				}
				if (d.held() != before) != (c.code == 200) {
					t.Errorf("written: %v", d.held() != before)
				}
				if place != "file" && c.code == 200 {
					d.written()
				} else if place != "file" {
					d.untouched()
				}
			})
		}
	}
}

// A file whose write lost a race holds what the ref does not: a decision is made
// on the ref's state, and the refused version stays kept. One with a write still queued that the ref has moved past decides
// nothing and says so.
func TestWebDecisionLeavesALostOrQueuedWriteAlone(t *testing.T) {
	for _, place := range []string{"queued, move", "queued, answer", "queued, reject", "lost race"} {
		t.Run(place, func(t *testing.T) {
			d := newDecidable(t, "file", "signoff", "ada", true)
			d.path = ticketFiles(t, d.ada)[0]
			run := func(dir string, args ...string) {
				if out, err := runAndSend(t, dir, args...); err != nil {
					t.Fatalf("%v: %v\n%s", args, err, out)
				}
			}
			if strings.HasPrefix(place, "queued") {
				// Offline, the write stays queued; another clone moves the
				// ticket, and ada learns of it without sending.
				gitRun(t, d.ada, "remote", "set-url", "origin", d.bare+"-gone")
				run(d.ada, "note", d.id, "mine, unsent")
				gitRun(t, d.ada, "remote", "set-url", "origin", d.bare)
				run(d.grace, "pull", d.id, "--steal")
				run(d.grace, "move", d.id, "--to", "human", "--question", asked, "--force")
				ref := gitref.RefName(d.id)
				gitRun(t, d.ada, "fetch", "--quiet", "origin", "+"+ref+":"+ref)
			} else {
				run(d.grace, "pull", d.id, "--steal")
				run(d.grace, "move", d.id, "--to", "human", "--question", asked, "--force")
				ref := gitref.RefName(d.id)
				gitRun(t, d.ada, "fetch", "--quiet", "origin", "+"+ref+":"+ref)
				// What the remote refused: the file's last write was not sent.
				raw, _ := os.ReadFile(d.path)
				if _, err := webSrc(t, d.ada).y.Box.Refuse(d.id, raw); err != nil {
					t.Fatal(err)
				}
			}
			d.old, _ = os.ReadFile(d.path)
			before := d.sha()
			if behind := d.shown()["behind-ref"] == true; !behind {
				t.Fatalf("behind %v", behind)
			}
			if place == "lost race" {
				d.b.want(200, "POST", "/"+d.id+"/notes", `{"text":"mine","from":"human"}`)
				flushRefs()
				if d.sha() == before {
					t.Error("the ref was not written")
				}
				d.written()
				return
			}
			path, body := "/move", `{"to":"done","from":"signoff"}`
			if place == "queued, answer" {
				path, body = "/notes", `{"text":"mine","from":"signoff","answers":"which one?"}`
			}
			if place == "queued, reject" {
				path, body = "/reject", `{"why":"no","from":"signoff"}`
			}
			code, ans := d.b.call("POST", "/"+d.id+path, body)
			if code != 409 || !strings.Contains(fmt.Sprint(ans["error"]), "not been sent") {
				t.Errorf("%d %v", code, ans["error"])
			}
			// The refused request still sends what was queued, as every request
			// does; nothing of the decision is in it, and the note is not lost.
			flushRefs()
			on := gitOut(t, d.bare, "show", gitref.RefName(d.id)+":"+d.id+".md")
			now, _ := os.ReadFile(d.path)
			if !strings.Contains(on, "\nstatus: human\n") || !strings.Contains(string(now)+on, "mine, unsent") {
				t.Errorf("ref:\n%s\nfile:\n%s", on, now)
			}
		})
	}
}

// The text of Give back and an answer comes out the same in a file and on a ref.
func TestWebDecisionTextOnAFileAndOnARef(t *testing.T) {
	long := strings.Repeat("sehr lang ", 4000)
	for i, c := range []struct{ name, in string }{
		{"empty", ""},
		{"blank", " \n "},
		{"CRLF", "one\r\ntwo"},
		{"NUL", "a\x00b"},
		{"umlauts and quotes", `Jürgen says "no": it's #1`},
		{"several lines", "one\ntwo\n\nthree"},
		{"very long", long},
		{"forged heading", "x\n# Heading"},
	} {
		t.Run(c.name, func(t *testing.T) {
			var codes []int
			var notes []string
			for _, place := range []string{"file", "ref"} {
				d := newDecidable(t, place, "signoff", "ada", false)
				before := d.sha()
				code, _ := d.b.call("POST", "/"+d.id+"/move",
					`{"to":"in-progress","from":"signoff","note":`+quote(c.in)+`,"version":`+quote(d.shown()["version"].(string))+`}`)
				flushRefs()
				codes = append(codes, code)
				body := d.shown()["body"].(string)
				last := d.shown()["panel"].(map[string]any)["notes"]
				list, _ := last.([]any)
				text := ""
				if len(list) > 0 {
					text = fmt.Sprint(list[len(list)-1].(map[string]any)["text"])
				}
				notes = append(notes, text)
				if code != 200 && (d.sha() != before || d.shown()["status"] != "signoff") {
					t.Errorf("%s: refused, yet written:\n%s", place, body)
				}
			}
			if codes[0] != codes[1] || notes[0] != notes[1] {
				t.Errorf("case %d: file %d %.80q, ref %d %.80q", i, codes[0], notes[0], codes[1], notes[1])
			}
		})
	}
}

// Outside a person's lane a colleague's ticket stays theirs to move.
func TestWebMoveOfAColleaguesRefTicketIsStillRefused(t *testing.T) {
	d := newDecidable(t, "ref", "in-progress", "grace", false)
	before := d.sha()
	ans := d.b.want(409, "POST", "/"+d.id+"/move", `{"to":"review","from":"in-progress","version":`+quote(d.shown()["version"].(string))+`}`)
	if !strings.Contains(fmt.Sprint(ans["refused"]), "not_owner") || d.sha() != before {
		t.Errorf("%v", ans)
	}
	d.untouched()
}

// The page showed a current file, so its press names no version. A teammate then
// writes the ticket and the background fetch runs: nothing is decided on a state
// nobody read.
func TestWebDecisionWithoutAVersionOnATicketThatWentStale(t *testing.T) {
	for _, c := range []struct{ name, lane, path, body string }{
		{"accept", "signoff", "/move", `{"to":"done","from":"signoff","shown":""}`},
		{"give back", "signoff", "/move", `{"to":"in-progress","from":"signoff","shown":"","note":"still open"}`},
		{"answer", "human", "/move", `{"to":"in-progress","from":"human","note":"this one","answers":"which one?"}`},
		{"answer stays", "human", "/notes", `{"text":"this one","from":"human","answers":"which one?"}`},
		{"bulk move", "signoff", "bulk", ""},
		{"reject", "signoff", "/reject", `{"why":"no","from":"signoff"}`},
	} {
		for _, place := range []string{"behind", "ref"} {
			t.Run(place+"/"+c.name, func(t *testing.T) {
				d := newDecidable(t, "file", c.lane, "ada", true)
				d.path = ticketFiles(t, d.ada)[0]
				if v := d.shown(); v["behind-ref"] == true || v["on-ref-only"] == true {
					t.Fatal("the page was to show a current file")
				}
				for _, args := range [][]string{{"pull", d.id, "--steal"}, {"note", d.id, "written meanwhile"}} {
					if out, err := runAndSend(t, d.grace, args...); err != nil {
						t.Fatalf("%v: %v\n%s", args, err, out)
					}
				}
				if out, err := runCLI(t, d.ada, "fetch"); err != nil {
					t.Fatalf("fetch: %v\n%s", err, out)
				}
				if place == "ref" {
					if err := os.Remove(d.path); err != nil {
						t.Fatal(err)
					}
					d.path = ""
				} else {
					d.old, _ = os.ReadFile(d.path)
				}
				before := d.sha()
				if c.path == "bulk" {
					ans := d.b.want(200, "POST", "/move", `{"ids":[`+quote(d.id)+`],"to":"done","from":{`+quote(d.id)+`:"signoff"}}`)
					if !strings.Contains(fmt.Sprint(ans), "read it again") {
						t.Errorf("%v", ans)
					}
				} else {
					code, ans := d.b.call("POST", "/"+d.id+c.path, c.body)
					if code != 409 || !strings.Contains(fmt.Sprint(ans["error"]), "read it again") {
						t.Errorf("%d %v", code, ans)
					}
				}
				if d.sha() != before {
					t.Error("the ref was written")
				}
				d.untouched()
			})
		}
	}
}

// A file that went old under an open Reject dialog: the rejection is made on the
// version shown, and the ticket archived with it.
func TestWebRejectsATicketWhoseFileIsBehind(t *testing.T) {
	d := newDecidable(t, "behind", "signoff", "ada", true)
	v := d.shown()
	code, ans := d.b.call("POST", "/"+d.id+"/reject", `{"why":"not wanted","from":"signoff","version":`+quote(fmt.Sprint(v["version"]))+`}`)
	if code != 200 {
		t.Fatalf("%d %v", code, ans)
	}
	if ref := d.onRef(); !strings.Contains(ref, "not wanted") {
		t.Errorf("the ref carries no rejection:\n%s", ref)
	}
	d.gone()
	if files := d.filed(); len(files) != 1 {
		t.Errorf("filed %v", files)
	}
}

// A rejection on a ref records the commits as Accept does: found in the
// ticket's own worktree, in the same write as the rejection.
func TestWebRejectOnARefRecordsTheCommits(t *testing.T) {
	for _, place := range []string{"ref", "behind"} {
		t.Run(place, func(t *testing.T) {
			d := newDecidable(t, place, "signoff", "ada", false)
			branch := "feat/" + strings.ToLower(d.h)
			gitRun(t, d.ada, "commit", "--quiet", "--allow-empty", "-m", "base")
			tree := filepath.Join(t.TempDir(), "own")
			gitRun(t, d.ada, "worktree", "add", "--quiet", "-b", branch, tree)
			gitRun(t, tree, "commit", "--quiet", "--allow-empty", "-m", "feat("+d.h+"): work")
			sha := strings.TrimSpace(gitOut(t, tree, "rev-parse", "HEAD"))
			writes := func() string { return gitOut(t, d.bare, "rev-list", "--count", gitref.RefName(d.id)) }
			before := writes()

			d.b.want(200, "POST", "/"+d.id+"/reject", `{"why":"no","from":"signoff","version":`+quote(d.shown()["version"].(string))+`}`)
			on := d.onRef()
			if !strings.Contains(on, sha) || !strings.Contains(on, "rejected-kind: wontfix") {
				t.Errorf("want the rejection and %s:\n%s", sha, on)
			}
			was, _ := strconv.Atoi(strings.TrimSpace(before))
			if now, _ := strconv.Atoi(strings.TrimSpace(writes())); place == "ref" && now != was+1 {
				t.Errorf("ref writes %d -> %d, want one", was, now)
			}
			d.gone()
		})
	}
}

// A note fetches before it writes on a ref, so it may land on a state the page
// never read: the answer names the version it was applied to, and the one it left.
func TestWebNoteAnswersTheVersionItWasAppliedTo(t *testing.T) {
	for _, place := range []string{"file", "ref", "behind"} {
		t.Run(place, func(t *testing.T) {
			d := newDecidable(t, place, "human", "ada", true)
			begun := d.shown()["version"]
			// A teammate's write ada has not fetched; a current file does not fetch.
			if place != "file" {
				for _, args := range [][]string{{"pull", d.id, "--steal"}, {"note", d.id, "STOP"}} {
					if out, err := runAndSend(t, d.grace, args...); err != nil {
						t.Fatalf("%v: %v\n%s", args, err, out)
					}
				}
			}
			if d.shown()["version"] != begun {
				t.Fatal("the write was fetched before the note")
			}
			ans := d.b.want(200, "POST", "/"+d.id+"/notes", `{"text":"mine","from":"human"}`)
			noted, _ := ans["noted"].(map[string]any)
			if (noted["from"] == begun) != (place == "file") {
				t.Errorf("noted %v, begun on %v", noted, begun)
			}
			if now := d.shown()["version"]; noted["to"] != now || now == begun {
				t.Errorf("noted %v, now %v", noted, now)
			}
		})
	}
}

// hookLog sets the user's hook to one that notes each move, and reads it.
func hookLog(t *testing.T) func() string {
	t.Helper()
	log := filepath.Join(t.TempDir(), "hook.log")
	script, body := filepath.Join(t.TempDir(), "hook.sh"), "#!/bin/sh\necho \"$JAIRA_EVENT $JAIRA_TICKET $JAIRA_STATUS $JAIRA_ACTOR\" >> "+log+"\n"
	if runtime.GOOS == "windows" {
		script, body = filepath.Join(t.TempDir(), "hook.cmd"), "@>>\""+log+"\" echo %JAIRA_EVENT% %JAIRA_TICKET% %JAIRA_STATUS% %JAIRA_ACTOR%\r\n"
	}
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := settings.Save(settings.Settings{Hook: script}); err != nil {
		t.Fatal(err)
	}
	return func() string {
		raw, _ := os.ReadFile(log)
		return strings.ReplaceAll(string(raw), "\r\n", "\n")
	}
}

// theirClaim is another session claiming the ticket, and the claim on its ref.
func (d *decidable) theirClaim() {
	d.t.Setenv("JAIRA_USER", "grace")
	if out, err := runAndSend(d.t, d.grace, "claim", d.id, "--steal"); err != nil {
		d.t.Fatalf("claim: %v\n%s", err, out)
	}
	d.t.Setenv("JAIRA_USER", "")
}

func (d *decidable) onRef() string {
	d.arrive()
	return gitOut(d.t, d.bare, "show", gitref.RefName(d.id)+":"+d.id+".md")
}

func TestWebClaimsATicketWithoutACurrentFile(t *testing.T) {
	for _, place := range []string{"ref", "behind", "file"} {
		t.Run(place, func(t *testing.T) {
			d := newDecidable(t, place, "in-progress", "grace", false)
			// A pull for the "file" place takes the ticket over.
			assignee := d.shown()["assignee"]
			for _, c := range []struct{ name, claimedBy string }{{"claim", "web:ada"}, {"release", ""}} {
				was := d.shown()["version"]
				ans := d.b.want(200, "POST", "/"+d.id+"/"+c.name, ``)
				noted, _ := ans["noted"].(map[string]any)
				if noted["from"] != was || noted["to"] != ans["version"] || noted["to"] == noted["from"] {
					t.Errorf("%s: noted %v, page had %v, answer %v", c.name, noted, was, ans["version"])
				}
				got := d.shown()
				claim := got["panel"].(map[string]any)["claim"].(map[string]any)
				if claim["by"] != c.claimedBy || got["assignee"] != assignee {
					t.Errorf("%s: claim %v, assignee %v", c.name, claim, got["assignee"])
				}
				if place != "file" {
					if on := d.onRef(); strings.Contains(on, "web:ada") != (c.claimedBy != "") {
						t.Errorf("%s: on the ref:\n%s", c.name, on)
					}
					d.written()
				}
			}
		})
	}
	for _, place := range []string{"ref", "behind"} {
		for _, c := range append([]halfFailure{{"claimed meanwhile", 409, "claim", (*decidable).theirClaim}}, halfFailures...) {
			if waits(place, c.name) {
				continue
			}
			for _, press := range []string{"claim", "release"} {
				t.Run(place+"/"+press+"/"+c.name, func(t *testing.T) {
					d := newDecidable(t, place, "in-progress", "grace", false)
					c.meanwhile(d)
					before := ""
					if c.name != "ref gone" {
						before = d.sha()
					}
					code, ans := d.b.call("POST", "/"+d.id+"/"+press, ``)
					if code != c.code || !strings.Contains(fmt.Sprint(ans["error"]), c.says) {
						t.Errorf("%d %v; want %d with %q", code, ans["error"], c.code, c.says)
					}
					if before != "" && d.sha() != before {
						t.Error("the ref was written")
					}
					d.untouched()
				})
			}
		}
	}
}

// A write of ada's that waits to be sent, overtaken on the remote: a move is
// refused, a claim goes into the file and is sent with the queue.
func TestWebClaimAndMoveOnAnOvertakenQueuedWrite(t *testing.T) {
	d := newDecidable(t, "file", "in-progress", "ada", false)
	gitRun(t, d.ada, "remote", "set-url", "origin", d.bare+"-gone")
	d.b.want(200, "POST", "/"+d.id+"/notes", `{"text":"queued here"}`)
	gitRun(t, d.ada, "remote", "set-url", "origin", d.bare)
	time.Sleep(1100 * time.Millisecond) // "older than its ref" is judged by updated-at, one second
	for _, args := range [][]string{{"pull", d.id, "--steal"}, {"note", d.id, "theirs"}} {
		if out, err := runAndSend(t, d.grace, args...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	ref := gitref.RefName(d.id)
	gitRun(t, d.ada, "fetch", "--quiet", "origin", "+"+ref+":"+ref)
	w := webSrc(t, d.ada)
	res, err := w.MoveMany([]string{d.id}, web.MoveInput{To: "todo"}, nil, nil, nil)
	if err != nil || len(res) != 1 || res[0].Status != 409 || res[0].Moved {
		t.Errorf("move: %+v %v", res, err)
	}
	if _, err := w.Claim(d.id); err != nil && !errors.As(err, new(*web.RecordedError)) {
		t.Fatalf("claim: %v", err)
	}
	tk, err := w.s.Load(d.id)
	if err != nil || tk.ClaimedBy != "web:ada" || !strings.Contains(tk.Doc().String(), "queued here") {
		t.Errorf("%v: claimed by %q", err, tk.ClaimedBy)
	}
}

// Taking a card up claims it for the person on the page when it is nobody's; a
// decision keeps the assignee. Gates and refusals are those of a file.
func TestWebMovesACardWithoutACurrentFile(t *testing.T) {
	for _, place := range []string{"ref", "behind"} {
		for _, assignee := range []string{"ada", "", "grace"} {
			for _, c := range []struct {
				from, to, body string
				decides        bool
			}{
				{"todo", "in-progress", ``, false},
				{"in-progress", "todo", ``, false},
				{"human", "in-progress", `,"shown":"` + asked + `","note":"this one","answers":"` + asked + `"`, true},
				{"signoff", "in-progress", `,"note":"still open"`, true},
			} {
				t.Run(fmt.Sprintf("%s/%q/%s", place, assignee, c.from), func(t *testing.T) {
					d := newDecidable(t, place, c.from, assignee, false)
					heard := hookLog(t)
					press := func(force bool) (int, map[string]any) {
						return d.b.call("POST", "/"+d.id+"/move", fmt.Sprintf(`{"to":%q,"from":%q,"force":%t,"version":%s%s}`,
							c.to, c.from, force, quote(d.shown()["version"].(string)), c.body))
					}
					before := d.sha()
					code, ans := press(false)
					forced := false
					// A colleague's card moves outside the lanes of a person only forced.
					if assignee == "grace" && !c.decides {
						if code != 409 || !strings.Contains(fmt.Sprint(ans["refused"]), gate.CodeNotOwner) || d.sha() != before || heard() != "" {
							t.Fatalf("%d %v", code, ans)
						}
						// The words name the press that then works, and no pull.
						if said := fmt.Sprint(ans["refused"]); !strings.Contains(said, "set the assignee in the panel, or "+pageForce) || strings.Contains(said, "jaira pull") {
							t.Error(said)
						}
						d.untouched()
						code, ans = press(true)
						forced = true
					}
					if code != 200 {
						t.Fatalf("forced %v: %d %v", forced, code, ans)
					}
					want := assignee
					if want == "" && !c.decides {
						want = "ada"
					}
					got := d.shown()
					if got["status"] != c.to || got["assignee"] != want {
						t.Errorf("status %v, assignee %v; want %s, %q", got["status"], got["assignee"], c.to, want)
					}
					if want != assignee && !strings.Contains(d.onRef(), "\nassigned-by: ada\n") {
						t.Errorf("assigned-by:\n%s", d.onRef())
					}
					if h := heard(); h != "move "+d.id+" "+c.to+" ada\n" {
						t.Errorf("hook log %q", h)
					}
					d.written()
				})
			}
		}
	}
}

// manyPlaces is ada's board with tickets in todo that lie on their ref, in an
// old file and in a current one.
type manyPlaces struct {
	*decidable
	ids []string
}

func newManyPlaces(t *testing.T, places ...string) *manyPlaces {
	t.Helper()
	ada, grace := twoBoards(t)
	m := &manyPlaces{decidable: &decidable{t: t, ada: ada, grace: grace}}
	m.bare = strings.TrimSpace(gitOut(t, ada, "remote", "get-url", "origin"))
	for i, place := range places {
		title := fmt.Sprintf("Card %d", i)
		assignee := "ada"
		if place == "theirs" {
			assignee = "grace"
		}
		id := createTicket(t, ada, title, "--assignee", "ada")
		flushRefs()
		run := func(args ...string) {
			if out, err := runAndSend(t, ada, args...); err != nil {
				t.Fatalf("%v: %v\n%s", args, err, out)
			}
		}
		run("pull", id)
		path := filepath.Join(ada, ".jaira", "tickets", ticket.Filename(id, title))
		first, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		run("move", id, "--to", "todo")
		run("set", id, "assignee="+assignee)
		switch place {
		case "behind":
			old := regexp.MustCompile(`(?m)^updated-at: .*\n`).ReplaceAllString(string(first), "")
			old = strings.Replace(old, "\n---\n", "\nupdated-at: 2026-09-10T08:00:00Z\n---\n", 1)
			if err := os.WriteFile(path, []byte(old), 0o644); err != nil {
				t.Fatal(err)
			}
		case "file":
			current(t, ada, id)
		default:
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
		}
		m.ids = append(m.ids, id)
	}
	m.b = hubOver(t, ada)
	return m
}

func (m *manyPlaces) versionOf(i int) string {
	return m.b.want(200, "GET", "/"+m.ids[i], ``)["version"].(string)
}

// move is a bulk move to in-progress of all cards, naming versions.
func (m *manyPlaces) move(versions map[string]string) []map[string]any {
	raw, _ := json.Marshal(map[string]any{"ids": m.ids, "to": "in-progress", "version": versions})
	var out []map[string]any
	for _, r := range m.b.want(200, "POST", "/move", string(raw))["results"].([]any) {
		out = append(out, r.(map[string]any))
	}
	return out
}

func TestWebBulkMoveOverFileRefAndBehind(t *testing.T) {
	m := newManyPlaces(t, "file", "ref", "behind", "ref", "ref", "theirs")
	versions := map[string]string{}
	for _, i := range []int{1, 2, 3, 5} {
		versions[m.ids[i]] = m.versionOf(i)
	}
	// Card 3 changes meanwhile, card 4 names no version, card 5 is a colleague's.
	for _, args := range [][]string{{"fetch"}, {"pull", m.ids[3], "--steal"}, {"note", m.ids[3], "wait"}} {
		if out, err := runAndSend(t, m.grace, args...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	for i, r := range m.move(versions) {
		ok := i < 3
		if r["moved"] != ok || !ok && r["status"] != float64(409) {
			t.Errorf("card %d: %v", i, r)
		}
	}
}

func TestWebBulkMoveVersionSpellings(t *testing.T) {
	m := newManyPlaces(t, "ref", "ref")
	a, b := m.versionOf(0), m.versionOf(1)
	res := m.move(map[string]string{
		strings.ToLower(m.ids[0]): a,
		m.ids[1]:                  b, ticket.Handle(m.ids[1]): "other",
	})
	if res[0]["moved"] != true || res[1]["moved"] != false || res[1]["status"] != float64(400) {
		t.Errorf("%v", res)
	}
	m.b.want(400, "POST", "/move", `{"ids":[`+quote(m.ids[0])+`],"to":"todo","version":{"nobody":"x"}}`)
}

func TestWebBulkMoveOfflineAsksOnce(t *testing.T) {
	m := newManyPlaces(t, "ref", "ref", "ref", "file")
	versions := map[string]string{m.ids[0]: m.versionOf(0), m.ids[1]: m.versionOf(1), m.ids[2]: m.versionOf(2)}
	gitRun(t, m.ada, "remote", "set-url", "origin", m.bare+"-gone")
	w := webSrc(t, m.ada)
	pressed := 0
	w.beforeMove = func() {
		// The remote is back after the first card: a second fetch would work.
		if pressed++; pressed == 2 {
			gitRun(t, m.ada, "remote", "set-url", "origin", m.bare)
		}
	}
	res, err := w.MoveMany(m.ids, web.MoveInput{To: "in-progress"}, nil, nil, versions)
	if err != nil {
		t.Fatal(err)
	}
	if res[0].Moved || res[1].Moved || res[2].Moved || !res[3].Moved {
		t.Errorf("%+v", res)
	}
	// Each refusal names its own card and no other.
	for i, r := range res[:3] {
		if !strings.HasPrefix(r.Error, ticket.Handle(m.ids[i])) || !strings.Contains(r.Error, "nothing was written") || r.Status != 500 {
			t.Errorf("card %d: %d %q", i, r.Status, r.Error)
		}
		for j, other := range m.ids {
			if j != i && strings.Contains(r.Error, ticket.Handle(other)) {
				t.Errorf("card %d names card %d: %q", i, j, r.Error)
			}
		}
	}
}

// A gate refuses a card on its ref as it refuses a file, and a refused move
// claims nothing.
func TestWebRefusedMoveOfACardSetsNoAssignee(t *testing.T) {
	said := map[string]string{}
	for _, place := range []string{"file", "ref", "behind"} {
		d := newDecidable(t, place, "in-progress", "", false)
		if place == "file" {
			d.b.want(200, "PATCH", "/"+d.id, `{"assignee":""}`) // the pull had taken it
		}
		was := d.shown()["assignee"]
		before := d.sha()
		ans := d.b.want(409, "POST", "/"+d.id+"/move",
			fmt.Sprintf(`{"to":"done","from":"in-progress","version":%s}`, quote(d.shown()["version"].(string))))
		var codes []string
		for _, v := range ans["refused"].([]any) {
			codes = append(codes, v.(map[string]any)["code"].(string))
		}
		said[place] = strings.Join(codes, ",")
		if got := d.shown(); got["assignee"] != was || d.sha() != before {
			t.Errorf("%s: assignee %v -> %v, ref moved %v", place, was, got["assignee"], d.sha() != before)
		}
	}
	if said["ref"] != said["file"] || said["behind"] != said["file"] || said["file"] == "" {
		t.Errorf("refusals differ: %v", said)
	}
}

// Half failures of a move, single and bulk, write nothing and say why.
func TestWebMoveThatCannotBeWrittenWritesNothing(t *testing.T) {
	for _, place := range []string{"ref", "behind"} {
		for _, c := range halfFailures {
			if waits(place, c.name) {
				continue
			}
			for _, bulk := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%s/bulk %v", place, c.name, bulk), func(t *testing.T) {
					d := newDecidable(t, place, "todo", "ada", false)
					v := quote(d.shown()["version"].(string))
					c.meanwhile(d)
					before := ""
					if c.name != "ref gone" {
						before = d.sha()
					}
					var said string
					if bulk {
						ans := d.b.want(200, "POST", "/move", `{"ids":[`+quote(d.id)+`],"to":"in-progress","version":{`+quote(d.id)+`:`+v+`}}`)
						r := ans["results"].([]any)[0].(map[string]any)
						if r["moved"] != false {
							t.Errorf("moved: %v", r)
						}
						said = fmt.Sprint(r["error"])
					} else {
						code, ans := d.b.call("POST", "/"+d.id+"/move", `{"to":"in-progress","version":`+v+`}`)
						if code == 200 {
							t.Errorf("moved: %v", ans)
						}
						said = fmt.Sprint(ans["error"])
					}
					if !strings.Contains(said, c.says) {
						t.Errorf("said %q, want %q", said, c.says)
					}
					if before != "" && d.sha() != before {
						t.Error("the ref was written")
					}
					d.untouched()
				})
			}
		}
	}
}

// A claim over a change of somebody else says so: noted.from is not what the
// page showed, so the page does not count that change as its own.
func TestWebClaimNamesTheVersionItWasAppliedTo(t *testing.T) {
	d := newDecidable(t, "ref", "in-progress", "grace", false)
	was := d.shown()["version"]
	for _, args := range [][]string{{"pull", d.id, "--steal"}, {"note", d.id, "meanwhile"}} {
		if out, err := runAndSend(t, d.grace, args...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	ans := d.b.want(200, "POST", "/"+d.id+"/claim", ``)
	if from := ans["noted"].(map[string]any)["from"]; from == was {
		t.Errorf("noted from %v, the version before the note", from)
	}
}

// A write queued here that the ref has moved past: the page shows this side, so
// no decision goes over what the other wrote.
func TestWebDecidesNothingOverAnOvertakenWrite(t *testing.T) {
	for _, place := range []string{"file", "behind"} {
		for _, op := range []string{"accept", "archive", "logbook", "delete", "reject"} {
			t.Run(place+"/"+op, func(t *testing.T) {
				lane := "signoff"
				if op == "logbook" {
					lane = "done"
				}
				d := newDecidable(t, place, lane, "ada", true)
				gitRun(t, d.ada, "remote", "set-url", "origin", d.bare+"-gone")
				d.b.want(200, "POST", "/"+d.id+"/notes", `{"text":"queued here"}`)
				gitRun(t, d.ada, "remote", "set-url", "origin", d.bare)
				d.teammate("context=DO NOT ACCEPT")
				ref := gitref.RefName(d.id)
				gitRun(t, d.ada, "fetch", "--quiet", "origin", "+"+ref+":"+ref)
				version := `"version":` + quote(d.shown()["version"].(string))
				method, path, body := "POST", "/"+op, `{`+version+`}`
				switch op {
				case "accept":
					path, body = "/move", `{"to":"done","from":"signoff","shown":"",`+version+`}`
				case "delete":
					method, path, body = "DELETE", "", `{"confirm":`+quote(d.h)+`,`+version+`}`
				case "reject":
					body = `{"why":"no",` + version + `}`
				}
				if code, ans := d.b.call(method, "/"+d.id+path, body); code != 409 {
					t.Errorf("%d %v; want 409", code, ans["error"])
				}
			})
		}
	}
}

// What a teammate wrote and nobody here has fetched counts as well: the lane's
// File away leaves a ticket sent back on the board, and an answer is refused.
func TestWebDecidesNothingOverAnUnfetchedWrite(t *testing.T) {
	for _, queued := range []bool{true, false} {
		t.Run(fmt.Sprintf("file away, queued %v", queued), func(t *testing.T) {
			d := newDecidable(t, "file", "done", "ada", true)
			if queued {
				gitRun(t, d.ada, "remote", "set-url", "origin", d.bare+"-gone")
			}
			d.b.want(200, "POST", "/"+d.id+"/notes", `{"text":"mine"}`)
			gitRun(t, d.ada, "remote", "set-url", "origin", d.bare)
			t.Setenv("JAIRA_USER", "grace")
			for _, args := range [][]string{{"fetch"}, {"move", d.id, "--to", "in-progress", "--force"}} {
				if out, err := runAndSend(t, d.grace, args...); err != nil {
					t.Fatalf("%v: %v\n%s", args, err, out)
				}
			}
			t.Setenv("JAIRA_USER", "")
			ans := d.b.logbook(200, "POST", `{"board":"","ids":`+idList(d.id)+`}`)
			if len(titles(ans)) != 0 || !strings.Contains(keptText(ans), d.h) {
				t.Errorf("filed %v, kept %q; want it kept", titles(ans), keptText(ans))
			}
		})
	}
	t.Run("answer", func(t *testing.T) {
		d := newDecidable(t, "file", "human", "ada", false)
		gitRun(t, d.ada, "remote", "set-url", "origin", d.bare+"-gone")
		d.b.want(200, "POST", "/"+d.id+"/notes", `{"text":"queued here"}`)
		gitRun(t, d.ada, "remote", "set-url", "origin", d.bare)
		d.teammate("context=THE FACTS CHANGED")
		path, body := d.decision("answer stays")
		if code, ans := d.b.call("POST", path, body); code != 409 {
			t.Errorf("%d %v; want 409", code, ans["error"])
		}
	})
}
