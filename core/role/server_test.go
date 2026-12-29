//go:build !windows

// Not on Windows: the stubbed machine is this one, and the scripts there
// compare POSIX paths, which Git Bash and git.exe spell differently.

package role

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// serverRig is two machines in one temp directory: here, where a teamlead
// starts a worker, and there, which the hc stub reaches by running the command
// with there's HOME. Both have a clone of the same bare repository. hc and the
// board are stubs; git and the scripts are real.
type serverRig struct {
	bash, tmp, scripts string
	here, there, home  string // the main checkout here; the clone there, and the HOME it is in
	env                []string
}

const serverHC = `#!/usr/bin/env bash
# The hc here: it knows the machines in $RIG/machines and runs what is meant for them.
case "$1" in
  machine) printf '{"machines":['; sep=""
           for m in $(cat "$RIG/machines"); do printf '%s{"name":"%s","state":"connected"}' "$sep" "$m"; sep=,; done
           printf ']}\r\n'; exit 0 ;;
  get)     echo '{"address":"t3","labels":{"herdr.space":"space-1"}}'; exit 0 ;;
esac
[ ! -e "$RIG/down" ] || { echo '{"error":{"kind":"unreachable"}}' >&2; exit 1; }
case "$1" in
  exec) while [ "$1" != -- ]; do shift; done; shift
        # Another reap.sh finishes while this start is under way.
        [ ! -e "$RIG/reaped" ] || rm -f "$RIG"/src/shop/.git/jaira/server/*
        [ ! -e "$RIG/cut" ] || { cat >/dev/null; exit 1; }
        env -u GIT_CONFIG_GLOBAL -u HERDR_ENV -u HERDR_BIN_PATH -u HC_TERMINAL_ID -u HC_BIN HOME="$RIG/home" "$@" | sed 's/$/\r/'
        exit "${PIPESTATUS[0]}" ;;
  send) [ ! -e "$RIG/send-fails" ] || { echo '{"error":{"kind":"blocked"}}' >&2; exit 9; }
        shift; [ "$1" = --json ] && shift
        echo "$*" >> "$RIG/sent" ;;
  *)    echo "unexpected hc $*" >&2; exit 2 ;;
esac
`

const serverHCThere = `#!/usr/bin/env bash
# The hc there: a folder per terminal, holding its label and what was typed.
t="$RIG/terminals"; mkdir -p "$t"
case "$1" in
  ls)   want=""; while [ $# -gt 0 ]; do [ "$1" = --label ] && want="${2#jaira.tab=}"; shift; done
        printf '{"terminals":['; sep=""
        for d in "$t"/*; do
          [ -d "$d" ] || continue
          [ -z "$want" ] || [ "$(cat "$d/label")" = "$want" ] || continue
          printf '%s{"address":"%s","status":"%s"}' "$sep" "${d##*/}" "$(sed 's/^none$//' "$d/status")"; sep=,
        done; echo ']}' ;;
  run)  [ ! -e "$RIG/run-fails" ] || { echo '{"error":{"kind":"spawn_failed"}}' >&2; exit 1; }
        n=1; while ! mkdir "$t/t$n" 2>/dev/null; do n=$((n + 1)); done
        echo "$*" >> "$RIG/ran"
        while [ $# -gt 0 ]; do case "$2" in jaira.tab=*) echo "${2#jaira.tab=}" > "$t/t$n/label" ;; esac; shift; done
        cat "$RIG/status" > "$t/t$n/status" 2>/dev/null || echo working > "$t/t$n/status"
        [ ! -e "$RIG/slow" ] || { echo none > "$t/t$n/status"; (sleep 4; echo working > "$t/t$n/status") >/dev/null 2>&1 & }
        echo "{\"address\":\"t$n\"}" ;;
  get)  [ -d "$t/$2" ] || { echo '{"error":{"kind":"not_found"}}' >&2; exit 3; }
        app=claude-code; st="$(cat "$t/$2/status")"; [ "$st" != none ] || { app=""; st=""; }
        echo "{\"address\":\"$2\",\"status_ms\":$(cat "$RIG/since" 2>/dev/null || date +%s000),\"labels\":{\"jaira.tab\":\"$(cat "$t/$2/label")\"},\"status\":{\"app\":\"$app\",\"state\":\"$st\"}}" ;;
  send) echo "$3" >> "$t/$2/typed"; echo "$3" >> "$RIG/typed"
        [ ! -e "$RIG/worker-writes" ] || echo work > "$(sed "s/^cd '//; s/' && .*//" <<<"$3")/found.txt" ;;
  kill) ;;
  rm)   rm -rf "${t:?}/$2" ;;
  *)    echo "unexpected hc there $*" >&2; exit 2 ;;
esac
`

// newServerRig installs the roles on both sides. realJaira answers what the
// stub does not: 'json get', and 'roles list' off this test's settings.json.
func newServerRig(t *testing.T) *serverRig {
	t.Helper()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skipf("no bash on this machine: %v", err)
	}
	if _, err := exec.LookPath("flock"); err != nil {
		t.Skip("the machine needs flock, and this one stands in for it")
	}
	path := jairaPath(t)
	tmp, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	r := &serverRig{
		bash: bash, tmp: tmp,
		here: filepath.Join(tmp, "src", "shop"),
		home: filepath.Join(tmp, "home"),
	}
	// A blank in the path there, and a ~ in the settings.
	r.there = filepath.Join(r.home, "my projects", "shop")
	r.scripts = filepath.Join(tmp, "skills", "jaira-dispatcher", "scripts")
	for _, d := range []string{filepath.Join(tmp, "skills"), filepath.Join(r.home, ".claude", "skills")} {
		if _, err := install(d, false, true, false); err != nil {
			t.Fatal(err)
		}
	}
	jaira := `#!/usr/bin/env bash
s="$RIG/board"
if [ "$1" = -C ] && [ ! -e "$RIG/real-board" ]; then
  case "$3" in
    show)   cat "$s/shown" 2>/dev/null || exit 5; exit 0 ;;
    lanes)  cat "$s/lanes"; exit 0 ;;
    fetch)  exit 0 ;;
    whoami) echo '{"remote":"origin"}'; exit 0 ;;
    note)   echo "note $5" >> "$s/log"; exit 0 ;;
    set)    echo "set $5" >> "$s/log"; echo '{"status":"in-progress"}' > "$s/shown"; exit 0 ;;
    pull)   echo "pull $4" >> "$s/log"; cp "$s/ref" "$s/shown"; exit 0 ;;
  esac
fi
exec "` + filepath.Join(strings.SplitN(path, string(os.PathListSeparator), 2)[0], "jaira") + `" "$@"
`
	r.write(t, "bin/hc", serverHC)
	r.write(t, "bin/jaira", jaira)
	sleep, err := exec.LookPath("sleep")
	if err != nil {
		t.Fatal(err)
	}
	// After each look watch sleeps JAIRA_WATCH_EVERY, 77 here, which this makes
	// no pause at all; there it stands still when the test wants to kill it.
	r.write(t, "bin/sleep", `#!/usr/bin/env bash
if [ "$1" = 77 ]; then
  [ -e "$RIG/watcher" ] || echo "$PPID" > "$RIG/watcher"
  # Park is read before the look is counted: who counts and then asks to park
  # always gets one more look.
  [ ! -e "$RIG/park" ] || set -- 600
  echo look >> "$RIG/looks"
  [ "$1" != 77 ] || exit 0
  : > "$RIG/parked"
fi
exec "`+sleep+`" "$@"
`)
	r.write(t, "bin-there/hc", serverHCThere)
	r.write(t, "bin-there/jaira", jaira)
	r.write(t, "bin-there/claude", "#!/bin/sh\n")
	r.write(t, "bin-there/docker", "#!/bin/sh\nexit 1\n")
	r.write(t, "bin-there/gh", `#!/usr/bin/env bash
case "$*" in
  "repo view"*) echo '{"isFork":false,"nameWithOwner":"o/shop","url":"https://github.com/o/shop"}' ;;
  *) cat "$RIG/merged" 2>/dev/null || echo '[]' ;;
esac
`)
	// A login shell sets PATH anew, there as on a real machine.
	r.write(t, "home/.profile", "echo 'Welcome to the machine'\nexport PATH='"+filepath.Join(tmp, "bin-there")+":"+path+"'\n")
	r.write(t, "machines", "build\n")
	r.write(t, "board/shown", `{"status":"in-progress","question":""}`)
	r.write(t, "board/lanes", closeTabLanes)
	r.write(t, "jaira-home/settings.json", `{"server":{"machine":"build","max-workers":2,"projects":{"shop":"~/my projects/shop"}}}`)

	r.git(t, tmp, "init", "-q", "--bare", "-b", "master", "origin.git")
	r.git(t, tmp, "clone", "-q", "origin.git", r.here)
	r.write(t, "src/shop/README", "one\n")
	r.git(t, r.here, "add", "README")
	r.git(t, r.here, "commit", "-q", "-m", "one")
	r.git(t, r.here, "push", "-q", "origin", "HEAD:master")
	r.git(t, tmp, "clone", "-q", "origin.git", r.there)
	// What the clone there lacks, and one thing it has already.
	r.git(t, r.here, "config", "user.name", "Someone Ä")
	r.git(t, r.here, "config", "user.email", "someone@example.com")
	r.git(t, r.here, "config", "merge.jaira.driver", `"/here/bin/jaira" merge-driver %O %A %B`)
	r.git(t, r.here, "config", "jaira.forge", "github")
	r.git(t, r.there, "config", "user.email", "own@example.com")
	// A remote nobody can reach is no reason to stop.
	r.git(t, r.there, "remote", "add", "old", filepath.Join(tmp, "gone.git"))
	// The board is where jaira finds its project; it is on no branch here.
	for _, clone := range []string{"src/shop", "home/my projects/shop"} {
		r.write(t, clone+"/.jaira/tickets/.keep", "")
		r.write(t, clone+"/.git/info/exclude", ".jaira/\n")
	}

	r.env = append(os.Environ(), "RIG="+tmp, "JAIRA_HOME="+filepath.Join(tmp, "jaira-home"),
		"JAIRA_NO_FETCH=1", "JAIRA_NO_SNAPSHOT=1", "JAIRA_NO_UPDATE_CHECK=1", "JAIRA_WATCH_EVERY=77",
		"WSL_DISTRO_NAME=", "HERDR_ENV=", "HERDR_BIN_PATH=", "HC_TERMINAL_ID=t3", "HC_BIN=", "JAIRA_BRANCH_PREFIX=",
		"CLAUDE_CONFIG_DIR=", "HERDR_PANE_ID=", "TMPDIR="+tmp,
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com",
		"PATH="+filepath.Join(tmp, "bin")+string(os.PathListSeparator)+path)
	return r
}

