package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// setLane puts a ticket in a lane without a move, to start a test where a move
// would be refused on the way.
func (b *writeBoard) setLane(id, lane string) {
	b.t.Helper()
	s, err := ticket.At(b.dir)
	if err != nil {
		b.t.Fatal(err)
	}
	if _, err := s.Mutate(id, func(t *ticket.Ticket) error { return t.Doc().SetScalar(ticket.FieldStatus, lane) }); err != nil {
		b.t.Fatal(err)
	}
}

func (b *writeBoard) load(id string) *ticket.Ticket {
	b.t.Helper()
	// With the refs behind it: a write leaves a file that is a copy as it is.
	tk, err := webSrc(b.t, b.dir).s.Load(id)
	if err != nil {
		b.t.Fatal(err)
	}
	return tk
}

// named is body with the version the panel shows, as the page sends it with
// everything that decides about a ticket.
func (b *writeBoard) named(id, body string) string {
	b.t.Helper()
	v := `"version":` + quote(b.want(200, "GET", "/"+id, "")["version"].(string))
	if body == "" {
		return "{" + v + "}"
	}
	return strings.TrimSuffix(body, "}") + "," + v + "}"
}

func needs(ans map[string]any) string { return fmt.Sprint(ans["needs"]) }

func TestWebMovesATicket(t *testing.T) {
	b := newWriteBoard(t)
	id := b.create("Drag me")
	ans := b.want(200, "POST", "/"+id+"/move", `{"to":"todo"}`)
	if ans["status"] != "todo" {
		t.Fatalf("moved = %v", ans["status"])
	}
	if got := jsonCLI(t, b.dir, "show", id); got["status"] != "todo" {
		t.Errorf("the CLI reads %v", got["status"])
	}
	// Moving to the lane it is in writes nothing at all.
	before, _ := os.ReadFile(b.load(id).Path)
	b.want(200, "POST", "/"+id+"/move", `{"to":"todo","question":"ignored","note":"ignored"}`)
	if after, _ := os.ReadFile(b.load(id).Path); string(after) != string(before) {
		t.Errorf("a move to the same lane rewrote the ticket:\n%s\n---\n%s", before, after)
	}
}

// A person's pull claims an unassigned ticket, as the terminal board does.
func TestWebMoveClaimsAnUnassignedTicket(t *testing.T) {
	b := newWriteBoard(t)
	id := b.want(200, "POST", "", `{`+b.follows()+`,"title":"Nobody's","goal":"g","context":"c","dod":["x"]}`)["id"].(string)
	b.want(200, "POST", "/"+id+"/move", `{"to":"todo"}`)
	if got := b.load(id).Assignee; got != "ada" {
		t.Errorf("assignee = %q; want the person who moved it", got)
	}
}

func TestWebMoveRefusalIsData(t *testing.T) {
	b := newWriteBoard(t)
	id := b.create("Needs asking")

	ans := b.want(409, "POST", "/"+id+"/move", `{"to":"human"}`)
	if needs(ans) != "[question]" || ans["force_allowed"] != true {
		t.Fatalf("refusal = %v", ans)
	}
	refused, _ := ans["refused"].([]any)
	if len(refused) == 0 || refused[0].(map[string]any)["code"] != "needs_question" {
		t.Errorf("refused = %v", ans["refused"])
	}
	if b.load(id).Status == "human" {
		t.Fatal("a refused move wrote the lane")
	}
	// What the person typed rides in the same request.
	ans = b.want(200, "POST", "/"+id+"/move", "{\"to\":\"human\",\"question\":\"which one?\\r\\nthis one?\"}")
	if ans["status"] != "human" || !strings.Contains(fmt.Sprint(ans["question"]), "which one?") {
		t.Errorf("moved = %v %v", ans["status"], ans["question"])
	}

	// force writes what the gate refused, as --force does.
	id2 := b.create("Forced")
	b.want(409, "POST", "/"+id2+"/move", `{"to":"human","force":false}`)
	if ans := b.want(200, "POST", "/"+id2+"/move", `{"to":"human","force":true}`); ans["status"] != "human" {
		t.Errorf("forced = %v", ans["status"])
	}

	// A parking lane asks for a reason.
	id3 := b.create("Parked")
	ans = b.want(409, "POST", "/"+id3+"/move", `{"to":"blocked"}`)
	if needs(ans) != "[reason]" {
		t.Errorf("needs = %v", ans["needs"])
	}
	ans = b.want(200, "POST", "/"+id3+"/move", `{"to":"blocked","reason":"waits for the vendor"}`)
	if ans["status"] != "blocked" || ans["blocked_reason"] != "waits for the vendor" {
		t.Errorf("parked = %v %v", ans["status"], ans["blocked_reason"])
	}

	// The outcome a lane produces rides in the move out of it.
	id4 := b.create("Worked")
	b.want(200, "POST", "/"+id4+"/move", `{"to":"in-progress"}`)
	ans = b.want(409, "POST", "/"+id4+"/move", `{"to":"review"}`)
	if needs(ans) != "[what why resolves]" {
		t.Errorf("needs = %v", ans["needs"])
	}
	ans = b.want(200, "POST", "/"+id4+"/move", `{"to":"review","what":"did it","why":"asked","resolves":"the ticket"}`)
	if ans["status"] != "review" {
		t.Errorf("moved = %v", ans["status"])
	}
}

