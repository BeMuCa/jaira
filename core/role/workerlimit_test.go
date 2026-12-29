package role

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// limitRig is one machine: a Herdr, a ~/.jaira and two repositories.
type limitRig struct {
	scripts, home, state, bin, path string
	machine                         string // as JAIRA_TEST_MACHINE has it
	repos                           [2]string
}

func newLimitRig(t *testing.T, settings string) *limitRig {
	t.Helper()
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skipf("no bash on this machine: %v", err)
	}
	r := &limitRig{home: t.TempDir(), state: t.TempDir(), bin: t.TempDir(), path: jairaPath(t), machine: "8 0 16000 15000"}
	dir := t.TempDir()
	if _, err := install(dir, false, true, false); err != nil {
		t.Fatal(err)
	}
	r.scripts = filepath.Join(dir, "jaira-dispatcher", "scripts")
	for i, name := range []string{"shop", "blog"} {
		r.repos[i] = filepath.Join(t.TempDir(), name)
		for _, args := range [][]string{{"init", "-q", r.repos[i]},
			{"-C", r.repos[i], "-c", "user.name=t", "-c", "user.email=t@example.invalid", "commit", "-q", "--allow-empty", "-m", "x"}} {
			if b, err := exec.Command("git", args...).CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v\n%s", args, err, b)
			}
		}
	}
	// A tab is a folder holding its label; claude runs in it while the file
	// claude is there. 'down' makes Herdr answer nothing about its tabs.
	herdr := `#!/usr/bin/env bash
s="` + filepath.ToSlash(r.state) + `"
case "$1 $2" in
  "tab create")
    [ ! -e "$s/exit3" ] || exit 3
    while [ $# -gt 0 ]; do [ "$1" != --label ] || label="$2"; shift; done
    n=1; until mkdir "$s/t$n" 2>/dev/null; do n=$((n+1)); done
    echo "$label" >"$s/t$n/label"; : >"$s/t$n/claude"
    echo "{\"result\":{\"tab\":{\"tab_id\":\"t$n\"},\"root_pane\":{\"pane_id\":\"p$n\"}}}" ;;
  "tab list")
    [ ! -e "$s/down" ] || exit 1
    printf '{"result":{"tabs":['; sep=""
    for d in "$s"/t*/; do [ -d "$d" ] || continue; printf '%s{"label":"%s"}' "$sep" "$(cat "$d/label")"; sep=,; done
    echo ']}}' ;;
  "pane get")
    d="$s/t${3#p}"; [ -d "$d" ] || { echo '{"error":{"code":"pane_not_found"}}' >&2; exit 1; }
    a=""; [ ! -e "$d/claude" ] || a=claude
    echo "{\"result\":{\"pane\":{\"agent\":\"$a\",\"agent_status\":\"idle\",\"tab_id\":\"t${3#p}\"}}}" ;;
  "tab get") echo "{\"result\":{\"tab\":{\"tab_id\":\"$3\",\"label\":\"$(cat "$s/$3/label")\"}}}" ;;
esac
`
	if err := os.WriteFile(filepath.Join(r.bin, "herdr"), []byte(herdr), 0o755); err != nil {
		t.Fatal(err)
	}
	// The real jaira, but for a ticket whose state a test wrote down.
	jaira := `#!/usr/bin/env bash
if [ "${3:-}" = show ] && [ -f "` + filepath.ToSlash(r.state) + `/$4.json" ]; then cat "` + filepath.ToSlash(r.state) + `/$4.json"; exit; fi
PATH="${PATH#*:}" exec jaira "$@"
`
	if err := os.WriteFile(filepath.Join(r.bin, "jaira"), []byte(jaira), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(r.home, "settings.json"), []byte(settings), 0o644); err != nil {
		t.Fatal(err)
	}
	return r
}

func (r *limitRig) script(name string, args ...string) (int, string) {
	c := exec.Command("bash", append([]string{filepath.Join(r.scripts, name)}, args...)...)
	c.Env = append(os.Environ(), "JAIRA_HOME="+r.home, "HERDR_ENV=1", "HERDR_BIN_PATH="+filepath.Join(r.bin, "herdr"),
		"HERDR_WORKSPACE_ID=", "JAIRA_SPAWN_PAUSE=0", "JAIRA_LANE_TIMEOUT=1", "CLAUDE_CODE_MESSAGING_SOCKET=",
		"JAIRA_TEST_MACHINE="+r.machine, "PATH="+r.bin+string(os.PathListSeparator)+r.path)
	out, _ := c.CombinedOutput()
	return c.ProcessState.ExitCode(), string(out)
}

