package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestMain lets the test binary stand in for toolshed, so that serve can be
// tested as a process of its own.
func TestMain(m *testing.M) {
	if os.Getenv("TOOLSHED_TEST_RUN") != "" {
		main()
	}
	os.Exit(m.Run())
}

// shell runs commands on one data directory with a clock file.
type shell struct {
	t   *testing.T
	dir string
}

const testConfig = `{
  "open_days": ["mon", "tue", "wed", "thu", "fri", "sat", "sun"],
  "tokens": [{"name": "boss", "token": "admin-token", "role": "admin"}]
}`

func newShell(t *testing.T) *shell {
	sh := &shell{t, t.TempDir()}
	sh.write("config.json", testConfig)
	sh.setClock("2026-03-02T10:00:00+01:00")
	return sh
}

func (sh *shell) write(name, text string) string {
	sh.t.Helper()
	path := filepath.Join(sh.dir, name)
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		sh.t.Fatal(err)
	}
	return path
}

func (sh *shell) setClock(now string) { sh.write("clock", now) }

func (sh *shell) env(name string) string {
	return map[string]string{"TOOLSHED_DATA": sh.dir, "TOOLSHED_CLOCK_FILE": filepath.Join(sh.dir, "clock")}[name]
}

func (sh *shell) try(args ...string) (code int, out, errOut string) {
	var o, e bytes.Buffer
	a := &app{in: strings.NewReader(""), out: &o, errOut: &e, env: sh.env}
	code = a.main(args)
	return code, o.String(), e.String()
}

// run expects the command to succeed and returns what it printed.
func (sh *shell) run(args ...string) string {
	sh.t.Helper()
	code, out, errOut := sh.try(args...)
	if code != exitOK {
		sh.t.Fatalf("%q: exit code %d: %s", args, code, errOut)
	}
	return out
}

func (sh *shell) wantOutput(want string, args ...string) {
	sh.t.Helper()
	if got := sh.run(args...); got != want {
		sh.t.Errorf("%q printed %q, want %q", args, got, want)
	}
}

func (sh *shell) wantCode(want int, args ...string) {
	sh.t.Helper()
	if code, _, errOut := sh.try(args...); code != want || !strings.HasPrefix(errOut, "toolshed: ") {
		sh.t.Errorf("%q: exit code %d, want %d: %s", args, code, want, errOut)
	}
}

func TestADayAtTheDesk(t *testing.T) {
	sh := newShell(t)
	sh.wantOutput("I-0001 Hand saw\n", "item", "add", "Hand saw", "--fee", "1.25", "--copies", "2", "--tags", "wood")
	sh.wantOutput("M-0001 Ada\n", "member", "add", "--email", "ada@example.org", "Ada")
	sh.wantOutput("L-00001 Hand saw lent to Ada, due on 2026-03-09\n", "lend", "i-1", "m-1")
	sh.wantOutput("L-00001 Hand saw renewed, due on 2026-03-16\n", "renew", "L-1")
	sh.setClock("2026-03-05T10:00:00+01:00")
	sh.wantOutput("L-00001 Hand saw returned by Ada, fee 3.75\n", "return", "l-1")
	sh.wantOutput("M-0001 Ada is blocked\n", "member", "block", "M-1")
	sh.wantCode(exitRefused, "lend", "I-1", "M-1")
	sh.wantOutput("M-0001 Ada may borrow\n", "member", "unblock", "M-1")
	sh.wantOutput("I-0001 Rip saw\n", "item", "edit", "I-1", "--name", "Rip saw")
	sh.wantOutput("I-0001 Rip saw is retired\n", "item", "retire", "I-1")
	sh.wantOutput("ok: 1 item, 1 member, 1 loan, last event 9\n", "verify")
	sh.wantOutput("compacted: 1 item, 1 member, 1 loan, last event 9\n", "compact")
	sh.wantOutput("ok: 1 item, 1 member, 1 loan, last event 9\n", "verify")
}

