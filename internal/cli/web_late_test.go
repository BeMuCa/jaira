package cli

import (
	"errors"
	"fmt"
	"github.com/BeMuCa/jaira/core/milestone"
	"github.com/BeMuCa/jaira/core/web"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/ticket"
)

// checkUnqueued says an answer names this ticket as saved but not queued.
func checkUnqueued(t *testing.T, what, id string, ans map[string]any) {
	t.Helper()
	text, _ := ans["not_queued"].(string)
	said, _ := ans["push_error"].(string)
	if !strings.Contains(text, ticket.Handle(id)) || !strings.Contains(text, "could not be queued") || !strings.HasPrefix(said, text) {
		t.Errorf("%s: not_queued = %q beside push_error %q", what, text, said)
	}
	lost, _ := ans["unqueued"].(map[string]any)
	if held, _ := lost[id].(string); held == "" || !strings.Contains(text, held) || queuedIn(ans, id) {
		t.Errorf("%s: unqueued = %v, queued = %v; want %s unqueued only", what, lost, ans["queued"], id)
	}
}

func queuedIn(ans map[string]any, id string) bool {
	ids, _ := ans["queued"].([]any)
	return slices.Contains(ids, any(id))
}

// filesOf are the files under .jaira that are this ticket, as "folder/name".
func filesOf(t *testing.T, dir, id string) []string {
	t.Helper()
	var found []string
	root := filepath.Join(dir, ticket.DirName)
	for _, pattern := range []string{"tickets/*.md", "archive/*.md", "logbook/*/*.md"} {
		m, err := filepath.Glob(filepath.Join(root, pattern))
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range m {
			if strings.HasPrefix(filepath.Base(p), id) {
				rel, _ := filepath.Rel(root, p)
				found = append(found, strings.Split(filepath.ToSlash(rel), "/")[0])
			}
		}
	}
	return found
}

// keepDone makes done a lane that keeps its tickets, up to holds, as the
// builtin one files each on entry.
func keepDone(t *testing.T, dir string, holds int) {
	t.Helper()
	if out, err := runCLI(t, dir, "list"); err != nil {
		t.Fatalf("materialise lanes: %v\n%s", err, out)
	}
	lane := fmt.Sprintf("---\nid: done\nname: Done\nafter: signoff\nprecedence: 60\nagentic: false\nterminal: true\nholds: %d\ndescription: kept for these tests\n---\n", holds)
	if err := os.WriteFile(filepath.Join(dir, ticket.DirName, "lanes", "done.md"), []byte(lane), 0o644); err != nil {
		t.Fatal(err)
	}
}

// An edit that renames records its milestone twice. Queued the second time, the
// whole file is on its way: the first failure is not reported.
func TestWebMilestoneQueuedTheSecondTimeReportsNoFailure(t *testing.T) {
	ada, _ := twoBoards(t)
	t.Setenv("JAIRA_USER", "ada")
	src, err := newWebSource(ada)
	if err != nil {
		t.Fatal(err)
	}
	const id = "FWTGZ4"
	record := func() error { return src.late.RecordMilestone(id, "m-"+id+".md", []byte("m\n")) }
	repair := breakQueue(t, ada, "milestone-ids")
	first := record()
	if first == nil {
		t.Fatal("the broken queue took the write")
	}
	repair()
	if err := record(); err != nil {
		t.Fatal(err)
	}
	var got *web.RecordedError
	if err := src.msDone(&milestone.RecordError{Name: "m", Err: first}); !errors.As(err, &got) {
		t.Fatalf("msDone = %v", err)
	}
	if got.NotQueued != "" || got.Unqueued != nil || !slices.Equal(got.Queued, []string{id}) {
		t.Errorf("answer = %+v; want %s queued only", got.Recorded, id)
	}
}