func TestWebMoveOutOfAPersonsLaneNeedsANote(t *testing.T) {
	b := newWriteBoard(t)
	id := b.create("Sent back")
	b.setLane(id, "signoff")
	for _, body := range []string{`{"to":"in-progress"}`, `{"to":"in-progress","force":true}`, `{"to":"in-progress","note":"  "}`} {
		ans := b.want(409, "POST", "/"+id+"/move", body)
		if needs(ans) != "[note]" || ans["force_allowed"] != false {
			t.Errorf("%s: refusal = %v", body, ans)
		}
	}
	if b.load(id).Status != "signoff" {
		t.Fatal("the refused send-back moved the ticket")
	}
	ans := b.want(200, "POST", "/"+id+"/move", `{"to":"in-progress","note":"tests are still red"}`)
	raw, _ := os.ReadFile(b.load(id).Path)
	notes := string(raw)
	if ans["status"] != "in-progress" || !strings.Contains(notes, "sent back to in-progress from signoff: tests are still red") {
		t.Errorf("sent back = %v %s", ans["status"], notes)
	}
	if got := b.load(id); got.BackBy != ticket.BackByPerson || got.BackFrom != "signoff" {
		t.Errorf("back = %q by %q", got.BackFrom, got.BackBy)
	}
}

// signoffReady puts a ticket in signoff with everything the accept needs.
func (b *writeBoard) signoffReady(title string) string {
	b.t.Helper()
	id := b.create(title)
	b.setLane(id, "signoff")
	for _, n := range []string{"1", "2"} {
		b.want(200, "PATCH", "/"+id+"/dod/"+n, `{"state":"done","proof":"a test"}`)
	}
	b.want(200, "PATCH", "/"+id, `{"goal":"g"}`)
	if out, err := runCLI(b.t, b.dir, "set", id, "commits=abc1234", "outcome-what=w", "outcome-why=y", "outcome-resolves=r"); err != nil {
		b.t.Fatalf("set: %v\n%s", err, out)
	}
	return id
}

// Signoff into done is the board's accept: a person's key, no note.
func TestWebAcceptsFromSignoff(t *testing.T) {
	b := newWriteBoard(t)
	id := b.signoffReady("Accept me")
	ans := b.want(200, "POST", "/"+id+"/move", `{"to":"done"}`)
	if ans["status"] != "done" {
		t.Errorf("accepted = %v", ans["status"])
	}
}

// Pins a decision: the page cannot tell a person from another local process,
// so a bare JSON POST to loopback (webDo sends no Origin, as curl does)
// accepts signoff into done. The spec makes a web
// write a person's write; changing that is a decision, not a fix.
func TestWebAcceptIsAnyLocalRequests(t *testing.T) {
	b := newWriteBoard(t)
	id := b.signoffReady("Accepted by curl")
	w := webDo(t, b.h, "POST", b.base+"/"+id+"/move", `{"to":"done"}`)
	if w.Code != 200 {
		t.Fatalf("accept = %d %s", w.Code, w.Body)
	}
	if got := b.load(id).Status; got != "done" {
		t.Errorf("the accept left the ticket in %q", got)
	}
}

