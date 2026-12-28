package cli

import (
	"bufio"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// runningWeb is the real 'jaira web' on clone, its own fetch loop included, and
// what the board answers there.
func runningWeb(t *testing.T, clone string) func() web.Board {
	t.Helper()
	cmd := binCmd(buildJaira(t, t.TempDir()), clone, io.Discard, "web", "--port", "0", "--no-open")
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	url := ""
	for sc := bufio.NewScanner(out); url == "" && sc.Scan(); {
		url = regexp.MustCompile(`http://127\.0\.0\.1:\d+`).FindString(sc.Text())
	}
	if url == "" {
		t.Fatal("no address printed")
	}
	go func() { _, _ = io.Copy(io.Discard, out) }()
	get := func(path string, v any) {
		res, err := http.Get(url + path)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if err := json.NewDecoder(res.Body).Decode(v); err != nil {
			t.Fatalf("%s: %d %v", path, res.StatusCode, err)
		}
	}
	var repos []web.RepoInfo
	get("/api/repos", &repos)
	i := slices.IndexFunc(repos, func(r web.RepoInfo) bool { return r.Start })
	if i < 0 {
		t.Fatalf("repos = %+v", repos)
	}
	return func() (b web.Board) {
		get("/api/repos/"+repos[i].Key+"/board", &b)
		return b
	}
}

func warned(b web.Board, parts ...string) bool {
	for _, w := range b.Warnings {
		all := true
		for _, p := range parts {
			all = all && strings.Contains(w, p)
		}
		if all {
			return true
		}
	}
	return false
}

// The page's fetch sends in a process nobody reads. What it could not send has
// to stand on the page.
func TestThePagesOwnFetchLeavesNoTicketSilentlyUnsent(t *testing.T) {
	t.Run("held", func(t *testing.T) {
		ada, grace, id := bothHoldATicket(t)
		say(t, grace, "set", id, "goal=TEAM")
		if out, err := runCLI(t, ada, "set", id, "goal=MINE"); err != nil {
			t.Fatalf("set: %v\n%s", err, out)
		}
		board := runningWeb(t, ada)
		h := ticket.Handle(id)
		waitUntil(t, "the held ticket on the page", func() bool { return warned(board(), h+" is held, not sent: goal", "'jaira resolve "+h) })
		if warned(board(), "'jaira fetch'") {
			t.Errorf("a fetch settles no hold: %q", board().Warnings)
		}
	})
	t.Run("failed", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("a hook in a bare repository is a shell script")
		}
		ada, _, id := bothHoldATicket(t)
		if out, err := runCLI(t, ada, "set", id, "goal=MINE"); err != nil {
			t.Fatalf("set: %v\n%s", err, out)
		}
		bare := strings.TrimSpace(gitOut(t, ada, "remote", "get-url", "origin"))
		if err := os.WriteFile(filepath.Join(bare, "hooks", "pre-receive"), []byte("#!/bin/sh\necho no pushes today >&2\nexit 1\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		board := runningWeb(t, ada)
		waitUntil(t, "the ticket that could not be sent on the page", func() bool { return warned(board(), ticket.Handle(id)+" could not be sent: ") })
	})
}

// The hold leaves the page with the answer, and no command announces it after.
func TestASettledHoldIsNotAnnounced(t *testing.T) {
	ada, grace, id := bothHoldATicket(t)
	say(t, grace, "set", id, "goal=TEAM")
	if out, err := runCLI(t, ada, "set", id, "goal=MINE"); err != nil {
		t.Fatalf("set: %v\n%s", err, out)
	}
	backgroundFetch(t, ada)
	src, err := newWebSource(ada)
	if err != nil {
		t.Fatal(err)
	}
	if got := webRefused(src.y, src.s); len(got) != 1 || !strings.Contains(got[0], "is held") {
		t.Fatalf("the page shows %q", got)
	}
	if out, err := runCLI(t, ada, "resolve", id, "--take-ours", "--json"); err != nil {
		t.Fatalf("resolve: %v\n%s", err, out)
	}
	if got := webRefused(src.y, src.s); len(got) != 0 {
		t.Errorf("settled, and the page still shows %q", got)
	}
	if got := nextCommand(t, ada); strings.Contains(got, ticket.Handle(id)) {
		t.Errorf("settled, and the next command says %q", got)
	}
	if n := len(filed(t)); n != 0 {
		t.Errorf("%d still on file", n)
	}
}

// Through the proxy of --allow-host no answer says where things lie on this
// machine; on the machine itself they all do.
func TestNoAnswerThroughTheProxyNamesALocalPath(t *testing.T) {
	const phone = "board.example.ts.net"
	clone, id := refusedBefore(t)
	if err := os.WriteFile(filepath.Join(clone, ".jaira", "tickets", "broken.md"), []byte("---\nid: [\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	hub := webHubFor(clone)
	hub.Start, hub.AllowHost = clone, phone
	t.Cleanup(hub.Close)
	hub.Reconcile()
	real, err := filepath.EvalSymlinks(filepath.Dir(clone))
	if err != nil {
		t.Fatal(err)
	}
	named := func(body string) bool {
		for _, dir := range []string{filepath.Dir(clone), real} {
			j, _ := json.Marshal(dir)
			if strings.Contains(body, string(j[1:len(j)-1])) {
				return true
			}
		}
		return false
	}
	ask := func(host, path string) string {
		r := httptest.NewRequest("GET", path, nil)
		r.Host = host
		w := httptest.NewRecorder()
		hub.Handler().ServeHTTP(w, r)
		return w.Body.String()
	}
	var repos []web.RepoInfo
	if err := json.Unmarshal([]byte(ask(phone, "/api/repos")), &repos); err != nil || len(repos) != 1 {
		t.Fatalf("repos = %+v, %v", repos, err)
	}
	at := "/api/repos/" + repos[0].Key
	phonePage := "/p/" + repos[0].Key + "/api"
	local := 0
	for _, path := range []string{"/api/repos", phonePage + "/sync", phonePage + "/waiting", phonePage + "/phone", "/api/search?q=shared",
		at + "/board", at + "/sync", at + "/tickets/" + id, at + "/tickets/nope", at + "/epics", at + "/unassigned", at + "/boards",
		at + "/roadmap", at + "/logbook", at + "/release"} {
		got := ask(phone, path)
		if named(got) {
			t.Errorf("%s names a path of this machine: %s", path, got)
		}
		if !json.Valid([]byte(got)) {
			t.Errorf("%s is no JSON any more: %s", path, got)
		}
		if named(ask("127.0.0.1:4747", path)) {
			local++
		}
	}
	// the list, the sync state twice, the board, the ticket
	if local < 5 {
		t.Errorf("only %d local answers name a path; the reader here is to keep them", local)
	}
	if got := ask(phone, at+"/board"); !strings.Contains(got, "your version is kept in ") {
		t.Errorf("the line itself is gone: %s", got)
	}
}
