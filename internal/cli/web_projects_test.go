package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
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
	hub.Reconcile()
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
