package scripts_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// check-ticket-refs.sh in a pull request from a clone of the board's repository
// and in one from a fork, whose own remote has none of the board's refs.
func TestCheckTicketRefs(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the script runs in CI on ubuntu; bash on a Windows runner may be WSL's")
	}
	for _, tool := range []string{"bash", "git"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s not found: %v", tool, err)
		}
	}
	script, err := filepath.Abs("check-ticket-refs.sh")
	if err != nil {
		t.Fatal(err)
	}
	const id, other = "01MASY0EJRATMDH2TF73CFN1YW", "01MASY0ABFWQ2FWCFGXXJ1ZPNG"
	const file = ".jaira/tickets/" + id + "-ein ticket mit ümlaut.md"

	cases := []struct {
		name  string
		files map[string]string
		ref   bool
		red   string
	}{
		{"the ref's state", map[string]string{file: "two\n"}, true, ""},
		{"an older state, the ref went on", map[string]string{file: "one\n"}, true, ""},
		{"CRLF", map[string]string{file: "one\r\n"}, true, ""},
		{"edited by hand, CRLF", map[string]string{file: "two\r\nby hand\r\n"}, true, file},
		{"edited by hand", map[string]string{file: "two\nby hand\n"}, true, file},
		{"edited by hand, the ref is deleted", map[string]string{file: "two\nby hand\n"}, false, ""},
		{"filed as the ref has it", map[string]string{".jaira/logbook/as-20261228/" + id + "-x.md": "two\n"}, true, ""},
		{"edited in the logbook", map[string]string{".jaira/logbook/as-20261228/" + id + "-x.md": "no\n"}, true, "logbook"},
		{"edited in the archive", map[string]string{".jaira/archive/" + id + "-x.md": "no\n"}, true, "archive"},
		{"a board in a subdirectory", map[string]string{"sub/" + file: "no\n"}, true, "sub/"},
		{"one good, one edited", map[string]string{file: "two\n", ".jaira/tickets/" + other + "-y.md": "no\n"}, true, other},
		{"no ticket file", map[string]string{"a.go": "x\n", ".jaira/logbook/as-1/milestones/m-ABC.md": "m\n"}, true, ""},
	}
	for _, fork := range []bool{false, true} {
		for _, c := range cases {
			name := c.name
			if fork {
				name += ", from a fork"
			}
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				root := t.TempDir()
				git := func(dir string, args ...string) string {
					t.Helper()
					cmd := exec.Command("git", args...)
					cmd.Dir = filepath.Join(root, dir)
					cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
					out, err := cmd.CombinedOutput()
					if err != nil {
						t.Fatalf("git %v: %v\n%s", args, err, out)
					}
					return strings.TrimSpace(string(out))
				}
				put := func(name, text string) {
					t.Helper()
					p := filepath.Join(root, "work", filepath.FromSlash(name))
					if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
						t.Fatal(err)
					}
				}
				git("", "init", "-q", "--bare", "board.git")
				git("", "clone", "-q", "board.git", "work")
				put("readme", "r\n")
				git("work", "add", "-A")
				git("work", "commit", "-q", "-m", "base")
				base := git("work", "rev-parse", "HEAD")
				git("work", "push", "-q", "origin", "HEAD:refs/heads/master")
				if c.ref {
					for _, id := range []string{id, other} {
						parent := []string{}
						for _, text := range []string{"one\n", "two\n"} {
							put("../state", text)
							blob := git("work", "hash-object", "-w", "../state")
							cmd := exec.Command("git", "mktree")
							cmd.Dir = filepath.Join(root, "work")
							cmd.Stdin = strings.NewReader("100644 blob " + blob + "\t" + id + ".md\n")
							tree, err := cmd.Output()
							if err != nil {
								t.Fatal(err)
							}
							parent = []string{"-p", git("work", append([]string{"commit-tree", strings.TrimSpace(string(tree)), "-m", text}, parent...)...)}
						}
						git("work", "push", "-q", "origin", parent[1]+":refs/jaira/tickets/"+id)
					}
				}
				for name, text := range c.files {
					put(name, text)
				}
				git("work", "add", "-A")
				git("work", "commit", "-q", "-m", "work")
				remote := "origin"
				if fork {
					git("", "init", "-q", "--bare", "fork.git")
					git("work", "remote", "add", "fork", "../fork.git")
					git("work", "push", "-q", "fork", "HEAD:refs/heads/feat")
					git("", "clone", "-q", "board.git", "ci")
					git("ci", "fetch", "-q", "../fork.git", "feat:pull")
				} else {
					git("work", "push", "-q", "origin", "HEAD:refs/heads/pull")
					git("", "clone", "-q", "board.git", "ci")
				}
				head := git("work", "rev-parse", "HEAD")

				cmd := exec.Command("bash", script, base, head, remote)
				cmd.Dir = filepath.Join(root, "ci")
				out, err := cmd.CombinedOutput()
				if (err != nil) != (c.red != "") {
					t.Fatalf("red %v, want %v:\n%s", err, c.red != "", out)
				}
				if c.red != "" && (!strings.Contains(string(out), c.red) || strings.Count(string(out), "::error") != 1) {
					t.Errorf("does not name %s alone:\n%s", c.red, out)
				}
			})
		}
	}

	t.Run("a remote that does not answer is no pass", func(t *testing.T) {
		dir := t.TempDir()
		sh := "git init -q . && git commit -q --allow-empty -m a && mkdir -p .jaira/tickets && echo x > '" + file + "' && git add -A && git commit -q -m b && bash '" + script + "' HEAD^ HEAD ./gone"
		cmd := exec.Command("bash", "-c", sh)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err == nil {
			t.Errorf("passed:\n%s", out)
		}
	})
}
