package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/phone"
	"github.com/BeMuCa/jaira/core/phone/phonetest"
	"github.com/BeMuCa/jaira/core/project"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// soloBoard is one repository with a board and a bare remote of its own, its
// git user called name.
func soloBoard(t *testing.T, base, name string) string {
	t.Helper()
	bare, dir := filepath.Join(base, name+".git"), filepath.Join(base, name)
	gitRun(t, base, "init", "--bare", "--quiet", bare)
	gitRun(t, base, "clone", "--quiet", bare, dir)
	gitRun(t, dir, "config", "user.name", name)
	gitRun(t, dir, "config", "user.email", name+"@example.test")
	mustCLI(t, dir, "init")
	return dir
}

// webHome is a machine of its own: no project known, no user forced.
func webHome(t *testing.T) string {
	t.Helper()
	base := t.TempDir()
	t.Setenv("JAIRA_USER", "")
	t.Setenv("JAIRA_HOME", filepath.Join(base, "home"))
	t.Setenv("JAIRA_LANES_DIR", filepath.Join(base, "no-lanes"))
	return base
}

func testWebHub(t *testing.T, start string) http.Handler {
	t.Helper()
	hub := newWebHub(start, phoneHost, nil)
	// A fetch is a child of this very binary, which here is the test.
	open := hub.Open
	hub.Open = func(root string) (*web.Handle, error) {
		opened, err := open(root)
		if err == nil {
			opened.Server.Fetch = nil
		}
		return opened, err
	}
	t.Cleanup(hub.Close)
	return hub.Handler()
}

func pathOf(dir string) string { return "/p/" + web.ProjectKey(project.Canonical(dir)) }