// write puts a file under the rig's directory; what starts with #! can run.
func (r *serverRig) write(t *testing.T, rel, body string) {
	t.Helper()
	p := filepath.Join(r.tmp, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	mode := os.FileMode(0o644)
	if strings.HasPrefix(body, "#!") {
		mode = 0o755
	}
	if err := os.WriteFile(p, []byte(body), mode); err != nil {
		t.Fatal(err)
	}
}

func (r *serverRig) read(rel string) string {
	b, _ := os.ReadFile(filepath.Join(r.tmp, rel))
	return string(b)
}

func (r *serverRig) git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func (r *serverRig) cmd(script string, args ...string) *exec.Cmd {
	cmd := exec.Command(r.bash, append([]string{filepath.Join(r.scripts, script)}, args...)...)
	cmd.Dir, cmd.Env = r.here, r.env
	return cmd
}

// run returns what the script printed, both streams, and its exit code.
func (r *serverRig) run(t *testing.T, script string, args ...string) (string, int) {
	t.Helper()
	cmd := r.cmd(script, args...)
	out, err := cmd.CombinedOutput()
	if err != nil && cmd.ProcessState == nil {
		t.Fatal(err)
	}
	return string(out), cmd.ProcessState.ExitCode()
}

func (r *serverRig) start(t *testing.T, id string) (string, int) {
	t.Helper()
	return r.run(t, "spawn.sh", "--on", "build", strings.ToLower(id), id, "worker", r.here)
}

func (r *serverRig) worktree(slug string) string {
	return filepath.Join(filepath.Dir(r.there), ".worktrees", "shop-"+slug)
}

func (r *serverRig) tabs() int {
	l, _ := os.ReadDir(filepath.Join(r.tmp, "terminals"))
	return len(l)
}

func (r *serverRig) recorded(id string) bool {
	_, err := os.Stat(filepath.Join(r.here, ".git", "jaira", "server", id))
	return err == nil
}

// nothingThere fails when a start left a tab, a worktree, a branch or a record.
func (r *serverRig) nothingThere(t *testing.T) {
	t.Helper()
	if n := r.tabs(); n != 0 {
		t.Errorf("%d tabs left there", n)
	}
	if _, err := os.Stat(r.worktree("ab12cd")); err == nil {
		t.Error("the worktree is left there")
	}
	if b := r.git(t, r.there, "branch", "--list", "feat/*"); b != "" {
		t.Errorf("branch left there: %s", b)
	}
	if r.recorded("AB12CD") {
		t.Error("a record is left here")
	}
}

// The worker starts there: worktree and branch from the remote's default
// branch as it is now, a tab, and its request on claude's command line, with
// the ticket for a parent. Nothing is made here but the record.
func TestServerStartsAWorkerThere(t *testing.T) {
	t.Parallel()
	r := newServerRig(t)
	r.write(t, "src/shop/README", "two\n")
	r.git(t, r.here, "commit", "-qam", "two")
	r.git(t, r.here, "push", "-q", "origin", "HEAD:master")
	out, rc := r.start(t, "AB12CD")
	if rc != 0 || !strings.HasSuffix(out, "build/t1\n") {
		t.Fatalf("exit %d: %s", rc, out)
	}
	if !strings.Contains(out, "a person picks the mode") {
		t.Errorf("nothing said about the permission mode: %s", out)
	}
	wt := r.worktree("ab12cd")
	if got, want := r.git(t, wt, "rev-parse", "HEAD"), r.git(t, r.here, "rev-parse", "HEAD"); got != want {
		t.Errorf("the worktree stands on %s, the default branch on %s", got, want)
	}
	if got := r.git(t, wt, "branch", "--show-current"); got != "feat/ab12cd" {
		t.Errorf("branch %q", got)
	}
	if got := r.read("typed"); !strings.Contains(got, "claude '/jaira-worker AB12CD --parent ticket ") || !strings.Contains(got, "; push the branch after every commit, never with force, ") || strings.Count(got, "\n") != 1 {
		t.Errorf("typed %q", got)
	}
	if !r.recorded("AB12CD") {
		t.Error("no record here")
	}
	// Seen in the Herdr App: the space of the tab it was started from.
	if got := r.read("ran"); !strings.Contains(got, "--outlive-parent") ||
		!strings.Contains(got, "--label jaira.tab=AB12CD/worker --label herdr.space=space-1") {
		t.Errorf("hc run there got %q", got)
	}
	// What the fresh clone lacked, in that clone alone; its own stays.
	for k, want := range map[string]string{
		"user.name": "Someone Ä", "user.email": "own@example.com", "jaira.forge": "github",
		"merge.jaira.driver": `"` + filepath.Join(r.tmp, "bin-there", "jaira") + `" merge-driver %O %A %B`,
	} {
		if got := r.git(t, r.there, "config", "--local", k); got != want {
			t.Errorf("%s there is %q, want %q", k, got, want)
		}
	}
	if got := r.read("home/.gitconfig"); got != "" {
		t.Errorf("the global git config there was written: %q", got)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(r.here), ".worktrees")); err == nil {
		t.Error("a worktree was made here")
	}

	// A second start finds the first one's worker, a local one the record.
	if out, rc := r.start(t, "AB12CD"); rc != 3 || !strings.Contains(out, "build/t1") || r.tabs() != 1 {
		t.Errorf("second start: exit %d, %d tabs: %s", rc, r.tabs(), out)
	}
	cmd := r.cmd("spawn.sh", "ab12cd", "ab12cd", "worker", r.here)
	cmd.Env = append(cmd.Env, "HERDR_ENV=1")
	if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "AB12CD is worked on build") && !strings.Contains(string(out), "is worked on build") {
		t.Errorf("a second worker here: %v %s", err, out)
	}

	// By its full id it is the same ticket, there and here.
	const ulid = "01MAH6DX3J94921RAQF2AB12CD"
	if out, rc := r.run(t, "spawn.sh", "--on", "build", "ab12cd", ulid, "worker", r.here); rc != 3 || !strings.Contains(out, "build/t1") || r.tabs() != 1 {
		t.Errorf("by its full id: exit %d, %d tabs: %s", rc, r.tabs(), out)
	}
	cmd = r.cmd("spawn.sh", "ab12cd", ulid, "worker", r.here)
	cmd.Env = append(cmd.Env, "HERDR_ENV=1")
	if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "is worked on build") {
		t.Errorf("a second worker here by its full id: %v %s", err, out)
	}

	// The limit counts every worker tab there.
	if out, rc := r.start(t, "EF34GH"); rc != 0 {
		t.Fatalf("second ticket: exit %d: %s", rc, out)
	}
	if out, rc := r.start(t, "JK56MN"); rc != 3 || !strings.Contains(out, "2 of 2 workers are open there") || r.recorded("JK56MN") {
		t.Errorf("past the limit: exit %d: %s", rc, out)
	}
}