// What a landed move has to say - what force overrode, a definition of done
// nobody ticked - comes back with it, as 'jaira move --json' reports it.
func TestWebMoveAnswerCarriesOverrodeAndDoDUnticked(t *testing.T) {
	b := newWriteBoard(t)
	id := b.create("Forced out")
	if ans := b.want(200, "POST", "/"+id+"/move", `{"to":"human","force":true}`); fmt.Sprint(ans["overrode"]) == "<nil>" {
		t.Errorf("a forced move does not say what it overrode: %v", ans)
	}
	id2 := b.create("Unticked")
	b.want(200, "POST", "/"+id2+"/move", `{"to":"in-progress"}`)
	ans := b.want(200, "POST", "/"+id2+"/move", `{"to":"review","what":"w","why":"y","resolves":"r"}`)
	if ans["dod_unticked"] != float64(2) {
		t.Errorf("dod_unticked = %v, want 2", ans["dod_unticked"])
	}
	id3 := b.create("Clean")
	if ans := b.want(200, "POST", "/"+id3+"/move", `{"to":"todo"}`); ans["overrode"] != nil || ans["dod_unticked"] != nil || ans["trim_error"] != nil {
		t.Errorf("a plain move carries notes: %v", ans)
	}
}

// A lane's trim that fails after the move landed is reported with the move,
// single and bulk, not swallowed.
func TestWebMoveReportsAFailedTrim(t *testing.T) {
	for _, bulk := range []bool{false, true} {
		dir, s, _, mover := holdsFixture(t, 10)
		b := hubOver(t, dir)
		// One unreadable ticket makes the trim abort.
		if err := os.WriteFile(filepath.Join(s.TicketsDir(), "broken.md"), []byte("not frontmatter at all"), 0o644); err != nil {
			t.Fatal(err)
		}
		var ans map[string]any
		if bulk {
			ans = b.want(200, "POST", "/move", `{"ids":["`+mover.ID+`"],"to":"done","force":true}`)
			ans = ans["results"].([]any)[0].(map[string]any)
		} else {
			ans = b.want(200, "POST", "/"+mover.ID+"/move", `{"to":"done","force":true}`)
		}
		if msg, _ := ans["trim_error"].(string); msg == "" {
			t.Errorf("bulk=%v: the failed trim is not reported: %v", bulk, ans)
		}
		if b.load(mover.ID).Status != "done" {
			t.Errorf("bulk=%v: the move did not land", bulk)
		}
	}
}

func TestWebMoveRefusesWhatCannotBeForced(t *testing.T) {
	b := newWriteBoard(t)
	id := b.create("Odd requests")
	for _, body := range []string{
		`{}`, `{"to":""}`, `{"to":"nowhere"}`, `{"to":"nowhere","force":true}`,
		`{"to":"todo","nope":1}`, `{"to":"todo","question":"a\u0000b"}`, `{"to":"todo","note":"x\u001b[2J"}`,
		"{\"to\":\"todo\",\"note\":\"first\u0007 forged\"}",
	} {
		b.want(400, "POST", "/"+id+"/move", body)
	}
	if got := b.load(id).Status; got != "backlog" {
		t.Errorf("status = %q after refused requests", got)
	}
	b.want(404, "POST", "/NOSUCH/move", `{"to":"todo"}`)
}