// Every ticket write of the page that is saved but cannot be queued is answered
// as made, and is made whole: the warning stands beside it.
func TestWebReportsATicketWriteThatCouldNotBeQueued(t *testing.T) {
	ada, _ := twoBoards(t)
	t.Setenv("JAIRA_USER", "ada")
	keepDone(t, ada, 10)
	b := hubOver(t, ada)
	read := func(id string) string {
		data, err := os.ReadFile(b.load(id).Path)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	type write struct {
		what, method, path, body string
		setup                    func(id string)
		landed                   func(id string) bool
	}
	writes := []write{
		{"goal", "PATCH", "", `{"goal":"new goal"}`, nil, func(id string) bool { return b.load(id).Goal == "new goal" }},
		{"body", "PATCH", "", `{"body":"# t\n\nfree text\n"}`, nil, func(id string) bool { return strings.Contains(read(id), "free text") }},
		{"note", "POST", "/notes", `{"text":"only once"}`, nil, func(id string) bool { return strings.Count(read(id), "only once") == 1 }},
		{"add item", "POST", "/dod", `{"section":"dod","items":["third"]}`, nil, func(id string) bool { return strings.Contains(read(id), "third") }},
		{"tick item", "PATCH", "/dod/1", `{"section":"dod","state":"done","proof":"seen"}`, nil, func(id string) bool { return strings.Contains(read(id), "seen") }},
		{"tag", "POST", "/tags", `{"add":["ui"]}`, nil, func(id string) bool { return len(b.load(id).Tags) == 1 }},
		{"claim", "POST", "/claim", "", nil, func(id string) bool { return b.load(id).ClaimedBy != "" }},
		{"release", "POST", "/release", "", func(id string) { b.want(200, "POST", "/"+id+"/claim", "") },
			func(id string) bool { return b.load(id).ClaimedBy == "" }},
		{"move", "POST", "/move", `{"to":"todo"}`, nil, func(id string) bool { return b.load(id).Status == "todo" }},
		{"archive", "POST", "/archive", "", nil, func(id string) bool { return fmt.Sprint(filesOf(t, ada, id)) == "[archive]" }},
		{"logbook", "POST", "/logbook", "", func(id string) { b.want(200, "POST", "/"+id+"/move", `{"to":"done","force":true}`) },
			func(id string) bool { return fmt.Sprint(filesOf(t, ada, id)) == "[logbook]" }},
		{"reject", "POST", "/reject", `{"why":"not worth it"}`, nil, func(id string) bool { return fmt.Sprint(filesOf(t, ada, id)) == "[archive]" }},
		{"delete", "DELETE", "", "", nil, func(id string) bool { return len(filesOf(t, ada, id)) == 0 }},
	}
	ids := make([]string, len(writes))
	for i, w := range writes {
		ids[i] = b.create(w.what)
		if w.setup != nil {
			w.setup(ids[i])
		}
	}
	breakQueue(t, ada, "tickets")
	for i, w := range writes {
		id, body := ids[i], w.body
		if w.what == "delete" {
			body = `{"confirm":` + quote(ticket.Handle(id)) + `}`
		}
		ans := b.want(200, w.method, "/"+id+w.path, body)
		checkUnqueued(t, w.what, id, ans)
		if w.what != "delete" && ans["id"] != id {
			t.Errorf("%s: the answer holds no ticket: %v", w.what, ans)
		}
		if !w.landed(id) {
			t.Errorf("%s: the change is not on disk", w.what)
		}
	}
}

func TestWebQueuedAgainClearsTheTicketWarning(t *testing.T) {
	ada, _ := twoBoards(t)
	t.Setenv("JAIRA_USER", "ada")
	b := hubOver(t, ada)
	id := b.create("One")
	repair := breakQueue(t, ada, "tickets")
	checkUnqueued(t, "note", id, b.want(200, "POST", "/"+id+"/notes", `{"text":"lost"}`))
	// A refusal stays a refusal.
	b.want(400, "POST", "/"+id+"/notes", `{"text":""}`)
	b.want(404, "POST", "/ZZZZZZ/notes", `{"text":"x"}`)
	b.want(409, "PATCH", "/"+id, `{"goal":"x","version":"stale"}`)
	repair()
	gone := b.create("Gone")
	b.want(200, "POST", "/"+gone+"/archive", "")
	if ans := b.want(200, "POST", "/"+gone+"/restore", ""); ans["queued"] != nil {
		t.Errorf("a restore says queued = %v", ans["queued"])
	}
	// Only a write that queued the ticket says so: a page keeps its warning
	// through every other answer. A write that leaves the file as it was is
	// still queued, but a move to the lane the ticket is in writes nothing.
	for _, c := range []struct{ what, method, path, body string }{
		{"same goal", "PATCH", "", `{"goal":"g"}`},
		{"tag", "POST", "/tags", `{"add":["ui"]}`},
		{"same tag", "POST", "/tags", `{"add":["ui"]}`},
		{"tick", "PATCH", "/dod/1", `{"section":"dod","state":"done"}`},
		{"same tick", "PATCH", "/dod/1", `{"section":"dod","state":"done"}`},
		{"claim", "POST", "/claim", ""},
		{"claim again", "POST", "/claim", ""},
		{"same lane", "POST", "/move", `{"to":"backlog"}`},
		{"note", "POST", "/notes", `{"text":"again"}`},
	} {
		ans := b.want(200, c.method, "/"+id+c.path, c.body)
		if want := c.what != "same lane"; queuedIn(ans, id) != want || ans["not_queued"] != nil {
			t.Errorf("%s: queued = %v, not_queued = %v; want queued %v", c.what, ans["queued"], ans["not_queued"], want)
		}
	}
}

// What the warning of each kind of write tells the person to do reaches the
// other clone.
func TestWebUnqueuedTicketWriteReachesTheOtherCloneAsAdvised(t *testing.T) {
	setup := func(t *testing.T) (ada, grace string, b *writeBoard, id string, cli func(dir string, args ...string) string) {
		ada, grace = twoBoards(t)
		t.Setenv("JAIRA_USER", "ada")
		b = hubOver(t, ada)
		id = b.create("One")
		cli = func(dir string, args ...string) string {
			out, err := runAndSend(t, dir, args...)
			if err != nil {
				t.Fatalf("%v: %v\n%s", args, err, out)
			}
			return out
		}
		return
	}
	// unqueued makes one write while the queue is broken, then repairs it.
	unqueued := func(t *testing.T, ada string, b *writeBoard, id, method, path, body string) {
		repair := breakQueue(t, ada, "tickets")
		ans := b.want(200, method, "/"+id+path, body)
		checkUnqueued(t, path, id, ans)
		repair()
		if h := ticket.Handle(id); method == "PATCH" {
			want := "If it is held then, 'jaira resolve " + h + "' shows both sides and 'jaira resolve " + h + " --take-ours' keeps this one and sends it."
			if text := fmt.Sprint(ans["not_queued"]); !strings.HasSuffix(text, want) {
				t.Errorf("not_queued = %q; want it to end %q", text, want)
			}
		}
	}

	// sendRest is for the write whose arrival grace is about to check. The ticket
	// stamp has second resolution, so its push may find the ref changed and only
	// merge: one more write then sends it. Any other push_error fails the test.
	sendRest := func(t *testing.T, b *writeBoard, id string, ans map[string]any) {
		switch said := ans["push_error"]; said {
		case nil:
		case ticket.Handle(id) + ": someone else wrote it first; your change was merged into theirs and goes out with the next send":
			b.create("Next send")
		default:
			t.Errorf("push_error = %v", said)
		}
	}

	t.Run("edit", func(t *testing.T) {
		ada, grace, b, id, cli := setup(t)
		unqueued(t, ada, b, id, "PATCH", "", `{"goal":"the new goal"}`)
		cli(ada, "fetch")
		cli(grace, "fetch")
		if out := cli(grace, "show", id); strings.Contains(out, "the new goal") {
			t.Fatalf("grace has the unqueued edit already; the advice assumes she does not:\n%s", out)
		}
		time.Sleep(1100 * time.Millisecond) // the stamp has second resolution: equal stamps hide a held write
		ans := b.want(200, "POST", "/"+id+"/notes", `{"text":"one more"}`)
		if strings.Contains(fmt.Sprint(ans["push_error"]), "held") {
			cli(ada, "resolve", id, "--take-ours")
		} else {
			sendRest(t, b, id, ans)
		}
		cli(grace, "fetch")
		if out := cli(grace, "show", id); !strings.Contains(out, "the new goal") || !strings.Contains(out, "one more") {
			t.Errorf("grace lacks the edit:\n%s", out)
		}
	})
	t.Run("reject", func(t *testing.T) {
		ada, grace, b, id, cli := setup(t)
		unqueued(t, ada, b, id, "POST", "/reject", `{"why":"superseded by events"}`)
		b.want(200, "POST", "/"+id+"/restore", "")
		cli(ada, "pull", ticket.Handle(id))
		sendRest(t, b, id, b.want(200, "POST", "/"+id+"/reject", `{"why":"superseded by events"}`))
		cli(grace, "fetch")
		if out := cli(grace, "show", id); !strings.Contains(out, "superseded by events") {
			t.Errorf("grace lacks the reason:\n%s", out)
		}
	})
	// Filing keeps the ref (refsync.RecordFiled): what reaches the others is
	// the ref holding the archived state.
	t.Run("archive", func(t *testing.T) {
		ada, grace, b, id, cli := setup(t)
		unqueued(t, ada, b, id, "POST", "/archive", "")
		b.want(200, "POST", "/"+id+"/restore", "")
		cli(ada, "pull", ticket.Handle(id))
		sendRest(t, b, id, b.want(200, "POST", "/"+id+"/archive", ""))
		b.create("Another")
		cli(grace, "fetch")
		s, err := ticket.At(grace)
		if err != nil {
			t.Fatal(err)
		}
		ref, _, err := newSyncer(s, nil, nil).Repo.Read(id)
		if err != nil {
			t.Fatal(err)
		}
		m, err := filepath.Glob(filepath.Join(ada, ticket.DirName, "archive", id+"*.md"))
		if err != nil || len(m) != 1 {
			t.Fatalf("archived files = %v %v", m, err)
		}
		file, err := os.ReadFile(m[0])
		if err != nil {
			t.Fatal(err)
		}
		// The send may restamp the ref: the stamp is no part of the state.
		stamp := regexp.MustCompile(`updated-at: .*`)
		if got, want := stamp.ReplaceAll(ref, nil), stamp.ReplaceAll(file, nil); string(got) != string(want) {
			t.Errorf("the ref differs from the archived file:\n%s\n---\n%s", got, want)
		}
	})
	t.Run("delete", func(t *testing.T) {
		ada, grace, b, id, cli := setup(t)
		confirm := `{"confirm":` + quote(ticket.Handle(id)) + `}`
		unqueued(t, ada, b, id, "DELETE", "", confirm)
		cli(ada, "pull", ticket.Handle(id))
		sendRest(t, b, id, b.want(200, "DELETE", "/"+id, confirm))
		cli(grace, "fetch")
		if out, err := runCLI(t, grace, "show", id); err == nil {
			t.Errorf("grace still finds the deleted ticket:\n%s", out)
		}
	})
}

// A new follow-up that could not be queued is one ticket, answered as made; its
// next write sends it.
func TestWebCreateThatCouldNotBeQueuedMakesOneTicket(t *testing.T) {
	ada, grace := twoBoards(t)
	t.Setenv("JAIRA_USER", "ada")
	b := hubOver(t, ada)
	src := b.create("Source")
	repair := breakQueue(t, ada, "tickets")
	body := `{"title":"Follow-up: Source","follows":` + quote(ticket.Handle(src)) + `}`
	ans := b.want(200, "POST", "", body)
	id, _ := ans["id"].(string)
	checkUnqueued(t, body, id, ans)
	if n := len(filesOf(t, ada, id)); n != 1 {
		t.Errorf("%d files", n)
	}
	if n := len(ticketFiles(t, ada)); n != 2 {
		t.Errorf("%d tickets, want the source and the new one", n)
	}
	repair()
	b.want(200, "POST", "/"+id+"/notes", `{"text":"send it"}`)
	if out, err := runAndSend(t, grace, "fetch"); err != nil {
		t.Fatalf("fetch: %v\n%s", err, out)
	}
	if out, err := runCLI(t, grace, "show", id); err != nil || !strings.Contains(out, "Follow-up: Source") {
		t.Errorf("grace lacks the new ticket: %v\n%s", err, out)
	}
}

// Tags are on the ticket before the tag list is written: a list that fails is a
// warning on a saved ticket, and pressing again adds nothing twice.
func TestWebTagWithABrokenTagListIsSavedWithAWarning(t *testing.T) {
	dir, s := lateBoard(t)
	b := hubOver(t, dir)
	id := b.create("One")
	// A refusal writes nothing.
	b.want(400, "POST", "/"+id+"/tags", `{"add":["a b!"]}`)
	if tags := b.load(id).Tags; len(tags) != 0 {
		t.Fatalf("a refused name left %v", tags)
	}
	blocked := blockTags(t, s)
	for range 2 {
		ans := b.want(200, "POST", "/"+id+"/tags", `{"add":["ui"]}`)
		text, _ := ans["not_queued"].(string)
		said, _ := ans["push_error"].(string)
		if !strings.HasPrefix(text, ticket.Handle(id)+" has its tags, but a later step failed") || !strings.HasPrefix(said, text) {
			t.Errorf("not_queued = %q beside push_error %q", text, said)
		}
		if tags := b.load(id).Tags; !slices.Equal(tags, []string{"ui"}) {
			t.Errorf("tags = %v", tags)
		}
	}
	if err := os.Remove(blocked); err != nil {
		t.Fatal(err)
	}
	b.want(200, "POST", "/"+id+"/tags", `{"remove":["ui"]}`)
	if ans := b.want(200, "POST", "/"+id+"/tags", `{"add":["ui"]}`); ans["not_queued"] != nil {
		t.Errorf("not_queued = %v", ans["not_queued"])
	}
	data, err := os.ReadFile(filepath.Join(dir, ticket.DirName, "tags"))
	if err != nil || !strings.Contains(string(data), "ui") {
		t.Errorf("tag list: %v\n%s", err, data)
	}
}

// staleAt is the page's recorder with the n-th freshness check failing: n=2 is
// a step after a first write.
type staleAt struct {
	*lateRecorder
	n, checks int
}

func (f *staleAt) Base(string, *ticket.Ticket) (*ticket.Ticket, error) {
	if f.checks++; f.checks == f.n {
		return nil, errors.New("late")
	}
	return nil, nil
}

func TestWebItemAndPatchWritesAreOneStep(t *testing.T) {
	ada, _ := twoBoards(t)
	t.Setenv("JAIRA_USER", "ada")
	b := hubOver(t, ada)
	goal, done := "the goal", "done"
	writes := []struct {
		what, mark string
		do         func(*webSource, string) error
	}{
		{"add items", "third", func(w *webSource, id string) error {
			_, err := w.AddItems(id, web.ItemsAdd{Section: "dod", Items: []string{"third"}})
			return err
		}},
		{"tick item", "seen", func(w *webSource, id string) error {
			_, err := w.SetItem(id, 1, web.ItemEdit{Section: "dod", State: &done, Proof: "seen"})
			return err
		}},
		{"patch", "the goal", func(w *webSource, id string) error {
			_, err := w.PatchTicket(id, web.TicketPatch{Goal: &goal})
			return err
		}},
	}
	for _, c := range writes {
		for _, n := range []int{2, 1} {
			id := b.create(c.what)
			src, err := newWebSource(ada)
			if err != nil {
				t.Fatal(err)
			}
			src.s.Recorder = &staleAt{lateRecorder: src.late, n: n}
			read := func() string {
				data, err := os.ReadFile(b.load(id).Path)
				if err != nil {
					t.Fatal(err)
				}
				return string(data)
			}
			before := read()
			err = c.do(src, id)
			var rec *web.RecordedError
			failed := err != nil && !errors.As(err, &rec)
			if n == 2 {
				if failed || !strings.Contains(read(), c.mark) {
					t.Errorf("%s: err = %v\n%s", c.what, err, read())
				}
				continue
			}
			if !failed || read() != before {
				t.Errorf("%s: err = %v, file changed = %v", c.what, err, read() != before)
			}
			if err := c.do(src, id); err != nil && !errors.As(err, &rec) || strings.Count(read(), c.mark) != 1 {
				t.Errorf("%s again: err = %v\n%s", c.what, err, read())
			}
		}
	}
}

// waitsAs brings the ticket into state on ada's board: her goal edit merged into
// a teammate's write ("merged") or held against it ("held").
func waitsAs(t *testing.T, b *writeBoard, grace, id, state string) {
	t.Helper()
	jsonOf(t, grace, "pull", id)
	field := map[string]string{"merged": "context", "held": "goal"}[state]
	say(t, grace, "set", id, field+"=TEAM")
	if state == "held" {
		b.want(200, "PATCH", "/"+id, `{"goal":"MINE"}`)
	} else {
		// On the local ref it would be merged and sent in one go.
		bare := strings.TrimSpace(gitOut(t, b.dir, "remote", "get-url", "origin"))
		gitRun(t, b.dir, "remote", "set-url", "origin", "http://127.0.0.1:1/none")
		b.want(200, "PATCH", "/"+id, `{"goal":"MINE"}`)
		offChain(t, b.dir, id)
		gitRun(t, b.dir, "remote", "set-url", "origin", bare)
		say(t, b.dir, "fetch")
	}
	s, err := ticket.At(b.dir)
	if err != nil {
		t.Fatal(err)
	}
	e, ok := outbox.At(s).Pending(id)
	if !ok || (state == "merged") != (e.Merged && len(e.Held()) == 0) || (state == "held") != (len(e.Held()) > 0) {
		t.Fatalf("%s: waiting entry = %+v, %v", state, e, ok)
	}
}

// A write whose text is saved and cannot be queued is answered as made, also
// over a ticket whose waiting write was merged or is held: the first such write
// moves the file's stamp on, and the next one must not take that for a
// stranger's.
func TestWebUnqueuedWriteOverAMergedOrHeldEntry(t *testing.T) {
	writes := []struct{ what, method, path, body string }{
		{"edit", "PATCH", "", `{"context":"again"}`},
		{"tick", "PATCH", "/dod/1", `{"section":"dod","state":"done","proof":"seen"}`},
		{"archive", "POST", "/archive", ""},
		{"logbook", "POST", "/logbook", ""},
		{"reject", "POST", "/reject", `{"why":"not worth it"}`},
		{"move", "POST", "/move", `{"to":"todo"}`},
	}
	for _, state := range []string{"merged", "held"} {
		for _, sub := range []string{"", "tickets"} {
			t.Run(state+"/outbox/"+sub, func(t *testing.T) {
				t.Setenv("JAIRA_USER", "ada")
				ada, grace := twoBoards(t)
				keepDone(t, ada, 10)
				b := hubOver(t, ada)
				ids := make([]string, len(writes))
				for i, w := range writes {
					ids[i] = b.create(w.what)
					if w.what == "logbook" {
						b.want(200, "POST", "/"+ids[i]+"/move", `{"to":"done","force":true}`)
					}
					waitsAs(t, b, grace, ids[i], state)
				}
				denyQueue(t, ada, sub)
				for i, w := range writes {
					checkUnqueued(t, w.what+": first", ids[i], b.want(200, "PATCH", "/"+ids[i], `{"goal":"saved"}`))
				}
				// A new 'jaira web' and a 'jaira pull' in between change nothing.
				b = hubOver(t, ada)
				for i, w := range writes {
					_, _ = runCLI(t, ada, "pull", ids[i]) // may refuse: a write is unsent
					if got := b.load(ids[i]).Goal; got != "saved" {
						t.Errorf("%s: goal after pull = %q", w.what, got)
					}
					checkUnqueued(t, w.what, ids[i], b.want(200, w.method, "/"+ids[i]+w.path, w.body))
				}
			})
		}
	}
}

// The warning of a write that could not be queued, followed to the end: change
// the ticket once more, and take ours if it is held, which it can be although
// nobody else wrote. For a filed ticket: restore, pull, file it again.
func TestWebNotQueuedAdviceOverAWaitingEntry(t *testing.T) {
	for _, state := range []string{"nothing", "merged", "held"} {
		for _, what := range []string{"note", "reject"} {
			if state == "nothing" && what == "reject" {
				continue // TestWebUnqueuedTicketWriteReachesTheOtherCloneAsAdvised
			}
			t.Run(state+"/"+what, func(t *testing.T) {
				t.Setenv("JAIRA_USER", "ada")
				ada, grace := twoBoards(t)
				b := hubOver(t, ada)
				id := b.create("One")
				if state != "nothing" {
					waitsAs(t, b, grace, id, state)
				}
				repair := denyQueue(t, ada, "")
				method, path, body := "PATCH", "", `{"goal":"the new goal"}`
				if what == "reject" {
					method, path, body = "POST", "/reject", `{"why":"superseded by events"}`
				}
				ans := b.want(200, method, "/"+id+path, body)
				checkUnqueued(t, what, id, ans)
				repair()
				time.Sleep(1100 * time.Millisecond) // the stamp has second resolution: equal stamps hide a held write
				want := "superseded by events"
				if what == "note" {
					text := fmt.Sprint(ans["not_queued"])
					if !strings.Contains(text, "that queues all of it. It is then sent or held, and it can be held although nobody else wrote.") {
						t.Errorf("not_queued = %q", text)
					}
					ans = b.want(200, "POST", "/"+id+"/notes", `{"text":"one more"}`)
					held := strings.Contains(fmt.Sprint(ans["push_error"]), "held")
					if state == "nothing" && !held {
						t.Errorf("push_error = %v; the text says it can be held", ans["push_error"])
					}
					if held {
						say(t, ada, "resolve", id, "--take-ours")
					}
					want = "one more"
				} else {
					b.want(200, "POST", "/"+id+"/restore", "")
					ans = b.want(200, "POST", "/"+id+"/reject", `{"why":"superseded by events"}`)
					// Still held: the held line's own steps lead on.
					if said := fmt.Sprint(ans["push_error"]); state == "held" {
						if !strings.Contains(said, "is held") {
							t.Errorf("push_error = %q", said)
						}
						b.want(200, "POST", "/"+id+"/restore", "")
						say(t, ada, "resolve", id, "--take-ours")
						b.want(200, "POST", "/"+id+"/reject", `{"why":"superseded by events"}`)
					}
				}
				// A push that found the ref moved only merged: the next one sends.
				b.create("Next send")
				if what == "note" {
					say(t, grace, "fetch")
					out := say(t, grace, "show", id)
					if !strings.Contains(out, "the new goal") || !strings.Contains(out, want) {
						t.Errorf("grace lacks the edit:\n%s", out)
					}
				} else if got := remoteTicket(t, grace, id); got.Rejected.Why != want {
					t.Errorf("the ref holds no rejection: %+v", got)
				}
			})
		}
	}
}
