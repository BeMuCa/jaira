package cli

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/phone"
	"github.com/BeMuCa/jaira/core/project"
	"github.com/BeMuCa/jaira/core/remote"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// recordWorker writes down a worker as spawn.sh does, run by a program that says the
// agent in it is in state; "" for one that does not answer.
func recordWorker(t *testing.T, dir, handle, state string) {
	t.Helper()
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("no bash")
	}
	panes := filepath.Join(dir, ".git", "jaira", "panes")
	if err := os.MkdirAll(panes, 0o755); err != nil {
		t.Fatal(err)
	}
	herdr := filepath.Join(t.TempDir(), "herdr")
	body := "#!/bin/sh\nexit 1\n"
	if state != "" {
		body = `#!/bin/sh
case "$1" in
pane) echo '{"result":{"pane":{"agent":"claude","agent_status":"` + state + `","tab_id":"t1"}}}' ;;
tab) echo '{"result":{"tab":{"label":"` + handle + `/worker"}}}' ;;
esac
`
	}
	if err := os.WriteFile(herdr, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	rec := "pane=p-" + handle + "\nticket=" + handle + "\nlane=worker\nherdr=" + herdr + "\nsince=1798300000\n"
	if err := os.WriteFile(filepath.Join(panes, "p-"+handle), []byte(rec), 0o644); err != nil {
		t.Fatal(err)
	}
}

func rowOf(t *testing.T, got web.Workers, handle string) web.WorkerRow {
	t.Helper()
	for _, r := range got.Workers {
		if r.Ticket == handle {
			return r
		}
	}
	t.Fatalf("%s is not among %+v; problems %q", handle, got.Workers, got.Problems)
	return web.WorkerRow{}
}

func TestTheOverviewHoldsAllProjectsAndNamesWhatItCannotRead(t *testing.T) {
	skipOnWindows(t)
	one, two := twoBoards(t)
	works, waits := ticket.Handle(createTicket(t, one, "Exports")), ticket.Handle(createTicket(t, two, "Imports"))
	for _, c := range [][]string{{one, "pull", works}, {one, "move", works, "--to", "in-progress", "--force"}, {two, "pull", waits}, {two, "move", waits, "--to", "signoff", "--force"}} {
		if out, err := runAndSend(t, c[0], c[1:]...); err != nil {
			t.Fatalf("%v: %v\n%s", c, err, out)
		}
	}
	recordWorker(t, one, works, "working")
	recordWorker(t, two, waits, "idle")
	broken := filepath.Join(t.TempDir(), "broken")

	got := workersOverview(t.Context(), []string{one, broken, two}, false)
	if len(got.Workers) != 2 || got.Workers[0].Ticket != waits {
		t.Fatalf("the one that waits is not first: %+v", got.Workers)
	}
	w, s := rowOf(t, got, works), rowOf(t, got, waits)
	if !w.Here || w.Computer != hostName() || w.Project != "ada" || w.Title != "Exports" || w.Lane != "in-progress" || w.State != "working" || w.Waits || w.Quiet || !w.Since.Equal(time.Unix(1798300000, 0)) {
		t.Errorf("the one at work: %+v", w)
	}
	if s.Project != "grace" || s.Lane != "signoff" || s.State != "done" || !s.Waits {
		t.Errorf("the one in signoff: %+v", s)
	}
	if len(got.Problems) != 1 || !strings.HasPrefix(got.Problems[0], "broken: ") {
		t.Errorf("problems %q", got.Problems)
	}
	// Two boards in one repository have its workers once.
	if got := workersOverview(t.Context(), []string{one, one}, false); len(got.Workers) != 1 {
		t.Errorf("listed twice: %+v", got.Workers)
	}
	recordWorker(t, one, works, "")
	if r := rowOf(t, workersOverview(t.Context(), []string{one}, false), works); r.State != "unknown" {
		t.Errorf("a Herdr that does not answer: %+v", r)
	}
	recordWorker(t, one, works, "blocked")
	if r := rowOf(t, workersOverview(t.Context(), []string{one}, false), works); r.State != "dialog" || !r.Waits {
		t.Errorf("at a dialog: %+v", r)
	}
}

func skipOnWindows(t *testing.T) {
	t.Helper()
	if os.PathSeparator == '\\' {
		t.Skip("the stub of Herdr is a shell script")
	}
}

