package role

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// workerRig is a repository with one ticket and a machine whose herdr and
// claude are stubs over the same state: a folder per agent, holding its label,
// its state in Herdr's words, and what it was asked. The scripts, git and
// jaira are real.
type workerRig struct {
	repo, state, home, jaira, handle string
	starter                          string
	env                              []string
}

const herdrWorkerStub = `#!/usr/bin/env bash
s="$STUB_STATE"
echo "herdr $*" >>"$s/calls"
case "$1 $2" in
  "tab create") while [ $# -gt 0 ]; do [ "$1" != --label ] || label="$2"; shift; done
                n=1; until mkdir "$s/a$n" 2>/dev/null; do n=$((n+1)); done
                echo "$label" >"$s/a$n/label"; echo idle >"$s/a$n/state"
                echo "{\"result\":{\"tab\":{\"tab_id\":\"t$n\"},\"root_pane\":{\"pane_id\":\"p$n\"}}}" ;;
  "tab list")   echo '{"result":{"tabs":[]}}' ;;
  "pane get")   d="$s/a${3#p}"; [ -e "$d/state" ] || { echo '{"error":{"code":"pane_not_found"}}' >&2; exit 1; }
                echo "{\"result\":{\"pane\":{\"agent\":\"claude\",\"agent_status\":\"$(cat "$d/state")\",\"tab_id\":\"t${3#p}\"}}}" ;;
  "tab get")    echo "{\"result\":{\"tab\":{\"tab_id\":\"$3\",\"label\":\"$(cat "$s/a${3#t}/label")\"}}}" ;;
  "tab close")  rm -f "$s/a${3#t}/state" ;;
  "pane run")   echo "$4" >"$s/a${3#p}/started" ;;
  "pane send-text") echo "$4" >"$s/a${3#p}/request" ;;
  "pane read")  printf 'line one\nline two\nline three\n' ;;
esac
`

// The real jaira, but for a ticket whose state a test wrote down.
const jairaWorkerStub = `#!/usr/bin/env bash
if [ "${3:-}" = show ] && [ -f "$STUB_STATE/shown.json" ]; then exec cat "$STUB_STATE/shown.json"; fi
PATH="${PATH#*:}" exec jaira "$@"
`

const claudeWorkerStub = `#!/usr/bin/env bash
s="$STUB_STATE"
echo "claude $*" >>"$s/calls"
case "$1" in
  --bg) [ ! -e "$s/untrusted" ] || { echo "Workspace not trusted. Run claude in $PWD once and accept the trust prompt, then retry." >&2; exit 1; }
        n=1; until mkdir "$s/a$n" 2>/dev/null; do n=$((n+1)); done
        echo "claude $*" >"$s/a$n/started"; [ -z "${JAIRA_SPAWN_FROM_BINARY:-}" ] || echo leaked >"$s/leaked"; echo working >"$s/a$n/state"
        while [ $# -gt 1 ]; do [ "$1" != --name ] || echo "$2" >"$s/a$n/label"; shift; done
        echo "$1" >"$s/a$n/request"; pwd >"$s/a$n/cwd"
        printf 'backgrounded · 0000000%s\n  claude attach 0000000%s    open\n  claude stop 0000000%s      stop this session\n' $n $n $n ;;
  agents) [ ! -e "$s/down" ] || exit 1
          printf '[\n  {\n    "pid": 1,\n    "kind": "interactive",\n    "sessionId": "ffffffff-1",\n    "name": "a \\"sessionId\\": \\"00000001\\" person",\n    "status": "busy"\n  }'
          for d in "$s"/a*/; do [ -d "$d" ] || continue
            n="${d%/}"; n="${n##*/a}"; pid='"pid": 7,'
            case "$(cat "$d/state")" in
              blocked) st='"status": "waiting", "waitingFor": "permission prompt", "state": "blocked"' ;;
              idle)    st='"status": "idle", "state": "done"' ;;
              starting) st='"state": "working"'; pid="" ;;
              stopped) st='"state": "stopped"'; pid="" ;;
              *)       st='"status": "busy", "state": "working"' ;;
            esac
            printf ',\n  {\n    %s\n    "id": "0000000%s",\n    "kind": "background",\n    "sessionId": "0000000%s-9a",\n    "name": "%s",\n    %s\n  }' "$pid" $n $n "$(cat "$d/label")" "$st"
          done; echo; echo ']' ;;
  logs) printf '\033[2J\033[Hline one\033[20Hline 2\033[1Gline two\r\nline three' ;;
  stop) echo stopped >"$s/a${2#0000000}/state" ;;
esac
`

