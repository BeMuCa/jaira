//go:build !windows

package role

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// leash returns a process group for a command that would not end by itself:
// cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pgid: leash(t)}. The
// group is killed when the test ends and when this process does, in whatever
// way: its leader reads a pipe that only this process holds open.
func leash(t *testing.T) int {
	t.Helper()
	guard := exec.Command("sh", "-c", "read -r _; kill -KILL 0")
	guard.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	hold, err := guard.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := guard.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = syscall.Kill(-guard.Process.Pid, syscall.SIGKILL)
		_ = hold.Close()
		_ = guard.Wait()
	})
	return guard.Process.Pid
}

// start runs a command in dir until the test ends, with everything it starts.
func start(t *testing.T, dir string, name string, args ...string) *exec.Cmd {
	t.Helper()
	// A fakeClaude just written can still be open for writing in a fork of
	// a parallel test: exec then fails with ETXTBSY until that fork execs.
	var cmd *exec.Cmd
	group := leash(t)
	for i := 0; ; i++ {
		cmd = exec.Command(name, args...)
		cmd.Dir = dir
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pgid: group}
		err := cmd.Start()
		if err == nil {
			break
		}
		if !errors.Is(err, syscall.ETXTBSY) || i == 50 {
			t.Fatal(err)
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Cleanup(func() {
		_ = syscall.Kill(-group, syscall.SIGKILL)
		_ = cmd.Wait()
	})
	return cmd
}

// fakeClaude is a bash binary named claude: its comm is claude, as the real
// one's is, and it runs what -c says.
func fakeClaude(t *testing.T) string {
	t.Helper()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("no bash")
	}
	b, err := os.ReadFile(bash)
	if err != nil {
		t.Skipf("cannot copy bash: %v", err)
	}
	p := filepath.Join(t.TempDir(), "claude")
	if err := os.WriteFile(p, b, 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

// waitFor polls until busy.sh sees something in dir: a child the started
// process forks may not be there yet when Start returns.
func waitFor(t *testing.T, r *reapRig, dir string) {
	t.Helper()
	for range 200 {
		if r.busy(t, r.repo, dir) != "" {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func (r *reapRig) busy(t *testing.T, cwd, dir string) string {
	t.Helper()
	cmd := exec.Command(r.bash, filepath.Join(r.scripts, "busy.sh"), dir)
	cmd.Dir = cwd
	cmd.Env = r.env
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("busy.sh %s: %v\n%s", dir, err, out)
	}
	return string(out)
}

func needProc(t *testing.T) {
	t.Helper()
	if _, err := os.Readlink("/proc/self/cwd"); err != nil {
		t.Skip("no /proc on this machine: the lsof path is a person's check (DoD)")
	}
}

// close-tab.sh and reap.sh ask one question - does something still run in
// this worktree - and give one answer, 'busy: <reason>'. Every case runs
// through both, on a ticket that is done and merged.
func TestBusyIsOneRuleForCloseTabAndReap(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		proc  bool                                         // needs /proc
		setup func(t *testing.T, r *reapRig) (want string) // "" for idle
	}{
		"idle": {false, func(t *testing.T, r *reapRig) string { return "" }},
		"locked with a reason": {false, func(t *testing.T, r *reapRig) string {
			gd := r.git(t, r.wt, "rev-parse", "--absolute-git-dir")
			r.write(t, filepath.Join(gd, "jaira-busy"), "render für das Demo-Video\r\nzweite Zeile\n")
			return "busy: render für das Demo-Video (lock " + filepath.Join(gd, "jaira-busy")
		}},
		"locked without a reason": {false, func(t *testing.T, r *reapRig) string {
			gd := r.git(t, r.wt, "rev-parse", "--absolute-git-dir")
			r.write(t, filepath.Join(gd, "jaira-busy"), "")
			return "busy: locked (lock "
		}},
		"a job in a folder with a space": {true, func(t *testing.T, r *reapRig) string {
			d := filepath.Join(r.wt, "out dir")
			if err := os.MkdirAll(d, 0o755); err != nil {
				t.Fatal(err)
			}
			start(t, d, "sleep", "300")
			return "(sleep) runs in " + d + "\n"
		}},
		// The incident: a render the worker's Bash tool started is claude's
		// grandchild, under the shell the tool runs it in.
		"a Bash-tool job under claude": {true, func(t *testing.T, r *reapRig) string {
			start(t, r.wt, fakeClaude(t), "-c", `bash -c "sleep 301; :" & wait`)
			waitFor(t, r, r.wt)
			return "(sleep) runs in " + r.wt + "\n"
		}},
		// claude's MCP and language servers end with it: they never hold it.
		"claude, its shell and its direct children": {true, func(t *testing.T, r *reapRig) string {
			start(t, r.wt, fakeClaude(t), "-c", `sleep 302 & bash -c "read" </dev/zero & wait`)
			return ""
		}},
		// claude started through its versioned binary: comm is the version,
		// not claude, and its MCP servers still end with it.
		"claude from its versioned binary, and its direct children": {true, func(t *testing.T, r *reapRig) string {
			c := fakeClaude(t)
			v := filepath.Join(t.TempDir(), "claude", "versions", "2.1.999")
			if err := os.MkdirAll(filepath.Dir(v), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Rename(c, v); err != nil {
				t.Fatal(err)
			}
			start(t, r.wt, v, "-c", `sleep 304 & wait`)
			return ""
		}},
		"a job in a sibling worktree": {true, func(t *testing.T, r *reapRig) string {
			d := r.wt + "2"
			if err := os.MkdirAll(d, 0o755); err != nil {
				t.Fatal(err)
			}
			start(t, d, "sleep", "303")
			return ""
		}},
		"a one-off container": {false, func(t *testing.T, r *reapRig) string {
			r.write(t, r.docker+".ps", "c1\nc2\n")
			r.write(t, r.docker+".inspect",
				"/stack-web-1\x1fjaira_ab12cd\x1f\x1f"+r.wt+"\n"+
					"/jaira_ab12cd-render-run-1\x1fjaira_ab12cd\x1fTrue\x1f/var/lib/docker/volumes/x\x1f"+r.wt+"/out dir\n")
			return "busy: container jaira_ab12cd-render-run-1 has " + r.wt + "/out dir mounted"
		}},
		"a container of no project": {false, func(t *testing.T, r *reapRig) string {
			r.write(t, r.docker+".ps", "c1\n")
			r.write(t, r.docker+".inspect", "/ffmpeg\x1f\x1f\x1f"+r.wt+"\n")
			return "busy: container ffmpeg has " + r.wt + " mounted"
		}},
		// The stack worktree-setup started is worktree-teardown's to stop.
		"only a setup stack, and a sibling's container": {false, func(t *testing.T, r *reapRig) string {
			r.write(t, r.docker+".ps", "c1\nc2\n")
			r.write(t, r.docker+".inspect",
				"/stack-db-1\x1fjaira_ab12cd\x1fFalse\x1f"+r.wt+"/db\n"+
					"/other\x1f\x1f\x1f"+r.wt+"2\n")
			return ""
		}},
		// Docker Desktop on WSL names the source by an alias; the distro's
		// mount table says which path it stands for.
		"a container whose bind source is Docker Desktop's alias": {false, func(t *testing.T, r *reapRig) string {
			const a = "docker-desktop-bind-mounts/Ubuntu-24.04/"
			mi := filepath.Join(t.TempDir(), "mountinfo")
			r.write(t, mi,
				"100 1 8:48 "+strings.ReplaceAll(r.wt, " ", `\040`)+"/out /mnt/wsl/"+a+"aaa rw - ext4 /dev/sdd rw\n"+
					"101 1 8:48 "+r.wt+"2 /mnt/wsl/"+a+"bbb rw - ext4 /dev/sdd rw\n")
			r.env = append(r.env, "JAIRA_MOUNTINFO="+mi)
			r.write(t, r.docker+".ps", "c1\nc2\n")
			r.write(t, r.docker+".inspect",
				"/sibling\x1f\x1f\x1f/run/desktop/mnt/host/wsl/"+a+"bbb\n"+
					"/render\x1f\x1f\x1f/run/desktop/mnt/host/wsl/"+a+"aaa\n")
			return "busy: container render has " + r.wt + "/out mounted"
		}},
		"docker does not answer": {false, func(t *testing.T, r *reapRig) string {
			r.write(t, r.docker+".down", "")
			return ""
		}},
		// A daemon that hangs under reap.lock would stall every later round.
		"docker hangs": {false, func(t *testing.T, r *reapRig) string {
			if _, err := exec.LookPath("timeout"); err != nil {
				t.Skip("no timeout(1): busy.sh runs docker unbounded here")
			}
			r.write(t, r.docker+".hangs", "")
			return ""
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if c.proc {
				needProc(t)
			}
			r, parent := newCloseTabRig(t)
			want := c.setup(t, r)
			r.write(t, r.shown, `{"status":"done","question":""}`)
			r.mergedAt(t, r.git(t, r.repo, "rev-parse", "feat/ab12cd"))

			tab := r.closeTab(t, "p1", "--dry-run", "--parent", parent, "AB12CD")
			reap := r.run(t, r.repo, "reap.sh", "--dry-run")
			if want == "" {
				if !strings.Contains(tab, "would close AB12CD") {
					t.Errorf("close-tab.sh: %q, want it closed", tab)
				}
				if !strings.Contains(reap, "would remove "+r.wt+"\n") {
					t.Errorf("reap.sh: %q, want the worktree removed", reap)
				}
				return
			}
			if !strings.HasPrefix(tab, "kept AB12CD: busy: ") || !strings.Contains(tab, want) {
				t.Errorf("close-tab.sh: %q, want kept for %q", tab, want)
			}
			if !strings.Contains(reap, "kept AB12CD: busy: ") || !strings.Contains(reap, want) {
				t.Errorf("reap.sh: %q, want kept for %q", reap, want)
			}
			if strings.Contains(reap, "would close") || strings.Contains(reap, "would remove") {
				t.Errorf("reap.sh would still close or remove:\n%s", reap)
			}
		})
	}
}

// A busy worktree keeps its tabs too, not only the worktree: reap.sh asks
// before it closes anything, and a real run changes nothing.
func TestReapLeavesABusyWorktreeStanding(t *testing.T) {
	t.Parallel()
	needProc(t)
	r := newReapRig(t)
	r.mergedAt(t, r.git(t, r.repo, "rev-parse", "feat/ab12cd"))
	r.write(t, r.shown, `{"status":"done"}`)
	job := start(t, r.wt, "sleep", "304")
	out := r.run(t, r.repo, "reap.sh")
	if !strings.Contains(out, "kept AB12CD: busy: process ") {
		t.Errorf("want busy, got:\n%s", out)
	}
	if r.closedTabs() != "" || len(r.records(t)) != 2 {
		t.Errorf("a tab was closed: %q, records %v", r.closedTabs(), r.records(t))
	}
	if _, err := os.Stat(r.wt); err != nil {
		t.Fatalf("the worktree went: %v", err)
	}
	// The job ends: the next round reaps.
	_ = job.Process.Kill()
	_ = job.Wait()
	out = r.run(t, r.repo, "reap.sh")
	if _, err := os.Stat(r.wt); !os.IsNotExist(err) {
		t.Errorf("worktree still there after the job ended (%v):\n%s", err, out)
	}
}

// busy.sh never counts itself or what started it: close-tab.sh runs from the
// worker's own worktree, and so may whatever wraps it.
func TestBusyDoesNotCountItsOwnAncestors(t *testing.T) {
	t.Parallel()
	needProc(t)
	r := newReapRig(t)
	cmd := exec.Command("timeout", "30", r.bash, filepath.Join(r.scripts, "busy.sh"), r.wt)
	cmd.Dir = r.wt
	cmd.Env = r.env
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if len(out) != 0 {
		t.Errorf("busy.sh counted its caller: %q", out)
	}
	// A directory that is gone holds nothing; no <dir> is a usage error.
	if out := r.busy(t, r.repo, filepath.Join(r.wt, "gone")); out != "" {
		t.Errorf("a missing directory: %q", out)
	}
	if err := exec.Command(r.bash, filepath.Join(r.scripts, "busy.sh")).Run(); err == nil {
		t.Error("busy.sh without <dir>: exit 0, want 2")
	}
}

// A worker that finishes in a person's lane parks its tab whatever runs in
// its worktree: a park closes nothing. The busy rule holds once the cache
// window is over and reap.sh would close it.
func TestBusyLetsAWorkerParkAndHoldsItsClose(t *testing.T) {
	t.Parallel()
	r, parent := newCloseTabRig(t)
	r.write(t, r.shown, `{"status":"signoff","question":""}`)
	lock := filepath.Join(r.git(t, r.wt, "rev-parse", "--absolute-git-dir"), "jaira-busy")
	r.write(t, lock, "export\n")
	if out := r.closeTab(t, "p1", "--parent", parent, "AB12CD"); !strings.Contains(out, "kept AB12CD: cache warm until ") {
		t.Fatalf("close-tab.sh: %q, want the tab parked", out)
	}
	if rec := r.workerRecord(t); !strings.Contains(rec, "parked=") {
		t.Fatalf("no parked= with a lock in place: %q", rec)
	}
	r.env = append(r.env, "JAIRA_CACHE_WINDOW=0")
	if out := r.run(t, r.repo, "reap.sh"); !strings.Contains(out, "kept AB12CD: busy: export") {
		t.Errorf("reap.sh past the window: %q, want kept busy", out)
	}
	if got := r.closedTabs(); got != "" {
		t.Fatalf("closed %q under a lock", got)
	}
	if err := os.Remove(lock); err != nil {
		t.Fatal(err)
	}
	out := r.run(t, r.repo, "reap.sh")
	time.Sleep(300 * time.Millisecond) // close-tab.sh closes in the background
	if got := r.closedTabs(); got != "tp1" {
		t.Errorf("closed %q after the lock went, want tp1:\n%s", got, out)
	}
}
