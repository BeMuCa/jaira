package role

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// twoComputers is a server with stubs for Herdr and claude, and a laptop: one person,
// two homes, two clones of one bare repository, and nothing else between them.
func twoComputers(t *testing.T, starter string) (server, laptop *workerRig) {
	t.Helper()
	server = newWorkerRig(t, starter)
	// The limit asks a Herdr for all of its tabs.
	stub := strings.Replace(herdrWorkerStub, `echo '{"result":{"tabs":[]}}' ;;`, `for d in "$s"/a*/; do [ ! -e "$d/state" ] || echo "\"$(cat "$d/label")\""; done ;;`, 1)
	if err := os.WriteFile(filepath.Join(filepath.Dir(server.state), "bin", "herdr"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	tmp := filepath.Dir(filepath.Dir(server.repo))
	server.env = append(server.env, "JAIRA_SPAWN_PAUSE=0", "JAIRA_REMOTE=")
	laptop = &workerRig{repo: filepath.Join(tmp, "laptop", "shop"), state: server.state, home: filepath.Join(tmp, "laptop-home"), jaira: server.jaira}
	laptop.env = append(slices.Clone(server.env), "HOME="+laptop.home, "JAIRA_HOME="+filepath.Join(laptop.home, ".jaira"), "HERDR_ENV=", "HERDR_BIN_PATH=")
	bare := filepath.Join(tmp, "origin.git")
	for _, args := range [][]string{
		{"init", "-q", "--bare", "-b", "master", bare},
		{"-C", server.repo, "remote", "add", "origin", bare},
		{"-C", server.repo, "push", "-q", "origin", "master"},
		{"-C", server.repo, "fetch", "-q", "origin"},
		{"clone", "-q", bare, laptop.repo},
		{"-C", laptop.repo, "config", "user.name", "t"},
		{"-C", laptop.repo, "config", "user.email", "t@example.invalid"},
	} {
		if b, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, b)
		}
	}
	for _, r := range []*workerRig{server, laptop} {
		if err := os.MkdirAll(filepath.Join(r.home, ".jaira"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(r.home, ".jaira", "settings.json"), []byte(`{"max-workers": 1}`), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	laptop.must(t, "init")
	var made struct{ Handle string }
	if err := json.Unmarshal([]byte(laptop.must(t, "create", "Ask me", "--json")), &made); err != nil {
		t.Fatal(err)
	}
	laptop.handle, server.handle = made.Handle, made.Handle

	// Computers know each other by their keys, and only the person's mailbox puts one out.
	if _, errOut, code := laptop.run("worker", "allow"); code == 0 || !strings.Contains(errOut, "'jaira mailbox on'") {
		t.Fatalf("worker allow without a mailbox: exit %d\n%s", code, errOut)
	}
	laptop.must(t, "mailbox", "on")
	word := regexp.MustCompile(`jaira-key-v1\.[^,\s]+`)
	list, err := exec.Command("git", "-C", laptop.repo, "show", "refs/jaira/people:people").Output()
	if err != nil {
		t.Fatal(err)
	}
	laptopKey := word.FindString(string(list))
	server.must(t, "inbox")
	print := func(r *workerRig) string {
		var got struct {
			Computers []struct {
				Fingerprint string
				Here        bool `json:"this_computer"`
			}
		}
		if err := json.Unmarshal([]byte(r.must(t, "worker", "allow", "--json")), &got); err != nil || !got.Computers[0].Here {
			t.Fatalf("worker allow: %v %+v", err, got)
		}
		return got.Computers[0].Fingerprint
	}
	onLaptop, onServer := print(laptop), print(server)
	laptop.must(t, "people", "trust", "--own", "t", onServer)
	server.must(t, "people", "trust", "--own", "t", onLaptop)

	// Allowing is a person's, at a terminal; here the test writes what it would.
	if _, errOut, code := server.run("worker", "allow", onLaptop); code != 3 || !strings.Contains(errOut, "at a terminal") {
		t.Fatalf("allow without a terminal: exit %d\n%s", code, errOut)
	}
	known, err := filepath.Glob(filepath.Join(server.home, ".jaira", "repo", "*", "known-keys.json"))
	if err != nil || len(known) != 1 {
		t.Fatalf("known keys: %v %v", known, err)
	}
	b, _ := json.Marshal(map[string]string{strings.ReplaceAll(onLaptop, "-", ""): laptopKey})
	if err := os.WriteFile(filepath.Join(filepath.Dir(known[0]), "remote-allowed.json"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	laptop.starter = onServer
	return server, laptop
}

// news is what 'jaira worker watch' prints on the laptop.
func (r *workerRig) news(t *testing.T, want string) {
	t.Helper()
	if got := r.must(t, "worker", "watch", "--every", "1s"); !strings.Contains(got, want) {
		t.Fatalf("watch printed\n%s\nwant %q", got, want)
	}
}

// sees checks what 'jaira worker overview' shows on the laptop of the one worker, which
// runs on the server, and that nobody else can read it off the refs.
func (r *workerRig) sees(t *testing.T, state, question string) {
	t.Helper()
	var got struct {
		Workers []struct {
			Computer, Project, Ticket, Title, Lane, State, Question, Since string
			Here                                                           bool `json:"this_computer"`
			Waits                                                          bool `json:"waits_for_person"`
			Quiet                                                          bool
		}
		Problems []string
	}
	raw := r.must(t, "worker", "overview", "--json")
	if err := json.Unmarshal([]byte(raw), &got); err != nil || len(got.Workers) != 1 || len(got.Problems) != 0 {
		t.Fatalf("overview: %v\n%s", err, raw)
	}
	w := got.Workers[0]
	if w.Computer == "" || w.Project != "shop" || w.Ticket != r.handle || w.Title != "Ask me" || w.Lane == "" || w.Since == "" || w.Here || w.Quiet ||
		!strings.Contains(state, w.State) || w.Question != question || w.Waits != (question != "") {
		t.Errorf("overview shows %+v, want %s %q", w, state, question)
	}
	refs, err := exec.Command("git", "-C", r.repo, "for-each-ref", "--format=%(refname)", "refs/jaira/control").Output()
	if err != nil || len(refs) == 0 {
		t.Fatalf("no control refs: %v", err)
	}
	for _, ref := range strings.Fields(string(refs)) {
		all, err := exec.Command("git", "-C", r.repo, "log", "-p", "--format=%an %s %b", ref).Output()
		if err != nil {
			t.Fatal(err)
		}
		for _, word := range []string{r.handle, "shop", "Ask me", "red or blue"} {
			if strings.Contains(string(all), word) || strings.Contains(ref, word) {
				t.Errorf("%q can be read on %s", word, ref)
			}
		}
	}
}

// The whole way without ssh: a ticket started from the laptop, its question answered
// there, its end reported.
func TestAWorkerOnAnotherComputer(t *testing.T) {
	t.Parallel()
	for _, starter := range []string{"herdr", "claude-bg"} {
		t.Run(starter, func(t *testing.T) {
			t.Parallel()
			server, laptop := twoComputers(t, starter)
			listen := func() { t.Helper(); server.must(t, "worker", "listen", "--once") }
			on := "--on=" + laptop.starter

			laptop.must(t, "worker", "start", laptop.handle, on)
			listen()
			laptop.news(t, "its worker was started")
			if got := server.read("a1/label"); got != server.handle+"/worker" {
				t.Fatalf("labelled %q", got)
			}
			if got := server.read("a1/started"); !strings.Contains(got, "--parent ticket") {
				t.Errorf("started as %q, want the ticket as its parent", got)
			}
			laptop.sees(t, "working or idle", "")
			listen() // the same line is still on the ref
			if got := server.read("a2/label"); got != "" {
				t.Errorf("a second worker: %q", got)
			}

			// The worker asks, on its own copy of the ticket.
			wt := filepath.Join(filepath.Dir(server.repo), ".worktrees", "shop-"+strings.ToLower(server.handle))
			there := *server
			there.repo = wt
			there.must(t, "pull", server.handle)
			there.must(t, "set", server.handle, "question=red or blue?")
			server.set(t, "a1/state", "idle")
			listen()
			laptop.news(t, "its worker asks: red or blue?")
			laptop.sees(t, "question", "red or blue?")

			answer := "red\n## Plan\n$(touch " + filepath.Join(server.state, "ran") + "); `id`"
			laptop.must(t, "worker", "answer", laptop.handle, answer, on)
			listen()
			laptop.news(t, "the answer reached its worker")
			shown := there.must(t, "show", server.handle, "--json")
			if !strings.Contains(shown, "answer: red ## Plan $(touch ") || !strings.Contains(shown, `"question": ""`) {
				t.Errorf("the ticket after the answer:\n%s", shown)
			}
			if starter == "herdr" {
				if got := server.read("a1/request"); !strings.HasPrefix(got, "answer "+server.handle+": it is on the ticket") {
					t.Errorf("typed %q", got)
				}
			} else if server.read("a1/state") != "stopped" || server.read("a2/label") != server.handle+"/worker" {
				t.Error("no new session reads the answer")
			}
			if strings.Contains(server.read("calls"), "touch") || server.read("ran") != "" {
				t.Error("the answer's text reached a terminal")
			}
			// The same answer again is for a question that is gone.
			if _, errOut, code := laptop.run("worker", "answer", laptop.handle, "blue", on); code != 3 {
				t.Errorf("an answer to nothing: exit %d\n%s", code, errOut)
			}

			// Another ticket finds no room, and starts once there is.
			var second struct{ Handle string }
			if err := json.Unmarshal([]byte(laptop.must(t, "create", "Another", "--json")), &second); err != nil {
				t.Fatal(err)
			}
			laptop.must(t, "worker", "start", second.Handle, on)
			listen()
			laptop.news(t, "place 1 in the queue")

			// Its claude ends although the ticket is not finished.
			for _, a := range []string{"a1", "a2"} {
				if server.read(a+"/state") != "" {
					if starter == "herdr" {
						_ = os.Remove(filepath.Join(server.state, a, "state"))
					} else {
						server.set(t, a+"/state", "stopped")
					}
				}
			}
			listen()
			laptop.news(t, "its worker is gone although the ticket is not finished")
			if got := laptop.must(t, "inbox"); !strings.Contains(got, second.Handle+" on ") || !strings.Contains(got, "its worker was started") {
				t.Errorf("the laptop's inbox:\n%s", got)
			}

			// Changed after the laptop looked: nothing starts. The laptop does not fetch.
			laptop.must(t, "worker", "stop", second.Handle, on)
			listen()
			laptop.news(t, "its worker was stopped")
			before := strings.Count(server.read("calls"), "tab create") + strings.Count(server.read("calls"), "--bg")
			server.must(t, "fetch")
			server.must(t, "pull", second.Handle)
			server.must(t, "note", second.Handle, "do something else")
			laptop.must(t, "worker", "start", second.Handle, on)
			listen()
			laptop.news(t, "not started, the ticket is not what you saw")
			if after := strings.Count(server.read("calls"), "tab create") + strings.Count(server.read("calls"), "--bg"); after != before {
				t.Error("a changed ticket was started")
			}
		})
	}
}

// A ticket given back on the laptop, whose worker runs on the server: the worker that is
// warm goes on, a cold one makes room for a new one, and taken over by the laptop none is
// left on the server. There are never two.
func TestAGiveBackOnAnotherComputer(t *testing.T) {
	t.Parallel()
	for _, starter := range []string{"herdr", "claude-bg"} {
		t.Run(starter, func(t *testing.T) {
			t.Parallel()
			server, laptop := twoComputers(t, starter)
			on := "--on=" + laptop.starter
			listen := func() { t.Helper(); server.must(t, "worker", "listen", "--once") }
			running := func() (out []string) {
				for _, a := range []string{"a1", "a2", "a3", "a4"} {
					if st := server.read(a + "/state"); st != "" && st != "stopped" {
						out = append(out, a)
					}
				}
				return out
			}
			wt := filepath.Join(filepath.Dir(server.repo), ".worktrees", "shop-"+strings.ToLower(server.handle))
			there := *server
			there.repo = wt
			// giveBack has the worker hand the ticket over and the laptop give it back.
			giveBack := func() string {
				t.Helper()
				server.set(t, running()[0]+"/state", "idle")
				there.must(t, "pull", server.handle)
				there.must(t, "move", server.handle, "--to", "human", "--question", "good?", "--force")
				laptop.must(t, "fetch")
				said := make(chan string)
				go func() {
					_, errOut, _ := laptop.run("move", laptop.handle, "--to", "in-progress")
					said <- errOut
				}()
				for {
					select {
					case out := <-said:
						return out
					default:
						listen()
					}
				}
			}

			laptop.must(t, "worker", "start", laptop.handle, on)
			listen()
			laptop.must(t, "fetch")
			laptop.must(t, "pull", laptop.handle)
			laptop.must(t, "move", laptop.handle, "--to", "in-progress", "--force")

			// Parked a moment ago.
			recs, _ := filepath.Glob(filepath.Join(server.repo, ".git", "jaira", "panes", "*"))
			if len(recs) != 1 {
				t.Fatalf("records %v", recs)
			}
			b, err := os.ReadFile(recs[0])
			if err != nil {
				t.Fatal(err)
			}
			b = append(b, "parked="+strconv.FormatInt(time.Now().Unix(), 10)+"\n"...)
			if err := os.WriteFile(recs[0], b, 0o644); err != nil {
				t.Fatal(err)
			}
			if out := giveBack(); !strings.Contains(out, "goes on on ") {
				t.Fatalf("the move said\n%s", out)
			}
			want := "a1"
			if starter == "claude-bg" { // nothing can be typed there
				want = "a2"
			} else if got := server.read("a1/request"); !strings.HasPrefix(got, "continue "+server.handle+": read the ticket") {
				t.Errorf("typed %q", got)
			}
			if got := running(); !slices.Equal(got, []string{want}) {
				t.Fatalf("running %v, want %s", got, want)
			}
			if got := there.must(t, "show", server.handle, "--json"); !strings.Contains(got, `"status": "in-progress"`) {
				t.Errorf("the worker's copy of the ticket is old:\n%s", got)
			}

			// Its cache is cold now.
			server.env = append(server.env, "JAIRA_CACHE_WINDOW=0")
			giveBack()
			next := map[string]string{"a1": "a2", "a2": "a3"}[want]
			if got := running(); !slices.Equal(got, []string{next}) {
				t.Fatalf("running %v, want a new one, %s", got, next)
			}
			if got := server.read(next + "/label"); got != server.handle+"/worker" {
				t.Errorf("labelled %q", got)
			}

			// The laptop takes it over.
			server.set(t, next+"/state", "idle")
			laptop.must(t, "worker", "continue", laptop.handle, "--here")
			if _, errOut, code := server.run("worker", "start", server.handle); code != 3 {
				t.Errorf("a start on the server: exit %d\n%s", code, errOut)
			}
			listen()
			last := map[string]string{"a2": "a3", "a3": "a4"}[next]
			if got := running(); !slices.Equal(got, []string{last}) {
				t.Errorf("running %v, want only the laptop's, %s", got, last)
			}

			// No second one there while this one runs.
			if _, errOut, code := laptop.run("worker", "continue", laptop.handle, on); code != 3 || !strings.Contains(errOut, "has a worker on this computer") {
				t.Errorf("continue --on: exit %d\n%s", code, errOut)
			}

			// A new one cannot start on a branch that went two ways: the old one stays.
			branch := "feat/" + strings.ToLower(laptop.handle)
			git := func(args ...string) string {
				t.Helper()
				b, err := exec.Command("git", append([]string{"-C", laptop.repo}, args...)...).CombinedOutput()
				if err != nil {
					t.Fatalf("git %v: %v\n%s", args, err, b)
				}
				return strings.TrimSpace(string(b))
			}
			git("-C", filepath.Join(filepath.Dir(laptop.repo), ".worktrees", "shop-"+strings.ToLower(laptop.handle)), "commit", "-q", "--allow-empty", "-m", "here")
			git("push", "-q", "-f", "origin", git("commit-tree", "origin/master^{tree}", "-p", "origin/master", "-m", "there")+":refs/heads/"+branch)
			laptop.env = append(laptop.env, "JAIRA_CACHE_WINDOW=0")
			server.set(t, last+"/state", "idle")
			if _, errOut, code := laptop.run("worker", "continue", laptop.handle); code == 0 || !strings.Contains(errOut, "different commits") {
				t.Errorf("continue on a branch that went two ways: exit %d\n%s", code, errOut)
			}
			if got := running(); !slices.Equal(got, []string{last}) {
				t.Errorf("running %v, want still %s", got, last)
			}
		})
	}
}

// Taken over, taken back, and taken over again, while the server hears of it late: what
// was sent for an earlier worker of it neither ends a later one nor starts a second.
func TestATicketTakenBackKeepsItsWorker(t *testing.T) {
	t.Parallel()
	server, laptop := twoComputers(t, "claude-bg")
	on := "--on=" + laptop.starter
	listen := func() { t.Helper(); server.must(t, "worker", "listen", "--once") }
	is := func(want ...string) {
		t.Helper()
		for i, w := range want {
			if got := server.read("a" + strconv.Itoa(i+1) + "/state"); got != w {
				t.Fatalf("a%d is %q, want %q", i+1, got, w)
			}
		}
	}
	laptop.must(t, "worker", "start", laptop.handle, on)
	listen()
	server.set(t, "a1/state", "idle")
	laptop.must(t, "worker", "continue", laptop.handle, "--here")
	is("idle", "working")

	// The server never heard of it, and takes it back.
	server.must(t, "worker", "continue", server.handle, "--here")
	is("stopped", "working", "working")
	listen()
	is("stopped", "working", "working")
	laptop.news(t, "a later one works the ticket here")

	// Over to the laptop once more. An answer sent to the server comes too late.
	server.set(t, "a2/state", "stopped")
	laptop.must(t, "worker", "continue", laptop.handle, "--here")
	is("stopped", "stopped", "working", "working")
	laptop.must(t, "pull", laptop.handle)
	laptop.must(t, "set", laptop.handle, "question=red or blue?")
	laptop.must(t, "worker", "answer", laptop.handle, "red", on)
	listen()
	is("stopped", "stopped", "stopped", "working", "")
	laptop.news(t, "is worked on another computer by now")
	if got := laptop.must(t, "show", laptop.handle, "--json"); !strings.Contains(got, `"question": "red or blue?"`) {
		t.Errorf("the question is gone:\n%s", got)
	}
}

// Two clones on one computer: the ticket names the computer, the records are each
// clone's own.
func TestAWorkerInAnotherCloneIsTheOnlyOne(t *testing.T) {
	t.Parallel()
	server, laptop := twoComputers(t, "claude-bg")
	on := "--on=" + laptop.starter
	other := secondClone(t, server)
	other.must(t, "worker", "start", other.handle)
	only := func() {
		t.Helper()
		if a, b := server.read("a1/state"), server.read("a2/state"); a != "working" || b != "" {
			t.Fatalf("a1 %q, a2 %q", a, b)
		}
	}
	only()
	server.must(t, "fetch")
	for _, args := range [][]string{{"start"}, {"claim"}, {"continue"}, {"continue", "--here"}, {"continue", "--elsewhere"}} {
		_, errOut, code := server.run(append([]string{"worker", args[0], server.handle}, args[1:]...)...)
		if code != 3 || !strings.Contains(errOut, "another clone on this computer, "+other.repo) {
			t.Errorf("%v: exit %d\n%s", args, code, errOut)
		}
		only()
	}
	// Given back in the clone without the worker: said, not passed over in silence.
	server.must(t, "move", server.handle, "--to", "human", "--question", "good?", "--force")
	if _, errOut, _ := server.run("move", server.handle, "--to", "in-progress"); !strings.Contains(errOut, "no worker goes on with it") ||
		!strings.Contains(errOut, "another clone on this computer, "+other.repo) {
		t.Errorf("given back in the other clone:\n%s", errOut)
	}
	only()
	// Asked from the laptop, where the clone without the worker listens.
	laptop.must(t, "fetch")
	said := make(chan string)
	go func() {
		_, errOut, code := laptop.run("worker", "continue", laptop.handle, on)
		said <- strconv.Itoa(code) + errOut
	}()
	for out := ""; out == ""; {
		select {
		case out = <-said:
			if !strings.HasPrefix(out, "3") || !strings.Contains(out, "another clone") {
				t.Errorf("the laptop heard %s", out)
			}
		default:
			server.must(t, "worker", "listen", "--once")
		}
	}
	only()
	server.must(t, "worker", "listen", "--once")
	if got := laptop.must(t, "inbox"); strings.Contains(got, "its worker is gone") {
		t.Errorf("a worker of another clone is told as gone:\n%s", got)
	}
	// Taken over from the laptop: the stop reaches the clone that does not listen.
	laptop.must(t, "worker", "continue", laptop.handle, "--here")
	server.must(t, "worker", "listen", "--once")
	if a, b := server.read("a1/state"), server.read("a2/state"); a != "stopped" || b != "working" {
		t.Errorf("after the take-over a1 %q, a2 %q", a, b)
	}
}

// Two clones that start the same ticket at the same time: one waits for the other, or
// is refused, by the command and by spawn.sh itself.
func TestTwoClonesStartATicketOnce(t *testing.T) {
	t.Parallel()
	server, _ := twoComputers(t, "claude-bg")
	other := secondClone(t, server)
	server.must(t, "fetch")
	codes := make(chan int, 2)
	for i, r := range []*workerRig{server, other} {
		go func() {
			time.Sleep(time.Duration(i) * 700 * time.Millisecond)
			_, _, code := r.run("worker", "start", r.handle)
			codes <- code
		}()
	}
	if a, b := <-codes, <-codes; a+b != 3 {
		t.Errorf("exit %d and %d, want one refused", a, b)
	}
	if a, b := server.read("a1/state"), server.read("a2/state"); a != "working" || b != "" {
		t.Errorf("a1 %q, a2 %q", a, b)
	}
}

func secondClone(t *testing.T, server *workerRig) *workerRig {
	t.Helper()
	other := *server
	other.repo = filepath.Join(filepath.Dir(server.repo), "second", "shop")
	for _, args := range [][]string{
		{"clone", "-q", filepath.Join(filepath.Dir(filepath.Dir(server.repo)), "origin.git"), other.repo},
		{"-C", other.repo, "config", "user.name", "t"},
		{"-C", other.repo, "config", "user.email", "t@example.invalid"},
	} {
		if b, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, b)
		}
	}
	other.must(t, "init")
	other.must(t, "fetch")
	return &other
}

// A fork or a mirror has the same tickets and is another board: its worker is neither in
// the way nor stopped. Without a remote that cannot be told, so it is said.
func TestAWorkerOfAnotherBoardIsLeftAlone(t *testing.T) {
	t.Parallel()
	for name, change := range map[string][]string{
		"mirror":    {"set-url", "origin", "https://mirror.invalid/shop.git"},
		"no remote": {"remove", "origin"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			server, laptop := twoComputers(t, "claude-bg")
			other := secondClone(t, server)
			other.must(t, "worker", "start", other.handle)
			if b, err := exec.Command("git", append([]string{"-C", other.repo, "remote"}, change...)...).CombinedOutput(); err != nil {
				t.Fatalf("%v\n%s", err, b)
			}
			server.must(t, "fetch")
			_, errOut, code := server.run("worker", "claim", server.handle)
			if unsure := name == "no remote"; unsure != (code == 3 && strings.Contains(errOut, "cannot be told")) || !unsure && code != 0 {
				t.Errorf("claim: exit %d\n%s", code, errOut)
			}
			laptop.must(t, "fetch")
			laptop.must(t, "worker", "continue", laptop.handle, "--here")
			server.must(t, "worker", "listen", "--once")
			if a := server.read("a1/state"); a != "working" {
				t.Errorf("the worker of the other board is %q", a)
			}
			if got := laptop.must(t, "inbox"); name == "no remote" && !strings.Contains(got, "is not stopped") {
				t.Errorf("the sender heard\n%s", got)
			}
		})
	}
}

// A worker whose person answered in its own tab moves its ticket on by itself, with a
// plain 'jaira move' in its worktree: that is no give-back, and it stays the only one.
func TestAWorkerThatMovesItsOwnTicketStays(t *testing.T) {
	t.Parallel()
	for _, starter := range []string{"herdr", "claude-bg"} {
		t.Run(starter, func(t *testing.T) {
			t.Parallel()
			server, _ := twoComputers(t, starter)
			server.must(t, "worker", "start", server.handle)
			server.set(t, "a1/state", "idle")
			wt := filepath.Join(filepath.Dir(server.repo), ".worktrees", "shop-"+strings.ToLower(server.handle))
			sub := filepath.Join(wt, "sub")
			if err := os.Mkdir(sub, 0o755); err != nil {
				t.Fatal(err)
			}
			for _, dir := range []string{wt, sub} {
				for _, args := range [][]string{{"pull", server.handle}, {"move", server.handle, "--to", "human", "--question", "good?", "--force"}, {"move", server.handle, "--to", "in-progress"}} {
					c := exec.Command(server.jaira, args...)
					c.Dir, c.Env = dir, server.env
					if b, err := c.CombinedOutput(); err != nil || strings.Contains(string(b), "goes on") {
						t.Errorf("%v in %s: %v\n%s", args, dir, err, b)
					}
				}
			}
			if a, b := server.read("a1/state"), server.read("a2/state"); a != "idle" || b != "" {
				t.Errorf("a1 %q, a2 %q", a, b)
			}
		})
	}
}

// A worker started with --no-worktree sits in a folder others use: a give-back from there
// is not its own move, and it is neither told nor ended, from here or another computer.
func TestAWorkerInASharedFolderIsLeftAlone(t *testing.T) {
	t.Parallel()
	for _, starter := range []string{"herdr", "claude-bg"} {
		t.Run(starter, func(t *testing.T) {
			t.Parallel()
			server, laptop := twoComputers(t, starter)
			server.must(t, "worker", "start", server.handle, "--no-worktree")
			server.set(t, "a1/state", "idle")
			alone := func(what, said, second string) {
				t.Helper()
				if !strings.Contains(said, "--no-worktree") || !strings.Contains(said, server.repo) {
					t.Errorf("%s said\n%s", what, said)
				}
				if a, b := server.read("a1/state"), server.read("a2/state"); a != "idle" || b != second {
					t.Errorf("%s: a1 %q, a2 %q", what, a, b)
				}
			}
			server.must(t, "move", server.handle, "--to", "human", "--question", "good?", "--force")
			_, errOut, _ := server.run("move", server.handle, "--to", "in-progress")
			alone("the give-back", errOut, "")
			_, errOut, code := server.run("worker", "continue", server.handle)
			if code != 3 {
				t.Errorf("continue: exit %d", code)
			}
			alone("continue", errOut, "")

			server.must(t, "fetch")
			laptop.must(t, "fetch")
			laptop.must(t, "worker", "continue", laptop.handle, "--here")
			server.must(t, "worker", "listen", "--once")
			alone("the take-over", laptop.must(t, "inbox"), "working") // the laptop's own
		})
	}
}

// The cockpit starts a worker with --no-worktree in the worktree of the ticket's branch,
// whatever that is called. It is the ticket's own, so a give-back goes on in it, and on
// what is there. The old worker is ended only once nothing refuses the new one.
func TestAWorkerInAWorktreeOfAnotherNameGoesOn(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"shop-fix-login", "login-", "stopped rebase"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			server, _ := twoComputers(t, "herdr")
			git := func(args ...string) string {
				t.Helper()
				b, err := exec.Command("git", args...).CombinedOutput()
				if err != nil {
					t.Fatalf("git %v: %v\n%s", args, err, b)
				}
				return strings.TrimSpace(string(b))
			}
			folder := name
			if name == "login-" {
				folder += strings.ToLower(server.handle)
			}
			wt := filepath.Join(filepath.Dir(server.repo), ".worktrees", folder)
			git("-C", server.repo, "worktree", "add", "-q", "-b", "fix-login", wt)
			there := *server
			there.repo = wt
			there.must(t, "worker", "start", server.handle, "--no-worktree")
			if name == "stopped rebase" {
				git("-C", wt, "checkout", "-q", "--detach")
				git("-C", wt, "-c", "user.name=t", "-c", "user.email=t@example.invalid", "commit", "-q", "--allow-empty", "-m", "half done")
			}
			at := git("-C", wt, "rev-parse", "HEAD")
			giveBack := func() string {
				t.Helper()
				server.set(t, "a1/state", "idle")
				server.must(t, "move", server.handle, "--to", "human", "--question", "good?", "--force")
				_, errOut, _ := server.run("move", server.handle, "--to", "in-progress")
				return errOut
			}

			recs, _ := filepath.Glob(filepath.Join(server.repo, ".git", "jaira", "panes", "*"))
			if len(recs) != 1 {
				t.Fatalf("records %v", recs)
			}
			f, err := os.OpenFile(recs[0], os.O_APPEND|os.O_WRONLY, 0)
			if err == nil {
				_, err = f.WriteString("parked=" + strconv.FormatInt(time.Now().Unix(), 10) + "\n")
				err = errors.Join(err, f.Close())
			}
			if err != nil {
				t.Fatal(err)
			}
			if said := giveBack(); !strings.HasPrefix(server.read("a1/request"), "continue "+server.handle) || server.read("a2/state") != "" {
				t.Errorf("warm: typed %q, a2 %q\n%s", server.read("a1/request"), server.read("a2/state"), said)
			}

			// Cold, and spawn.sh refuses whatever it is asked.
			server.env = append(server.env, "JAIRA_CACHE_WINDOW=0")
			settings := filepath.Join(server.home, ".jaira", "settings.json")
			before, _ := os.ReadFile(settings)
			if err := os.WriteFile(settings, []byte(`{"max-workers":"many"}`), 0o644); err != nil {
				t.Fatal(err)
			}
			if said := giveBack(); server.read("a1/state") != "idle" || server.read("a2/state") != "" || !strings.Contains(said, "stays") {
				t.Errorf("refused: a1 %q, a2 %q\n%s", server.read("a1/state"), server.read("a2/state"), said)
			}
			if len(before) == 0 {
				before = []byte("{}")
			}
			if err := os.WriteFile(settings, before, 0o644); err != nil {
				t.Fatal(err)
			}

			if said := giveBack(); server.read("a1/state") != "" || server.read("a2/state") == "" {
				t.Errorf("cold: a1 %q, a2 %q\n%s", server.read("a1/state"), server.read("a2/state"), said)
			}
			var ls struct {
				Workers []struct{ Worktree string }
			}
			if err := json.Unmarshal([]byte(server.must(t, "worker", "ls", "--json")), &ls); err != nil || len(ls.Workers) == 0 || ls.Workers[0].Worktree != wt {
				t.Errorf("the new one is in %+v, want %s (%v)", ls, wt, err)
			}
			if got := git("-C", wt, "rev-parse", "HEAD"); got != at {
				t.Errorf("the worktree went from %s to %s", at, got)
			}
		})
	}
}