func TestTheOverviewOfAnotherComputer(t *testing.T) {
	laptop, server, _, onServer := twoOfOnePerson(t)
	id := createTicket(t, on(t, laptop), "Exports")
	look := func(fetch bool, roots ...string) web.Workers {
		t.Helper()
		on(t, laptop)
		return workersOverview(t.Context(), roots, fetch)
	}
	got := look(true, laptop)
	if len(got.Computers) != 1 || got.Computers[0].Computer != onServer || !got.Computers[0].Heard.IsZero() || len(got.Workers) != 0 || len(got.Problems) != 0 {
		t.Fatalf("before the server listens: %+v", got)
	}

	on(t, server)
	if _, err := openStore(); err != nil {
		t.Fatal(err)
	}
	node := refs.Remote()
	tell := func(at time.Time, w ...remote.Worker) {
		t.Helper()
		on(t, server)
		if err := node.Repo.Fetch(); err != nil {
			t.Fatal(err)
		}
		node.Box.Now = func() time.Time { return at }
		l := &remote.Listener{Node: node, Host: toldHost{w}, Name: "build"}
		if err := l.Open(); err != nil {
			t.Fatal(err)
		}
		if err := l.Tick(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	since := time.Now().Add(-time.Hour)
	tell(time.Now(), remote.Worker{Ticket: ticket.Handle(id), Lane: "in-progress", Role: "worker", State: "question", Question: "red\x1b[2J\nor blue?", Waits: true, Since: since})
	got = look(true, laptop)
	r := rowOf(t, got, ticket.Handle(id))
	if r.Here || r.Computer != "build" || r.Project != "ada" || r.Title != "Exports" || r.Lane != "in-progress" || r.State != "question" || !r.Waits || r.Quiet || r.Question != "red or blue?" || !r.Since.Equal(since) {
		t.Errorf("got %+v", r)
	}

	// A second clone here that has not fetched since does not hide the newer lines.
	second := filepath.Join(filepath.Dir(laptop), "second")
	gitRun(t, filepath.Dir(laptop), "clone", "--quiet", filepath.Join(filepath.Dir(laptop), "board.git"), second)
	gitRun(t, second, "config", "user.name", "ada")
	if out, err := runCLI(t, second, "init"); err != nil {
		t.Fatalf("init: %v\n%s", err, out)
	}
	if got := look(false, second, laptop); len(got.Workers) != 1 || got.Workers[0].Project != "ada" {
		t.Errorf("with two clones: %+v", got.Workers)
	}

	// Written long ago: last heard, not running.
	tell(time.Now().Add(-time.Hour), remote.Worker{Ticket: ticket.Handle(id), Lane: "review", Role: "worker", State: "working", Since: since})
	got = look(true, laptop)
	if r := rowOf(t, got, ticket.Handle(id)); !r.Quiet || !got.Computers[0].Quiet {
		// The line from just now is replaced, so the old one is the last heard.
		t.Errorf("quiet for an hour: %+v", r)
	}
	var out strings.Builder
	printOverview(&out, got)
	if !strings.Contains(out.String(), "last heard "+got.Computers[0].Heard.Local().Format("2006-01-02 15:04")) {
		t.Errorf("printed\n%s", out.String())
	}

	// Without the remote what is known stays, and the reason is said.
	gitRun(t, laptop, "remote", "set-url", "origin", filepath.Join(t.TempDir(), "gone.git"))
	got = look(true, laptop)
	if len(got.Workers) != 1 || len(got.Problems) != 1 || !strings.Contains(got.Problems[0], "not reached") {
		t.Errorf("offline: %+v", got)
	}
}

// toldHost is a computer with these workers and nothing to carry out.
type toldHost struct{ workers []remote.Worker }

func (toldHost) State(context.Context, string) (string, string, error) { return "", "", nil }
func (toldHost) Start(context.Context, string, string) (string, error) { return "", nil }
func (toldHost) Stop(context.Context, string) error                    { return nil }
func (toldHost) Answer(context.Context, string, string, string) error  { return nil }
func (toldHost) Status(context.Context) (string, error)                { return "", nil }
func (h toldHost) Look(context.Context, []string) (map[string]remote.Look, []remote.Worker, error) {
	return nil, h.workers, nil
}

// The page gets the list through the hub, of all projects, and only a signed look does.
func TestOnlyASignedLookReadsTheWorkers(t *testing.T) {
	skipOnWindows(t)
	b := newPhoneBoard(t)
	recordWorker(t, b.dir, ticket.Handle(b.id), "idle")
	b.page = testWebHub(t, project.Board(b.dir))
	path := pathOf(b.dir) + "/api/workers"
	if w := b.post(path, phone.Signed{}); w.Code != 409 || strings.Contains(w.Body.String(), ticket.Handle(b.id)) {
		t.Fatalf("without a signature: %d %s", w.Code, w.Body)
	}
	w := b.post(path, b.device.Look(b.open, phone.Look{At: time.Now().Unix()}))
	var got web.Workers
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if r := rowOf(t, got, ticket.Handle(b.id)); !r.Here || !r.Waits || r.Lane != "signoff" || r.Title != "Mine" {
		t.Errorf("got %+v", r)
	}
}