func TestWebBulkMove(t *testing.T) {
	b := newWriteBoard(t)
	ok1, ok2 := b.create("One"), b.create("Two")
	needsQ := b.create("Three")
	body := func(ids []string, rest string) string {
		return `{"ids":` + quote2(ids) + `,` + rest + `}`
	}

	b.want(400, "POST", "/move", `{"to":"todo"}`)
	b.want(400, "POST", "/move", `{"ids":[],"to":"todo"}`)
	b.want(400, "POST", "/move", `{"ids":["x"],"to":"todo","nope":1}`)

	ans := b.want(200, "POST", "/move", body([]string{ok1, "NOSUCH", ok1, ticket.Handle(ok1), ok2}, `"to":"todo"`))
	results := ans["results"].([]any)
	var got []string
	for _, r := range results {
		m := r.(map[string]any)
		got = append(got, fmt.Sprintf("%v:%v:%v", m["id"], m["moved"], m["status"]))
	}
	want := []string{ok1 + ":true:<nil>", "NOSUCH:false:404", ok2 + ":true:<nil>"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("results = %v; want %v", got, want)
	}
	if b.load(ok1).Status != "todo" || b.load(ok2).Status != "todo" {
		t.Error("the other tickets did not move")
	}

	// A refusal on one leaves the others moving, and says why.
	ans = b.want(200, "POST", "/move", body([]string{needsQ, ok1}, `"to":"human","question":""`))
	results = ans["results"].([]any)
	r0, r1 := results[0].(map[string]any), results[1].(map[string]any)
	ref, _ := r0["refusal"].(map[string]any)
	if r0["moved"] != false || r0["status"] != float64(409) || fmt.Sprint(ref["needs"]) != "[question]" {
		t.Errorf("refused = %v", r0)
	}
	if r1["moved"] != false || r1["refusal"] == nil {
		t.Errorf("both lack a question: %v", r1)
	}
	ans = b.want(200, "POST", "/move", body([]string{needsQ, ok1}, `"to":"human","question":"which?"`))
	for _, r := range ans["results"].([]any) {
		m := r.(map[string]any)
		tk, _ := m["ticket"].(map[string]any)
		if m["moved"] != true || tk["status"] != "human" {
			t.Errorf("moved with a question = %v", m)
		}
	}
	// Mixed: one in the lane already (unchanged), one moved, one unknown lane.
	ans = b.want(200, "POST", "/move", body([]string{ok1, ok2}, `"to":"human"`))
	r0 = ans["results"].([]any)[0].(map[string]any)
	if r0["unchanged"] != true || r0["moved"] != false {
		t.Errorf("same lane = %v", r0)
	}
	ans = b.want(200, "POST", "/move", body([]string{ok2}, `"to":"nowhere","force":true`))
	if r := ans["results"].([]any)[0].(map[string]any); r["status"] != float64(400) || r["moved"] != false {
		t.Errorf("unknown lane = %v", r)
	}
}

func quote2(ids []string) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = quote(id)
	}
	return "[" + strings.Join(parts, ",") + "]"
}

// The user's hook hears of a move from the page as it does of one from the CLI.
func TestWebMoveFiresTheMoveHook(t *testing.T) {
	b := newWriteBoard(t)
	heard := hookLog(t)
	id := b.create("Heard")
	other := b.create("Heard too")
	b.want(200, "POST", "/"+id+"/move", `{"to":"todo"}`)
	b.want(409, "POST", "/"+other+"/move", `{"to":"human"}`)
	b.want(200, "POST", "/move", `{"ids":["`+other+`"],"to":"todo"}`)
	want := "move " + id + " todo ada\nmove " + other + " todo ada\n"
	if got := heard(); got != want {
		t.Errorf("hook log = %q; want %q", got, want)
	}
}

// core/web recovers a handler panic and keeps serving, so a panic inside the
// locked part of a move must release the repo's write lock.
func TestWebMovePanicReleasesTheWriteLock(t *testing.T) {
	b := newWriteBoard(t)
	id := b.create("Panic")
	src, err := newWebSource(b.dir)
	if err != nil {
		t.Fatal(err)
	}
	src.beforeMove = func() { panic("boom") }
	for name, call := range map[string]func(){
		"Move":     func() { src.Move(id, web.MoveInput{To: "todo"}) },
		"MoveMany": func() { src.MoveMany([]string{id}, web.MoveInput{To: "todo"}, nil, nil, nil) },
	} {
		func() {
			defer func() { recover() }()
			call()
		}()
		if !src.mu.TryLock() {
			t.Fatalf("%s left the write lock held after a panic", name)
		}
		src.mu.Unlock()
	}
}