func (r *limitRig) spawn(repo int, ticket, lane string, flags ...string) (int, string) {
	return r.script("spawn.sh", append(flags, strings.ToLower(ticket), ticket, lane, r.repos[repo])...)
}

func (r *limitRig) tabs() int {
	d, _ := filepath.Glob(filepath.Join(r.state, "t*"))
	return len(d)
}

// closeTabs closes the tabs of the ticket, "" for all of them.
func (r *limitRig) closeTabs(t *testing.T, ticket string) {
	t.Helper()
	all, _ := filepath.Glob(filepath.Join(r.state, "t*"))
	closed := 0
	for _, d := range all {
		if b, _ := os.ReadFile(filepath.Join(d, "label")); strings.HasPrefix(string(b), ticket) {
			os.RemoveAll(d)
			closed++
		}
	}
	if closed == 0 {
		t.Fatalf("no tab of %q in %v", ticket, all)
	}
}

func want(t *testing.T, what string, code, wantCode int, out string, texts ...string) {
	t.Helper()
	if code != wantCode {
		t.Fatalf("%s: exit %d, want %d\n%s", what, code, wantCode, out)
	}
	for _, s := range texts {
		if !strings.Contains(out, s) {
			t.Errorf("%s: no %q in\n%s", what, s, out)
		}
	}
}

func TestWorkerLimitCountsAllRepositories(t *testing.T) {
	t.Parallel()
	r := newLimitRig(t, `{"max-workers": 2}`)
	code, out := r.spawn(0, "AAAAAA", "worker")
	want(t, "first", code, 0, out)
	code, out = r.spawn(1, "BBBBBB", "dispatch")
	want(t, "second, other repository", code, 0, out)

	code, out = r.spawn(0, "CCCCCC", "worker")
	want(t, "third", code, 3, out, "no room: 2 of 2 workers are open on this machine", "AAAAAA in shop since 20", "BBBBBB in blog since 20", "CCCCCC")
	if _, err := os.Stat(filepath.Join(filepath.Dir(r.repos[0]), ".worktrees", "shop-cccccc")); !os.IsNotExist(err) || r.tabs() != 2 {
		t.Errorf("the refused start made something: worktree %v, %d tabs", err, r.tabs())
	}
	code, out = r.script("run-lane.sh", "CCCCCC", "critique", r.repos[0])
	want(t, "run-lane at the limit", code, 6, out, "no room")

	// The worker's own review agent, and a person's chat, need no place.
	code, out = r.spawn(1, "BBBBBB", "review")
	want(t, "a lane of a ticket with a place", code, 0, out)
	code, out = r.spawn(0, "CCCCCC", "explain", "--no-worktree")
	want(t, "a chat", code, 0, out)

	// So does the lane agent of a worker older than the limit, which has no
	// place written down: it is started out of the ticket's own worktree.
	wt := filepath.Join(filepath.Dir(r.repos[0]), ".worktrees", "shop-ababab")
	if b, err := exec.Command("git", "-C", r.repos[0], "worktree", "add", "-q", wt).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, b)
	}
	code, out = r.script("spawn.sh", "ababab", "ABABAB", "review", wt)
	want(t, "a lane agent of an older worker", code, 0, out)
	code, out = r.script("spawn.sh", "ababab", "ABABAB", "worker", wt)
	want(t, "that ticket, which has a place now", code, 0, out)
	r.closeTabs(t, "ABABAB")
	code, out = r.script("spawn.sh", "ababab", "ABABAB", "worker", wt)
	want(t, "a worker is no lane agent", code, 3, out, "no room")

	// Herdr mute: nobody is taken for closed.
	os.WriteFile(filepath.Join(r.state, "down"), nil, 0o644)
	os.Remove(filepath.Join(r.state, "t1", "claude"))
	code, out = r.spawn(0, "CCCCCC", "worker")
	want(t, "Herdr mute", code, 3, out, "Herdr did not answer")
	os.Remove(filepath.Join(r.state, "down"))

	// claude in the first one's tab is gone: its place is free.
	code, out = r.spawn(0, "CCCCCC", "worker")
	want(t, "after a crash", code, 0, out)
	code, out = r.spawn(0, "DDDDDD", "worker")
	want(t, "full again", code, 3, out, "BBBBBB in blog", "CCCCCC in shop")
	code, out = r.spawn(0, "DDDDDD", "worker", "--force")
	want(t, "--force", code, 0, out)

	// A ticket in a person's lane keeps its place while its tab is open, one
	// that is done does not.
	os.WriteFile(filepath.Join(r.state, "CCCCCC.json"), []byte(`{"status":"signoff"}`), 0o644)
	code, out = r.spawn(0, "FFFFFF", "worker")
	want(t, "one in signoff", code, 3, out, "CCCCCC in shop")
	for _, id := range []string{"CCCCCC", "DDDDDD"} {
		os.WriteFile(filepath.Join(r.state, id+".json"), []byte(`{"status":"done"}`), 0o644)
	}
	code, out = r.spawn(0, "FFFFFF", "worker")
	want(t, "two done", code, 0, out)

	// Every tab closed: every place is free.
	r.closeTabs(t, "")
	code, out = r.spawn(1, "EEEEEE", "worker")
	want(t, "after closing the tabs", code, 0, out)
}

