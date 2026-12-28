package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/ticket"
)

// liftBoard is exportBoard with the ticket's file in the checkout and committed.
func liftBoard(t *testing.T) (clone, h, id, file string) {
	t.Helper()
	clone, h, id = exportBoard(t)
	mustCLI(t, clone, "dod", h, "--add", "first")
	mustCLI(t, clone, "dod", h, "--add", "second")
	mustCLI(t, clone, "export", h)
	gitRun(t, clone, "commit", "--quiet", "-m", "the ticket")
	return clone, h, id, ticketFiles(t, clone)[0]
}

func edit(t *testing.T, file string, change func(string) string) {
	t.Helper()
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	now := change(string(b))
	if now == string(b) {
		t.Fatal("the edit changed nothing")
	}
	if err := os.WriteFile(file, []byte(now), 0o644); err != nil {
		t.Fatal(err)
	}
}

func set(key, value string) func(string) string {
	line := regexp.MustCompile(`(?m)^` + key + `:.*\n`)
	return func(s string) string {
		s = line.ReplaceAllString(s, "")
		return strings.Replace(s, "\n---\n", "\n"+key+": "+value+"\n---\n", 1)
	}
}

func refState(t *testing.T, clone, id string) string {
	t.Helper()
	b, _, err := (&gitref.Repo{Dir: clone}).ReadNewest(id)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func update(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := runUpdate(t, dir, args...)
	if err != nil {
		t.Fatalf("update %v: %v\n%s", args, err, out)
	}
	flushRefs() // what the program does after every command
	return out
}

func keptFiles(t *testing.T, clone, id string) []string {
	t.Helper()
	k, err := filepath.Glob(filepath.Join(stateDirOf(t, clone), "outbox", "refused", id+"-*.md"))
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func wantAll(t *testing.T, what, text string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(text, w) {
			t.Errorf("%s lacks %q:\n%s", what, w, text)
		}
	}
}

const nextSecond = 1100 * time.Millisecond // the stamp has seconds

func TestUpdateLiftsWhatOnlyTheFileHolds(t *testing.T) {
	later := func(s string) string {
		return set("updated-at", time.Now().UTC().Add(time.Minute).Format(time.RFC3339))(s)
	}
	for _, tt := range []struct {
		name string
		ref  [][]string // jaira commands that move the ref on, behind the file
		file func(string) string
		want []string // on the ref
		not  []string
	}{
		{"an old file typed into", [][]string{{"note", "", "on the ref"}},
			func(s string) string { return set("goal", "typed goal")(s) + "typed line\n" },
			[]string{"typed goal", "typed line", "on the ref"}, []string{"what does not stand"}},
		{"written by an older jaira that did not know the ref's writes",
			[][]string{{"note", "", "on the ref"}, {"set", "", "context=ref context"}, {"dod", "", "2", "--done", "--proof", "ref proof"}},
			func(s string) string {
				return later(strings.Replace(s, "- [ ] second", "- [x] second\n  proof: file proof", 1))
			},
			[]string{"on the ref", "ref context", "- [x] first\n  proof: ref proof", "- [x] second\n  proof: file proof"}, []string{"what does not stand"}},
		{"both changed the same", [][]string{{"set", "", "goal=ref goal"}, {"dod", "", "2", "--done", "--proof", "ref proof"}},
			func(s string) string {
				return later(set("goal", "file goal")(strings.Replace(s, "- [ ] first", "- [x] first\n  proof: file proof", 1)))
			},
			[]string{"goal: ref goal", "  > goal: file goal", "proof: ref proof", "  >   proof: file proof"}, []string{"conflict-theirs", "merge-conflicts"}},
		{"both ticked the same and wrote another goal", [][]string{{"set", "", "goal=ref goal"}, {"dod", "", "2", "--done"}},
			func(s string) string {
				return later(set("goal", "file goal")(strings.Replace(s, "- [ ] first", "- [x] first", 1)))
			},
			[]string{"ref goal", "file goal", "- [x] first"}, nil},
		{"a git merge left a field open in it", [][]string{{"note", "", "on the ref"}},
			func(s string) string {
				return set("merge-conflicts", "[goal]")(set("conflict-theirs-goal", "parked goal")(s))
			},
			[]string{"conflict-theirs-goal: parked goal", "merge-conflicts: [goal]", "on the ref"}, []string{"what does not stand"}},
		{"a git merge left a field open in it, and the ref has yet another value", [][]string{{"set", "", "goal=ref goal"}},
			func(s string) string {
				return later(set("goal", "file goal")(set("merge-conflicts", "[goal]")(set("conflict-theirs-goal", "parked goal")(s))))
			},
			[]string{"ref goal", "file goal", "parked goal"}, nil},
		{"with a remark in the frontmatter", [][]string{{"note", "", "on the ref"}},
			func(s string) string { return strings.Replace(s, "\n---\n", "\n# a remark by hand\n---\n", 1) },
			[]string{"# a remark by hand", "on the ref"}, nil},
		{"with the line endings of Windows", [][]string{{"note", "", "on the ref"}},
			func(s string) string { return strings.ReplaceAll(s+"typed line\n", "\n", "\r\n") },
			[]string{"typed line", "on the ref"}, []string{"\r"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			clone, h, id, file := liftBoard(t)
			time.Sleep(nextSecond)
			for _, c := range tt.ref {
				c[1] = h
				mustCLI(t, clone, c...)
			}
			flushRefs()
			edit(t, file, tt.file)
			had, _ := os.ReadFile(file)

			before := gitOut(t, clone, "for-each-ref")
			out := update(t, clone, "--dry-run")
			wantAll(t, "the dry run", out, "Would merge into "+h)
			if now := gitOut(t, clone, "for-each-ref"); now != before || len(keptFiles(t, clone, id)) != 0 {
				t.Errorf("--dry-run wrote:\n%s", now)
			}

			out = update(t, clone)
			ref := refState(t, clone, id)
			wantAll(t, "the ref", ref, tt.want...)
			for _, n := range tt.not {
				if strings.Contains(ref, n) {
					t.Errorf("the ref has %q:\n%s", n, ref)
				}
			}
			kept := keptFiles(t, clone, id)
			if len(kept) != 1 {
				t.Fatalf("kept: %v", kept)
			}
			if k, _ := os.ReadFile(kept[0]); string(k) != string(had) {
				t.Errorf("the copy is not the file:\n%s", k)
			}
			wantAll(t, "update", out, "Merged into "+h, kept[0])
			if r := gitOut(t, clone, "ls-remote", "origin", "refs/jaira/tickets/"+id); !strings.HasPrefix(r, strings.TrimSpace(gitOut(t, clone, "rev-parse", "refs/jaira/tickets/"+id))) ||
				!strings.Contains(gitOut(t, clone, "show", "refs/jaira/tickets/"+id+":"+id+".md"), tt.want[0]) {
				t.Errorf("the remote lacks it: %s", r)
			}
			if now, _ := os.ReadFile(file); string(now) != string(had) {
				t.Errorf("update changed the file:\n%s", now)
			}

			before = gitOut(t, clone, "for-each-ref")
			out = update(t, clone)
			if now := gitOut(t, clone, "for-each-ref"); now != before || strings.Contains(out, h) || len(keptFiles(t, clone, id)) != 1 {
				t.Errorf("the second update did something:\n%s", out)
			}
			// Whoever writes next writes on the ref, and the file is a mere copy.
			mustCLI(t, clone, "note", h, "after it")
			wantAll(t, "the ref", refState(t, clone, id), append(tt.want, "after it")...)
			if len(keptFiles(t, clone, id)) != 1 {
				t.Error("the lifted file was kept once more")
			}
		})
	}
}

// The state most like the file is one its writer never saw: what that one added must
// not go as if the file had taken it back.
func TestUpdateNamesWhatAWrongBaseWouldTakeAway(t *testing.T) {
	clone, h, id, file := liftBoard(t)
	update(t, clone) // sends what waits
	time.Sleep(nextSecond)
	bare := strings.TrimSpace(gitOut(t, clone, "remote", "get-url", "origin"))
	stamp := func(d time.Duration) func(string) string {
		return set("updated-at", time.Now().UTC().Add(d).Format(time.RFC3339))
	}
	same := func(s string) string {
		for _, key := range []string{"goal", "context", "assignee", "mode", "outcome-what", "outcome-why", "outcome-resolves", "review-summary", "review-gaps"} {
			s = set(key, "one "+key)(s)
		}
		return s
	}
	secondWriter(t, bare, t.TempDir(), id, stamp(0)(set("tags", "[urgent]")(set("related", "["+id+"]")(same(
		strings.Replace(remoteTicketFile(t, bare, id), "- [ ] second", "- [ ] second, reworded", 1)))))+"a line of hers\n")
	if !strings.Contains(remoteTicketFile(t, bare, id), "second, reworded") {
		t.Fatal("the teammate's write lacks the new wording")
	}
	edit(t, file, func(s string) string { return stamp(time.Minute)(same(s)) })
	wantAll(t, "update", update(t, clone), "Merged into "+h)
	wantAll(t, "the ref", refState(t, clone, id), "urgent", "related: ["+id, "second, reworded", "a line of hers", "one goal")
}

// A committed file may be an old state of the ticket or one of a branch of its own. That
// the branch was merged says nothing: 'jaira export' writes the ref into the merge.
func TestUpdateTellsAnOldFileFromAnotherBranchs(t *testing.T) {
	for _, mergedBefore := range []bool{false, true} {
		t.Run(fmt.Sprintf("merged %v", mergedBefore), func(t *testing.T) { oldAndOwn(t, mergedBefore) })
	}
}

func oldAndOwn(t *testing.T, mergedBefore bool) {
	clone, _, _, file := liftBoard(t)
	path, id := strange(t, clone, file)
	commit := func(dir string) {
		gitRun(t, dir, "add", ".jaira/tickets")
		gitRun(t, dir, "commit", "--quiet", "-m", "the file")
	}
	at := func(d time.Duration, line string) func(string) string {
		return func(s string) string {
			return set("updated-at", time.Now().UTC().Add(d).Format(time.RFC3339))(s) + line + "\n"
		}
	}
	edit(t, path, at(-3*time.Hour, "in every branch"))
	commit(clone)
	trees := map[string]string{}
	for _, name := range []string{"old", "own"} {
		trees[name] = filepath.Join(t.TempDir(), name)
		gitRun(t, clone, "worktree", "add", "--quiet", "-b", name, trees[name])
	}
	edit(t, filepath.Join(trees["own"], ".jaira", "tickets", filepath.Base(path)), at(-2*time.Hour, "written on the other branch"))
	commit(trees["own"])
	edit(t, path, at(-time.Hour, "written here"))
	commit(clone)
	if mergedBefore {
		mustCLI(t, clone, "note", id, "makes the ref")
		gitRun(t, clone, "merge", "--quiet", "--no-commit", "-s", "ours", "own")
		mustCLI(t, clone, "export", id)
		gitRun(t, clone, "commit", "--quiet", "-m", "merge own")
	}
	out := update(t, clone)
	wantAll(t, "update", out, "Merged into "+ticket.Handle(id))
	if n := strings.Count(out, "Merged into"); n != 1 {
		t.Errorf("%d files were merged:\n%s", n, out)
	}
	wantAll(t, "the ref", refState(t, clone, id), "in every branch", "written here", "written on the other branch")
	if out := update(t, clone); strings.Contains(out, ticket.Handle(id)) {
		t.Errorf("the second update:\n%s", out)
	}
}

func TestUpdateLeavesACopyOfTheRefAlone(t *testing.T) {
	clone, h, id, _ := liftBoard(t)
	mustCLI(t, clone, "note", h, "on the ref")
	flushRefs()
	before := gitOut(t, clone, "for-each-ref")
	out := update(t, clone)
	if now := gitOut(t, clone, "for-each-ref"); now != before || strings.Contains(out, h) || len(keptFiles(t, clone, id)) != 0 {
		t.Errorf("update did something with an old copy:\n%s", out)
	}
}

// strange is a ticket file no ref knows, as an older jaira or a hand left it.
func strange(t *testing.T, clone, file string) (path, id string) {
	t.Helper()
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	old := ticket.IDFromFilename(filepath.Base(file))
	id = ticket.NewID(time.Now())
	path = filepath.Join(clone, ".jaira", "tickets", id+"-strange.md")
	if err := os.WriteFile(path, []byte(strings.ReplaceAll(string(b), old, id)), 0o644); err != nil {
		t.Fatal(err)
	}
	return path, id
}

func TestUpdateGivesATicketWithoutARefOne(t *testing.T) {
	clone, _, _, file := liftBoard(t)
	path, id := strange(t, clone, file)
	wantAll(t, "the dry run", update(t, clone, "--dry-run"), "Would put "+ticket.Handle(id)+" on a ref")
	if _, _, err := (&gitref.Repo{Dir: clone}).ReadNewest(id); err == nil {
		t.Fatal("--dry-run made the ref")
	}
	wantAll(t, "update", update(t, clone), "Put "+ticket.Handle(id)+" on a ref")
	b, _ := os.ReadFile(path)
	if got := refState(t, clone, id); got != string(b) {
		t.Errorf("the ref:\n%s", got)
	}
	remoteTicket(t, clone, id)
	if out := update(t, clone); strings.Contains(out, ticket.Handle(id)) {
		t.Errorf("the second update:\n%s", out)
	}
}

// Nothing brings a ticket back that has left the board, whichever way it left and
// however little this clone saw of it.
func TestUpdateBringsNoTicketBack(t *testing.T) {
	fresh := func(t *testing.T, clone string) string {
		dir := filepath.Join(t.TempDir(), "fresh")
		gitRun(t, clone, "clone", "--quiet", strings.TrimSpace(gitOut(t, clone, "remote", "get-url", "origin")), dir)
		return dir
	}
	push := func(t *testing.T, clone string) {
		gitRun(t, clone, "push", "--quiet", "origin", "HEAD:refs/heads/main")
	}
	dropRef := func(t *testing.T, clone, id string) {
		flushRefs()
		gitRun(t, clone, "push", "--quiet", "origin", ":refs/jaira/tickets/"+id)
	}
	for _, tt := range []struct {
		name string
		off  func(t *testing.T, clone, h, id, file string) (dir string)
	}{
		{"filed away here", func(t *testing.T, clone, h, id, file string) string {
			b, _ := os.ReadFile(file)
			mustCLI(t, clone, "archive", h)
			dropRef(t, clone, id)
			if err := os.WriteFile(file, append(b, "typed\n"...), 0o644); err != nil {
				t.Fatal(err)
			}
			return clone
		}},
		{"deleted here", func(t *testing.T, clone, h, id, file string) string {
			b, _ := os.ReadFile(file)
			mustCLI(t, clone, "delete", h, "--force")
			flushRefs()
			if err := os.WriteFile(file, b, 0o644); err != nil {
				t.Fatal(err)
			}
			return clone
		}},
		{"taken off by somebody else", func(t *testing.T, clone, h, id, file string) string {
			mustCLI(t, clone, "fetch")
			dropRef(t, clone, id)
			return clone
		}},
		{"landed, and this clone never saw the ref", func(t *testing.T, clone, h, id, file string) string {
			push(t, clone)
			dir := fresh(t, clone)
			gitRun(t, dir, "checkout", "--quiet", "main")
			mustCLI(t, clone, "archive", h)
			gitRun(t, clone, "add", "-A")
			gitRun(t, clone, "commit", "--quiet", "-m", "filed")
			push(t, clone)
			dropRef(t, clone, id)
			return dir
		}},
		{"deleted by a commit, and this clone never saw the ref", func(t *testing.T, clone, h, id, file string) string {
			push(t, clone)
			dir := fresh(t, clone)
			gitRun(t, dir, "checkout", "--quiet", "main")
			gitRun(t, clone, "rm", "--quiet", "-f", file)
			gitRun(t, clone, "commit", "--quiet", "-m", "deleted")
			push(t, clone)
			dropRef(t, clone, id)
			return dir
		}},
		{"only a snapshot knows it", func(t *testing.T, clone, h, id, file string) string {
			push(t, clone)
			dir := fresh(t, clone)
			gitRun(t, dir, "checkout", "--quiet", "main")
			mustCLI(t, clone, "snapshot")
			dropRef(t, clone, id)
			return dir
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			clone, h, id, file := liftBoard(t)
			flushRefs()
			dir := tt.off(t, clone, h, id, file)
			if len(ticketFiles(t, dir)) != 1 {
				t.Fatal("no file left to test with")
			}
			for range 2 {
				wantAll(t, "update", update(t, dir), "Left alone, filed away or deleted although a file is still here: "+h+"\n")
			}
			if r := gitOut(t, dir, "ls-remote", "origin", "refs/jaira/tickets/*"); r != "" {
				t.Errorf("the ticket is back: %s", r)
			}
			if r := gitOut(t, dir, "for-each-ref", "refs/jaira/tickets", "refs/jaira-local/tickets"); r != "" {
				t.Errorf("the ticket is back here: %s", r)
			}
		})
	}
}

// Filed away with its ref still there: what the file has goes to the ref, and the
// ticket stays in the lane it was filed in.
func TestUpdateKeepsAFiledTicketInItsLane(t *testing.T) {
	clone, h, id, file := liftBoard(t)
	b, _ := os.ReadFile(file)
	mustCLI(t, clone, "move", h, "--to", "done", "--force")
	mustCLI(t, clone, "logbook", h)
	flushRefs()
	time.Sleep(nextSecond)
	stamp := time.Now().UTC().Add(time.Minute).Format(time.RFC3339)
	if err := os.WriteFile(file, []byte(set("updated-at", stamp)(set("status", "todo")(string(b)+"typed line\n"))), 0o644); err != nil {
		t.Fatal(err)
	}
	update(t, clone)
	wantAll(t, "the ref", refState(t, clone, id), "status: done", "typed line")
}

// A write an older jaira queued, which put it on no local ref.
func TestUpdateSendsWhatWaitsFirst(t *testing.T) {
	for _, raced := range []bool{false, true} {
		clone, _, id, file := liftBoard(t)
		flushRefs()
		time.Sleep(nextSecond)
		edit(t, file, func(s string) string {
			return set("updated-at", time.Now().UTC().Format(time.RFC3339))(set("goal", "queued goal")(s))
		})
		b, _ := os.ReadFile(file)
		repo := &gitref.Repo{Dir: clone}
		sha, err := repo.SHA(id)
		if err != nil {
			t.Fatal(err)
		}
		if raced {
			bare := strings.TrimSpace(gitOut(t, clone, "remote", "get-url", "origin"))
			secondWriter(t, bare, t.TempDir(), id, set("updated-by", "grace")(set("updated-at", time.Now().UTC().Format(time.RFC3339))(remoteTicketFile(t, bare, id)))+"first on the ref\n")
		}
		if err := refs.Box.Queue(id, "write", b, sha, "ada"); err != nil {
			t.Fatal(err)
		}
		out := update(t, clone)
		if _, waits := refs.Box.Pending(id); waits {
			t.Errorf("raced %v: it still waits:\n%s", raced, out)
		}
		want := []string{"queued goal"}
		if raced {
			want = append(want, "first on the ref")
		}
		wantAll(t, "the ref", refState(t, clone, id), want...)
		remoteTicket(t, clone, id)
	}
}

func TestUpdateLiftsTheFilesOfEveryWorktree(t *testing.T) {
	for _, sub := range []string{"", "sub"} {
		t.Run("board in "+sub, func(t *testing.T) {
			clone, _, id, file := liftBoard(t)
			if sub != "" {
				t.Setenv("JAIRA_NO_FETCH", "1")
				clone = subfolderBoard(t)
				mustCLI(t, clone, "create", "in a subfolder")
				flushRefs()
				id = onlyRefID(t, clone)
				mustCLI(t, clone, "share")
				mustCLI(t, clone, "export", id)
				gitRun(t, clone, "add", "-A", ":/")
				gitRun(t, clone, "commit", "--quiet", "-m", "board")
				file = ticketFiles(t, clone)[0]
			}
			top := filepath.Join(t.TempDir(), "other")
			gitRun(t, clone, "worktree", "add", "--quiet", "-b", "other", top)
			tree := filepath.Join(top, sub)
			mustCLI(t, clone, "note", id, "on the ref")
			flushRefs()
			edit(t, file, func(s string) string { return set("goal", "goal of the main checkout")(s) })
			edit(t, ticketFiles(t, tree)[0], func(s string) string { return set("goal", "goal of the worktree")(s) + "typed there\n" })
			_, noRef := strange(t, tree, ticketFiles(t, tree)[0])
			update(t, clone)
			remoteTicket(t, clone, noRef)
			wantAll(t, "the ref", refState(t, clone, id), "goal of the main checkout", "goal of the worktree", "typed there", "on the ref")
			remoteTicket(t, clone, id)
			for _, dir := range []string{tree, clone} {
				if out := update(t, dir); strings.Contains(out, ticket.Handle(id)) || strings.Contains(out, ticket.Handle(noRef)) {
					t.Errorf("another update in %s:\n%s", dir, out)
				}
			}
			// Gone from its ref, with nothing but git to tell: the way through the
			// history has to start in the board's folder.
			gitRun(t, clone, "rm", "--quiet", "-f", file)
			gitRun(t, clone, "commit", "--quiet", "-m", "deleted")
			if why, err := (&gitref.Repo{Dir: clone}).TakenOff(id); err != nil || !strings.Contains(why, "removed in commit") {
				t.Errorf("taken off: %q (%v)", why, err)
			}
		})
	}
}

func TestUpdateWithoutANetworkLiftsNothing(t *testing.T) {
	clone, _, id, file := liftBoard(t)
	flushRefs()
	edit(t, file, func(s string) string { return s + "typed line\n" })
	url := strings.TrimSpace(gitOut(t, clone, "remote", "get-url", "origin"))
	gitRun(t, clone, "remote", "set-url", "origin", "http://127.0.0.1:1/board.git")
	wantAll(t, "update", update(t, clone), "the remote was not reached")
	if strings.Contains(refState(t, clone, id), "typed line") {
		t.Error("it was lifted without asking the remote")
	}
	gitRun(t, clone, "remote", "set-url", "origin", url)
	update(t, clone)
	wantAll(t, "the ref", refState(t, clone, id), "typed line")
}

// One file that cannot be read does not keep the others from their refs.
func TestUpdateNamesAFileItCannotRead(t *testing.T) {
	clone, h, id, file := liftBoard(t)
	path, other := strange(t, clone, file)
	if err := os.WriteFile(path, []byte("<<<<<<< ours\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	edit(t, file, func(s string) string { return s + "typed line\n" })
	wantAll(t, "update", update(t, clone), "Left "+ticket.Handle(other)+" alone", "Merged into "+h)
	wantAll(t, "the ref", refState(t, clone, id), "typed line")
}