// A move says which tickets it could not queue, one ticket or several, moved or
// refused, and the lane's trim goes on past a ticket it could not queue.
func TestWebBulkMoveReportsWhatCouldNotBeQueued(t *testing.T) {
	ada, _ := twoBoards(t)
	t.Setenv("JAIRA_USER", "ada")
	keepDone(t, ada, 1)
	b := hubOver(t, ada)
	one, two, old := b.create("One"), b.create("Two"), b.create("Old")
	b.want(200, "POST", "/"+old+"/move", `{"to":"done","force":true}`)
	breakQueue(t, ada, "tickets")

	ans := b.want(200, "POST", "/move", `{"ids":["`+one+`","`+two+`"],"to":"todo"}`)
	checkUnqueued(t, "bulk", one, ans)
	for i, id := range []string{one, two} {
		r := ans["results"].([]any)[i].(map[string]any)
		text := fmt.Sprint(r["not_queued"])
		lost, _ := ans["unqueued"].(map[string]any)
		if r["moved"] != true || !strings.Contains(text, ticket.Handle(id)) || !strings.Contains(fmt.Sprint(ans["not_queued"]), text) || lost[id] != text || queuedIn(ans, id) {
			t.Errorf("result %d = %v", i, r)
		}
	}

	ans = b.want(200, "POST", "/move", `{"to":"human","note":"typed","question":"","version":{"`+one+`":`+quote(b.want(200, "GET", "/"+one, "")["version"].(string))+`},"ids":["`+one+`"]}`)
	r := ans["results"].([]any)[0].(map[string]any)
	if r["moved"] != false || r["refusal"] == nil {
		t.Errorf("want a refusal, got %v", r)
	}

	// A refused single move of a ticket whose file is a copy writes nothing, so
	// there is nothing it could not queue.
	ans = b.want(409, "POST", "/"+two+"/move", b.named(two, `{"to":"human","what":"typed"}`))
	lost, _ := ans["unqueued"].(map[string]any)
	if ans["refused"] == nil || lost[two] != nil || ans["not_queued"] != nil || queuedIn(ans, two) {
		t.Errorf("refused single move: %v; want the refusal alone", ans)
	}

	ans = b.want(200, "POST", "/"+two+"/move", b.named(two, `{"to":"done","force":true}`))
	text := fmt.Sprint(ans["not_queued"])
	lost, _ = ans["unqueued"].(map[string]any)
	if lost[two] == nil || lost[old] == nil {
		t.Errorf("full lane: unqueued = %v; want the moved and the filed ticket", lost)
	}
	if ans["trim_error"] != nil || !strings.Contains(text, ticket.Handle(two)) || !strings.Contains(text, ticket.Handle(old)) {
		t.Errorf("full lane: trim_error %v, not_queued %q", ans["trim_error"], text)
	}
	if got := fmt.Sprint(filesOf(t, ada, old)); got != "[logbook]" {
		t.Errorf("the oldest ticket is in %s, want logbook", got)
	}
}

// A lane saved in the web editor with 'receipt: required' holds its ticket
// against a web move until the receipt is written, as 'jaira move' does.
func TestWebMoveIsHeldByAMissingReceipt(t *testing.T) {
	b := newWriteBoard(t)
	src, err := newWebSource(b.dir)
	if err != nil {
		t.Fatal(err)
	}
	f, err := src.LaneFile("backlog")
	if err != nil {
		t.Fatal(err)
	}
	content := strings.Replace(f.Content, "---\n", "---\nreceipt: required\n", 1)
	if _, err := src.SaveLaneFile("backlog", web.LaneFileSave{Content: content, Version: f.Version}); err != nil {
		t.Fatal(err)
	}
	id := b.create("Send it once")
	ans := b.want(409, "POST", "/"+id+"/move", `{"to":"todo"}`)
	if !strings.Contains(fmt.Sprint(ans), "receipt") {
		t.Errorf("refusal does not name the receipt: %v", ans)
	}
}