func TestWorkerLimitLastPlaceGoesToOne(t *testing.T) {
	t.Parallel()
	r := newLimitRig(t, `{"max-workers": 1}`)
	codes, outs := make([]int, 4), make([]string, 4)
	var wg sync.WaitGroup
	for i, id := range []string{"AAAAAA", "BBBBBB", "CCCCCC", "DDDDDD"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes[i], outs[i] = r.spawn(i%2, id, "worker")
		}()
	}
	wg.Wait()
	started := 0
	for i, c := range codes {
		switch c {
		case 0:
			started++
		case 3:
		default:
			t.Errorf("exit %d\n%s", c, outs[i])
		}
	}
	if started != 1 || r.tabs() != 1 {
		t.Errorf("%d started, %d tabs, want 1 and 1", started, r.tabs())
	}
}

// A start that fails gives its place back, and a 3 of some command inside
// spawn.sh is not taken for "no room".
func TestWorkerLimitFailedStartHoldsNoPlace(t *testing.T) {
	t.Parallel()
	r := newLimitRig(t, `{"max-workers": 1}`)
	os.WriteFile(filepath.Join(r.state, "exit3"), nil, 0o644)
	code, out := r.spawn(0, "AAAAAA", "worker")
	want(t, "Herdr fails with 3", code, 1, out)
	code, out = r.script("run-lane.sh", "AAAAAA", "critique", r.repos[0])
	want(t, "the same through run-lane.sh", code, 1, out)
	os.Remove(filepath.Join(r.state, "exit3"))
	code, out = r.spawn(1, "BBBBBB", "worker")
	want(t, "the next one", code, 0, out)
}

// What was open before the limit was set counts, in every repository, until its
// tab is closed; a chat does not, and a ticket's closed tab is no place for it.
func TestWorkerLimitCountsTabsFromBeforeIt(t *testing.T) {
	t.Parallel()
	r := newLimitRig(t, `{}`)
	for i, lane := range []string{"worker", "worker", "explain"} {
		flags := []string{}
		if lane == "explain" {
			flags = append(flags, "--no-worktree")
		}
		code, out := r.spawn(i%2, []string{"AAAAAA", "BBBBBB", "CCCCCC"}[i], lane, flags...)
		want(t, "before the limit", code, 0, out)
	}
	if b, _ := os.ReadFile(filepath.Join(r.repos[0], ".git", "jaira", "panes", "p1")); !strings.Contains(string(b), "\nherdr="+filepath.Join(r.bin, "herdr")+"\n") {
		t.Errorf("the record does not say which Herdr has the tab:\n%s", b)
	}
	limit := func(s string) { os.WriteFile(filepath.Join(r.home, "settings.json"), []byte(s), 0o644) }
	limit(`{"max-workers": 2}`)
	code, out := r.spawn(1, "DDDDDD", "worker")
	want(t, "at the limit", code, 3, out, "2 of 2", "AAAAAA in shop since 20", "BBBBBB in blog since 20")
	os.RemoveAll(filepath.Join(r.state, "t1"))
	code, out = r.spawn(1, "DDDDDD", "worker")
	want(t, "one of them closed", code, 0, out)
	code, out = r.spawn(0, "AAAAAA", "worker")
	want(t, "the closed one again", code, 3, out, "BBBBBB in blog", "DDDDDD in blog")
	limit(`{"max-workers": 3}`)
	code, out = r.spawn(0, "AAAAAA", "worker")
	want(t, "with one place more", code, 0, out)
}