// Without the person's entry nothing starts there, and the reason is said.
func TestServerStartNeedsThePersonsEntry(t *testing.T) {
	t.Parallel()
	r := newServerRig(t)
	for name, c := range map[string]struct{ settings, says string }{
		"no file":         {"", `no "server" entry`},
		"no entry":        {`{"dispatch":"worker"}`, `no "server" entry`},
		"another project": {`{"server":{"machine":"build","max-workers":2,"projects":{"other":"~/other"}}}`, `project "shop" is not under "projects"`},
		"another machine": {`{"server":{"machine":"big","max-workers":2,"projects":{"shop":"~/shop"}}}`, `names the machine 'big', not 'build'`},
		"no limit":        {`{"server":{"machine":"build","projects":{"shop":"~/shop"}}}`, `"max-workers"`},
		"broken entry":    {`{"server":"build"}`, "does not parse"},
	} {
		r.write(t, "jaira-home/settings.json", c.settings)
		out, rc := r.start(t, "AB12CD")
		if rc != 3 || !strings.Contains(out, "not allowed: ") || !strings.Contains(out, c.says) {
			t.Errorf("%s: exit %d, want 3 and %q: %s", name, rc, c.says, out)
		}
		r.nothingThere(t)
	}
	if out, rc := r.run(t, "spawn.sh", "--on", "build", "ab12cd", "AB12CD", "review", r.here); rc != 2 {
		t.Errorf("a single lane there: exit %d: %s", rc, out)
	}
}

// Everything missing there is named at once, and nothing is started.
func TestServerStartNamesWhatIsMissingThere(t *testing.T) {
	t.Parallel()
	r := newServerRig(t)
	if err := os.Remove(filepath.Join(r.tmp, "bin-there", "claude")); err != nil {
		t.Fatal(err)
	}
	// PATH without this machine's own claude, git and the rest linked in.
	r.linkTools(t)
	r.write(t, "bin-there/jaira", "#!/bin/sh\nexit 2\n")
	r.write(t, "home/.claude/skills/jaira-dispatcher/scripts/spawn.sh", "#!/bin/sh\necho old\n")
	r.git(t, r.there, "remote", "set-url", "origin", filepath.Join(r.tmp, "gone.git"))
	out, rc := r.start(t, "AB12CD")
	if rc != 3 {
		t.Fatalf("exit %d: %s", rc, out)
	}
	for _, want := range []string{"missing there: ", "jaira (or it is too old)", "Claude Code (claude)", "roles as new as here",
		"access to push to origin", "the right clone at", "nothing was installed or started"} {
		if !strings.Contains(out, want) {
			t.Errorf("not named: %q in %s", want, out)
		}
	}
	r.nothingThere(t)

	r.write(t, "jaira-home/settings.json", `{"server":{"machine":"build","max-workers":2,"projects":{"shop":"~/nowhere"}}}`)
	if out, _ := r.start(t, "AB12CD"); !strings.Contains(out, "a clone at "+r.home+"/nowhere") {
		t.Errorf("no clone: %s", out)
	}
}

// linkTools gives there a PATH of its own, of the tools the scripts call.
func (r *serverRig) linkTools(t *testing.T) {
	t.Helper()
	for _, n := range strings.Fields("bash sh env git flock grep sed tr tail head cat ls mkdir rm mktemp dirname basename seq sleep cksum cut sort uname") {
		p, err := exec.LookPath(n)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(p, filepath.Join(r.tmp, "bin-there", n)); err != nil {
			t.Fatal(err)
		}
	}
	r.write(t, "home/.profile", "export PATH='"+filepath.Join(r.tmp, "bin-there")+"'\n")
	r.write(t, "home/.bashrc", "export PATH='"+filepath.Join(r.tmp, "bin-there")+"'\n")
}

// A step that fails there takes back what this start made. Work found in the
// worktree is nowhere else: it stays, and is named.
func TestServerStartLeavesNoHalfStart(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		file, body string
		left       bool
	}{
		"no tab":                      {file: "run-fails"},
		"claude does not come up":     {file: "status", body: "none\n"},
		"setup of the worktree fails": {file: "home/my projects/shop/.jaira/worktree-setup", body: "#!/bin/sh\nexit 1\n"},
		// hc ends what runs past its deadline; the start was told to stop
		// while the worktree was made, and a tab opened after that.
		"cut off halfway": {file: "home/my projects/shop/.jaira/worktree-setup",
			body: "#!/bin/sh\nkill -TERM $(ps -o ppid= -p $PPID)\n"},
		"claude down, work left there": {file: "status", body: "none\n", left: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newServerRig(t)
			r.write(t, c.file, c.body)
			if c.left {
				r.write(t, "worker-writes", "")
			}
			out, rc := r.start(t, "AB12CD")
			if rc != 1 {
				t.Fatalf("exit %d: %s", rc, out)
			}
			if !c.left {
				if !strings.Contains(out, "removed again") {
					t.Errorf("said %s", out)
				}
				r.nothingThere(t)
				return
			}
			if !strings.Contains(out, "still there, look at it: worktree "+r.worktree("ab12cd")+", which holds work") {
				t.Errorf("said %s", out)
			}
			if _, err := os.Stat(filepath.Join(r.worktree("ab12cd"), "found.txt")); err != nil || !r.recorded("AB12CD") {
				t.Errorf("work or record gone: %v", err)
			}
		})
	}
}

// Two starts at once: of one ticket only one opens a tab, and the other takes
// nothing of it away; of two tickets for the last place only one gets it.
func TestServerStartsOneAtATime(t *testing.T) {
	t.Parallel()
	for name, ids := range map[string][2]string{"one ticket": {"AB12CD", "AB12CD"}, "one place": {"AB12CD", "EF34GH"}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newServerRig(t)
			r.write(t, "jaira-home/settings.json", `{"server":{"machine":"build","max-workers":1,"projects":{"shop":"~/my projects/shop"}}}`)
			codes := make(chan int, 2)
			for _, id := range ids {
				cmd := r.cmd("spawn.sh", "--on", "build", strings.ToLower(id), id, "worker", r.here)
				go func() { _ = cmd.Run(); codes <- cmd.ProcessState.ExitCode() }()
			}
			if a, b := <-codes, <-codes; a+b != 3 || a*b != 0 {
				t.Errorf("exits %d and %d, want 0 and 3", a, b)
			}
			wts, _ := filepath.Glob(r.worktree("*"))
			if r.tabs() != 1 || len(wts) != 1 {
				t.Errorf("%d tabs, worktrees %v", r.tabs(), wts)
			}
		})
	}
}

// Work on the ticket that only this machine has stops a start there.
func TestServerStartRefusesATicketWorkedOnHere(t *testing.T) {
	t.Parallel()
	r := newServerRig(t)
	wt := filepath.Join(r.tmp, "wt")
	r.git(t, r.here, "worktree", "add", "-q", wt, "-b", "feat/ab12cd")
	if out, rc := r.start(t, "AB12CD"); rc != 3 || !strings.Contains(out, "worked on here") {
		t.Errorf("worktree here: exit %d: %s", rc, out)
	}
	r.git(t, wt, "commit", "-q", "--allow-empty", "-m", "work")
	r.git(t, r.here, "worktree", "remove", wt)
	if out, rc := r.start(t, "AB12CD"); rc != 3 || !strings.Contains(out, "push it first") {
		t.Errorf("commits here: exit %d: %s", rc, out)
	}
	r.nothingThere(t)
	// Under another branch it is the ticket's all the same.
	r.git(t, r.here, "worktree", "add", "-q", wt, "-b", "feat/colour")
	r.git(t, r.here, "push", "-q", "origin", "feat/ab12cd")
	for _, msg := range []string{"feat(EF34GH, AB12CD): work", "Fix(ab12cd): x", "fix: x\n\nRefs 01MAH6DX3J94921RAQF2AB12CD"} {
		r.git(t, wt, "commit", "-q", "--allow-empty", "-m", msg)
		if out, rc := r.start(t, "AB12CD"); rc != 3 || !strings.Contains(out, "has commits here") {
			t.Errorf("%q on another branch: exit %d: %s", msg, rc, out)
		}
		r.git(t, wt, "reset", "-q", "--hard", "HEAD~1")
	}
	r.git(t, wt, "checkout", "-q", "--detach")
	r.git(t, wt, "commit", "-q", "--allow-empty", "-m", "fix(AB12CD): x")
	if out, rc := r.start(t, "AB12CD"); rc != 3 || !strings.Contains(out, "has commits here") {
		t.Errorf("commits on no branch: exit %d: %s", rc, out)
	}
	r.git(t, wt, "checkout", "-q", "feat/colour")
	// Neither stands in the way of the start below: the handle inside a longer
	// word, and a worktree that has no commit yet.
	r.git(t, wt, "commit", "-q", "--allow-empty", "-m", "This reverts commit 9f0ab12cd3c4d5.")
	r.git(t, r.here, "worktree", "remove", wt)
	r.git(t, r.here, "worktree", "add", "-q", "--detach", wt)
	r.git(t, wt, "checkout", "-q", "--orphan", "empty")
	// A tab here works it without a branch of its own; a chat about it does not.
	for _, lane := range []string{"worker", "review", "discuss"} {
		r.write(t, "src/shop/.git/jaira/panes/p1", "pane=p1\nticket=ab12cd\nlane="+lane+"\nworktree="+r.here+"\n")
		if lane == "discuss" {
			break
		}
		if out, rc := r.start(t, "AB12CD"); rc != 3 || !strings.Contains(out, "is worked on here, in "+r.here) {
			t.Errorf("a %s tab here: exit %d: %s", lane, rc, out)
		}
	}
	// Pushed, the worker there goes on from it.
	if out, rc := r.start(t, "AB12CD"); rc != 0 {
		t.Fatalf("pushed: exit %d: %s", rc, out)
	}
	if got, want := r.git(t, r.worktree("ab12cd"), "rev-parse", "HEAD"), r.git(t, r.here, "rev-parse", "feat/ab12cd"); got != want {
		t.Errorf("there on %s, pushed was %s", got, want)
	}
}