// Where the work of the last worker is not known, nothing is started on a guess: it ran
// in the main checkout, which is on any branch by now, or its worktree is gone, though a
// branch of the ticket's name may be left from an earlier one.
func TestAContinueThatCannotTellTheBranchIsRefused(t *testing.T) {
	t.Parallel()
	for name, start := range map[string][]string{
		"main checkout": {"--no-worktree"},
		"other branch":  {"--branch", "fix-login"},
		"own branch":    nil,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			server, laptop := twoComputers(t, "claude-bg")
			branch := "feat/" + strings.ToLower(server.handle)
			git := gitOf(t, server.repo)
			git("branch", "fix-login")
			git("branch", branch)
			server.must(t, append([]string{"worker", "start", server.handle}, start...)...)
			server.must(t, "worker", "stop", server.handle)
			if name != "main checkout" {
				git("worktree", "remove", "--force", filepath.Join(filepath.Dir(server.repo), ".worktrees", "shop-"+strings.ToLower(server.handle)))
			}
			git("push", "-q", "origin", git("commit-tree", "HEAD^{tree}", "-p", "HEAD", "-m", "newer")+":refs/heads/master")
			at := git("rev-parse", "HEAD")

			refused := func(want string, args ...string) {
				t.Helper()
				_, errOut, code := server.run(append([]string{"worker", "continue", server.handle}, args...)...)
				if code != 3 || server.read("a2/state") != "" || !strings.Contains(errOut, want) {
					t.Errorf("exit %d, a2 %q, want %q\n%s", code, server.read("a2/state"), want, errOut)
				}
			}
			refused("with 'jaira worker start " + server.handle)
			// What was pushed since is not left out by the start it names.
			git("push", "-q", "origin", git("commit-tree", "HEAD^{tree}", "-p", "HEAD", "-m", "pushed")+":refs/heads/"+branch)
			refused("'git fetch origin " + branch + ":" + branch + "', then 'jaira worker start " + server.handle)
			if got := git("rev-parse", "HEAD"); got != at {
				t.Errorf("the main checkout went from %s to %s", at, got)
			}

			// From the laptop: it is not claimed for the server either.
			laptop.must(t, "fetch")
			said := make(chan string)
			go func() {
				_, errOut, _ := laptop.run("worker", "continue", laptop.handle, "--on="+laptop.starter)
				said <- errOut
			}()
			for out := ""; out == ""; {
				select {
				case out = <-said:
					if !strings.Contains(out, "jaira worker start "+server.handle) || server.read("a2/state") != "" {
						t.Errorf("a2 %q, the laptop heard\n%s", server.read("a2/state"), out)
					}
				default:
					server.must(t, "worker", "listen", "--once")
				}
			}
		})
	}
}

