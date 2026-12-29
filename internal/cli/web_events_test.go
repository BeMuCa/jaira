package cli

import (
	"bufio"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/project"
	"github.com/BeMuCa/jaira/core/web"
)

// An open page hears of a ticket whoever changed it: the CLI in this checkout,
// an agent in another worktree, a fetch that brings a teammate's change, a hand
// in the file. Reading the board is no change, or the page would never rest.
func TestWebTellsAnOpenPageOfEveryChange(t *testing.T) {
	base := webHome(t)
	dir := soloBoard(t, base, "ada")
	mate := filepath.Join(base, "mate")
	id := createTicket(t, dir, "watched", "--mine")
	mustSend := func(dir string, args ...string) {
		t.Helper()
		if out, err := runAndSend(t, dir, args...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	gitRun(t, dir, "commit", "--quiet", "--allow-empty", "-m", "init")
	gitRun(t, dir, "worktree", "add", "--quiet", filepath.Join(base, "tree"))
	mustCLI(t, filepath.Join(base, "tree"), "init")
	gitRun(t, base, "clone", "--quiet", filepath.Join(base, "ada.git"), mate)
	gitRun(t, mate, "config", "user.name", "grace")
	gitRun(t, mate, "config", "user.email", "grace@example.test")
	mustCLI(t, mate, "init")
	mustCLI(t, mate, "fetch")

	h := testWebHub(t, dir)
	detail := "/api/repos/" + web.ProjectKey(project.Canonical(dir)) + "/tickets/" + id
	srv := httptest.NewServer(h)
	defer srv.Close()
	res, err := http.Get(srv.URL + pathOf(dir) + "/api/events")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	changes := make(chan struct{}, 100)
	connected := make(chan struct{}, 100)
	go func() {
		for sc := bufio.NewScanner(res.Body); sc.Scan(); {
			switch sc.Text() {
			case "event: change":
				changes <- struct{}{}
			case "event: sync":
				connected <- struct{}{}
			}
		}
	}()
	select {
	case <-connected:
	case <-time.After(30 * time.Second):
		t.Fatal("the page was not connected")
	}
	quiet := func() {
		for {
			select {
			case <-changes:
			case <-time.After(1500 * time.Millisecond):
				return
			}
		}
	}
	title := func() string {
		var got struct{ Title string }
		webGet(t, h, detail, &got)
		return got.Title
	}
	for _, c := range []struct {
		title string
		write func(title string)
	}{
		{"by the CLI", func(s string) { mustSend(dir, "set", id, "title="+s) }},
		{"by an agent in a worktree", func(s string) { mustSend(filepath.Join(base, "tree"), "set", id, "title="+s) }},
		{"by a teammate, fetched", func(s string) {
			mustCLI(t, mate, "fetch")
			mustSend(mate, "set", id, "title="+s)
			mustCLI(t, dir, "fetch")
		}},
	} {
		quiet()
		c.write(c.title)
		deadline := time.After(30 * time.Second)
		for isTold := false; !isTold || title() != c.title; {
			select {
			case <-changes:
				isTold = true
			case <-deadline:
				t.Fatalf("%s: no event brought it; the page shows %q", c.title, title())
			}
		}
	}

	quiet()
	for _, path := range []string{"/api/epics", "/api/tickets", "/api/unassigned?all=1", "/api/boards", "/api/waiting", "/api/messages"} {
		webDo(t, h, "GET", pathOf(dir)+path, "")
	}
	webDo(t, h, "GET", detail, "")
	webDo(t, h, "GET", "/api/projects", "")
	select {
	case <-changes:
		t.Error("reading the board counts as a change of it")
	case <-time.After(1500 * time.Millisecond):
	}
}