// Started from Windows, the merge driver here names jaira.exe.
func TestServerStartTakesTheDriverOfAnExe(t *testing.T) {
	t.Parallel()
	r := newServerRig(t)
	r.git(t, r.here, "config", "merge.jaira.driver", `"C:\\Users\\some one\\bin\\jaira.exe" merge-driver %O %A %B`)
	if out, rc := r.start(t, "AB12CD"); rc != 0 {
		t.Fatalf("exit %d: %s", rc, out)
	}
	want := `"` + filepath.Join(r.tmp, "bin-there", "jaira") + `" merge-driver %O %A %B`
	if got := r.git(t, r.there, "config", "merge.jaira.driver"); got != want {
		t.Errorf("driver there: %s, want %s", got, want)
	}
}

// One repository is one repository however its remote is written.
func TestServerKnowsARemoteByAnyOfItsURLs(t *testing.T) {
	t.Parallel()
	r := newServerRig(t)
	for url, want := range map[string]string{
		"https://host/o/Shop.git":                 "host/o/shop",
		"https://host:8443/o/shop":                "host/o/shop",
		"https://someone:secret@host:8443/o/shop": "host/o/shop",
		"git@host:o/shop.git":                     "host/o/shop",
		"ssh://git@host/o/shop.git":               "host/o/shop",
		"ssh://git@host:2222/o/shop.git/":         "host/o/shop",
		"git@host:2222/shop.git":                  "host/2222/shop", // a group, not a port
		"https://[2001:DB8::1]/o/Shop.git":        "[2001:db8::1]/o/shop",
		"https://a:b@[2001:db8::1]:8443/o/shop":   "[2001:db8::1]/o/shop",
		"ssh://git@[2001:db8::1]/o/shop.git":      "[2001:db8::1]/o/shop",
		"ssh://git@[2001:db8::1]:2222/o/shop/":    "[2001:db8::1]/o/shop",
		"git@[2001:db8::1]:o/shop.git":            "[2001:db8::1]/o/shop",
		"[2001:db8::1]:o/shop":                    "[2001:db8::1]/o/shop",
		"https://[2001:db8::2]/o/shop":            "[2001:db8::2]/o/shop", // another host
	} {
		out, err := exec.Command(r.bash, "-c", `eval "$(sed -n '/^url_id() {/,/^}/p' "$1")"; url_id "$2"`, "-",
			filepath.Join(r.scripts, "server.sh"), url).CombinedOutput()
		if got := strings.TrimSpace(string(out)); err != nil || got != want {
			t.Errorf("%s: %q (%v), want %s", url, got, err, want)
		}
	}
}

// A reap.sh that ends while a start is under way finds no tab there yet; the
// record it takes away is written again.
func TestServerStartOutlivesAReapBesideIt(t *testing.T) {
	t.Parallel()
	r := newServerRig(t)
	r.write(t, "reaped", "")
	if out, rc := r.start(t, "AB12CD"); rc != 0 || !r.recorded("AB12CD") {
		t.Errorf("exit %d, recorded %v: %s", rc, r.recorded("AB12CD"), out)
	}
}

// 'Trust this folder?' is a person's: the tab stays, and the start says so.
func TestServerStartLeavesTheTrustDialogToThePerson(t *testing.T) {
	t.Parallel()
	r := newServerRig(t)
	r.write(t, "status", "blocked\n")
	out, rc := r.start(t, "AB12CD")
	if rc != 0 || !strings.Contains(out, "a person answers it in that tab") || r.tabs() != 1 {
		t.Fatalf("exit %d, %d tabs: %s", rc, r.tabs(), out)
	}
	if got := r.read("typed"); strings.Count(got, "\n") != 1 {
		t.Errorf("something was typed at the dialog: %q", got)
	}
}

// The record of a worker that runs is the only way to it: a start with another
// slug, machine or clone is refused before it, and leaves it as it was.
func TestServerStartKeepsTheRecordOfARunningWorker(t *testing.T) {
	t.Parallel()
	r := newServerRig(t)
	if out, rc := r.start(t, "AB12CD"); rc != 0 {
		t.Fatal(out)
	}
	const rec = "src/shop/.git/jaira/server/AB12CD"
	before := r.read(rec)
	r.write(t, "machines", "build\nbig\n")
	refused := func(what string, args ...string) {
		t.Helper()
		out, rc := r.run(t, "spawn.sh", append([]string{"--on"}, args...)...)
		if rc != 3 || !strings.Contains(out, "was started on build already") || r.read(rec) != before || r.tabs() != 1 {
			t.Errorf("%s: exit %d, %d tabs, record %q: %s", what, rc, r.tabs(), r.read(rec), out)
		}
	}
	refused("another slug", "build", "other", "AB12CD", "worker", r.here)
	r.write(t, "jaira-home/settings.json", `{"server":{"machine":"build","max-workers":2,"projects":{"shop":"~/other"}}}`)
	refused("another clone", "build", "ab12cd", "AB12CD", "worker", r.here)
	r.write(t, "jaira-home/settings.json", `{"server":{"machine":"big","max-workers":2,"projects":{"shop":"~/my projects/shop"}}}`)
	refused("another machine", "big", "ab12cd", "AB12CD", "worker", r.here)
}

// An answer that is lost keeps the record: a worker may run there.
func TestServerStartCutOffKeepsTheRecord(t *testing.T) {
	t.Parallel()
	r := newServerRig(t)
	r.write(t, "cut", "")
	out, rc := r.start(t, "AB12CD")
	if rc != 1 || !strings.Contains(out, "is not known") || !r.recorded("AB12CD") {
		t.Errorf("exit %d: %s", rc, out)
	}
}

// Under WSL the machine is asked for at the Herdr App's hc.exe when the hc in
// WSL does not know it; nowhere else.
func TestServerFindsTheWindowsHcUnderWSL(t *testing.T) {
	t.Parallel()
	r := newServerRig(t)
	r.write(t, "bin/hc.exe", serverHC)
	r.write(t, "bin/hc", "#!/bin/sh\necho '{\"machines\":[]}'\n")
	if out, rc := r.start(t, "AB12CD"); rc != 3 || !strings.Contains(out, "no hc here knows a machine 'build'") {
		t.Errorf("outside WSL: exit %d: %s", rc, out)
	}
	r.env = append(r.env, "WSL_DISTRO_NAME=Ubuntu")
	if out, rc := r.start(t, "AB12CD"); rc != 0 || !strings.HasSuffix(out, "build/t1\n") {
		t.Errorf("under WSL: exit %d: %s", rc, out)
	}
}

// watchLimit ends a watch that hangs. It is no measure of a busy machine.
const watchLimit = 3 * time.Minute

// watchFor runs watch until it ends, or fails after a while.
func (r *serverRig) watchFor(t *testing.T, args ...string) string {
	t.Helper()
	out, ended := r.watchUntil(t, func() bool { return false }, args...)
	if !ended {
		t.Fatalf("watch did not end: %s", out)
	}
	return out
}

// watchForget lets a watch see the ticket back at work.
func (r *serverRig) watchForget(t *testing.T, id string) {
	t.Helper()
	seen := filepath.Join(r.here, ".git", "jaira", "server-seen", id)
	forgotten := func() bool {
		_, err := os.Stat(seen)
		return os.IsNotExist(err)
	}
	looked := r.looks()
	if out, ended := r.watchUntil(t, func() bool { return r.looks() > looked && forgotten() }); ended {
		t.Fatalf("watch ended with nothing new: %s", out)
	}
	if !forgotten() {
		t.Fatal("what was said before is still remembered")
	}
}

// looks counts the looks that watches have finished without news.
func (r *serverRig) looks() int { return strings.Count(r.read("looks"), "\n") }

// quiet fails when watch ends by itself within three looks.
func (r *serverRig) quiet(t *testing.T) {
	t.Helper()
	want := r.looks() + 3
	// The look that watch stands still after is the third.
	if out, ended := r.watchUntil(t, func() bool { return r.looks() >= want-1 }); ended {
		t.Fatalf("watch ended with nothing new: %s", out)
	}
	if r.looks() < want {
		t.Fatal("watch did not get to three looks")
	}
}

// watchUntil runs watch until it ends by itself, which it reports, or until
// enough holds or watchLimit is over, and then kills it: between two looks, so
// that no git is cut off and leaves its lock to the next watch.
func (r *serverRig) watchUntil(t *testing.T, enough func() bool, args ...string) (string, bool) {
	t.Helper()
	cmd := r.cmd("server.sh", append([]string{"watch"}, args...)...)
	group := leash(t)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pgid: group}
	var out strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	park, parked := filepath.Join(r.tmp, "park"), filepath.Join(r.tmp, "parked")
	defer func() { _, _ = os.Remove(park), os.Remove(parked) }()
	limit, parking := time.After(watchLimit), false
	for {
		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("watch: %v\n%s", err, out.String())
			}
			return out.String(), true
		case <-limit:
		case <-time.After(20 * time.Millisecond):
			if !parking && enough() {
				r.write(t, "park", "")
				parking = true
			}
			if _, err := os.Stat(parked); err != nil {
				continue
			}
		}
		_ = syscall.Kill(-group, syscall.SIGKILL)
		<-done
		return out.String(), false
	}
}

