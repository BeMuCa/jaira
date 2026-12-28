package role

import (
	"cmp"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf16"
)

// scratchRig is a merged ticket whose worktree had Claude Code sessions, with
// Claude Code's own folders — transcripts, sessions, scratch — made up beside it.
type scratchRig struct {
	*reapRig
	claude, tmp string // CLAUDE_CONFIG_DIR, and claude-<uid> with the scratch folders
}

func newScratchRig(t *testing.T) *scratchRig {
	t.Helper()
	r := newReapRig(t)
	dir := filepath.Dir(r.closed)
	s := &scratchRig{r, filepath.Join(dir, "claude"), filepath.Join(dir, fmt.Sprintf("claude-%d", os.Getuid()))}
	r.env = append(r.env, "CLAUDE_CONFIG_DIR="+s.claude)
	r.git(t, r.wt, "commit", "-q", "--allow-empty", "-m", "feat(AB12CD): work")
	r.mergedAt(t, r.git(t, r.repo, "rev-parse", "feat/ab12cd"))
	r.write(t, r.shown, `{"status":"done"}`)
	return s
}

func encoded(dir string) string {
	// Claude Code counts in UTF-16, where an emoji is two characters.
	name := regexp.MustCompile(`[^A-Za-z0-9]`).ReplaceAllStringFunc(dir, func(c string) string {
		return strings.Repeat("-", len(utf16.Encode([]rune(c))))
	})
	if len(name) > 200 {
		name = name[:200] + "-1a2b3c"
	}
	return name
}

// number is a scratch folder's, a new one each time: reap.sh asks every process
// of the machine whether it uses /claude-<uid>/s/<number>, so a fixed one would
// be found in use by another run of these tests.
func number() string { return strconv.FormatInt(1e11+rand.Int64N(9e11), 10) }

// session writes the transcript of a session started in cwd, filed under the
// folder name of filedAs, and makes its two folders. It returns both.
func (s *scratchRig) session(t *testing.T, filedAs, cwd, id string) []string {
	t.Helper()
	scratch, out := filepath.Join(s.tmp, "s", number()), filepath.Join(s.tmp, encoded(filedAs), id)
	s.write(t, filepath.Join(scratch, "scratchpad", "probe", "main.go"), "package main\n")
	s.write(t, filepath.Join(out, "tasks", "x.output"), "x\n")
	s.write(t, filepath.Join(s.claude, "projects", encoded(filedAs), id+".jsonl"),
		`{"type":"attachment","attachment":{"type":"environment","snapshot":{"scratchpadDirectory":"`+scratch+`/scratchpad"}},"cwd":"`+cwd+`","sessionId":"`+id+`"}
{"type":"user","cwd":"`+cwd+`/sub","sessionId":"`+id+`"}
`)
	return []string{scratch, out}
}

func there(path string) bool { _, err := os.Lstat(path); return err == nil }

const sid = "11111111-2222-4333-8444-55555555555"

// The scratch folders of every session started in a merged ticket's worktree
// go with it, and no other: not one another directory's session made, though
// its path encodes to the same name, not one a transcript only quotes, not a
// link, not a path that is no scratch folder.
func TestReapRemovesTheScratchFoldersOfTheTicketsSessions(t *testing.T) {
	t.Parallel()
	s := newScratchRig(t)
	mine := append(s.session(t, s.wt, s.wt, sid+"1"), s.session(t, s.wt, s.wt, sid+"2")...)
	// Go's module cache is read-only, directories included.
	ro := filepath.Join(mine[0], "scratchpad", "mod")
	s.write(t, filepath.Join(ro, "go.mod"), "module x\n")
	if err := os.Chmod(ro, 0o555); err != nil {
		t.Fatal(err)
	}

	twin := strings.Replace(s.wt, "jaira-ab12cd", "jaira.ab12cd", 1)
	stay := append(s.session(t, s.repo, s.repo, sid+"3"), s.session(t, twin, twin, sid+"4")...)
	precious := filepath.Join(filepath.Dir(s.closed), "precious", "scratchpad")
	s.write(t, filepath.Join(precious, "f"), "x")
	parked := filepath.Join(filepath.Dir(s.closed), "parked")
	s.write(t, filepath.Join(parked, "f"), "x")
	link := filepath.Join(s.tmp, "s", number())
	if err := os.Symlink(parked, link); err != nil {
		t.Fatal(err)
	}
	stay = append(stay, precious, filepath.Join(parked, "f"), link)
	tr := filepath.Join(s.claude, "projects", encoded(s.wt), sid+"1.jsonl")
	b, err := os.ReadFile(tr)
	if err != nil {
		t.Fatal(err)
	}
	s.write(t, tr, string(b)+
		`{"content":"\"scratchpadDirectory\":\"`+stay[0]+`/scratchpad\""}`+"\n"+
		`{"snapshot":{"scratchpadDirectory":"`+precious+`"}}`+"\n"+
		`{"snapshot":{"scratchpadDirectory":"`+link+`/scratchpad"}}`+"\n")

	out := s.run(t, s.repo, "reap.sh", "--dry-run")
	for _, d := range mine {
		if !strings.Contains(out, "would remove "+d+"\n") || !there(d) {
			t.Errorf("--dry-run: %s not announced, or gone:\n%s", d, out)
		}
	}
	out = s.run(t, s.repo, "reap.sh")
	for _, d := range mine {
		if there(d) || !strings.Contains(out, "removed "+d+"\n") {
			t.Errorf("%s is still there, or its removal was not said:\n%s", d, out)
		}
	}
	for _, d := range stay {
		if !there(d) {
			t.Errorf("%s belongs to no session of this worktree and is gone:\n%s", d, out)
		}
	}
	if there(s.wt) || len(s.records(t)) != 0 {
		t.Errorf("worktree or records left:\n%s", out)
	}
}

