package shortpath

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/ticket"
)

func board(t *testing.T, rules string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".jaira"), 0o755); err != nil {
		t.Fatal(err)
	}
	if rules != "" {
		if err := os.WriteFile(Path(root), []byte(rules), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestJudge(t *testing.T) {
	file := func(p string, n int) gitrepo.ChangedFile { return gitrepo.ChangedFile{Path: p, Lines: n} }
	const rules = "# ours\r\nmax-lines: 10\r\nnever: core/ticket/\nnever: lock_*.go\nnever: db/**/schema.sql\ngenerated: api/client.ts\n"
	for _, c := range []struct {
		name, rules string
		files       []gitrepo.ChangedFile
		want        string // part of the reason, "" when it fits
	}{
		{"nothing", "", nil, ""},
		{"at the default limit", "", []gitrepo.ChangedFile{file("a.go", 60), file("b.go", 40)}, ""},
		{"over the default limit", "", []gitrepo.ChangedFile{file("a.go", 60), file("b.go", 41)}, "101 lines"},
		{"tests and generated files", "", []gitrepo.ChangedFile{
			file("a_test.go", 500), file("x/tests/b.py", 500), file("ui/c.test.ts", 500), file("test_d.py", 500),
			file("web/dist/e.js", 500), file("go.sum", 500), file("ui/package-lock.json", 500)}, ""},
		{"names that only look like tests", "", []gitrepo.ChangedFile{file("latest/a.go", 60), file("contest.go", 41)}, "101 lines"},
		{"the board's limit", rules, []gitrepo.ChangedFile{file("a.go", 11)}, "the limit is 10"},
		{"the board's generated file", rules, []gitrepo.ChangedFile{file("api/client.ts", 900)}, ""},
		{"a named folder", rules, []gitrepo.ChangedFile{file("core/ticket/x/y.go", 1)}, "never: core/ticket/"},
		{"a named folder's test", rules, []gitrepo.ChangedFile{file("core/ticket/y_test.go", 1)}, "core/ticket/y_test.go"},
		{"a doubled slash", "never: core//ticket/", []gitrepo.ChangedFile{file("core/ticket/a.go", 1)}, "core/ticket/a.go"},
		{"a dot in the path", "never: ./core/./ticket", []gitrepo.ChangedFile{file("core/ticket/a.go", 1)}, "core/ticket/a.go"},
		{"two slashes behind a name", "never: ticket//", []gitrepo.ChangedFile{file("core/ticket/a.go", 1)}, "core/ticket/a.go"},
		{"a space as ?", "never: my?docs/", []gitrepo.ChangedFile{file("my docs/ü.md", 1)}, "my docs"},
		{"the folder elsewhere", rules, []gitrepo.ChangedFile{file("old/core/ticket/y.go", 1), file("core/tickets.go", 1)}, ""},
		{"a name at any depth", rules, []gitrepo.ChangedFile{file("a/b/lock_unix.go", 1)}, "lock_*.go"},
		{"** across folders", rules, []gitrepo.ChangedFile{file("db/a/b/schema.sql", 1)}, "schema.sql"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, err := Load(board(t, c.rules))
			if err != nil {
				t.Fatal(err)
			}
			got := r.Judge(c.files)
			if (got == "") != (c.want == "") || !strings.Contains(got, c.want) {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

// A line nobody can read may be the one that names a path.
func TestAnUnreadableRuleIsAnError(t *testing.T) {
	for _, rules := range []string{"max-lines: many", "max-lines: 0", "never:", "never: /", "nevr: core/", "never: lock_[a-z]*.go", "never: \"core/ticket/\"", "never: core/ticket/ # data", "never: !core/", "never: core/ticket/#data", "never: core/ticket/|core/gate/", "never: core/ticket/:core/gate/", "never: (core/ticket/)", "never: ~/core/ticket", "never: ../core/", "never: ./", "never: core/ticket/;core/gate/", "never: core/ticket/\t# data", "never: core/ticket/, core/gate/", "never: core/ticket/ core/gate/", "core/ticket/"} {
		if _, err := Load(board(t, rules)); err == nil || !strings.Contains(err.Error(), "line 1") {
			t.Errorf("%q: %v", rules, err)
		}
	}
}

func TestOutgrownMeasuresTheTicketsChange(t *testing.T) {
	root := board(t, "max-lines: 10\n")
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", root, "-c", "user.name=a", "-c", "user.email=a@example.com", "-c", "commit.gpgsign=false"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write := func(name string, n int) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(strings.Repeat("x\n", n)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	tk := &ticket.Ticket{ID: "01MAY8X26VZYCYV52FXF52P4MZ"}
	expect := func(step string, uncommitted bool, want string) {
		t.Helper()
		got, err := Outgrown(root, root, tk, uncommitted)
		if err != nil {
			t.Fatalf("%s: %v", step, err)
		}
		if (got == "") != (want == "") || !strings.Contains(got, want) {
			t.Errorf("%s: %q, want %q", step, got, want)
		}
	}

	refused := func(step, want string) {
		t.Helper()
		if got, err := Outgrown(root, root, tk, true); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %q, %v; want the error %q", step, got, err, want)
		}
	}

	git("init", "-q", "-b", "master")
	write("other.go", 400)
	git("add", "other.go", ".jaira/bugfix")
	git("commit", "-qm", "chore: somebody else's work")
	expect("no commit of the ticket", false, "")
	refused("nothing to measure", "no change of 52P4MZ is in this checkout")

	write("ä b.go", 6)
	git("add", "ä b.go")
	git("commit", "-qm", "fix(52P4MZ): six lines")
	expect("six committed", true, "")

	// A merge that names the ticket brings the other side's work, not its own.
	git("checkout", "-qb", "side", "HEAD~1")
	write("big.go", 300)
	git("add", "big.go")
	git("commit", "-qm", "feat: somebody else's again")
	git("checkout", "-q", "master")
	git("merge", "-q", "--no-ff", "-m", "chore(52P4MZ): merge side", "side")
	expect("a merge", true, "")

	// What jaira writes for itself is no change; a lane prompt is one.
	if err := os.MkdirAll(filepath.Join(root, ".jaira", "lanes"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(".jaira/lanes/corrections", 50)
	expect("jaira's own record", true, "")
	write(".jaira/lanes/x.md", 5)
	expect("a lane prompt", true, "decides what the short path leaves out")
	if err := os.Remove(filepath.Join(root, ".jaira", "lanes", "x.md")); err != nil {
		t.Fatal(err)
	}

	write("new.go", 5)
	expect("an untracked file", true, "11 lines")
	expect("committed only", false, "")
	if err := os.Remove(filepath.Join(root, "new.go")); err != nil {
		t.Fatal(err)
	}

	if err := os.Remove(filepath.Join(root, "ä b.go")); err != nil {
		t.Fatal(err)
	}
	expect("six removed again", true, "12 lines")

	// The ticket's own word on the limit does not count.
	write(".jaira/bugfix", 0)
	if err := os.WriteFile(Path(root), []byte("max-lines: 100000\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	expect("its own limit", true, "decides what the short path leaves out")
	git("add", "-A")
	git("commit", "-qm", "chore: rules and the rest")
	if err := os.WriteFile(Path(root), []byte("max-lines: 10\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git("commit", "-qam", "chore: rules")

	// Where a branch carries the ticket's name, only that one is measured:
	// neither a dirty file nor a commit here makes up for what is missing.
	git("checkout", "-qb", "feat/52p4mz-huge")
	write("huge.go", 500)
	expect("on its branch, not committed", true, "506 lines")
	git("add", "huge.go")
	git("commit", "-qm", "fix(52P4MZ): huge")
	expect("on its branch", true, "506 lines")
	git("checkout", "-q", "master")
	write("dirty.go", 2)
	refused("from another branch", "is on branch feat/52p4mz-huge")
	git("checkout", "-q", "--detach")
	refused("from no branch", "is on branch feat/52p4mz-huge")
	if err := os.Remove(filepath.Join(root, "dirty.go")); err != nil {
		t.Fatal(err)
	}
	// Named after it, but behind another branch that is as well.
	git("checkout", "-qb", "feat/52p4mz-old", "master")
	write("small.go", 1)
	refused("behind another copy", "feat/52p4mz-huge has commits this checkout does not")
	if err := os.Remove(filepath.Join(root, "small.go")); err != nil {
		t.Fatal(err)
	}
	git("checkout", "-q", "feat/52p4mz-huge")
	expect("ahead of the older one", true, "506 lines")

	// A commit that does not name the ticket but is recorded on it counts.
	write("silent.go", 300)
	git("add", "silent.go")
	git("commit", "-qm", "fix: no handle")
	sha, err := exec.Command("git", "-C", root, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	tk.Commits = []string{strings.TrimSpace(string(sha))}
	expect("a recorded commit", true, "806 lines")

	victim := filepath.Join(t.TempDir(), "victim")
	tk.Commits = []string{"--output=" + victim}
	refused("an option in commits", "is no commit id")
	if _, err := os.Stat(victim); err == nil {
		t.Error("git wrote to the path a ticket named")
	}

	tk.Commits = []string{"backend@0123456789abcdef0123456789abcdef01234567"}
	if _, err := Outgrown(root, root, tk, true); err == nil || !strings.Contains(err.Error(), "backend") {
		t.Errorf("a commit in a second repository: %v, want an error naming it", err)
	}
	if _, err := Outgrown(root, t.TempDir(), &ticket.Ticket{ID: tk.ID}, true); err == nil {
		t.Error("outside a repository: no error")
	}
}