// waitsIn puts a ticket of the board's own user into signoff.
func waitsIn(t *testing.T, dir, title string) string {
	t.Helper()
	id := createTicket(t, dir, title, "--mine")
	for _, args := range [][]string{{"pull", id}, {"move", id, "--to", "signoff", "--force"}} {
		if out, err := runAndSend(t, dir, args...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	return id
}

// Two projects answer at once, each with its own tickets, people and git
// identity, while what the process keeps for its own command is neither read
// nor written: g.dir points nowhere and refs is nil. Under -race the
// concurrent requests show that no state is shared.
func TestWebServesTwoProjectsApart(t *testing.T) {
	base := webHome(t)
	dirs := map[string]string{"ada": soloBoard(t, base, "ada"), "grace": soloBoard(t, base, "grace")}
	for who, dir := range dirs {
		waitsIn(t, dir, who+"'s ticket")
	}
	mustCLI(t, dirs["grace"], "people", "alias", "Grace Hopper", "grace")

	nowhere := filepath.Join(base, "nowhere")
	g.dir, refs, peopleCache, openedStore = nowhere, nil, nil, nil
	h := testWebHub(t, "")
	var wg sync.WaitGroup
	for who, dir := range dirs {
		me := map[string]string{"ada": "ada", "grace": "Grace Hopper"}[who]
		for range 3 {
			wg.Go(func() {
				var got web.Waiting
				webGet(t, h, pathOf(dir)+"/api/waiting", &got)
				if got.Me != me || len(got.Tickets) != 1 || got.Tickets[0].Ticket["title"] != who+"'s ticket" || got.Tickets[0].Ticket["creator"] != me {
					t.Errorf("%s: %+v", who, got)
				}
			})
		}
		// One after the other: a second write queued while the first is sent
		// reads as one that waits.
		wg.Go(func() {
			for i := range 3 {
				if w := webDo(t, h, "POST", pathOf(dir)+"/api/epics", fmt.Sprintf(`{"name":"%s-%d"}`, who, i)); w.Code != 200 || strings.Contains(w.Body.String(), "push_error") {
					t.Errorf("%s: create: %d %s", who, w.Code, w.Body)
				}
			}
		})
		wg.Go(func() {
			var got web.Projects
			webGet(t, h, "/api/projects", &got)
			for _, p := range got.Projects {
				if p.Waiting == nil || *p.Waiting != 1 || p.Error != "" || p.Problem != "" {
					t.Errorf("%+v", p)
				}
			}
			if len(got.Projects) != 2 {
				t.Errorf("%d projects", len(got.Projects))
			}
		})
	}
	wg.Wait()
	for who, dir := range dirs {
		me := map[string]string{"ada": "ada", "grace": "Grace Hopper"}[who]
		if got := strings.Fields(gitOut(t, dir, "for-each-ref", "--format=%(refname:lstrip=3)", "refs/jaira/epics")); strings.Join(got, " ") != fmt.Sprintf("%[1]s-0 %[1]s-1 %[1]s-2", who) {
			t.Errorf("%s holds the epics %v", who, got)
		}
		if author := strings.TrimSpace(gitOut(t, dir, "log", "-1", "--format=%an", "refs/jaira/epics/"+who+"-0")); author != me {
			t.Errorf("%s's epic is authored by %q", who, author)
		}
	}
	if g.dir != nowhere || refs != nil || peopleCache != nil || openedStore != nil {
		t.Error("the page wrote what the process keeps for its own command")
	}
}

// Started anywhere: outside a board the last used project opens; a worktree
// counts as its main checkout; a board opened meanwhile appears; one that
// cannot be read says why.
func TestWebListsKnownProjects(t *testing.T) {
	base := webHome(t)
	h := testWebHub(t, "")
	list := func() (keys []string, start string, all []web.Project) {
		t.Helper()
		var got web.Projects
		webGet(t, h, "/api/projects", &got)
		for _, p := range got.Projects {
			keys = append(keys, p.Name)
		}
		return keys, got.Start, got.Projects
	}
	if keys, start, _ := list(); len(keys) != 0 || start != "" {
		t.Fatalf("nothing known, yet %v", keys)
	}
	ada, grace := soloBoard(t, base, "ada"), soloBoard(t, base, "grace")
	gitRun(t, ada, "add", "-A")
	gitRun(t, ada, "commit", "--quiet", "--allow-empty", "-m", "x")
	tree := filepath.Join(base, "ada-tree")
	gitRun(t, ada, "worktree", "add", "--quiet", tree)
	if err := os.MkdirAll(filepath.Join(tree, ".jaira", "tickets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(base, "home", "projects.json")); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ dir, start, known string }{
		{base, "", ""}, {tree, ada, "ada"}, {filepath.Join(grace, ".jaira"), grace, "grace ada"},
	} {
		g.dir = c.dir
		start, stateDir, err := webStart(os.Stderr)
		if want := c.start; err != nil || stateDir == "" || want == "" && start != "" || want != "" && start != project.Canonical(want) {
			t.Fatalf("started in %s: %q, log in %q, %v", c.dir, start, stateDir, err)
		}
		if keys, _, _ := list(); len(keys) != len(strings.Fields(c.known)) {
			t.Fatalf("started in %s: the list holds %v, want %s", c.dir, keys, c.known)
		}
	}
	opened := func(dir, at string) {
		t.Helper()
		if _, err := project.Remember(dir); err != nil {
			t.Fatal(err)
		}
		file := filepath.Join(base, "home", "projects.json")
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var ps []project.Project
		if err := json.Unmarshal(b, &ps); err != nil {
			t.Fatal(err)
		}
		for i := range ps {
			if ps[i].Root == project.Board(dir) {
				ps[i].LastOpen = at
			}
		}
		if b, err = json.Marshal(ps); err == nil {
			err = os.WriteFile(file, b, 0o644)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	opened(grace, "2036-01-01T10:00:00Z")
	opened(tree, "2036-01-02T10:00:00Z")
	if keys, start, _ := list(); strings.Join(keys, " ") != "ada grace" || "/p/"+start != pathOf(ada) {
		t.Fatalf("projects %v, start %s; want ada once, last used", keys, start)
	}
	if err := os.RemoveAll(filepath.Join(ada, ".jaira", "tickets")); err != nil {
		t.Fatal(err)
	}
	if _, start, all := list(); !strings.Contains(all[0].Error, "tickets") || all[1].Error != "" || "/p/"+start != pathOf(grace) {
		t.Fatalf("a board without tickets: %+v, start %s", all, start)
	}
}

// The page runs for days: a repository, a remote, another remote or none, given
// to a board after it was opened, counts from the next look on.
func TestWebFollowsARepositoryThatChanges(t *testing.T) {
	base := webHome(t)
	ada := soloBoard(t, base, "ada")
	waitsIn(t, ada, "ada's ticket")
	bare, dir := filepath.Join(base, "ada.git"), filepath.Join(base, "late")
	if err := os.MkdirAll(filepath.Join(dir, ".jaira", "tickets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := project.Remember(dir); err != nil {
		t.Fatal(err)
	}
	h := testWebHub(t, dir)
	try := func(name string, want, waiting int) {
		t.Helper()
		var got web.Projects
		webGet(t, h, "/api/projects", &got)
		for _, p := range got.Projects {
			if "/p/"+p.Key == pathOf(dir) && (p.Error != "" || p.Waiting == nil || *p.Waiting != waiting) {
				t.Fatalf("%s: %+v, want %d waiting", name, p, waiting)
			}
		}
		if w := webDo(t, h, "POST", pathOf(dir)+"/api/epics", `{"name":"`+name+`"}`); w.Code != want || w.Code == 200 && strings.Contains(w.Body.String(), "push_error") {
			t.Fatalf("%s: %d %s, want %d", name, w.Code, w.Body, want)
		}
	}
	try("no-repository", 500, 0)
	gitRun(t, dir, "init", "--quiet")
	gitRun(t, dir, "config", "user.name", "ada")
	gitRun(t, dir, "config", "user.email", "ada@example.test")
	try("no-remote", 500, 0)
	gitRun(t, dir, "remote", "add", "origin", bare)
	gitRun(t, dir, "fetch", "--quiet", "origin", "+refs/jaira/*:refs/jaira/*")
	try("first-remote", 200, 1)
	gitRun(t, dir, "remote", "rename", "origin", "other")
	try("renamed-remote", 200, 1)
	gitRun(t, dir, "remote", "remove", "other")
	try("removed-remote", 500, 0)
}

// The advice on a refused write names the tree it was made in, unless that is
// the board it is said on: the page shows another than the one it was started in.
func TestRefusedWriteNamesItsTreeOnThePage(t *testing.T) {
	shown, tree := t.TempDir(), t.TempDir()
	openedStore = &ticket.Store{Root: tree}
	t.Cleanup(func() { openedStore = nil })
	for root, want := range map[string]string{tree: "'jaira fetch' in " + tree + " to", shown: "'jaira fetch' to"} {
		r := refsync.Report{Result: outbox.Result{Kind: outbox.KindTicket, ID: "A3K9QP"}, Root: root}
		if _, got := lostLine(r, &ticket.Store{Root: shown}); !strings.Contains(got, want) {
			t.Errorf("a write from %s: %q, want %q", root, got, want)
		}
	}
}

// Two boards with the very same ticket, in two clones and in one repository
// below each other, and one phone registered once, in neither's folder: it
// decides in both, what it signs for one is taken by that one's cockpit alone,
// and the other's page refuses it. Removed, it decides in neither.
func TestOnePhoneDecidesInEveryProjectAndEachTimeInOne(t *testing.T) {
	was := atATerminal
	atATerminal = func() bool { return true }
	t.Cleanup(func() { atATerminal = was })
	for _, below := range []bool{false, true} {
		t.Run(map[bool]string{false: "two clones", true: "a board below the other"}[below], func(t *testing.T) {
			base := webHome(t)
			one := soloBoard(t, base, "ada")
			id := waitsIn(t, one, "Same")
			two := filepath.Join(base, "copy")
			if below {
				two = filepath.Join(one, "tools", "copy")
			}
			if err := os.MkdirAll(filepath.Dir(two), 0o755); err != nil {
				t.Fatal(err)
			}
			if below {
				if err := os.CopyFS(filepath.Join(two, ".jaira"), os.DirFS(filepath.Join(one, ".jaira"))); err != nil {
					t.Fatal(err)
				}
			} else if err := os.CopyFS(two, os.DirFS(one)); err != nil {
				t.Fatal(err)
			}
			mustCLI(t, two, "list")
			if _, err := project.Remember(two); err != nil {
				t.Fatal(err)
			}
			h := testWebHub(t, project.Board(one))
			post := func(dir, path string, body any) *httptest.ResponseRecorder {
				t.Helper()
				b, err := json.Marshal(body)
				if err != nil {
					t.Fatal(err)
				}
				return webDoAs(t, h, phoneHost, pathOf(dir)+path, string(b))
			}
			d := phonetest.New(t, phoneHost)
			out, err := runCLI(t, base, "web", "phone", "add", "iPhone")
			if err != nil {
				t.Fatalf("phone add: %v\n%s", err, out)
			}
			code := strings.Fields(out)[1]
			// Typed on the page of one project.
			if w := post(two, "/api/phone", d.Registration(code)); w.Code != 200 {
				t.Fatalf("register: %d %s", w.Code, w.Body)
			}
			session := d.Open(time.Now().Add(phone.SessionFor))
			dirs := []string{one, two}
			n := 0
			// press signs one decision and one ask about the ticket for dir.
			press := func(dir string) (decision, ask phone.Signed) {
				t.Helper()
				var now web.Waiting
				webGet(t, h, pathOf(dir)+"/api/waiting", &now)
				if len(now.Tickets) != 1 || now.Tickets[0].Ticket["id"] != id {
					t.Fatalf("%s waits with %+v", dir, now)
				}
				n++
				pressed := fmt.Sprintf("%032x", n)
				d.Project = strings.TrimPrefix(pathOf(dir), "/p/")
				return d.Sign(session, phone.Decision{ID: pressed, Ticket: id, Commit: now.Tickets[0].Commit, Stand: now.Tickets[0].Stand, At: time.Now().Unix()}),
					d.Ask(session, phone.Ask{ID: pressed, Kind: "explain", Ticket: id, Text: "x", At: time.Now().Unix()})
			}
			taken := func(dir, what, one string) bool {
				t.Helper()
				return jsonOf(t, dir, "web", what, "take")[one] != nil
			}
			for i, dir := range dirs {
				other := dirs[1-i]
				decision, ask := press(dir)
				for path, signed := range map[string]phone.Signed{"/api/decisions": decision, "/api/asks": ask} {
					if w := post(other, path, signed); w.Code != 409 || !strings.Contains(w.Body.String(), "for this project") {
						t.Errorf("%s: signed for the other project: %d %s", path, w.Code, w.Body)
					}
					if w := post(dir, path, signed); w.Code != 200 {
						t.Fatalf("%s: %d %s", path, w.Code, w.Body)
					}
				}
				for _, c := range []string{other, dir} {
					if got := taken(c, "decisions", "decision"); got != (c == dir) {
						t.Errorf("cockpit in %s takes the decision for %s: %v", c, dir, got)
					}
					if got := taken(c, "asks", "ask"); got != (c == dir) {
						t.Errorf("cockpit in %s takes the ask for %s: %v", c, dir, got)
					}
				}
				mustCLI(t, dir, "web", "decisions", "done", fmt.Sprintf("%032x", n), "--text=done")
			}
			for _, dir := range dirs {
				decision, _ := press(dir)
				if w := post(dir, "/api/decisions", decision); w.Code != 200 {
					t.Fatalf("decide: %d %s", w.Code, w.Body)
				}
			}
			mustCLI(t, base, "web", "phone", "rm", "iPhone")
			for _, dir := range dirs {
				if taken(dir, "decisions", "decision") {
					t.Errorf("%s: a removed phone decided", dir)
				}
				decision, _ := press(dir)
				if w := post(dir, "/api/decisions", decision); w.Code != 409 || !strings.Contains(w.Body.String(), "not registered") {
					t.Errorf("a removed phone: %d %s", w.Code, w.Body)
				}
			}
		})
	}
}

// A phone an older jaira registered for one project decides in all of them
// after the update, also through the cockpit of a worktree.
func TestAPhoneRegisteredForOneProjectGoesOn(t *testing.T) {
	base := webHome(t)
	ada, grace := soloBoard(t, base, "ada"), soloBoard(t, base, "grace")
	id := waitsIn(t, grace, "Hers")
	tree := filepath.Join(base, "grace-tree")
	gitRun(t, grace, "commit", "--quiet", "--allow-empty", "-m", "x")
	gitRun(t, grace, "worktree", "add", "--quiet", tree)
	s, err := ticket.At(project.Canonical(ada))
	if err != nil {
		t.Fatal(err)
	}
	d := phonetest.New(t, phoneHost)
	in := d.Registration("")
	b, err := json.Marshal([]phone.Phone{{Name: "iPhone", Host: phoneHost, ID: in.ID, Key: in.Key, Added: time.Now()}})
	if err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(s.RepoStateDir(), "phone", "phones.json")
	if err := os.MkdirAll(filepath.Dir(old), 0o700); err == nil {
		err = os.WriteFile(old, b, 0o600)
	}
	if err != nil {
		t.Fatal(err)
	}
	h := testWebHub(t, project.Board(grace))
	var info web.Phone
	webGet(t, h, pathOf(grace)+"/api/phone", &info)
	var now web.Waiting
	webGet(t, h, pathOf(grace)+"/api/waiting", &now)
	if len(info.Phones) != 1 || len(now.Tickets) != 1 {
		t.Fatalf("phones %v, waiting %+v", info.Phones, now)
	}
	d.Project = strings.TrimPrefix(pathOf(grace), "/p/")
	signed := d.Sign(d.Open(time.Now().Add(time.Hour)), phone.Decision{ID: strings.Repeat("a", 32), Ticket: id, Commit: now.Tickets[0].Commit, Stand: now.Tickets[0].Stand, At: time.Now().Unix()})
	body, err := json.Marshal(signed)
	if err != nil {
		t.Fatal(err)
	}
	if w := webDoAs(t, h, phoneHost, pathOf(grace)+"/api/decisions", string(body)); w.Code != 200 {
		t.Fatalf("decide: %d %s", w.Code, w.Body)
	}
	if got := jsonOf(t, tree, "web", "decisions", "take"); got["decision"] == nil {
		t.Fatalf("the cockpit in a worktree takes %v", got)
	}
	if out, err := runCLI(t, base, "web", "phone", "ls"); err != nil || strings.Count(out, "iPhone") != 1 {
		t.Fatalf("ls = %s, %v", out, err)
	}
}

func webDoAs(t *testing.T, h http.Handler, host, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest("POST", path, strings.NewReader(body))
	r.Host = host
	r.Header.Set("Origin", "https://"+host)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