// A ticket not merged yet keeps everything.
func TestReapKeepsTheScratchOfAnUnmergedTicket(t *testing.T) {
	t.Parallel()
	s := newScratchRig(t)
	mine := s.session(t, s.wt, s.wt, sid+"1")
	s.write(t, s.merged, "[]")
	out := s.run(t, s.repo, "reap.sh")
	for _, d := range mine {
		if !there(d) {
			t.Errorf("%s went before the merge:\n%s", d, out)
		}
	}
}

// Whatever still uses a scratch folder keeps it: its working directory, an open
// file, its command line, its environment, or the session itself. The ticket's
// records stay as well, so the round after the process ended removes it.
func TestReapKeepsAScratchFolderInUse(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name  string
		start func(s *scratchRig, scratch string) *exec.Cmd
	}{
		{"working directory", func(_ *scratchRig, d string) *exec.Cmd {
			cmd := exec.Command("sleep", "120")
			cmd.Dir = filepath.Join(d, "scratchpad")
			return cmd
		}},
		{"open file", func(_ *scratchRig, d string) *exec.Cmd {
			cmd := exec.Command("sleep", "120")
			f, _ := os.Open(filepath.Join(d, "scratchpad", "probe", "main.go"))
			cmd.Stdin = f
			return cmd
		}},
		{"command line", func(_ *scratchRig, d string) *exec.Cmd {
			return exec.Command("bash", "-c", "sleep 120; :", d+"/scratchpad/run.sh")
		}},
		{"environment", func(_ *scratchRig, d string) *exec.Cmd {
			cmd := exec.Command("sleep", "120")
			cmd.Env = append(os.Environ(), "OUT="+d+"/scratchpad")
			return cmd
		}},
		{"the session itself", func(*scratchRig, string) *exec.Cmd {
			return exec.Command("sleep", "120")
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if c.name == "environment" && !there("/proc/self/environ") {
				t.Skip("another process's environment is read from /proc only")
			}
			s := newScratchRig(t)
			// The second round finds no worktree to read the branch from.
			s.git(t, s.wt, "branch", "-m", "fix/other")
			gh := filepath.Join(filepath.Dir(s.closed), "bin", "gh")
			b, err := os.ReadFile(gh)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(gh, []byte(strings.ReplaceAll(string(b), "feat/ab12cd", "fix/other")), 0o755); err != nil {
				t.Fatal(err)
			}
			d := s.session(t, s.wt, s.wt, sid+"1")[0]
			cmd := c.start(s, d)
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			if f, ok := cmd.Stdin.(*os.File); ok {
				_ = f.Close() // the child has its own; this process must not keep it open
			}
			stop := func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }
			defer stop()
			if c.name == "the session itself" {
				s.write(t, filepath.Join(s.claude, "sessions", "1.json"),
					fmt.Sprintf(`{"pid":%d,"sessionId":"%s1"}`, cmd.Process.Pid, sid))
			}
			time.Sleep(100 * time.Millisecond) // the child has to be past exec

			out := s.run(t, s.repo, "reap.sh")
			if !there(d) || !strings.Contains(out, "kept AB12CD: "+d+" is still in use") {
				t.Fatalf("a folder in use went, or was not named:\n%s", out)
			}
			if len(s.records(t)) == 0 {
				t.Fatalf("no record left to come back by:\n%s", out)
			}
			stop()
			out = s.run(t, s.repo, "reap.sh")
			if there(d) || len(s.records(t)) != 0 {
				t.Errorf("the next round left the folder or the records:\n%s", out)
			}
			if b := s.git(t, s.repo, "branch", "--list", "fix/other"); b != "" {
				t.Errorf("branch still there: %q\n%s", b, out)
			}
		})
	}
}