func TestLists(t *testing.T) {
	sh := newShell(t)
	sh.run("item", "add", "Saw", "--category", "Wood", "--deposit", "20")
	sh.run("item", "add", "Drill")
	sh.run("item", "retire", "I-2")
	sh.run("member", "add", "Ada", "--tier", "plus")
	sh.run("lend", "I-1", "M-1")
	want := "ID      Name  Category  Tags   Fee  Deposit  Available\nI-0001  Saw   Wood            0.00    20.00        0/1\n"
	sh.wantOutput(want, "item", "list")

	for _, tt := range []struct {
		args []string
		want int
	}{
		{[]string{"item", "list"}, 1},
		{[]string{"item", "list", "--all"}, 2},
		{[]string{"item", "list", "--available"}, 0},
		{[]string{"item", "list", "--search", "saw", "--category", "wood"}, 1},
		{[]string{"member", "list", "--tier", "basic"}, 0},
		{[]string{"member", "list", "--blocked"}, 0},
		{[]string{"loan", "list", "--status", "open", "--item", "i-1", "--member", "m-1"}, 1},
		{[]string{"loan", "list", "--status", "overdue"}, 0},
	} {
		var rows []map[string]any
		if err := json.Unmarshal([]byte(sh.run(append(tt.args, "--json")...)), &rows); err != nil || len(rows) != tt.want {
			t.Errorf("%q: %d rows, %v, want %d", tt.args, len(rows), err, tt.want)
		}
	}
}

func TestShow(t *testing.T) {
	sh := newShell(t)
	sh.run("item", "add", "Saw", "--fee", "2")
	sh.run("member", "add", "Ada")
	sh.run("lend", "I-1", "M-1")
	sh.setClock("2026-03-06T09:00:00+01:00")
	for args, part := range map[string]string{
		"item show i-1":          "Available:   0 of 1\n",
		"item show i-1 --json":   `"available": 0`,
		"member show m-1":        "Open loans: 1\n",
		"member show m-1 --json": `"open_loans": 1`,
		"loan show l-1":          "Fee so far: 8.00\n",
		"loan show l-1 --json":   `"fee_so_far_cents": 800`,
	} {
		if out := sh.run(strings.Fields(args)...); !strings.Contains(out, part) {
			t.Errorf("%s: %q is missing in\n%s", args, part, out)
		}
	}
	for _, args := range []string{"item show I-9", "member show M-9", "loan show L-9"} {
		sh.wantCode(exitFailure, strings.Fields(args)...)
	}
}

func TestUsageErrors(t *testing.T) {
	sh := newShell(t)
	for _, args := range []string{
		"", "paint", "item", "item paint", "item add", "item add Saw --fee abc", "item add Saw --copies x",
		"item edit I-1", "item list extra", "item list --sort age", "lend I-1", "member list --tier gold",
		"loan list --status lost", "report overdue --format pdf", "report revenue --from x", "--bad",
	} {
		sh.wantCode(exitUsage, strings.Fields(args)...)
	}
	sh.wantCode(exitFailure, "item", "add", "Saw", "--copies", "0")
}

func TestHelp(t *testing.T) {
	sh := newShell(t)
	all := sh.run("help")
	for _, cmd := range commands {
		if !strings.Contains(all, "  "+cmd.name) {
			t.Errorf("help does not list %q", cmd.name)
		}
		if out := sh.run(append(strings.Fields(cmd.name), "-h")...); !strings.HasPrefix(out, "Usage: toolshed "+cmd.name) {
			t.Errorf("%s -h printed %q", cmd.name, out)
		}
	}
}

func TestInit(t *testing.T) {
	sh := &shell{t, filepath.Join(t.TempDir(), "new", "shed")}
	a := func(args ...string) (int, string, string) { return sh.try(append(args, "--clock-file", "")...) }
	if code, _, errOut := a("item", "list"); code != exitFailure || !strings.Contains(errOut, "no such file") && !strings.Contains(errOut, "init") {
		t.Errorf("without init: %d %s", code, errOut)
	}
	if code, out, errOut := a("init", "--name", "Shed"); code != exitOK || !strings.Contains(out, "admin token: ") {
		t.Fatalf("init: %d %s %s", code, out, errOut)
	}
	if code, _, _ := a("init"); code != exitFailure {
		t.Errorf("second init: %d", code)
	}
	if code, _, errOut := a("item", "list"); code != exitOK {
		t.Errorf("after init: %d %s", code, errOut)
	}
}