func newWorkerRig(t *testing.T, starter string) *workerRig {
	t.Helper()
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skipf("no bash on this machine: %v", err)
	}
	if runtime.GOOS == "windows" {
		t.Skip("the stubs are bash scripts, which Go cannot start as programs there")
	}
	path := jairaPath(t)
	tmp, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	r := &workerRig{repo: filepath.Join(tmp, "src", "shop"), state: filepath.Join(tmp, "state"), home: filepath.Join(tmp, "home"),
		jaira: filepath.Join(built.dir, "jaira"), starter: starter}
	bin := filepath.Join(tmp, "bin")
	for _, d := range []string{r.repo, r.state, r.home, bin} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for name, body := range map[string]string{"herdr": herdrWorkerStub, "claude": claudeWorkerStub, "jaira": jairaWorkerStub} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	r.env = append(os.Environ(), "HOME="+r.home, "JAIRA_HOME="+filepath.Join(r.home, ".jaira"), "STUB_STATE="+r.state, "TMPDIR="+tmp,
		"JAIRA_NO_FETCH=1", "JAIRA_NO_SNAPSHOT=1", "JAIRA_NO_UPDATE_CHECK=1", "JAIRA_USER=t", "JAIRA_STARTER=", "JAIRA_BRANCH_PREFIX=",
		"CLAUDE_CODE_MESSAGING_SOCKET=", "CLAUDE_CODE_SESSION_ID=", "HC_TERMINAL_ID=", "HERDR_WORKSPACE_ID=", "HERDR_PANE_ID=",
		"HERDR_BIN_PATH=", "HERDR_ENV=", "PATH="+bin+string(os.PathListSeparator)+path)
	if starter == "herdr" {
		r.env = append(r.env, "HERDR_ENV=1", "HERDR_BIN_PATH="+filepath.Join(bin, "herdr"))
	}
	for _, args := range [][]string{{"init", "-q", "-b", "master"}, {"config", "user.name", "t"}, {"config", "user.email", "t@example.invalid"},
		{"commit", "-q", "--allow-empty", "-m", "one"}} {
		if b, err := exec.Command("git", append([]string{"-C", r.repo}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, b)
		}
	}
	r.must(t, "init")
	var made struct {
		Handle string `json:"handle"`
	}
	if err := json.Unmarshal([]byte(r.must(t, "create", "A small one", "--json")), &made); err != nil || made.Handle == "" {
		t.Fatalf("create: %v", err)
	}
	r.handle = made.Handle
	return r
}

func (r *workerRig) run(args ...string) (stdout, stderr string, code int) {
	c := exec.Command(r.jaira, append([]string{"-C", r.repo}, args...)...)
	c.Env = r.env
	var out, errOut strings.Builder
	c.Stdout, c.Stderr = &out, &errOut
	_ = c.Run()
	return out.String(), errOut.String(), c.ProcessState.ExitCode()
}

func (r *workerRig) must(t *testing.T, args ...string) string {
	t.Helper()
	out, errOut, code := r.run(args...)
	if code != 0 {
		t.Fatalf("jaira %v: exit %d\n%s\n%s", args, code, out, errOut)
	}
	return out
}

func (r *workerRig) read(name string) string {
	b, _ := os.ReadFile(filepath.Join(r.state, name))
	return strings.TrimSpace(string(b))
}