// A worker's start says in one line that there is little room for probes, asks
// where Claude Code keeps its folders, and goes on. A lane's agent and a
// machine with room say nothing.
func TestSpawnSaysWhenThereIsLittleRoomForProbes(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, lane, tmp, free string
		want                  string
		fs                    string // the filesystem's name, tmpfs when empty
	}{
		{"a worker on a full /tmp", "worker", "", "26624", "little room for probes: /tmp has 26 MB free", ""},
		{"a dispatcher", "dispatch", "", "0", "little room for probes: /tmp has 0 MB free", ""},
		{"another folder is set", "worker", "/other", "26624", "little room for probes: /other has 26 MB free", ""},
		{"just under the limit", "worker", "", "1048575", "little room for probes: /tmp has 1023 MB free", ""},
		{"room enough", "worker", "", "1048576", "", ""},
		{"one lane", "critique", "", "26624", "", ""},
		{"a name with spaces and a number, full", "worker", "", "0", "little room for probes: /tmp has 0 MB free", "//nas/My Share 2"},
		{"a name with a space, room enough", "worker", "", "1048576", "", "C:/Users/First Last/Temp"},
		{"overdrawn", "worker", "", "-2048", "little room for probes: /tmp has -2 MB free", ""},
		{"df says nothing", "worker", "", "", "", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := newReapRig(t)
			bin := filepath.Join(filepath.Dir(r.closed), "bin")
			df := "#!/usr/bin/env bash\nexit 1\n"
			if c.free != "" {
				df = "#!/usr/bin/env bash\necho 'Filesystem 1024-blocks Used Available Capacity Mounted on'\necho \"" + cmp.Or(c.fs, "tmpfs") + " 8000000 1 " + c.free + " 99% $2\"\n"
			}
			if err := os.WriteFile(filepath.Join(bin, "df"), []byte(df), 0o755); err != nil {
				t.Fatal(err)
			}
			r.env = append(r.env, "CLAUDE_CODE_TMPDIR="+c.tmp)
			out := r.run(t, r.wt, "spawn.sh", "--no-worktree", "--no-parent", "ab12cd", "ab12cd", c.lane, r.wt)
			n := strings.Count(out, "little room")
			if c.want == "" && n != 0 || c.want != "" && (n != 1 || !strings.Contains(out, c.want)) {
				t.Errorf("want %q once, got:\n%s", c.want, out)
			}
			if !strings.Contains(out, "p3") {
				t.Errorf("the start did not go on:\n%s", out)
			}
		})
	}
}

// A folder that cannot be removed is said, and the records stay for the next
// round, which finishes the job. Two rounds started at once do not get in each
// other's way.
func TestReapComesBackToAScratchFolderItCouldNotRemove(t *testing.T) {
	t.Parallel()
	if os.Getuid() == 0 {
		t.Skip("root removes from a read-only directory")
	}
	s := newScratchRig(t)
	d := s.session(t, s.wt, s.wt, sid+"1")[0]
	if err := os.Chmod(filepath.Dir(d), 0o555); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chmod(filepath.Dir(d), 0o755) }()
	out := s.run(t, s.repo, "reap.sh")
	if !strings.Contains(out, "kept AB12CD: removing "+d+" failed") || strings.Contains(out, "removed "+d+"\n") || len(s.records(t)) == 0 {
		t.Fatalf("a removal that failed was not said, or the records went:\n%s", out)
	}
	if err := os.Chmod(filepath.Dir(d), 0o755); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			cmd := exec.Command(s.bash, filepath.Join(s.scripts, "reap.sh"))
			cmd.Dir, cmd.Env = s.repo, s.env
			if b, err := cmd.CombinedOutput(); err != nil {
				t.Errorf("one of two rounds failed: %v\n%s", err, b)
			}
		})
	}
	wg.Wait()
	if there(d) || len(s.records(t)) != 0 {
		t.Errorf("the next round left the folder or the records")
	}
}

// The folder a transcript is in has one dash per letter, two per emoji, however
// many bytes it has and whatever locale the round runs under (cron has none),
// and is cut where it gets longer than 200 characters.
func TestReapFindsTheScratchFolderOfAnyPath(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ name, loc, dir string }{
		{"letters, C", "C", "größe-€"},
		{"letters, UTF-8", "C.UTF-8", "größe-€"},
		{"emoji, C", "C", "a-🚀-b"},
		{"emoji, UTF-8", "C.UTF-8", "a-🚀-b"},
		{"over 200 characters", "C.UTF-8", strings.Repeat("long", 50)},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			s := newScratchRig(t)
			s.env = append(s.env, "LC_ALL="+c.loc)
			wt := filepath.Join(filepath.Dir(s.wt), c.dir)
			s.git(t, s.repo, "worktree", "move", s.wt, wt)
			for _, rec := range s.records(t) {
				b, err := os.ReadFile(rec)
				if err != nil {
					t.Fatal(err)
				}
				s.write(t, rec, strings.ReplaceAll(string(b), s.wt, wt))
			}
			mine := s.session(t, wt, wt, sid+"1")
			// Another directory's, which a cut name may share.
			other := s.session(t, wt, wt+"x", sid+"2")
			out := s.run(t, s.repo, "reap.sh")
			for _, d := range append(mine, wt) {
				if there(d) {
					t.Errorf("%s stayed:\n%s", d, out)
				}
			}
			for _, d := range other {
				if !there(d) {
					t.Errorf("%s belongs to another directory and is gone:\n%s", d, out)
				}
			}
		})
	}
}