// A ticket that ran on another computer since goes on from what was pushed there, not from
// the last worker of this one. And while anything refuses it here, the other computer
// keeps the ticket and its worker.
func TestAnOlderWorkerHereDoesNotDecide(t *testing.T) {
	t.Parallel()
	for name, start := range map[string][]string{
		"main checkout": {"--no-worktree"},
		"other branch":  {"--branch", "fix-login"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			server, laptop := twoComputers(t, "claude-bg")
			branch := "feat/" + strings.ToLower(server.handle)
			git := gitOf(t, server.repo)
			git("branch", "fix-login")
			server.must(t, append([]string{"worker", "start", server.handle}, start...)...)
			server.must(t, "worker", "stop", server.handle)
			wt := filepath.Join(filepath.Dir(server.repo), ".worktrees", "shop-"+strings.ToLower(server.handle))
			if name == "other branch" {
				// Its folder is where the next one goes, so this one stood elsewhere.
				git("worktree", "move", wt, wt+"-old")
				recs, _ := filepath.Glob(filepath.Join(server.repo, ".git", "jaira", "panes", "*"))
				b, err := os.ReadFile(recs[0])
				if err == nil {
					err = os.WriteFile(recs[0], []byte(strings.ReplaceAll(string(b), wt+"\n", wt+"-old\n")), 0o644)
				}
				if err != nil {
					t.Fatal(err)
				}
			}
			time.Sleep(1100 * time.Millisecond) // both times count whole seconds
			laptop.must(t, "fetch")
			if out := laptop.must(t, "worker", "continue", laptop.handle, "--here"); !strings.Contains(out, branch+" was not pushed, so what was done there is not here") {
				t.Errorf("the take-over does not say what is missing:\n%s", out)
			}
			// Nothing is pushed there yet, and no branch here is known to hold the work.
			if _, errOut, code := server.run("worker", "continue", server.handle, "--here"); code != 3 || server.read("a3/state") != "" || !strings.Contains(errOut, "there is no "+branch) {
				t.Errorf("no branch: exit %d, a3 %q\n%s", code, server.read("a3/state"), errOut)
			}
			there := gitOf(t, filepath.Join(filepath.Dir(laptop.repo), ".worktrees", "shop-"+strings.ToLower(laptop.handle)))
			there("commit", "-q", "--allow-empty", "-m", "the work")
			there("push", "-q", "origin", "HEAD:refs/heads/"+branch)
			work := there("rev-parse", "HEAD")

			settings := filepath.Join(server.home, ".jaira", "settings.json")
			write := func(text string) {
				t.Helper()
				if err := os.WriteFile(settings, []byte(text), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			on := func() string { return regexp.MustCompile(`(?m)^worker-on:.*$`).FindString(ticketOnRemote(t, server)) }
			before := on()
			write(`{"max-workers":"many"}`)
			if _, errOut, code := server.run("worker", "continue", server.handle, "--here"); code == 0 || server.read("a3/state") != "" {
				t.Errorf("no start possible: exit %d, a3 %q\n%s", code, server.read("a3/state"), errOut)
			}
			laptop.must(t, "worker", "listen", "--once")
			if got := on(); before == "" || got != before || server.read("a2/state") != "working" {
				t.Errorf("a refused take-over: claimed %q, was %q; the laptop's worker is %q", got, before, server.read("a2/state"))
			}

			write(`{"max-workers":2}`)
			out, errOut, code := server.run("worker", "continue", server.handle, "--here")
			if code != 0 || server.read("a3/state") != "working" || strings.Contains(out, "not pushed") {
				t.Fatalf("exit %d, a3 %q\n%s", code, server.read("a3/state"), errOut)
			}
			if got := gitOf(t, wt)("rev-parse", "HEAD"); got != work {
				t.Errorf("it works on %s, the laptop pushed %s", got, work)
			}
		})
	}
}

// Another computer takes the ticket over while this one still looks at its workers: the
// look fetches, and still the claim here is for the ticket as it was before.
func TestATakeOverDuringTheChecksWins(t *testing.T) {
	t.Parallel()
	server, laptop := twoComputers(t, "claude-bg")
	server.must(t, "worker", "start", server.handle)
	server.must(t, "worker", "stop", server.handle)
	laptop.must(t, "fetch")
	bin := filepath.Join(filepath.Dir(server.state), "bin", "claude")
	if err := os.Rename(bin, bin+"-stub"); err != nil {
		t.Fatal(err)
	}
	once := filepath.Join(server.state, "once")
	for file, text := range map[string]string{
		bin: "#!/usr/bin/env bash\nif [ \"$1\" = agents ] && mv '" + once + "' '" + once + ".now' 2>/dev/null; then bash '" + once + ".now' >&2; fi\nexec '" + bin + "-stub' \"$@\"\n",
		once: "export HOME='" + laptop.home + "' JAIRA_HOME='" + filepath.Join(laptop.home, ".jaira") + "'\n" +
			"cd '" + laptop.repo + "' && '" + laptop.jaira + "' worker continue " + laptop.handle + " --here\n",
	} {
		if err := os.WriteFile(file, []byte(text), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	_, errOut, code := server.run("worker", "continue", server.handle)
	if code != 3 || !strings.Contains(errOut, "was changed just now") {
		t.Errorf("exit %d\n%s", code, errOut)
	}
	if a, b := server.read("a2/state"), server.read("a3/state"); a != "working" || b != "" {
		t.Errorf("a2 %q, a3 %q, want only the laptop's", a, b)
	}
}

func ticketOnRemote(t *testing.T, r *workerRig) string {
	t.Helper()
	r.must(t, "fetch")
	git := gitOf(t, r.repo)
	for _, ref := range strings.Fields(git("ls-remote", "origin", "refs/jaira/tickets/*")) {
		if strings.HasSuffix(ref, r.handle) {
			id := ref[strings.LastIndex(ref, "/")+1:]
			git("fetch", "-q", "origin", ref)
			return git("show", "FETCH_HEAD:"+id+".md")
		}
	}
	t.Fatal("the ticket is not on the remote")
	return ""
}

func gitOf(t *testing.T, dir string) func(args ...string) string {
	return func(args ...string) string {
		t.Helper()
		b, err := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.invalid"}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, b)
		}
		return strings.TrimSpace(string(b))
	}
}