func (r *workerRig) set(t *testing.T, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(r.state, name), []byte(body+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

type listed struct{ Worker, Ticket, Lane, Role, Starter, Since, State, Question, Worktree, Error string }

func (r *workerRig) ls(t *testing.T, args ...string) []listed {
	t.Helper()
	var got struct{ Workers []listed }
	if err := json.Unmarshal([]byte(r.must(t, append([]string{"worker", "ls", "--json"}, args...)...)), &got); err != nil {
		t.Fatal(err)
	}
	return got.Workers
}

// The same life of a worker, whoever runs it: started with worktree, branch,
// role, model and parent, listed with its state, read, and stopped.
func TestWorkerStartsListsReadsAndStops(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ starter, own, want string }{
		{"herdr", "", `--model '?sonnet'? --effort high`},
		{"claude-bg", "", `--model '?sonnet'? --effort high`},
		// The ticket's own model goes before the machine's.
		{"herdr", "haiku", `--model '?haiku'?( |$)`},
		{"claude-bg", "opus max", `--model '?opus'? --effort max`},
	} {
		starter := c.starter
		t.Run(starter+" "+c.own, func(t *testing.T) {
			t.Parallel()
			r := newWorkerRig(t, starter)
			if c.own != "" {
				r.must(t, "set", r.handle, "model="+c.own)
			}
			if err := os.MkdirAll(filepath.Join(r.home, ".jaira"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(r.home, ".jaira", "settings.json"),
				[]byte(`{"models":{"worker":{"model":"sonnet","effort":"high"}}}`), 0o644); err != nil {
				t.Fatal(err)
			}
			sock := filepath.Join(r.state, "parent.sock")
			r.set(t, "parent.sock", "")

			if got := r.ls(t); len(got) != 0 {
				t.Fatalf("before any start: %+v", got)
			}
			// No --starter: which one it is follows from whether Herdr is here.
			r.must(t, "worker", "start", r.handle, "--parent", "uds:"+sock)

			wt := filepath.Join(filepath.Dir(r.repo), ".worktrees", "shop-"+strings.ToLower(r.handle))
			b, err := exec.Command("git", "-C", wt, "symbolic-ref", "--short", "HEAD").Output()
			if want := "feat/" + strings.ToLower(r.handle); err != nil || strings.TrimSpace(string(b)) != want {
				t.Errorf("the worktree %s is on %q (%v), want %s", wt, b, err, want)
			}
			if got, want := r.read("a1/request"), "/jaira-worker "+r.handle+" --parent uds:"+sock+" - every question goes to uds:"+sock; !strings.HasPrefix(got, want) {
				t.Errorf("asked %q, want %q...", got, want)
			}
			if got := r.read("a1/started"); !regexp.MustCompile(c.want).MatchString(got) || !strings.Contains(got, "claude") {
				t.Errorf("started %q, want %s", got, c.want)
			}
			if got := r.read("a1/label"); got != r.handle+"/worker" {
				t.Errorf("labelled %q", got)
			}

			for _, role := range []string{"worker", "dispatch"} { // either carries the whole ticket
				if _, errOut, code := r.run("worker", "start", r.handle, "--no-parent", "--lane", role); code != 3 || !strings.Contains(errOut, "runs already") || r.read("a2/label") != "" {
					t.Errorf("start --lane %s beside the running worker: exit %d, want 3 and nothing started\n%s", role, code, errOut)
				}
			}

			for _, c := range []struct{ agent, question, want string }{
				{"working", "", "working"},
				{"blocked", "", "dialog"},
				{"blocked", "red or blue?", "dialog"},
				{"idle", "red or blue?", "question"},
				{"idle", "", "idle"},
			} {
				r.set(t, "a1/state", c.agent)
				r.must(t, "set", r.handle, "question="+c.question)
				got := r.ls(t)
				if len(got) != 1 || got[0].State != c.want {
					t.Fatalf("agent %s, question %q: %+v, want one %s", c.agent, c.question, got, c.want)
				}
				if g := got[0]; g.Ticket != r.handle || g.Lane != "backlog" || g.Role != "worker" || g.Starter != starter || g.Since == "" || g.Worktree != wt {
					t.Errorf("listed as %+v", g)
				}
			}
			r.set(t, "a1/state", "blocked")
			if out := r.must(t, "worker"); !strings.Contains(out, "waits for a person") {
				t.Errorf("the table does not say that a dialog is a person's:\n%s", out)
			}

			if got := r.must(t, "worker", "logs", r.handle, "-n", "2"); got != "line two\nline three\n" {
				t.Errorf("logs -n 2: %q", got)
			}

			if starter == "claude-bg" {
				if got := r.must(t, "worker", "logs", r.handle); got != "line one\n\nline two\nline three\n" {
					t.Errorf("logs over an almost empty screen: %q", got)
				}
			}

			r.must(t, "worker", "stop", r.handle)
			if got := r.ls(t); len(got) != 1 || got[0].State != "gone" {
				t.Errorf("after stop: %+v, want it gone", got)
			}
			if _, err := os.Stat(wt); err != nil {
				t.Errorf("stop took the worktree along: %v", err)
			}
			if _, _, code := r.run("worker", "stop", r.handle); code != 5 {
				t.Errorf("stopping a gone worker: exit %d, want 5", code)
			}

			// Started again: the gone one is replaced in the list, and kept in --all.
			r.must(t, "worker", "start", r.handle, "--no-parent")
			if got := r.ls(t); len(got) != 1 || got[0].State == "gone" {
				t.Errorf("after a second start: %+v", got)
			}
			if got := r.ls(t, "--all"); len(got) != 2 {
				t.Errorf("--all: %+v, want both", got)
			}
		})
	}
}

// A record counts whole seconds, so of two of one second the name of the tab
// decides which comes first. The list names the one that runs either way, and
// one row where none does.
func TestWorkerListOfTwoOfTheSameSecond(t *testing.T) {
	t.Parallel()
	r := newWorkerRig(t, "herdr")
	panes := filepath.Join(r.repo, ".git", "jaira", "panes")
	if err := os.MkdirAll(panes, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"1", "2"} {
		if err := os.Mkdir(filepath.Join(r.state, "a"+n), 0o755); err != nil {
			t.Fatal(err)
		}
		r.set(t, "a"+n+"/label", r.handle+"/worker")
		if err := os.WriteFile(filepath.Join(panes, "p"+n), []byte("pane=p"+n+"\nticket="+r.handle+"\nlane=worker\nsince=1000\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct{ runs, want, state string }{
		{"1", "p1", "idle"},
		{"2", "p2", "idle"},
		{"", "p1", "gone"},
	} {
		for _, n := range []string{"1", "2"} {
			if n == c.runs {
				r.set(t, "a"+n+"/state", "idle")
			} else if err := os.RemoveAll(filepath.Join(r.state, "a"+n, "state")); err != nil {
				t.Fatal(err)
			}
		}
		if got := r.ls(t); len(got) != 1 || got[0].Worker != c.want || got[0].State != c.state {
			t.Errorf("running %q: %+v, want only %s, %s", c.runs, got, c.want, c.state)
		}
		if got := r.ls(t, "--all"); len(got) != 2 {
			t.Errorf("running %q, --all: %+v, want both", c.runs, got)
		}
	}
}

// What jaira did not start it neither lists nor stops, a pane whose id was
// handed out again included.
func TestWorkerStopsOnlyWhatJairaStarted(t *testing.T) {
	t.Parallel()
	for _, starter := range []string{"herdr", "claude-bg"} {
		t.Run(starter, func(t *testing.T) {
			t.Parallel()
			r := newWorkerRig(t, starter)
			if err := os.Mkdir(filepath.Join(r.state, "a1"), 0o755); err != nil {
				t.Fatal(err)
			}
			r.set(t, "a1/label", r.handle+"/worker")
			r.set(t, "a1/state", "idle")
			for _, id := range []string{r.handle, "p1", "bg-00000001", "00000001"} {
				if _, _, code := r.run("worker", "stop", id); code != 5 {
					t.Errorf("stop %s: exit %d, want 5", id, code)
				}
			}
			if got := r.ls(t, "--all"); len(got) != 0 {
				t.Errorf("listed %+v", got)
			}

			r.must(t, "worker", "start", r.handle, "--no-parent")
			r.set(t, "a2/label", "somebody else's")
			if got := r.ls(t); starter == "claude-bg" && got[0].State != "working" {
				t.Errorf("a session a person renamed: %+v, want it still known by its id", got)
			}
			if _, _, code := r.run("worker", "stop", r.handle); starter == "herdr" && code != 5 {
				t.Errorf("stop of a pane with another label: exit %d, want 5", code)
			} else if starter == "claude-bg" {
				return
			}
			if got := r.read("calls"); strings.Contains(got, "tab close") || strings.Contains(got, "claude stop") {
				t.Errorf("something was stopped:\n%s", got)
			}

			// Two agents of one ticket: it asks which.
			r.set(t, "a2/label", r.handle+"/worker")
			r.must(t, "worker", "start", r.handle, "--lane", "in-progress", "--no-parent")
			if _, errOut, code := r.run("worker", "stop", r.handle); code != 2 || !strings.Contains(errOut, "--lane in-progress") {
				t.Errorf("stop with two agents: exit %d\n%s", code, errOut)
			}
			r.must(t, "worker", "stop", r.handle, "--lane", "in-progress")
			if r.read("a2/label") == "" || strings.Contains(r.read("a2/state"), "stopped") {
				t.Error("the worker was stopped along with the other")
			}
		})
	}
}

// Trust and the permission mode are a person's: jaira passes no mode, types
// nothing at a dialog, and starts nothing in a folder nobody trusts.
func TestWorkerLeavesTrustAndPermissionsToThePerson(t *testing.T) {
	t.Parallel()
	forbidden := regexp.MustCompile(`permission|dangerously|bypass|settings|send-keys|respawn|attach`)

	t.Run("claude-bg", func(t *testing.T) {
		t.Parallel()
		r := newWorkerRig(t, "claude-bg")
		r.set(t, "untrusted", "")
		_, errOut, code := r.run("worker", "start", r.handle, "--no-parent")
		if code != 1 || !strings.Contains(errOut, "a person has to run claude once in") {
			t.Errorf("untrusted folder: exit %d\n%s", code, errOut)
		}
		if got := r.ls(t, "--all"); len(got) != 0 {
			t.Errorf("a refused start is listed: %+v", got)
		}
		if err := os.Remove(filepath.Join(r.state, "untrusted")); err != nil {
			t.Fatal(err)
		}
		r.must(t, "worker", "start", r.handle, "--no-parent")
		r.set(t, "a1/state", "blocked")
		r.ls(t)
		r.must(t, "worker", "logs", r.handle)
		if got := forbidden.FindString(r.read("calls")); got != "" {
			t.Errorf("claude was called with %q:\n%s", got, r.read("calls"))
		}
	})
	t.Run("herdr", func(t *testing.T) {
		t.Parallel()
		r := newWorkerRig(t, "herdr")
		// Every tab opens at a dialog.
		stub := strings.Replace(herdrWorkerStub, `echo idle >`, `echo blocked >`, 1)
		if err := os.WriteFile(filepath.Join(filepath.Dir(r.state), "bin", "herdr"), []byte(stub), 0o755); err != nil {
			t.Fatal(err)
		}
		_, errOut, code := r.run("worker", "start", r.handle, "--no-parent")
		if code != 1 || !strings.Contains(errOut, "approval dialog") {
			t.Errorf("a tab at a dialog: exit %d\n%s", code, errOut)
		}
		if got := r.ls(t); len(got) != 1 || got[0].State != "dialog" {
			t.Errorf("listed %+v, want one dialog", got)
		}
		r.must(t, "worker", "logs", r.handle)
		if got := r.read("calls"); forbidden.MatchString(got) || strings.Contains(got, "send-text") {
			t.Errorf("something was typed at the dialog:\n%s", got)
		}
	})
}

func TestWorkerRefusesWhatItCannotStart(t *testing.T) {
	t.Parallel()
	r := newWorkerRig(t, "claude-bg")
	for _, c := range []struct {
		args []string
		code int
	}{
		{[]string{r.handle, "--starter", "tmux"}, 2},
		{[]string{r.handle, "--lane", "pr"}, 2},
		{[]string{r.handle, "--lane", "discuss"}, 2},
		{[]string{r.handle, "--lane", "critiqe"}, 2},
		{[]string{r.handle, "--lane", "backlog"}, 2},
		{[]string{r.handle, "--parent", "x", "--no-parent"}, 2},
		{[]string{r.handle, "--starter", "herdr"}, 1},
		{[]string{"ZZZZZZ"}, 5},
	} {
		if out, errOut, code := r.run(append([]string{"worker", "start"}, c.args...)...); code != c.code {
			t.Errorf("start %v: exit %d, want %d\n%s%s", c.args, code, c.code, out, errOut)
		}
	}
	if got := r.read("calls"); strings.Contains(got, "--bg") {
		t.Errorf("something was started:\n%s", got)
	}

	// The machine's limit holds for a background session as for a tab, and
	// a stopped one gives its place back.
	if err := os.MkdirAll(filepath.Join(r.home, ".jaira"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(r.home, ".jaira", "settings.json"), []byte(`{"max-workers": 1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	var second struct{ Handle string }
	if err := json.Unmarshal([]byte(r.must(t, "create", "Another", "--json")), &second); err != nil {
		t.Fatal(err)
	}
	r.must(t, "worker", "start", r.handle, "--no-parent")
	if _, errOut, code := r.run("worker", "start", second.Handle, "--no-parent"); code != 3 || !strings.Contains(errOut, "no room") {
		t.Errorf("over the limit: exit %d, want 3\n%s", code, errOut)
	}
	r.must(t, "worker", "stop", r.handle)
	r.must(t, "worker", "start", second.Handle, "--no-parent")
}

// A session nobody wrote down would run on where no command finds it: the
// start fails and says how to end it.
func TestWorkerNamesASessionItCouldNotWriteDown(t *testing.T) {
	t.Parallel()
	r := newWorkerRig(t, "claude-bg")
	if os.Getuid() == 0 {
		t.Skip("root writes into a read-only folder")
	}
	panes := filepath.Join(r.repo, ".git", "jaira", "panes")
	if err := os.MkdirAll(panes, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(panes, 0o555); err != nil {
		t.Fatal(err)
	}
	if _, errOut, code := r.run("worker", "start", r.handle, "--no-parent"); code != 1 || !strings.Contains(errOut, "claude stop 00000001") {
		t.Errorf("exit %d, want 1 and the way to stop it\n%s", code, errOut)
	}
}

// Two starts at any distance give one worker: the second waits for the first
// and then sees it.
func TestWorkerStartedTwiceRunsOnce(t *testing.T) {
	t.Parallel()
	r := newWorkerRig(t, "claude-bg")
	codes := make(chan int, 3)
	for i := range 3 {
		go func() {
			time.Sleep(time.Duration(i) * 400 * time.Millisecond)
			_, _, code := r.run("worker", "start", r.handle, "--no-parent")
			codes <- code
		}()
	}
	got := []int{<-codes, <-codes, <-codes}
	slices.Sort(got)
	if !slices.Equal(got, []int{0, 3, 3}) || r.read("a2/label") != "" {
		t.Errorf("exits %v, want one 0 and two 3, and one session", got)
	}
}

// A start a teamlead or the cockpit makes with spawn.sh itself counts too, from
// its first moment, however it spells the ticket and in either role that
// carries a whole one.
func TestWorkerWaitsForADirectSpawn(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ name, role string }{{"full id", "worker"}, {"dispatch", "dispatch"}} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := newWorkerRig(t, "claude-bg")
			var shown struct{ ID string }
			if err := json.Unmarshal([]byte(r.must(t, "show", r.handle, "--json")), &shown); err != nil {
				t.Fatal(err)
			}
			id := r.handle
			if c.name == "full id" {
				id = shown.ID
			}
			setup := filepath.Join(r.repo, ".jaira", "worktree-setup")
			if err := os.WriteFile(setup, []byte("#!/bin/sh\ntouch \"$STUB_STATE/in-setup\"\nsleep 3\n"), 0o755); err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			if err := WriteScripts(dir); err != nil {
				t.Fatal(err)
			}
			direct := exec.Command("bash", filepath.Join(dir, "spawn.sh"), "--no-parent", strings.ToLower(r.handle), id, c.role, r.repo)
			direct.Env, direct.Dir = r.env, r.repo
			if err := direct.Start(); err != nil {
				t.Fatal(err)
			}
			for i := 0; i < 300; i++ {
				if _, err := os.Stat(filepath.Join(r.state, "in-setup")); err == nil {
					break
				}
				time.Sleep(50 * time.Millisecond)
			}
			_, errOut, code := r.run("worker", "start", r.handle, "--no-parent")
			if err := direct.Wait(); err != nil {
				t.Errorf("the direct spawn: %v", err)
			}
			if code != 3 || !strings.Contains(errOut, "runs already") || r.read("a2/label") != "" {
				t.Errorf("start beside a spawn.sh in its setup: exit %d, want 3 and one session\n%s", code, errOut)
			}
		})
	}
}

// With one agent that answers and another that does not, stop asks which; an
// open tab whose claude has ended is in nobody's way.
func TestWorkerNeverGuessesWhichOne(t *testing.T) {
	t.Parallel()
	r := newWorkerRig(t, "claude-bg")
	r.must(t, "worker", "start", r.handle, "--no-parent", "--lane", "in-progress")
	mute := filepath.Join(r.repo, ".git", "jaira", "panes", "p9")
	if err := os.WriteFile(mute, []byte("pane=p9\nticket="+r.handle+"\nlane=worker\nherdr=/gone/herdr\nsince=1000\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, errOut, code := r.run("worker", "stop", r.handle); code != 2 || !strings.Contains(errOut, "p9 (--lane worker), which does not answer") || r.read("a1/state") == "stopped" {
		t.Errorf("stop: exit %d, want 2 and nothing stopped\n%s", code, errOut)
	}
	r.must(t, "worker", "stop", r.handle, "--lane", "in-progress")

	h := newWorkerRig(t, "herdr")
	h.must(t, "worker", "start", h.handle, "--no-parent")
	stub := strings.ReplaceAll(herdrWorkerStub, `\"agent\":\"claude\"`, `\"agent\":\"$(cat "$d/agent" 2>/dev/null || echo claude)\"`)
	if err := os.WriteFile(filepath.Join(filepath.Dir(h.state), "bin", "herdr"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	h.set(t, "a1/agent", "-")
	h.age(t, "p1")
	h.must(t, "worker", "start", h.handle, "--no-parent")
	h.must(t, "worker", "stop", h.handle)
	if h.read("a1/state") == "" || h.read("a2/state") != "" {
		t.Error("stop closed the dead tab, not the running worker")
	}
	h.must(t, "worker", "stop", h.handle) // now the tab left over
	if h.read("a1/state") != "" {
		t.Error("the tab whose claude had ended is still open")
	}
}

// age makes the agent in pane one that was started long ago.
func (r *workerRig) age(t *testing.T, pane string) {
	t.Helper()
	rec := filepath.Join(r.repo, ".git", "jaira", "panes", pane)
	b, err := os.ReadFile(rec)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rec, regexp.MustCompile(`since=\d+`).ReplaceAll(b, []byte("since=1000")), 0o644); err != nil {
		t.Fatal(err)
	}
}

// A claude that is slower than spawn.sh waits still comes up in its tab, and a second
// one would write into the same worktree.
func TestWorkerLateClaudeCountsAsRunning(t *testing.T) {
	t.Parallel()
	r := newWorkerRig(t, "herdr")
	r.env = append(r.env, "JAIRA_SPAWN_PAUSE=0")
	stub := strings.ReplaceAll(herdrWorkerStub, `\"agent\":\"claude\"`, `\"agent\":\"$(cat "$s/agent" 2>/dev/null || echo claude)\"`)
	if err := os.WriteFile(filepath.Join(filepath.Dir(r.state), "bin", "herdr"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	r.set(t, "agent", "-")
	if _, errOut, code := r.run("worker", "start", r.handle, "--parent", "ticket"); code != 1 || !strings.Contains(errOut, "did not come up") {
		t.Fatalf("a claude that does not come up: exit %d\n%s", code, errOut)
	}
	if got := r.ls(t); len(got) != 1 || got[0].State != "starting" {
		t.Errorf("listed %+v, want one starting", got)
	}
	if _, errOut, code := r.run("worker", "start", r.handle, "--parent", "ticket"); code != 3 || !strings.Contains(errOut, "runs already") || r.read("a2/label") != "" {
		t.Errorf("a second start: exit %d, want 3 and no second tab\n%s", code, errOut)
	}
	// Not for ever: one that never came leaves the ticket free again.
	r.age(t, "p1")
	if got := r.ls(t); len(got) != 1 || got[0].State != "gone" {
		t.Errorf("listed %+v, want it gone", got)
	}
	if err := os.Remove(filepath.Join(r.state, "agent")); err != nil {
		t.Fatal(err)
	}
	r.must(t, "worker", "stop", r.handle)
	r.must(t, "worker", "start", r.handle, "--parent", "ticket")
}

// A repository may lie in a folder whose name is a pattern.
func TestWorkerInAFolderNamedLikeAPattern(t *testing.T) {
	t.Parallel()
	r := newWorkerRig(t, "claude-bg")
	odd := filepath.Join(filepath.Dir(r.repo), "shop[1] *")
	if err := os.Rename(r.repo, odd); err != nil {
		t.Fatal(err)
	}
	r.repo = odd
	r.must(t, "worker", "start", r.handle, "--no-parent")
	if r.read("leaked") != "" {
		t.Error("the agent inherited JAIRA_SPAWN_FROM_BINARY: its own spawn.sh would take no claim")
	}
	if got := r.ls(t); len(got) != 1 || got[0].Ticket != r.handle {
		t.Errorf("listed %+v, want %s", got, r.handle)
	}
	r.must(t, "worker", "stop", r.handle)
}

// spawn.sh takes a full id as well as a handle.
func TestWorkerFindsWhatSpawnWasHandedAnyId(t *testing.T) {
	t.Parallel()
	r := newWorkerRig(t, "claude-bg")
	var shown struct{ ID string }
	if err := json.Unmarshal([]byte(r.must(t, "show", r.handle, "--json")), &shown); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := WriteScripts(dir); err != nil {
		t.Fatal(err)
	}
	c := exec.Command("bash", filepath.Join(dir, "spawn.sh"), "--no-parent", strings.ToLower(r.handle), shown.ID, "worker", r.repo)
	c.Env, c.Dir = r.env, r.repo
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("spawn.sh: %v\n%s", err, out)
	}
	got := r.ls(t)
	if len(got) != 1 || got[0].Ticket != r.handle || got[0].Lane == "" {
		t.Fatalf("listed %+v, want %s", got, r.handle)
	}
	wt := got[0].Worktree
	if _, _, code := r.run("worker", "start", r.handle, "--no-parent"); code != 3 {
		t.Errorf("a second start: exit %d, want 3", code)
	}
	r.must(t, "worker", "logs", r.handle)

	// Finished, it closes itself, named by the handle as its role names it.
	r.set(t, "shown.json", `{"status":"done","question":""}`)
	r.set(t, "parent.sock", "")
	c = exec.Command("bash", filepath.Join(dir, "close-tab.sh"), "--dry-run", "--parent", "uds:"+filepath.Join(r.state, "parent.sock"), r.handle, wt)
	c.Env, c.Dir = append(slices.Clone(r.env), "CLAUDE_CODE_SESSION_ID=00000001-9a"), wt
	if out, err := c.CombinedOutput(); err != nil || !strings.Contains(string(out), "would close "+r.handle) {
		t.Errorf("close-tab.sh: %v %s", err, out)
	}
	if err := os.Remove(filepath.Join(r.state, "shown.json")); err != nil {
		t.Fatal(err)
	}
	r.must(t, "worker", "stop", r.handle)
}

// A record of a Herdr that is gone for good stands in nobody's way.
func TestWorkerGoesPastARecordNobodyAnswersFor(t *testing.T) {
	t.Parallel()
	r := newWorkerRig(t, "claude-bg")
	if err := os.WriteFile(filepath.Join(r.repo, ".env"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	panes := filepath.Join(r.repo, ".git", "jaira", "panes")
	if err := os.MkdirAll(panes, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(panes, "p9"), []byte("pane=p9\nticket="+r.handle+"\nlane=worker\nherdr=/gone/herdr\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, errOut, code := r.run("worker", "start", r.handle, "--no-parent"); code != 1 || !strings.Contains(errOut, "--force") {
		t.Errorf("start: exit %d, want 1 naming --force\n%s", code, errOut)
	}
	_, errOut, code := r.run("worker", "start", r.handle, "--no-parent", "--force")
	if code != 0 {
		t.Fatalf("start --force: exit %d\n%s", code, errOut)
	}
	// Both within one second, as on a fast machine: the file's own time counts
	// finer than since=, and made the dead one look newer.
	b, err := os.ReadFile(filepath.Join(panes, "bg-00000001"))
	if err != nil {
		t.Fatal(err)
	}
	_, since, _ := strings.Cut(string(b), "since=")
	since, _, _ = strings.Cut(since, "\n")
	sec, err := strconv.ParseInt(since, 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	late := time.Unix(sec, 900_000_000)
	if err := os.Chtimes(filepath.Join(panes, "p9"), late, late); err != nil {
		t.Fatal(err)
	}
	// What the run says about the example must not name its own folder.
	if !strings.Contains(errOut, "from 'jaira roles install'") || strings.Contains(errOut, "jaira-worker-") {
		t.Errorf("about the .env: %s", errOut)
	}
	r.must(t, "worker", "logs", r.handle)
	r.must(t, "worker", "stop", r.handle)
}

// A starter that does not answer says nothing about its worker: it is listed
// as unknown, and not stopped.
func TestWorkerUnknownWhenNobodyAnswers(t *testing.T) {
	t.Parallel()
	r := newWorkerRig(t, "claude-bg")
	r.must(t, "worker", "start", r.handle, "--no-parent")
	r.set(t, "a1/state", "starting") // before the first turn there is no process yet
	if got := r.ls(t); len(got) != 1 || got[0].State != "working" {
		t.Errorf("a session that is coming up: %+v, want working", got)
	}
	r.set(t, "down", "")
	if got := r.ls(t); len(got) != 1 || got[0].State != "unknown" || got[0].Error == "" {
		t.Errorf("claude does not answer: %+v, want unknown with a reason", got)
	}
	if _, _, code := r.run("worker", "stop", r.handle); code != 1 {
		t.Errorf("stop without an answer: exit %d, want 1", code)
	}
}

// A background worker closes itself through close-tab.sh. It is told by its
// session id: Claude Code's service hands it the terminal variables of
// whatever terminal the service came from, here one that is somebody else's.
func TestCloseTabStopsABackgroundSession(t *testing.T) {
	t.Parallel()
	r := newWorkerRig(t, "claude-bg")
	r.must(t, "worker", "start", r.handle, "--no-parent")
	wt := r.ls(t)[0].Worktree
	dir := t.TempDir()
	if err := WriteScripts(dir); err != nil {
		t.Fatal(err)
	}
	sock := filepath.Join(r.state, "parent.sock")
	r.set(t, "parent.sock", "")
	r.must(t, "set", r.handle, "question=red or blue?")
	r.set(t, "a1/state", "idle")

	script := func(name string, extra []string, args ...string) string {
		c := exec.Command("bash", append([]string{filepath.Join(dir, name)}, args...)...)
		c.Dir = wt
		c.Env = append(slices.Clone(r.env), extra...)
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", name, err, out)
		}
		return string(out)
	}
	leaked := []string{"HERDR_ENV=1", "HERDR_BIN_PATH=" + filepath.Join(filepath.Dir(r.state), "bin", "herdr"), "HERDR_PANE_ID=p1",
		"CLAUDE_CODE_SESSION_ID=00000001-9a"}
	// The review it starts runs in the background as well, not in a tab there.
	if out := script("spawn.sh", leaked, "--no-worktree", "--no-parent", strings.ToLower(r.handle), r.handle, "review", wt); !strings.Contains(out, "bg-00000002") {
		t.Errorf("spawn.sh from a background worker: %q, want a background session", out)
	}
	// The ticket waits for an answer: reap.sh's question, asked of the session.
	out := script("close-tab.sh", append(leaked, "JAIRA_CACHE_WINDOW=0"), "--reap", "--dry-run", "--pane", "bg-00000001", r.handle, wt)
	if !strings.Contains(out, "would close "+r.handle+" bg-00000001") {
		t.Errorf("close-tab.sh --reap: %q", out)
	}
	// Finished, it closes itself: without --pane it finds its own session, not
	// the tab p1 the leaked variables name.
	r.set(t, "shown.json", `{"status":"done","question":""}`)
	out = script("close-tab.sh", leaked, "--parent", "uds:"+sock, r.handle, wt)
	if !strings.Contains(out, "closing "+r.handle+" bg-00000001") {
		t.Errorf("close-tab.sh: %q", out)
	}
	for i := 0; i < 50 && r.read("a1/state") != "stopped"; i++ {
		time.Sleep(100 * time.Millisecond) // the close runs detached
	}
	if got := r.read("a1/state"); got != "stopped" {
		t.Errorf("the session is %q, want stopped", got)
	}
	if calls := r.read("calls"); strings.Contains(calls, "herdr ") {
		t.Errorf("herdr was asked about a background session:\n%s", calls)
	}
}

// start, ls, logs and stop see the clone's workers however the path to it is spelled.
// Through a link to a subdirectory, git's relative answer leads elsewhere when
// joined onto the link.
func TestWorkerCommandsThroughSymlinks(t *testing.T) {
	t.Parallel()
	r := newWorkerRig(t, "claude-bg")
	repo, links := r.repo, t.TempDir()
	// The links sit in a repository of their own: whoever walks up from the
	// path as typed finds that one.
	if b, err := exec.Command("git", "-C", links, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, b)
	}
	sub, wt := filepath.Join(repo, "a", "b"), filepath.Join(filepath.Dir(repo), "side")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if b, err := exec.Command("git", "-C", repo, "worktree", "add", "-q", wt).CombinedOutput(); err != nil {
		t.Fatalf("worktree add: %v\n%s", err, b)
	}
	// A board of its own in the subdirectory: through a link to a directory
	// without one, no command finds the board above it.
	if err := os.CopyFS(filepath.Join(sub, ".jaira"), os.DirFS(filepath.Join(repo, ".jaira"))); err != nil {
		t.Fatal(err)
	}
	dirs := []string{repo, sub, wt}
	for i, to := range []string{repo, sub, wt} {
		link := filepath.Join(links, strconv.Itoa(i))
		if err := os.Symlink(to, link); err != nil {
			t.Fatal(err)
		}
		dirs = append(dirs, link)
	}
	for i, dir := range dirs {
		// A start places the worktree beside the typed path, so it runs from
		// the repository itself, and through the link to the subdirectory,
		// whose parents are another repository's.
		r.repo = repo
		if i == 4 {
			r.repo = dir
		}
		r.must(t, "worker", "start", r.handle, "--no-parent")
		for _, from := range []string{dir, repo} {
			r.repo = from
			if got := r.ls(t); len(got) != 1 || got[0].State == "gone" {
				t.Fatalf("started in %s, ls in %s: %+v, want the one worker", dir, from, got)
			}
		}
		r.repo = dir
		if got := r.must(t, "worker", "logs", r.handle, "-n", "1"); got != "line three\n" {
			t.Errorf("logs in %s: %q", dir, got)
		}
		r.must(t, "worker", "stop", r.handle)
	}
}

// Several tickets make one worker: one worktree, one role line naming them all,
// one shipment, and no second worker for any of them.
func TestWorkerStartsOneForSeveralTickets(t *testing.T) {
	t.Parallel()
	for _, starter := range []string{"herdr", "claude-bg"} {
		t.Run(starter, func(t *testing.T) {
			t.Parallel()
			r := newWorkerRig(t, starter)
			var second struct {
				Handle string `json:"handle"`
			}
			if err := json.Unmarshal([]byte(r.must(t, "create", "Another one", "--json")), &second); err != nil {
				t.Fatal(err)
			}
			r.must(t, "worker", "start", r.handle, second.Handle, "--no-parent")

			wt := filepath.Join(filepath.Dir(r.repo), ".worktrees", "shop-"+strings.ToLower(r.handle))
			other := filepath.Join(filepath.Dir(r.repo), ".worktrees", "shop-"+strings.ToLower(second.Handle))
			if _, err := os.Stat(wt); err != nil {
				t.Fatalf("no worktree %s: %v", wt, err)
			}
			if _, err := os.Stat(other); !os.IsNotExist(err) {
				t.Errorf("a second worktree %s: %v", other, err)
			}
			if got, want := r.read("a1/request"), "/jaira-worker "+r.handle+" "+second.Handle; !strings.HasPrefix(got, want) {
				t.Errorf("asked %q, want %q...", got, want)
			}
			for _, h := range []string{r.handle, second.Handle} {
				var shown struct {
					ShipsWith string `json:"ships_with"`
					Body      string `json:"body"`
				}
				if err := json.Unmarshal([]byte(r.must(t, "show", h, "--json")), &shown); err != nil {
					t.Fatal(err)
				}
				if shown.ShipsWith != strings.ToLower(r.handle) || !strings.Contains(shown.Body, "## Definition of Done") {
					t.Errorf("%s: ships with %q, its own checklist %v", h, shown.ShipsWith, strings.Contains(shown.Body, "## Definition of Done"))
				}
			}
			ls := r.must(t, "worker", "ls", "--json")
			for _, h := range []string{r.handle, second.Handle} {
				if !strings.Contains(ls, `"ticket":"`+h+`"`) && !strings.Contains(ls, `"ticket": "`+h+`"`) {
					t.Errorf("'worker ls' does not list %s:\n%s", h, ls)
				}
			}
			if _, errOut, code := r.run("worker", "start", second.Handle, "--no-parent"); code != 3 || !strings.Contains(errOut, "runs already") {
				t.Errorf("a second worker for the second ticket: exit %d\n%s", code, errOut)
			}
			r.must(t, "worker", "stop", r.handle)
			out, errOut, code := r.run("worker", "continue", second.Handle)
			if code == 0 || !strings.Contains(out+errOut, "jaira worker start "+r.handle+" "+second.Handle+" --branch") {
				t.Errorf("continuing a stopped worker of two: exit %d\n%s%s", code, out, errOut)
			}
		})
	}
}