// TestServerWatchHelper is the test process TestServerWatchEndsWithItsTest ends.
func TestServerWatchHelper(t *testing.T) {
	here := os.Getenv("JAIRA_TEST_WATCH_IN")
	if here == "" {
		t.Skip("only as the process another test ends")
	}
	r := &serverRig{bash: "bash", tmp: os.Getenv("RIG"), here: here, env: os.Environ()}
	r.scripts = filepath.Join(r.tmp, "skills", "jaira-dispatcher", "scripts")
	r.watchFor(t)
}

// A watch ends with the test process that started it, also when that is killed
// or runs into go test's time limit, which is a SIGQUIT.
func TestServerWatchEndsWithItsTest(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("ps"); err != nil {
		t.Skip("no ps to see the watch with")
	}
	for _, sig := range []syscall.Signal{syscall.SIGKILL, syscall.SIGQUIT} {
		t.Run(sig.String(), func(t *testing.T) {
			t.Parallel()
			r := newServerRig(t)
			if out, rc := r.start(t, "AB12CD"); rc != 0 {
				t.Fatal(out)
			}
			test := exec.Command(os.Args[0], "-test.run=^TestServerWatchHelper$")
			test.Env = append(r.env, "JAIRA_TEST_WATCH_IN="+r.here)
			test.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pgid: leash(t)}
			if err := test.Start(); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = test.Process.Kill() })
			wait := func(what string, ok func() bool) {
				t.Helper()
				for end := time.Now().Add(watchLimit / 3); !ok(); time.Sleep(20 * time.Millisecond) {
					if time.Now().After(end) {
						t.Fatal(what)
					}
				}
			}
			wait("watch never looked", func() bool { return r.looks() > 0 })
			var watch int
			if _, err := fmt.Sscan(r.read("watcher"), &watch); err != nil {
				t.Fatal(err)
			}
			// A dead one nobody waits for stays a zombie, as in a container.
			gone := func() bool {
				stat, _ := exec.Command("ps", "-o", "stat=", "-p", fmt.Sprint(watch)).Output()
				return len(stat) == 0 || stat[0] == 'Z'
			}
			if gone() {
				t.Fatal("watch does not run")
			}
			// One that outlived its test does not outlive this one.
			t.Cleanup(func() {
				if t.Failed() && !gone() {
					_ = syscall.Kill(watch, syscall.SIGKILL)
				}
			})
			_ = test.Process.Signal(sig)
			_ = test.Wait()
			wait("watch outlived its test", gone)
		})
	}
}

// Without a pause between two looks, watch would keep a processor busy.
func TestServerWatchAlwaysPauses(t *testing.T) {
	t.Parallel()
	r := newServerRig(t)
	if out, rc := r.start(t, "AB12CD"); rc != 0 {
		t.Fatal(out)
	}
	// A sleep that fails ends watch.
	r.write(t, "bin/sleep", "#!/bin/sh\necho \"$1\" >> \"$RIG/slept\"\nexit 1\n")
	for _, every := range []string{"0", "00", "10"} {
		cmd := r.cmd("server.sh", "watch")
		cmd.Env = append(cmd.Env, "JAIRA_WATCH_EVERY="+every)
		_ = cmd.Run()
	}
	if got := r.read("slept"); got != "1\n1\n10\n" {
		t.Errorf("slept %q", got)
	}
}

// A question wakes the teamlead once; the answer goes onto the ticket, then to
// the tab, and clears the question.
func TestServerCarriesAQuestionAndItsAnswer(t *testing.T) {
	t.Parallel()
	r := newServerRig(t)
	if out, rc := r.start(t, "AB12CD"); rc != 0 {
		t.Fatal(out)
	}
	r.quiet(t)
	r.write(t, "board/shown", `{"status":"in-progress","question":"red or blue?"}`)
	if out := r.watchFor(t); !strings.HasPrefix(out, "needs you: AB12CD asks: red or blue?") {
		t.Fatalf("watch said %q", out)
	}
	r.quiet(t)

	r.write(t, "send-fails", "")
	if out, rc := r.run(t, "server.sh", "answer", "AB12CD", "blue, über alles"); rc != 1 || !strings.Contains(out, "not delivered") {
		t.Errorf("failed send: exit %d: %s", rc, out)
	}
	if got := r.read("board/log"); got != "note answer: blue, über alles\n" {
		t.Errorf("after a failed send the board got %q; the question has to stay", got)
	}
	_ = os.Remove(filepath.Join(r.tmp, "send-fails"))
	_ = os.Remove(filepath.Join(r.tmp, "board", "log"))
	// Noted whatever the ticket holds already: "1" is part of an older answer.
	r.write(t, "board/shown", `{"status":"in-progress","question":"red or blue?","body":"- answer: blue, über alles 1\n"}`)
	if out, rc := r.run(t, "server.sh", "answer", "ab12cd", "blue, über alles"); rc != 0 {
		t.Fatalf("exit %d: %s", rc, out)
	}
	if got := r.read("sent"); got != "build/t1 -- answer AB12CD: blue, über alles\n" {
		t.Errorf("sent %q", got)
	}
	if got := r.read("board/log"); got != "note answer: blue, über alles\nset question=\n" {
		t.Errorf("board got %q", got)
	}
	// The same question asked again is news again.
	r.quiet(t)
	r.write(t, "board/shown", `{"status":"in-progress","question":"red or blue?"}`)
	if out := r.watchFor(t, "ab12cd"); !strings.Contains(out, "red or blue?") {
		t.Errorf("asked again: %q", out)
	}

	// A dialog, a tab that is gone, a machine that is off: nothing is sent or noted.
	before := r.read("board/log")
	r.write(t, "terminals/t1/status", "blocked\n")
	if out, rc := r.run(t, "server.sh", "answer", "AB12CD", "x"); rc != 1 || !strings.Contains(out, "dialog") {
		t.Errorf("dialog: exit %d: %s", rc, out)
	}
	// A shell would run the answer as a command.
	r.write(t, "terminals/t1/status", "none\n")
	if out, rc := r.run(t, "server.sh", "answer", "AB12CD", "x"); rc != 1 || !strings.Contains(out, "claude does not run in build/t1") {
		t.Errorf("claude gone: exit %d: %s", rc, out)
	}
	r.write(t, "down", "")
	if out, rc := r.run(t, "server.sh", "answer", "AB12CD", "x"); rc != 1 || !strings.Contains(out, "does not answer") {
		t.Errorf("off: exit %d: %s", rc, out)
	}
	_ = os.Remove(filepath.Join(r.tmp, "down"))
	_ = os.RemoveAll(filepath.Join(r.tmp, "terminals", "t1"))
	if out, rc := r.run(t, "server.sh", "answer", "AB12CD", "x"); rc != 1 || !strings.Contains(out, "no tab") {
		t.Errorf("gone: exit %d: %s", rc, out)
	}
	if r.read("board/log") != before {
		t.Errorf("board got %q", r.read("board/log"))
	}
}

