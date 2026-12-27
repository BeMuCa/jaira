package role

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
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

	laptop.must(t, "inbox") // publishes its key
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
	laptop.must(t, "people", "trust", "t", onServer)
	server.must(t, "people", "trust", "t", onLaptop)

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
