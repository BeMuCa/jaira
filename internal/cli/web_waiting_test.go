package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// What waits for me: my tickets in a person's lane on every board, the longest
// waiting first; not a teammate's, not one an agent still works, and one whose
// board is gone is named instead of dropped.
func TestWebWaitingListsMyTicketsOfEveryBoard(t *testing.T) {
	ada, _ := twoBoards(t)
	lanes := filepath.Join(ada, ticket.DirName, "boards", "video", "lanes")
	if err := os.MkdirAll(lanes, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"build.md":    "---\nid: build\nname: Build\nagentic: true\nmodel-tier: cheap\n---\nBuild it.\n",
		"approval.md": "---\nid: approval\nname: Approval\nrequires-human-exit: true\n---\n",
		"order":       "build\napproval\n",
	} {
		if err := os.WriteFile(filepath.Join(lanes, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run := func(args ...string) {
		t.Helper()
		if out, err := runAndSend(t, ada, args...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	mine := createTicket(t, ada, "Mine", "--mine")
	asks := createTicket(t, ada, "Asks", "--mine")
	theirs := createTicket(t, ada, "Theirs", "--mine")
	createTicket(t, ada, "Not there yet", "--mine")
	film := createTicket(t, ada, "Film", "--mine", "--board", "video")
	lost := createTicket(t, ada, "Lost", "--mine")
	for _, id := range []string{mine, asks, theirs, film, lost} {
		run("pull", id)
	}
	run("note", mine, "a long story nobody needs on a phone")
	run("note", mine, "explain: Recommendation: accept")
	run("move", mine, "--to", "signoff", "--force")
	run("move", theirs, "--to", "signoff", "--force")
	run("move", film, "--to", "approval", "--force")
	run("move", asks, "--to", "human", "--question", "A or B?", "--force")

	// Times to the second would tie: write them apart, the film the oldest.
	s := func() *ticket.Store {
		g.dir = ada
		s, err := openStore()
		if err != nil {
			t.Fatal(err)
		}
		return s
	}()
	edit := func(id, field, value string) {
		t.Helper()
		_, path, err := s.LoadAnywhere(id)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		d, err := ticket.ParseDoc(raw)
		if err != nil {
			t.Fatal(err)
		}
		if err := d.SetScalar(field, value); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, d.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	edit(film, "updated-at", "2036-01-01T10:00:00Z")
	edit(asks, "updated-at", "2036-01-02T10:00:00Z")
	edit(mine, "updated-at", "2036-01-03T10:00:00Z")
	edit(theirs, "assignee", "grace")
	edit(lost, "board", "gone")

	var got web.Waiting
	webGet(t, (&web.Server{Source: newWebSource(s)}).Handler(), "/api/waiting", &got)
	var ids []string
	for _, x := range got.Tickets {
		ids = append(ids, x.Board+"/"+x.Ticket["id"].(string))
	}
	if want := []string{"video/" + film, "/" + asks, "/" + mine}; strings.Join(ids, " ") != strings.Join(want, " ") {
		t.Fatalf("waiting = %v; want %v (problems %v)", ids, want, got.Problems)
	}
	if got.Me != "ada" || len(got.Lanes["video"]) != 2 || len(got.Lanes[""]) == 0 {
		t.Errorf("me %q, lanes %v", got.Me, got.Lanes)
	}
	if len(got.Problems) != 1 || !strings.Contains(got.Problems[0], ticket.Handle(lost)) {
		t.Errorf("problems = %v; want the ticket on the board that is gone", got.Problems)
	}
	if q := got.Tickets[1].Ticket["question"]; q != "A or B?" {
		t.Errorf("question = %v", q)
	}
	body := got.Tickets[2].Ticket["body"].(string)
	if !strings.Contains(body, "explain: Recommendation: accept") || strings.Contains(body, "long story") {
		t.Errorf("body = %q; want only the notes the page's rules read", body)
	}
	if hunt, ok := got.Tickets[2].Ticket["bughunt"]; !ok || hunt != nil {
		t.Errorf("bughunt = %v, %v; want null: none finished", hunt, ok)
	}
}

func TestTicketsTree(t *testing.T) {
	const main = "/r/shop"
	trees := []worktree{
		{main, "master"}, {"/r/review", "review/feat/a3k9qp"}, {"/r/.worktrees/shop-b3k9qp", ""},
		{"/r/.worktrees/x y", "feat/a3k9qp"}, {"/r/other", "feat/xa3k9qp"},
	}
	for handle, want := range map[string]string{"A3K9QP": "/r/.worktrees/x y", "B3K9QP": "/r/.worktrees/shop-b3k9qp", "C3K9QP": main} {
		if got := ticketsTree(trees, handle, main); got != want {
			t.Errorf("%s: %s; want %s", handle, got, want)
		}
	}
}

// A hunt is judged in the ticket's own worktree. Where no checkout here holds
// its commit, jaira's fail says nothing about the code, and the page is told
// that nobody knows.
func TestHuntForReadsTheTicketsOwnWorktree(t *testing.T) {
	dir := t.TempDir()
	repo := filepath.Join(dir, "shop")
	gitRun(t, dir, "init", "-q", "-b", "master", repo)
	gitRun(t, repo, "config", "user.name", "ada")
	gitRun(t, repo, "config", "user.email", "ada@example.test")
	gitRun(t, repo, "commit", "-q", "--allow-empty", "-m", "start")
	own := filepath.Join(dir, "own")
	gitRun(t, repo, "worktree", "add", "-q", "-b", "feat/a3k9qp", own)
	gitRun(t, own, "commit", "-q", "--allow-empty", "-m", "feat(A3K9QP): work")
	raw, err := exec.Command("git", "-C", own, "rev-parse", "--short", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	tk := &ticket.Ticket{ID: "01M11YYQZQ4HW090F77EA3K9QP", Body: ticket.NoteHeading + "\n- **2026-12-20 10:00 · ada** — bughunt: done at " + strings.TrimSpace(string(raw)) + " - 0 findings\n"}

	if h, known := huntFor(tk, worktrees(repo), repo); !known || h == nil || h.State != gitrepo.HuntOK {
		t.Errorf("own worktree: %+v, %v; want ok", h, known)
	}
	gitRun(t, repo, "worktree", "remove", own)
	if h, known := huntFor(tk, worktrees(repo), repo); known {
		t.Errorf("without it: %+v; want unknown", h)
	}
	tk.Body = ""
	if h, known := huntFor(tk, worktrees(repo), repo); !known || h != nil {
		t.Errorf("no hunt: %+v, %v; want none, known", h, known)
	}
}

func TestWebRefusesABadAllowHost(t *testing.T) {
	ada, _ := twoBoards(t)
	for _, bad := range []string{"", "*", "https://a.example", "a.example:443"} {
		if out, err := runCLI(t, ada, "web", "--no-open", "--allow-host", bad); err == nil || !strings.Contains(err.Error(), "--allow-host") {
			t.Errorf("--allow-host %q: %v\n%s", bad, err, out)
		}
	}
}