// What the cockpit hands over goes to the worker there while claude runs in
// its tab, else to a new one in the same worktree, never to two; asked before
// the ticket moves, a machine that is off or a dialog stops it.
func TestServerTellsTheWorkerThere(t *testing.T) {
	t.Parallel()
	const text = "[jaira-cockpit] Ticket AB12CD came back. Reason: ein Fehler, \"$x\""
	for name, c := range map[string]struct {
		setup       func(t *testing.T, r *serverRig)
		check       string // what --check says, "build" where it lets it through
		start, tell string // what comes out of --start and without a flag
		sent, runs  int    // lines sent and starts, after both
	}{
		"at work": {func(*testing.T, *serverRig) {}, "build", "old build/t1", "old build/t1", 2, 1},
		"idle": {func(t *testing.T, r *serverRig) {
			r.write(t, "terminals/t1/status", "idle\n")
		}, "build", "old build/t1", "old build/t1", 2, 1},
		"claude ended": {func(t *testing.T, r *serverRig) {
			r.write(t, "terminals/t1/status", "none\n")
		}, "build", "new build/t1", "no worker runs on build", 0, 2},
		"tab gone": {func(t *testing.T, r *serverRig) {
			_ = os.RemoveAll(filepath.Join(r.tmp, "terminals", "t1"))
		}, "build", "new build/t1", "no worker runs on build", 0, 2},
		"claude ended, no other room": {func(t *testing.T, r *serverRig) {
			r.write(t, "terminals/t1/status", "none\n")
			r.write(t, "jaira-home/settings.json", `{"server":{"machine":"build","max-workers":1,"projects":{"shop":"~/my projects/shop"}}}`)
		}, "build", "new build/t1", "no worker runs on build", 0, 2},
		"tab gone, no longer allowed": {func(t *testing.T, r *serverRig) {
			r.write(t, "terminals/t1/label", "ZZ99ZZ/worker\n")
			r.write(t, "jaira-home/settings.json", `{}`)
		}, "not allowed", "not allowed", "no worker runs on build", 0, 1},
		"tab gone, no room": {func(t *testing.T, r *serverRig) {
			r.write(t, "terminals/t1/label", "ZZ99ZZ/worker\n")
			r.write(t, "jaira-home/settings.json", `{"server":{"machine":"build","max-workers":1,"projects":{"shop":"~/my projects/shop"}}}`)
		}, "no room", "no room", "no worker runs on build", 0, 1},
		"dialog": {func(t *testing.T, r *serverRig) {
			r.write(t, "terminals/t1/status", "blocked\n")
		}, "waits at a dialog", "waits at a dialog", "waits at a dialog", 0, 1},
		"machine off": {func(t *testing.T, r *serverRig) {
			r.write(t, "down", "")
		}, "build does not answer", "build does not answer", "build does not answer", 0, 1},
		"not delivered": {func(t *testing.T, r *serverRig) {
			r.write(t, "send-fails", "")
		}, "build", "not delivered to build/t1", "not delivered to build/t1", 0, 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newServerRig(t)
			if out, rc := r.start(t, "AB12CD"); rc != 0 {
				t.Fatal(out)
			}
			c.setup(t, r)
			says := func(want string, args ...string) {
				t.Helper()
				out, rc := r.run(t, "server.sh", append([]string{"tell", "--root", r.here}, args...)...)
				fine := want == "build" || strings.HasPrefix(want, "old ") || strings.HasPrefix(want, "new ")
				if fine != (rc == 0) || fine && !strings.HasSuffix(out, want+"\n") || !strings.Contains(out, want) {
					t.Errorf("%v: exit %d: %s, want %q", args[0], rc, out, want)
				}
				// 3 says for sure that no worker runs there, which no start does.
				if sure := strings.HasPrefix(want, "no worker runs"); sure != (rc == 3) {
					t.Errorf("%v: exit %d with %q", args[0], rc, out)
				}
			}
			says(c.check, "--check", "AB12CD")
			if got := r.read("sent"); got != "" || strings.Count(r.read("ran"), "\n") != 1 {
				t.Errorf("--check sent %q or started a worker", got)
			}
			says(c.tell, "AB12CD", text)
			says(c.start, "--start", "AB12CD", text)
			if got, want := r.read("sent"), strings.Repeat("build/t1 -- "+text+"\n", c.sent); got != want {
				t.Errorf("sent %q, want %q", got, want)
			}
			if n := strings.Count(r.read("ran"), "\n"); n != c.runs {
				t.Errorf("%d starts, want %d", n, c.runs)
			}
			if n := r.tabs(); n != 1 {
				t.Errorf("%d tabs there, want 1", n)
			}
			if got := r.read("board/log"); got != "" {
				t.Errorf("wrote on the ticket: %q", got)
			}
		})
	}
	t.Run("two at once", func(t *testing.T) {
		t.Parallel()
		r := newServerRig(t)
		if out, rc := r.start(t, "AB12CD"); rc != 0 {
			t.Fatal(out)
		}
		// Claude has left the tab, and takes its time to come up in the next.
		r.write(t, "terminals/t1/status", "none\n")
		r.write(t, "slow", "")
		r.env = append(r.env, "JAIRA_SPAWN_PAUSE=1")
		codes := make(chan int, 2)
		for i := range 2 {
			time.Sleep(time.Duration(i) * 1500 * time.Millisecond)
			cmd := r.cmd("server.sh", "tell", "--start", "AB12CD", text)
			go func() { _ = cmd.Run(); codes <- cmd.ProcessState.ExitCode() }()
		}
		// The second finds the new worker, or loses the start to it.
		if a, b := <-codes, <-codes; a*b != 0 || a+b > 1 || r.tabs() != 1 || strings.Count(r.read("ran"), "\n") != 2 {
			t.Errorf("exits %d and %d, %d tabs, starts: %s", a, b, r.tabs(), r.read("ran"))
		}
	})
	r := newServerRig(t)
	// One argument too many is no dry run.
	if out, rc := r.run(t, "server.sh", "start", "build", "ef34gh", "EF34GH", r.here, "more"); rc != 0 || r.tabs() != 1 {
		t.Errorf("surplus argument: exit %d, %d tabs: %s", rc, r.tabs(), out)
	}
	if out, rc := r.run(t, "server.sh", "tell", "--check", "AB12CD"); rc != 1 || !strings.Contains(out, "not started on a machine") {
		t.Errorf("no record: exit %d: %s", rc, out)
	}
}

// Beside a question, watch ends on a person's lane - naming a branch that is
// not pushed -, a dialog and a tab that is gone. A ticket file here that is
// behind its ref is brought up to it first: the worker writes the ref.
func TestServerWatchSaysWhatNeedsSomebody(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		setup func(t *testing.T, r *serverRig)
		says  string
		not   string
	}{
		"signoff, not pushed": {func(t *testing.T, r *serverRig) {
			r.git(t, r.worktree("ab12cd"), "commit", "-q", "--allow-empty", "-m", "work")
			r.write(t, "board/shown", `{"status":"signoff"}`)
		}, "AB12CD is in signoff; feat/ab12cd is not pushed", ""},
		"signoff, pushed": {func(t *testing.T, r *serverRig) {
			r.git(t, r.worktree("ab12cd"), "commit", "-q", "--allow-empty", "-m", "work")
			r.git(t, r.worktree("ab12cd"), "push", "-q", "origin", "feat/ab12cd")
			r.write(t, "board/shown", `{"status":"signoff"}`)
		}, "AB12CD is in signoff", "pushed"},
		"dialog": {func(t *testing.T, r *serverRig) {
			r.write(t, "terminals/t1/status", "blocked\n")
		}, "needs you: AB12CD waits at a dialog in build/t1", ""},
		"claude ended": {func(t *testing.T, r *serverRig) {
			r.write(t, "terminals/t1/status", "none\n")
		}, "claude has ended in its tab build/t1", ""},
		"idle for long": {func(t *testing.T, r *serverRig) {
			r.write(t, "terminals/t1/status", "idle\n")
			r.write(t, "since", fmt.Sprint(time.Now().Add(-31*time.Minute).UnixMilli()))
		}, "its worker in build/t1 has been idle for 30 minutes", ""},
		"idle, then a question": {func(t *testing.T, r *serverRig) {
			r.write(t, "terminals/t1/status", "idle\n")
			r.write(t, "since", fmt.Sprint(time.Now().Add(-29*time.Minute).UnixMilli()))
			r.quiet(t)
			r.write(t, "board/shown", `{"status":"in-progress","question":"which?"}`)
		}, "asks: which?", "idle"},
		"signoff, never pushed, the machine off": {func(t *testing.T, r *serverRig) {
			r.write(t, "board/shown", `{"status":"signoff"}`)
			r.write(t, "down", "")
		}, "; feat/ab12cd could not be brought here", ""},
		"signoff, its copy here in the way": {func(t *testing.T, r *serverRig) {
			r.git(t, r.worktree("ab12cd"), "push", "-q", "origin", "feat/ab12cd")
			r.write(t, "src/.worktrees/shop-ab12cd/mine", "x\n")
			r.write(t, "board/shown", `{"status":"signoff"}`)
		}, "AB12CD is in signoff; feat/ab12cd could not be brought here", ""},
		"tab gone": {func(t *testing.T, r *serverRig) {
			_ = os.RemoveAll(filepath.Join(r.tmp, "terminals", "t1"))
		}, "its tab on build is gone while it is in in-progress", ""},
		"behind its ref": {func(t *testing.T, r *serverRig) {
			r.write(t, "board/shown", `{"status":"in-progress","behind-ref":true}`)
			r.write(t, "board/ref", `{"status":"in-progress","question":"which?"}`)
		}, "asks: which?", ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newServerRig(t)
			if out, rc := r.start(t, "AB12CD"); rc != 0 {
				t.Fatal(out)
			}
			c.setup(t, r)
			out := r.watchFor(t)
			if !strings.Contains(out, c.says) || c.not != "" && strings.Contains(out, c.not) {
				t.Errorf("watch said %q, want %q", out, c.says)
			}
			r.quiet(t)
		})
	}
}