// A ticket whose tab was closed and opened again has one place, that of the tab
// open now, also when the old pane's id belongs to somebody else by then.
func TestWorkerLimitTabOpenedAgain(t *testing.T) {
	t.Parallel()
	r := newLimitRig(t, `{"max-workers": 1}`)
	start := func(what, ticket string, exit int, texts ...string) {
		t.Helper()
		code, out := r.spawn(0, ticket, "worker")
		want(t, what, code, exit, out, texts...)
		if strings.Contains(out, "did not answer") {
			t.Errorf("%s: Herdr has answered\n%s", what, out)
		}
	}
	start("first", "AAAAAA", 0)
	os.Rename(filepath.Join(r.state, "t1"), filepath.Join(r.state, "gone"))
	os.Mkdir(filepath.Join(r.state, "t1"), 0o755) // so that the next one is t2
	os.WriteFile(filepath.Join(r.state, "t1", "label"), []byte("somebody"), 0o644)
	os.WriteFile(filepath.Join(r.state, "t1", "claude"), nil, 0o644)
	start("again", "AAAAAA", 0)
	start("while it is open", "BBBBBB", 3, "AAAAAA in shop")
	os.Remove(filepath.Join(r.state, "t2", "claude"))
	start("its claude ended, the old id is somebody else's", "BBBBBB", 0)

	os.RemoveAll(filepath.Join(r.state, "t3"))
	os.WriteFile(filepath.Join(r.state, "t2", "claude"), nil, 0o644)
	os.RemoveAll(filepath.Join(r.state, "t1"))
	start("the old id is nobody's", "CCCCCC", 3, "AAAAAA in shop")
	os.Remove(filepath.Join(r.state, "t2", "claude"))
	start("and its claude ended", "CCCCCC", 0)
}

func TestWorkerLimitSetting(t *testing.T) {
	t.Parallel()
	r := newLimitRig(t, `{}`)
	for _, id := range []string{"AAAAAA", "BBBBBB", "CCCCCC"} {
		code, out := r.spawn(0, id, "worker")
		want(t, "without the setting", code, 0, out)
	}
	if held, _ := filepath.Glob(filepath.Join(r.home, "workers", "*.place")); len(held) > 0 {
		t.Errorf("without the setting places are written down: %v", held)
	}
	for _, bad := range []string{`{"max-workers": "two"}`, `{"max-workers": 0}`, `{"max-workers": -1}`, `{"max-workers": 1.5}`, `{"max-workers": 1,}`} {
		os.WriteFile(filepath.Join(r.home, "settings.json"), []byte(bad), 0o644)
		code, out := r.spawn(0, "DDDDDD", "worker")
		want(t, bad, code, 2, out, `"max-workers"`)
	}
	// Something else wrong in the file does not lift the limit.
	r.closeTabs(t, "")
	os.WriteFile(filepath.Join(r.home, "settings.json"), []byte(`{"max-workers": 1, "dispatch": 5}`), 0o644)
	code, out := r.spawn(0, "DDDDDD", "worker")
	want(t, "first under the limit", code, 0, out)
	code, out = r.spawn(0, "EEEEEE", "worker")
	want(t, "second under the limit", code, 3, out, "no room")
}

// Under the floor of free memory nobody starts, limit or not; a person's chat
// does, and --force is still a person's word.
func TestNoAgentStartsWithoutMemory(t *testing.T) {
	t.Parallel()
	for name, settings := range map[string]string{"no limit set": `{}`, "a limit with room": `{"max-workers": 5}`} {
		r := newLimitRig(t, settings)
		r.machine = "8 0 16000 1999"
		for _, lane := range []string{"worker", "dispatch", "review"} {
			code, out := r.spawn(0, "AAAAAA", lane)
			want(t, name+": "+lane, code, 3, out, "no room: only 1999 MB of memory are free", "below 2000 MB")
		}
		if _, err := os.Stat(filepath.Join(filepath.Dir(r.repos[0]), ".worktrees", "shop-aaaaaa")); !os.IsNotExist(err) || r.tabs() != 0 {
			t.Errorf("%s: the refused start made something: worktree %v, %d tabs", name, err, r.tabs())
		}
		code, out := r.script("run-lane.sh", "AAAAAA", "critique", r.repos[0])
		want(t, name+": run-lane", code, 6, out, "no room")
		code, out = r.spawn(0, "AAAAAA", "explain", "--no-worktree")
		want(t, name+": a chat", code, 0, out)
		code, out = r.spawn(1, "BBBBBB", "worker", "--force")
		want(t, name+": forced", code, 0, out)
		r.machine = "8 0 16000 2000"
		code, out = r.spawn(0, "AAAAAA", "worker")
		want(t, name+": enough again", code, 0, out)
	}
}