func TestImportAndReports(t *testing.T) {
	sh := newShell(t)
	sh.wantOutput("imported 24 items\n", "import", "items", "../../examples/items.csv")
	sh.wantOutput("imported 10 members\n", "import", "members", "../../examples/members.csv")
	sh.wantCode(exitFailure, "import", "items", sh.write("bad.csv", "title\nSaw\n"))
	sh.wantCode(exitFailure, "import", "items", filepath.Join(sh.dir, "missing.csv"))
	sh.run("lend", "I-1", "M-2")
	sh.setClock("2026-03-12T10:00:00+01:00")
	if out := sh.run("report", "overdue"); !strings.Contains(out, "Bela Moreno") || !strings.HasSuffix(out, "1 overdue loan on 2026-03-12\n") {
		t.Errorf("overdue:\n%s", out)
	}
	sh.run("return", "L-1")
	sh.wantOutput("month,returns,fees\n2026-03,1,40.25\n", "report", "revenue", "--format", "csv")
	if out := sh.run("report", "usage", "--json"); !strings.Contains(out, `"lent": 1`) {
		t.Errorf("usage:\n%s", out)
	}
}

func TestTornJournalIsRepairedWithAWarning(t *testing.T) {
	sh := newShell(t)
	sh.run("item", "add", "Saw")
	raw, err := os.ReadFile(filepath.Join(sh.dir, "journal.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	sh.write("journal.jsonl", string(raw)+`{"seq":2,"at":`)
	code, out, errOut := sh.try("verify")
	if code != exitOK || !strings.Contains(errOut, "warning: journal.jsonl: line 2") || !strings.HasPrefix(out, "ok: 1 item") {
		t.Errorf("%d %q %q", code, out, errOut)
	}
}

// server is a running "toolshed serve".
type server struct {
	cmd *exec.Cmd
	url string
}

func (sh *shell) serve() *server {
	sh.t.Helper()
	cmd := exec.Command(os.Args[0], "serve", "--listen", "127.0.0.1:0")
	cmd.Env = append(os.Environ(), "TOOLSHED_TEST_RUN=1", "TOOLSHED_DATA="+sh.dir,
		"TOOLSHED_CLOCK_FILE="+filepath.Join(sh.dir, "clock"))
	out, err := cmd.StdoutPipe()
	if err != nil {
		sh.t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		sh.t.Fatal(err)
	}
	sh.t.Cleanup(func() {
		cmd.Process.Kill()
		cmd.Wait()
	})
	line, _ := bufio.NewReader(out).ReadString('\n')
	url, ok := strings.CutPrefix(strings.TrimSpace(line), "listening on ")
	if !ok {
		sh.t.Fatalf("serve printed %q", line)
	}
	return &server{cmd, url}
}

func (s *server) request(t *testing.T, method, path, body string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(method, s.url+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer admin-token")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	text, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(text)
}

func TestServe(t *testing.T) {
	reminded := make(chan string, 1)
	receiver := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		reminded <- r.Header.Get("X-Toolshed-Event")
	}))
	defer receiver.Close()

	sh := newShell(t)
	sh.write("config.json", strings.TrimSuffix(testConfig, "\n}")+
		`, "hooks": [{"name": "mailer", "url": "`+receiver.URL+`", "secret": "s", "events": ["loan.overdue"]}]}`)
	sh.run("item", "add", "Saw")
	sh.run("member", "add", "Ada")
	srv := sh.serve()
	sh.wantCode(exitLocked, "item", "list")

	if code, body := srv.request(t, "POST", "/api/v1/loans", `{"item_id":"I-0001","member_id":"M-0001"}`); code != 201 {
		t.Fatalf("lend: %d %s", code, body)
	}
	if code, body := srv.request(t, "GET", "/login", ""); code != 200 || !strings.Contains(body, "Log in") {
		t.Errorf("login page: %d", code)
	}
	if code, body := srv.request(t, "GET", "/healthz", ""); code != 200 || body != "{\"seq\":3,\"status\":\"ok\"}\n" {
		t.Errorf("healthz: %d %s", code, body)
	}
	sh.setClock("2026-03-10T09:00:00+01:00")
	select {
	case event := <-reminded:
		if event != "loan.overdue" {
			t.Errorf("the hook got %q", event)
		}
	case <-time.After(10 * time.Second):
		t.Error("no reminder came")
	}

	if err := srv.cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	if err := srv.cmd.Wait(); err != nil {
		t.Errorf("serve ended with %v", err)
	}
	sh.wantOutput("ok: 1 item, 1 member, 1 loan, last event 4\n", "verify")
}