// In signoff the branch, until then on origin only, is in a worktree here: the
// move to done finds its commits, a second round brings it up to date, the
// machine can still be started on, and reap.sh takes the copy away again.
func TestServerWatchBringsTheBranchHereForAccepting(t *testing.T) {
	t.Parallel()
	r := newServerRig(t)
	jaira := func(dir string, args ...string) string {
		t.Helper()
		cmd := exec.Command(filepath.Join(strings.SplitN(jairaPath(t), string(os.PathListSeparator), 2)[0], "jaira"), args...)
		cmd.Dir, cmd.Env = dir, r.env
		out, _ := cmd.CombinedOutput()
		return string(out)
	}
	// A real board beside the stub that answers the scripts.
	_ = os.RemoveAll(filepath.Join(r.here, ".jaira"))
	jaira(r.here, "init")
	var made struct{ Handle string }
	out := jaira(r.here, "create", "x", "--goal", "g", "--context", "c", "--dod", "d", "--assignee", "t", "--json")
	if err := json.Unmarshal([]byte(out[strings.Index(out, "{\n"):]), &made); err != nil || made.Handle == "" {
		t.Fatalf("create: %v %s", err, out)
	}
	id := made.Handle
	slug := strings.ToLower(id)
	if out, rc := r.start(t, id); rc != 0 {
		t.Fatal(out)
	}
	there, copied := r.worktree(slug), filepath.Join(r.tmp, "src", ".worktrees", "shop-"+slug)
	round := func(msg, more string) {
		t.Helper()
		r.git(t, there, "commit", "-q", "--allow-empty", "-m", "feat("+id+"): "+msg)
		r.git(t, there, "push", "-q", "origin", "feat/"+slug)
		r.write(t, "board/shown", `{"status":"signoff"}`)
		if out := r.watchFor(t); out != id+" is in signoff"+more+"\n" {
			t.Fatalf("watch said %q", out)
		}
		if got, want := r.git(t, copied, "rev-parse", "feat/"+slug, "HEAD"), r.git(t, there, "rev-parse", "HEAD", "HEAD"); got != want {
			t.Fatalf("here on %s, there on %s", got, want)
		}
	}
	round("one", "")
	if out, err := exec.Command("cp", "-r", filepath.Join(r.here, ".jaira"), copied).CombinedOutput(); err != nil {
		t.Fatal(string(out))
	}
	if out := jaira(r.here, "move", id, "--to", "done", "--dry-run", "--json"); !strings.Contains(out, "needs_commits") {
		t.Errorf("the main checkout does not have the commits, and the move there says: %s", out)
	}
	if out := jaira(copied, "move", id, "--to", "done", "--dry-run", "--json"); !strings.Contains(out, id) || strings.Contains(out, "needs_commits") {
		t.Errorf("move in the worktree here: %s", out)
	}
	// Given back: its tab is gone, it is started there again.
	r.write(t, "board/shown", `{"status":"in-progress"}`)
	_ = os.RemoveAll(filepath.Join(r.tmp, "terminals", "t1"))
	if out, rc := r.start(t, id); rc != 0 {
		t.Fatalf("started again: exit %d: %s", rc, out)
	}
	r.watchForget(t, id)
	// The branch is on origin: the machine may be off by now.
	r.write(t, "down", "")
	round("two", "; build does not answer, so it may hold commits that are not pushed")
	// On and off again, origin with it: the same state, said once.
	machine := func(on bool) {
		t.Helper()
		if on {
			_ = os.Remove(filepath.Join(r.tmp, "down"))
		} else {
			r.write(t, "down", "")
		}
		r.quiet(t)
	}
	origin, away := filepath.Join(r.tmp, "origin.git"), filepath.Join(r.tmp, "away.git")
	machine(false)
	machine(true)
	if err := os.Rename(origin, away); err != nil {
		t.Fatal(err)
	}
	machine(true)
	machine(false)
	if err := os.Rename(away, origin); err != nil {
		t.Fatal(err)
	}
	// It answers again, and what it holds is told apart.
	machine(true)
	r.git(t, there, "commit", "-q", "--allow-empty", "-m", "three")
	if out := r.watchFor(t); !strings.Contains(out, "is in signoff; feat/"+slug+" is not pushed") {
		t.Errorf("a commit left there: %q", out)
	}
	machine(false)
	machine(true)
	round("four", "")

	r.write(t, "bin/gh", r.read("bin-there/gh"))
	r.write(t, "merged", `[{"headRefOid":"`+r.git(t, there, "rev-parse", "HEAD")+`"}]`)
	r.write(t, "board/shown", `{"status":"done"}`)
	reap := r.cmd("reap.sh", r.here)
	reap.Env = append(reap.Env, "HERDR_BIN_PATH="+filepath.Join(r.tmp, "bin", "herdr"))
	r.write(t, "bin/herdr", "#!/bin/sh\n[ \"$1 $2\" = \"tab list\" ] && echo '{}' && exit 0\necho '{\"error\":{\"code\":\"pane_not_found\"}}' >&2; exit 1\n")
	reap.Env = append(reap.Env, "HC_TERMINAL_ID=")
	said, err := reap.CombinedOutput()
	if _, gone := os.Stat(copied); err != nil || gone == nil || r.recorded(id) || r.git(t, r.here, "branch", "--list", "feat/"+slug) != "" {
		t.Errorf("reap: %v, worktree, branch or record left here: %s", err, said)
	}
}

// On a shared board a give-back changes the ticket file in the worktree here,
// and the worker commits the same file with its second round. Both boards are
// real ones here, and the ticket travels on its ref.
func TestServerWatchBringsTheRoundAfterAGiveBack(t *testing.T) {
	t.Parallel()
	s := newSharedRig(t)
	r := s.r
	if out := s.round(t, "one"); out != s.id+" is in human\n" {
		t.Fatalf("round one: %q", out)
	}
	s.giveBack(t)
	if out := s.round(t, "two"); out != s.id+" is in human\n" {
		t.Fatalf("round two: %q", out)
	}
	if got, want := r.git(t, s.copied, "rev-parse", "HEAD"), r.git(t, s.there, "rev-parse", "HEAD"); got != want {
		t.Errorf("here on %s, there on %s", got, want)
	}
	if file := r.ticketFile(t, s.copied); !strings.Contains(file, "given back") || !strings.Contains(file, "two") {
		t.Errorf("the ticket here lacks a note: %s", file)
	}

	// What no ref holds stays, and watch says that the branch did not come.
	s.giveBack(t)
	files, _ := filepath.Glob(filepath.Join(s.copied, ".jaira", "tickets", "*.md"))
	mine := r.ticketFile(t, s.copied) + "\nnot sent\n"
	if err := os.WriteFile(files[0], []byte(mine), 0o644); err != nil {
		t.Fatal(err)
	}
	if out := s.round(t, "three"); !strings.Contains(out, "could not be brought here") {
		t.Errorf("round three: %q", out)
	}
	if got := r.ticketFile(t, s.copied); got != mine {
		t.Errorf("an edit that was not sent is gone: %s", got)
	}
}

// The ticket file here is put back only when it is what git calls in the way.
// Whatever else stops the branch, the file stays as it is, committed or not.
func TestServerWatchLeavesTheTicketFileWhereItIsNotInTheWay(t *testing.T) {
	t.Parallel()
	const other = ".jaira/tickets/01ZZZZZZZZZZZZZZZZZZZZZZZZ-other.md"
	for name, stop := range map[string]func(t *testing.T, s *sharedRig){
		"origin unreachable": func(t *testing.T, s *sharedRig) {
			if err := os.Rename(filepath.Join(s.r.tmp, "origin.git"), filepath.Join(s.r.tmp, "away.git")); err != nil {
				t.Fatal(err)
			}
		},
		"branch diverged": func(t *testing.T, s *sharedRig) {
			s.r.git(t, s.copied, "commit", "-q", "--allow-empty", "-m", "made here")
		},
		"another file in the way as well": func(t *testing.T, s *sharedRig) {
			if err := os.WriteFile(filepath.Join(s.copied, other), []byte("here\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(s.there, other), []byte("there\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			s.r.git(t, s.there, "add", "-f", other)
			s.r.git(t, s.there, "commit", "-q", "-m", "other")
			s.r.git(t, s.there, "push", "-q", "origin", "HEAD")
		},
	} {
		for _, committed := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s, committed %v", name, committed), func(t *testing.T) {
				t.Parallel()
				s := newSharedRig(t)
				s.codeOnly = !committed
				s.round(t, "one")
				s.giveBack(t)
				files, _ := filepath.Glob(filepath.Join(s.copied, ".jaira", "tickets", "*.md"))
				before, err := os.ReadFile(files[0])
				if err != nil {
					t.Fatal(err)
				}
				s.codeOnly = false
				s.work(t, "two")
				s.jaira(t, s.r.here, "fetch")
				stop(t, s)
				if out := s.r.watchFor(t); !strings.Contains(out, "could not be brought here") {
					t.Errorf("watch said %q", out)
				}
				if after, err := os.ReadFile(files[0]); err != nil || string(after) != string(before) {
					t.Errorf("the ticket file here changed (%v): %s", err, after)
				}
			})
		}
	}
}

// sharedRig is a serverRig with a real, shared board on both sides and one
// ticket whose worker was started there.
type sharedRig struct {
	r                       *serverRig
	id, slug, there, copied string
	codeOnly                bool // the worker leaves the ticket file out of its commit
}

