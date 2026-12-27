package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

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
	back := createTicket(t, ada, "Not there yet", "--mine")
	film := createTicket(t, ada, "Film", "--mine", "--board", "video")
	lost := createTicket(t, ada, "Lost", "--mine")
	lost2 := createTicket(t, ada, "Lost too", "--mine")
	astray := createTicket(t, ada, "In no lane", "--mine")
	for _, id := range []string{mine, asks, theirs, film, lost, lost2, astray, back} {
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
	edit(lost2, "board", "gone")
	edit(astray, "status", "nolane")
	// Tickets in a second file: an older state of one that waits, and one that
	// waited before it was worked on again.
	_, path, err := s.LoadAnywhere(mine)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	older := strings.Replace(string(raw), "2036-01-03T10:00:00Z", "2035-01-03T10:00:00Z", 1)
	for _, name := range []string{"0-copy.md", "z-copy.md"} {
		if err := os.WriteFile(filepath.Join(filepath.Dir(path), name), []byte(older), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	again := strings.NewReplacer(mine, back, "2036-01-03T10:00:00Z", "2020-01-03T10:00:00Z").Replace(string(raw))
	if err := os.WriteFile(filepath.Join(filepath.Dir(path), "back-copy.md"), []byte(again), 0o644); err != nil {
		t.Fatal(err)
	}

	var got web.Waiting
	src, err := newWebSource(s.Root)
	if err != nil {
		t.Fatal(err)
	}
	webGet(t, (&web.Server{Source: src}).Handler(), "/api/waiting", &got)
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
	for _, want := range []string{ticket.Handle(lost), ticket.Handle(lost2), ticket.Handle(astray), "copy.md"} {
		if !strings.Contains(strings.Join(got.Problems, "\n"), want) {
			t.Errorf("problems = %v; want one naming %s", got.Problems, want)
		}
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

// One entry per id, whatever List made of the copies: two states, equal
// states, or one and the same ticket for several files.
func TestOncePerTicket(t *testing.T) {
	at := func(id string, day int) *ticket.Ticket {
		return &ticket.Ticket{ID: id, UpdatedAt: time.Date(2026, 12, day, 0, 0, 0, 0, time.UTC)}
	}
	a, old, twin, b, undated := at("A", 5), at("A", 1), at("A", 5), at("B", 2), &ticket.Ticket{ID: "A"}
	for name, c := range map[string]struct{ in, want []*ticket.Ticket }{
		"none":               {nil, nil},
		"apart":              {[]*ticket.Ticket{a, b}, []*ticket.Ticket{a, b}},
		"older first":        {[]*ticket.Ticket{old, b, a}, []*ticket.Ticket{a, b}},
		"older last":         {[]*ticket.Ticket{a, b, old}, []*ticket.Ticket{a, b}},
		"equal times":        {[]*ticket.Ticket{a, twin, b}, []*ticket.Ticket{a, b}},
		"the same ticket":    {[]*ticket.Ticket{a, a, b, a}, []*ticket.Ticket{a, b}},
		"same, and an older": {[]*ticket.Ticket{old, a, a, undated}, []*ticket.Ticket{a}},
	} {
		if got := oncePerTicket(c.in); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v; want %v", name, got, c.want)
		}
	}
}

func TestTicketsTree(t *testing.T) {
	trees := []worktree{
		{"/r/shop", "main", "master"}, {"/r/review", "review", "review/feat/a3k9qp"}, {"/r/.worktrees/shop-b3k9qp", "detached", ""},
		{"/r/.worktrees/x y", "own", "feat/a3k9qp"}, {"/r/other", "other", "feat/xa3k9qp"},
	}
	for handle, want := range map[string]string{"A3K9QP": "own", "B3K9QP": "detached", "C3K9QP": ""} {
		if got := ticketsTree(trees, handle); got != want {
			t.Errorf("%s: %q; want %q", handle, got, want)
		}
	}
}

// A hunt is judged in the ticket's own worktree, in the board's directory
// there: from anywhere else the ticket's own file counts as code and a hunt
// that holds reads as stale. Where a checkout does not hold the hunt's commit,
// jaira's fail says nothing about the code, and nobody knows.
func TestHuntIsReadInTheBoardsDirectoryOfTheTicketsWorktree(t *testing.T) {
	for _, sub := range []string{".", "app", "a b/c"} {
		t.Run(sub, func(t *testing.T) {
			dir := t.TempDir()
			repo := filepath.Join(dir, "shop")
			gitRun(t, dir, "init", "-q", "-b", "master", repo)
			gitRun(t, repo, "config", "user.name", "ada")
			gitRun(t, repo, "config", "user.email", "ada@example.test")
			commit := func(top, name, msg string) string {
				t.Helper()
				file := filepath.Join(top, filepath.FromSlash(name))
				if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(file, []byte(msg), 0o644); err != nil {
					t.Fatal(err)
				}
				gitRun(t, top, "add", ".")
				gitRun(t, top, "commit", "-q", "-m", msg)
				sha, err := exec.Command("git", "-C", top, "rev-parse", "--short", "HEAD").Output()
				if err != nil {
					t.Fatal(err)
				}
				return strings.TrimSpace(string(sha))
			}
			board := sub + "/.jaira/tickets/a3k9qp.md"
			commit(repo, board, "start")
			own := filepath.Join(dir, "own")
			gitRun(t, repo, "worktree", "add", "-q", "-b", "feat/a3k9qp", own)
			at := commit(own, sub+"/a.go", "feat(A3K9QP): work")
			commit(own, board, "docs(A3K9QP): the ticket alone")

			root := filepath.Join(repo, filepath.FromSlash(sub))
			tree := ticketsTree(worktrees(root), "A3K9QP")
			tk := &ticket.Ticket{ID: "01M11YYQZQ4HW090F77EA3K9QP", Body: ticket.NoteHeading + "\n- **2026-12-20 10:00 · ada** — bughunt: done at " + at + " - 0 findings\n"}
			if h, known := huntIn(tree, tk); !known || h == nil || h.State != gitrepo.HuntOK {
				t.Errorf("own worktree %s: %+v, %v; want ok", tree, h, known)
			}
			if h, known := huntIn(root, tk); known {
				t.Errorf("checkout without the commit: %+v; want unknown", h)
			}
			commit(own, sub+"/a.go", "fix(A3K9QP): code after the hunt")
			if h, known := huntIn(tree, tk); !known || h == nil || h.State != gitrepo.HuntFail {
				t.Errorf("code after the hunt: %+v, %v; want fail", h, known)
			}
			tk.Body = ""
			if h, known := huntIn(tree, tk); !known || h != nil {
				t.Errorf("no hunt: %+v, %v; want none, known", h, known)
			}
		})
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

// A name chosen on a board without a remote is in no people list, so the git
// name is only one of the person's names: the waiting page counts every one of
// them, as the board's cards do, and nothing that merely looks like one.
func TestWebWaitingKnowsEveryNameOfMine(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH")
	}
	home := t.TempDir()
	t.Setenv("JAIRA_HOME", home)
	t.Setenv("JAIRA_LANES_DIR", filepath.Join(home, "no-lanes"))
	t.Setenv("JAIRA_USER", "")
	if err := os.WriteFile(filepath.Join(home, "identity"), []byte("ada@old.example\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	gitRun(t, dir, "init", "--quiet")
	gitRun(t, dir, "config", "user.name", "gitada")
	gitRun(t, dir, "config", "user.email", "gitada@example.test")
	run := func(args ...string) {
		t.Helper()
		if out, err := runCLI(t, dir, args...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	run("init")
	mine := map[string]bool{}
	for assignee, is := range map[string]bool{
		"gitada": true, "GitAda": true, "gitada@example.test": true, "ada@old.example": true, "Ada L": true,
		"gitad": false, "gitada2": false, "Ada": false, "Ada Lovelace": false, "gitada@example.org": false,
	} {
		id := createTicket(t, dir, "For "+assignee, "--assignee", assignee)
		run("move", id, "--to", "signoff", "--force")
		mine[id] = is
	}
	if err := answerFromPage(dir, web.NameAnswer{Do: "set", Name: "Ada L"}); err != nil {
		t.Fatal(err)
	}

	src, err := newWebSource(dir)
	if err != nil {
		t.Fatal(err)
	}
	got, err := src.Waiting()
	if err != nil {
		t.Fatal(err)
	}
	listed := map[string]bool{}
	for _, x := range got.Tickets {
		listed[x.Ticket["id"].(string)] = true
	}
	board, err := src.Board("", "")
	if err != nil {
		t.Fatal(err)
	}
	if got.Me != "Ada L" || len(board.Tickets["signoff"]) != len(mine) {
		t.Fatalf("me %q, %d cards in signoff", got.Me, len(board.Tickets["signoff"]))
	}
	for _, x := range board.Tickets["signoff"] {
		id, title := x["id"].(string), x["title"]
		card := x["card"].(web.Card)
		if listed[id] != mine[id] || got.Gone[id] == mine[id] || card.AssigneeMe != mine[id] {
			t.Errorf("%s: listed %v, gone %v, card mine %v; want mine %v", title, listed[id], got.Gone[id], card.AssigneeMe, mine[id])
		}
	}
}