func newSharedRig(t *testing.T) *sharedRig {
	t.Helper()
	r := newServerRig(t)
	s := &sharedRig{r: r}
	r.write(t, "real-board", "")
	for _, clone := range []string{r.here, r.there} {
		_ = os.RemoveAll(filepath.Join(clone, ".jaira"))
		_ = os.Remove(filepath.Join(clone, ".git", "info", "exclude"))
	}
	s.jaira(t, r.here, "init")
	s.jaira(t, r.here, "share")
	r.write(t, "src/shop/.jaira/tickets/.keep", "")
	r.git(t, r.here, "add", "-A")
	r.git(t, r.here, "commit", "-q", "--allow-empty", "-m", "board")
	r.git(t, r.here, "push", "-q", "origin", "HEAD:master")
	r.git(t, r.there, "pull", "-q", "origin", "master")
	out := s.jaira(t, r.here, "create", "x", "--goal", "g", "--context", "c", "--dod", "d", "--assignee", "Someone Ä", "--json")
	var made struct{ Handle string }
	if err := json.Unmarshal([]byte(out[strings.Index(out, "{\n"):]), &made); err != nil || made.Handle == "" {
		t.Fatalf("create: %v %s", err, out)
	}
	s.id, s.slug = made.Handle, strings.ToLower(made.Handle)
	if out, rc := r.start(t, s.id); rc != 0 {
		t.Fatal(out)
	}
	s.there, s.copied = r.worktree(s.slug), filepath.Join(r.tmp, "src", ".worktrees", "shop-"+s.slug)
	return s
}

func (s *sharedRig) jaira(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command(filepath.Join(s.r.tmp, "bin", "jaira"), args...)
	cmd.Dir, cmd.Env = dir, s.r.env
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("jaira %v: %v\n%s", args, err, out)
	}
	return string(out)
}

// work is a round of the worker there, up to the person's lane.
func (s *sharedRig) work(t *testing.T, msg string) {
	t.Helper()
	s.jaira(t, s.there, "fetch")
	s.jaira(t, s.there, "pull", s.id)
	s.jaira(t, s.there, "note", s.id, msg)
	if !s.codeOnly {
		s.r.git(t, s.there, "add", "-A")
	}
	s.r.git(t, s.there, "commit", "-q", "--allow-empty", "-m", "feat("+s.id+"): "+msg)
	s.r.git(t, s.there, "push", "-q", "origin", "feat/"+s.slug)
	s.jaira(t, s.there, "move", s.id, "--to", "human", "--question", "ok?")
	s.jaira(t, s.there, "set", s.id, "question=")
}

func (s *sharedRig) round(t *testing.T, msg string) string {
	t.Helper()
	s.work(t, msg)
	return s.r.watchFor(t)
}

// giveBack is the person's, in the worktree here; a watch sees it.
func (s *sharedRig) giveBack(t *testing.T) {
	t.Helper()
	s.jaira(t, s.copied, "pull", s.id)
	s.jaira(t, s.copied, "note", s.id, "given back")
	s.jaira(t, s.copied, "move", s.id, "--to", "backlog")
	s.r.watchForget(t, s.id)
}

// ticketFile is the one ticket file of a clone.
func (r *serverRig) ticketFile(t *testing.T, dir string) string {
	t.Helper()
	files, _ := filepath.Glob(filepath.Join(dir, ".jaira", "tickets", "*.md"))
	if len(files) != 1 {
		t.Fatalf("ticket files in %s: %v", dir, files)
	}
	b, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// One watch over a whole round: back at work the ticket's last state is
// forgotten at the next look, so the second signoff is said as well.
func TestServerWatchForgetsWhenTheTicketIsBackAtWork(t *testing.T) {
	t.Parallel()
	r := newServerRig(t)
	if out, rc := r.start(t, "AB12CD"); rc != 0 {
		t.Fatal(out)
	}
	signoff, work := `{"status":"signoff"}`, `{"status":"in-progress"}`
	r.write(t, "board/shown", signoff)
	r.watchFor(t)
	seen := filepath.Join(r.here, ".git", "jaira", "server-seen", "AB12CD")
	// In one step: watch must not read half a file.
	show := func(body string) {
		r.write(t, "board/next", body)
		if err := os.Rename(filepath.Join(r.tmp, "board", "next"), filepath.Join(r.tmp, "board", "shown")); err != nil {
			t.Fatal(err)
		}
	}
	// The first look finds nothing new. One may be under way when the ticket is
	// shown at work, the next one has to forget: look 21 would do so anyway, as
	// it asks the machine again.
	step, looked := 0, r.looks()
	out, ended := r.watchUntil(t, func() bool {
		switch step {
		case 0:
			if r.looks() > looked {
				show(work)
				step, looked = 1, r.looks()
			}
		case 1:
			late := r.looks() >= looked+2
			if _, err := os.Stat(seen); err == nil {
				return late
			}
			show(signoff)
			step = 2
		}
		return false
	})
	if !ended || step != 2 || !strings.Contains(out, "AB12CD is in signoff") {
		t.Errorf("second signoff: ended %v at step %d, said %q", ended, step, out)
	}
}

// reap.sh here clears away there by the rules of the reap.sh there, and a
// machine that does not answer keeps everything.
func TestReapClearsAwayThere(t *testing.T) {
	t.Parallel()
	r := newServerRig(t)
	if out, rc := r.start(t, "AB12CD"); rc != 0 {
		t.Fatal(out)
	}
	wt := r.worktree("ab12cd")
	r.git(t, wt, "commit", "-q", "--allow-empty", "-m", "work")
	r.git(t, wt, "push", "-q", "origin", "feat/ab12cd")
	still := func(when string) {
		t.Helper()
		if _, err := os.Stat(wt); err != nil || r.tabs() != 1 || !r.recorded("AB12CD") {
			t.Fatalf("%s: tab, worktree or record gone", when)
		}
	}
	if out, rc := r.run(t, "reap.sh", r.here); rc != 0 || !strings.Contains(out, "build: waiting AB12CD: feat/ab12cd has no merged pull request") {
		t.Errorf("not merged: exit %d: %s", rc, out)
	}
	still("not merged")

	// Started again by hand there, by its full id, it is the same ticket.
	panes, err := filepath.Glob(filepath.Join(r.there, ".git", "jaira", "panes", "*"))
	if err != nil || len(panes) != 1 {
		t.Fatalf("tab records there: %v %v", panes, err)
	}
	rec, err := os.ReadFile(panes[0])
	if err != nil {
		t.Fatal(err)
	}
	byID := strings.Replace(string(rec), "ticket=AB12CD", "ticket=01MAH6DX3J94921RAQF2AB12CD", 1)
	if byID == string(rec) {
		t.Fatalf("no ticket in the tab record: %s", rec)
	}
	if err := os.WriteFile(panes[0], []byte(byID), 0o644); err != nil {
		t.Fatal(err)
	}
	r.run(t, "reap.sh", r.here)
	still("by its full id")
	if err := os.WriteFile(panes[0], rec, 0o644); err != nil {
		t.Fatal(err)
	}

	r.write(t, "merged", `[{"headRefOid":"`+r.git(t, wt, "rev-parse", "HEAD")+`"}]`)
	r.write(t, "board/shown", `{"status":"done"}`)
	r.write(t, "down", "")
	if out, rc := r.run(t, "reap.sh", r.here); rc != 0 || out != "kept on build: it does not answer; its tabs, worktrees and branches stay\n" {
		t.Errorf("off: exit %d: %q", rc, out)
	}
	still("off")
	_ = os.Remove(filepath.Join(r.tmp, "down"))

	if out, _ := r.run(t, "reap.sh", "--dry-run", r.here); !strings.Contains(out, "build: would remove "+wt) {
		t.Errorf("--dry-run: %s", out)
	}
	still("--dry-run")

	r.write(t, "home/my projects/.worktrees/shop-ab12cd/new.txt", "work\n")
	if out, _ := r.run(t, "reap.sh", r.here); !strings.Contains(out, "build: kept AB12CD: "+wt+" has uncommitted changes") {
		t.Errorf("uncommitted: %s", out)
	}
	still("uncommitted")
	_ = os.Remove(filepath.Join(wt, "new.txt"))

	out, rc := r.run(t, "reap.sh", r.here)
	for _, want := range []string{"build: closed AB12CD/worker t1", "build: removed " + wt, "build: deleted branch feat/ab12cd"} {
		if !strings.Contains(out, want) {
			t.Errorf("exit %d, not said %q: %s", rc, want, out)
		}
	}
	r.nothingThere(t)
}

// The worker there closes its own tab by close-tab.sh, with the ticket for a
// parent: only once its branch is on a remote.
func TestCloseTabWithTheTicketForAParentWantsThePush(t *testing.T) {
	t.Parallel()
	r, _ := newCloseTabRig(t)
	r.write(t, r.shown, `{"status":"done","question":""}`)
	if out := r.closeTab(t, "p1", "--parent", "ticket", "AB12CD"); !strings.Contains(out, "kept AB12CD: the branch is not pushed") {
		t.Fatalf("not pushed: %q", out)
	}
	r.git(t, r.wt, "update-ref", "refs/remotes/origin/feat/ab12cd", "HEAD")
	if out := r.closeTab(t, "p1", "--parent", "ticket", "AB12CD"); !strings.Contains(out, "closing AB12CD tp1") {
		t.Fatalf("pushed: %q", out)
	}
	r.waitClosed(t, "tp1")
}
