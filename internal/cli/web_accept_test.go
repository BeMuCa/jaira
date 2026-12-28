package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/gate"
	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

var places = []string{"ref", "behind", "file"}

// server is a clone that stands for the server's merges: what it pushes, ada's
// checkout has not fetched. It starts at the commit ada pushed as main.
func (d *decidable) server() string {
	d.t.Helper()
	gitRun(d.t, d.ada, "commit", "--quiet", "--allow-empty", "-m", "base")
	gitRun(d.t, d.ada, "push", "--quiet", "origin", "HEAD:refs/heads/main")
	dir := filepath.Join(d.t.TempDir(), "server")
	gitRun(d.t, d.ada, "clone", "--quiet", "--no-checkout", d.bare, dir)
	gitRun(d.t, dir, "config", "user.name", "server")
	gitRun(d.t, dir, "config", "user.email", "server@example.test")
	gitRun(d.t, dir, "checkout", "--quiet", "-b", "main", "origin/main")
	return dir
}

// commitFile commits content as code.go in dir and returns the sha.
func commitFile(t *testing.T, dir, content, message string) string {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "code.go"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, dir, "add", "code.go")
	gitRun(t, dir, "commit", "--quiet", "-m", message)
	return strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
}

// checkout is what of ada's checkout a press must not change.
func (d *decidable) checkout() string {
	return gitOut(d.t, d.ada, "for-each-ref", "refs/heads", "refs/tags") + gitOut(d.t, d.ada, "rev-parse", "HEAD") +
		gitOut(d.t, d.ada, "status", "--porcelain", "--", ".", ":(exclude).jaira")
}

// held is the ticket as the remote and ada's disk hold it.
func (d *decidable) held() string {
	out := d.sha()
	for _, f := range ticketFiles(d.t, d.ada) {
		raw, _ := os.ReadFile(f)
		out += f + "\n" + string(raw)
	}
	return out
}

// Work merged on the server only: the press fetches, records the commits and
// leaves the checkout alone. On no branch at all it stays refused.
func TestWebAcceptFindsCommitsOnTheRemote(t *testing.T) {
	for _, place := range places {
		t.Run(place, func(t *testing.T) {
			d := newDecidable(t, place, "signoff", "ada", false)
			server := d.server()
			path, body := d.decision("accept")
			before := d.held()
			ans := d.b.want(409, "POST", path, body)
			if said := fmt.Sprint(ans["refused"]); !strings.Contains(said, "needs_commits") || !strings.Contains(said, "push its branch") || d.held() != before {
				t.Fatalf("on no branch: %v", said)
			}

			sha := commitFile(t, server, "package x\n", "feat("+d.h+"): work")
			gitRun(t, server, "push", "--quiet", "origin", "HEAD:refs/heads/story")
			was := d.checkout()
			path, body = d.decision("accept")
			ans = d.b.want(200, "POST", path, body)
			got := d.shown()
			if got["status"] != "done" || !strings.Contains(fmt.Sprint(got["commits"]), sha) || ans["fetch_error"] != nil {
				t.Errorf("status %v, commits %v, want %s; fetch_error %v", got["status"], got["commits"], sha, ans["fetch_error"])
			}
			if d.checkout() != was {
				t.Errorf("the checkout changed:\n%s\nwas:\n%s", d.checkout(), was)
			}
		})
	}
}

// Whether the press fetches is read off the ticket the move is judged on: a
// file older than its ref may name the target lane already, and then pushed
// code nobody hunted would pass on the branches fetched last.
func TestWebFetchReadsTheTicketTheMoveJudges(t *testing.T) {
	for _, stale := range []string{"signoff", "backlog"} {
		t.Run("file says "+stale, func(t *testing.T) {
			d := newDecidable(t, "behind", "in-progress", "ada", false)
			if out, err := runCLI(t, d.ada, "lanes", "add", "testing"); err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			server := d.server()
			commitFile(t, server, "package x\n", "feat("+d.h+"): work")
			gitRun(t, server, "push", "--quiet", "origin", "HEAD:refs/heads/story")
			old := regexp.MustCompile(`(?m)^status: .*$`).ReplaceAll(d.old, []byte("status: "+stale))
			if err := os.WriteFile(d.path, old, 0o644); err != nil {
				t.Fatal(err)
			}
			ans := d.b.want(409, "POST", "/"+d.id+"/move", `{"to":"signoff","from":"in-progress","shown":"","version":`+quote(d.shown()["version"].(string))+`}`)
			if said := fmt.Sprint(ans["refused"]); !strings.Contains(said, "needs_bughunt") {
				t.Error(said)
			}
		})
	}
}

// The list read off the remote branches: no snapshot commit, no commit scoped
// to other tickets, one of a rebased patch's copies.
func TestWebAcceptCommitListFromTheRemote(t *testing.T) {
	d := newDecidable(t, "ref", "signoff", "ada", false)
	server := d.server()
	work := commitFile(t, server, "package x\n", "feat("+d.h+"): work")
	gitRun(t, server, "push", "--quiet", "origin", "HEAD:refs/heads/story")
	gitRun(t, server, "checkout", "--quiet", "-b", "other", "origin/main")
	gitRun(t, server, "commit", "--quiet", "--allow-empty", "-m", "moved on")
	gitRun(t, server, "cherry-pick", work)
	copied := strings.TrimSpace(gitOut(t, server, "rev-parse", "HEAD"))
	gitRun(t, server, "commit", "--quiet", "--allow-empty", "-m", "fix(ZZZZZZ): follow-up of "+d.h)
	stranger := strings.TrimSpace(gitOut(t, server, "rev-parse", "HEAD"))
	gitRun(t, server, "push", "--quiet", "origin", "HEAD:refs/heads/rebased")
	// Another machine's snapshot branch, under a name this one does not know.
	gitRun(t, server, "commit", "--quiet", "--allow-empty", "-m", "board: 1 ticket(s), +1\n\nadded   "+d.id)
	snapshot := strings.TrimSpace(gitOut(t, server, "rev-parse", "HEAD"))
	gitRun(t, server, "push", "--quiet", "origin", "HEAD:refs/heads/team/board")

	path, body := d.decision("accept")
	d.b.want(200, "POST", path, body)
	got := fmt.Sprint(d.shown()["commits"])
	if strings.Contains(got, work) == strings.Contains(got, copied) {
		t.Errorf("want one of the copies %s, %s in %s", work, copied, got)
	}
	for name, sha := range map[string]string{"another ticket's": stranger, "snapshot": snapshot} {
		if strings.Contains(got, sha) {
			t.Errorf("%s commit %s in %s", name, sha, got)
		}
	}
}

// A fetch that never returns holds a press for the wait only, and the next
// press starts no second one.
func TestWebAcceptWithAFetchThatNeverReturns(t *testing.T) {
	for _, place := range places {
		t.Run(place, func(t *testing.T) {
			d := newDecidable(t, place, "signoff", "ada", true)
			version := d.shown()["version"].(string)
			w := webSrc(t, d.ada)
			var started atomic.Int32
			release := make(chan struct{})
			t.Cleanup(func() { close(release) })
			w.fetchBranches = func(context.Context, string) error { started.Add(1); <-release; return nil }
			w.fetchWait = 20 * time.Millisecond
			before := d.held()
			// An open criterion keeps the ticket here, so it can be pressed again.
			press := func() (web.MoveNotes, error) {
				return w.Move(d.id, web.MoveInput{To: "done", From: "signoff", Version: version})
			}
			if place != "file" {
				for range 2 {
					if _, err := press(); err == nil || !strings.Contains(err.Error(), "nothing was written") || !strings.Contains(err.Error(), "no answer") {
						t.Errorf("err %v", err)
					}
				}
				if d.held() != before {
					t.Error("something was written")
				}
			} else {
				notes, err := press()
				if err != nil || !strings.Contains(notes.FetchError, "no answer") {
					t.Errorf("notes %+v, err %v", notes, err)
				}
				_, _ = press()
			}
			if n := started.Load(); n != 1 {
				t.Errorf("%d fetches", n)
			}
		})
	}
}

// A fetch past its deadline is ended and the next press starts a new one.
func TestWebAcceptStartsAnotherFetchAfterTheDeadline(t *testing.T) {
	d := newDecidable(t, "ref", "signoff", "ada", true)
	version := d.shown()["version"].(string)
	w := webSrc(t, d.ada)
	var started atomic.Int32
	ended := make(chan struct{}, 2)
	w.fetchBranches = func(ctx context.Context, _ string) error {
		started.Add(1)
		<-ctx.Done()
		ended <- struct{}{}
		return ctx.Err()
	}
	w.fetchWait, w.fetchDeadline = 20*time.Millisecond, 100*time.Millisecond
	press := func() {
		_, _ = w.Move(d.id, web.MoveInput{To: "done", From: "signoff", Version: version})
	}
	for i := range 2 {
		press()
		select {
		case <-ended:
		case <-time.After(5 * time.Second):
			t.Fatalf("fetch %d was never ended", i+1)
		}
		w.fetchMu.Lock()
		done := w.fetching.done
		w.fetchMu.Unlock()
		<-done
	}
	if n := started.Load(); n != 2 {
		t.Errorf("%d fetches", n)
	}
}

// Offline a file is judged on what was fetched last and the answer says so; a
// ticket on its ref writes nothing.
func TestWebAcceptOffline(t *testing.T) {
	for _, place := range places {
		for _, commit := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/commit %v", place, commit), func(t *testing.T) {
				d := newDecidable(t, place, "signoff", "ada", commit)
				path, body := d.decision("accept")
				before := d.held()
				gitRun(t, d.ada, "remote", "set-url", "origin", d.bare+"-gone")
				code, ans := d.b.call("POST", path, body)
				said := fmt.Sprint(ans["error"], ans["refused"])
				switch {
				case place != "file":
					// Not current here: written on the ref or not at all.
					if code == 200 || !strings.Contains(said, "nothing was written") || d.held() != before {
						t.Errorf("%d %v", code, ans)
					}
				case commit:
					if code != 200 || ans["fetch_error"] == nil {
						t.Errorf("%d %v", code, ans)
					}
				default:
					if code != 409 || !strings.Contains(said, "what was fetched last") || d.held() != before {
						t.Errorf("%d %v", code, ans)
					}
				}
			})
		}
	}
}

// open adds two criteria a person has to confirm: 2 with a proof, 3 without,
// and a third, 4, that reads like 3. plan adds an open plan step too.
func (d *decidable) open(place string, plan bool) {
	d.t.Helper()
	dir := d.grace
	if place == "file" {
		dir = d.ada
	} else {
		d.t.Setenv("JAIRA_USER", "grace")
		defer d.t.Setenv("JAIRA_USER", "")
	}
	run := func(args ...string) {
		if out, err := runAndSend(d.t, dir, args...); err != nil {
			d.t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	// The assignee writes the criteria.
	run("set", d.id, "assignee="+map[bool]string{true: "ada", false: "grace"}[place == "file"])
	run("dod", d.id, "--add", "seen by a person: the dialog")
	run("dod", d.id, "--add", "same words")
	run("dod", d.id, "--add", "same words")
	run("dod", d.id, "2", "--doing", "--proof", "half seen")
	if plan {
		run("dod", d.id, "--add", "build it", "--plan")
	}
	if place != "file" {
		if out, err := runCLI(d.t, d.ada, "fetch"); err != nil {
			d.t.Fatalf("fetch: %v\n%s", err, out)
		}
	}
}

const (
	tick2 = `{"n":2,"text":"seen by a person: the dialog"}`
	tick3 = `{"n":3,"text":"same words"}`
	tick4 = `{"n":4,"text":"same words"}`
)

func (d *decidable) accept(version string, ticks ...string) (path, body string) {
	return "/" + d.id + "/move", `{"to":"done","from":"signoff","shown":"","version":` + quote(version) + `,"confirm":[` + strings.Join(ticks, ",") + `]}`
}

func TestWebAcceptConfirmsCriteria(t *testing.T) {
	for _, place := range places {
		t.Run(place, func(t *testing.T) {
			d := newDecidable(t, place, "signoff", "ada", true)
			d.open(place, false)
			path, body := d.accept(d.shown()["version"].(string), tick2, tick3, tick4)
			d.b.want(200, "POST", path, body)
			got := d.shown()
			if got["status"] != "done" {
				t.Fatalf("status %v", got["status"])
			}
			text := got["body"].(string)
			proof := `confirmed by ada in the web board on ` + time.Now().Format("2006-01-02")
			if n := strings.Count(text, proof); n != 3 || !strings.Contains(text, "half seen; "+proof) || strings.Contains(text, "- [ ] same words") {
				t.Errorf("%d proofs in\n%s", n, text)
			}
		})
	}
}

// Whatever refuses the press leaves every tick and proof as it was.
func TestWebAcceptRefusedTicksNothing(t *testing.T) {
	for _, place := range places {
		for _, c := range []struct {
			name         string
			commit, plan bool
			ticks        []string
			says         string
			meanwhile    func(d *decidable)
		}{
			{"an unticked criterion", true, false, []string{tick2, tick3}, "Accept dialog", nil},
			{"no commits", false, false, []string{tick2, tick3, tick4}, "needs_commits", nil},
			{"an open plan step", true, true, []string{tick2, tick3, tick4}, "plan_incomplete", nil},
			{"a reworded criterion", true, false, []string{`{"n":2,"text":"other words"}`, tick3, tick4}, "not as the page showed it", nil},
			{"a number twice", true, false, []string{tick2, tick3, tick3}, "not as the page showed it", nil},
			{"written meanwhile", true, false, []string{tick2, tick3, tick4}, "read it again", func(d *decidable) {
				dir := d.grace
				if len(ticketFiles(d.t, d.ada)) > 0 && d.path == "" {
					dir = d.ada
				}
				if out, err := runAndSend(d.t, dir, "note", d.id, "wait"); err != nil {
					d.t.Fatalf("%v\n%s", err, out)
				}
			}},
			{"a lost race", true, false, []string{tick2, tick3, tick4}, "read here", func(d *decidable) { denyPushes(d.t, d.ada) }},
			{"offline", false, false, []string{tick2, tick3, tick4}, "nothing was written", func(d *decidable) { gitRun(d.t, d.ada, "remote", "set-url", "origin", d.bare+"-gone") }},
		} {
			if c.name == "a lost race" && place == "file" {
				continue // a current file is written here and sent later
			}
			t.Run(place+"/"+c.name, func(t *testing.T) {
				d := newDecidable(t, place, "signoff", "ada", c.commit)
				d.open(place, c.plan)
				path, body := d.accept(d.shown()["version"].(string), c.ticks...)
				if c.meanwhile != nil {
					c.meanwhile(d)
				}
				before := d.held()
				code, ans := d.b.call("POST", path, body)
				said := fmt.Sprint(ans["error"], ans["refused"])
				if c.name == "offline" && place == "file" {
					c.says = "what was fetched last"
				}
				if code == 200 || !strings.Contains(said, c.says) {
					t.Errorf("%d %s; want %q", code, said, c.says)
				}
				if d.held() != before {
					t.Errorf("written:\n%s\nwas:\n%s", d.held(), before)
				}
			})
		}
	}
}

func TestWebAcceptTakesConfirmOnlyWithAVersionAndNoBulk(t *testing.T) {
	d := newDecidable(t, "file", "signoff", "ada", true)
	d.open("file", false)
	before := d.held()
	d.b.want(400, "POST", "/"+d.id+"/move", `{"to":"done","from":"signoff","confirm":[`+tick2+`]}`)
	d.b.want(400, "POST", "/"+d.id+"/move", `{"to":"in-progress","from":"signoff","note":"n","version":`+quote(d.shown()["version"].(string))+`,"confirm":[`+tick2+`]}`)
	if d.held() != before {
		t.Error("something was written")
	}
	if _, err := webSrc(t, d.ada).MoveMany([]string{d.id}, web.MoveInput{To: "done", Confirm: []web.Confirm{{N: 2}}}, nil, nil, nil); err == nil {
		t.Error("a bulk move took a confirm")
	}
}

func TestConfirmItemsKeepsCRLF(t *testing.T) {
	doc, err := ticket.ParseDoc([]byte("---\nid: 01M7WWZWSDHK37DGGHJFDF0YD6\nstatus: signoff\n---\r\n\r\n## Definition of Done\r\n\r\n- [ ] one\r\n  proof: old\r\n"))
	if err != nil {
		t.Fatal(err)
	}
	tk, err := ticket.Decode(doc, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := confirmItems(tk, []web.Confirm{{N: 1, Text: "one"}}, "ada", time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	want := "- [x] one\r\n  proof: old; confirmed by ada in the web board on 2026-12-27"
	if got := tk.Doc().Body(); !strings.Contains(got, want) {
		t.Errorf("%q", got)
	}
}

func codeSays(vs gate.Violations, code string) string {
	for _, v := range vs {
		if v.Code == code {
			return v.Message
		}
	}
	return ""
}

// A card of a ticket with no current file here is refused in the words of one
// with a file: the panel edits it, so no pull is named.
func TestWebRefusalsOfACardWithoutACurrentFile(t *testing.T) {
	tk := &ticket.Ticket{ID: "01M7WWZWSDHK37DGGHJFDF0YD6", Status: "in-progress"}
	const or = " — or, as the person deciding, pass --force"
	said := map[string]string{
		gate.CodeNotOwner:        "set the assignee in the panel, or " + pageForce,
		gate.CodeNeedsReason:     "give the reason when you move it, or set waiting-on in the panel",
		gate.CodeNeedsSignal:     "Add one in the panel, or " + pageForce,
		gate.CodeStepNotChosen:   "tick the option in the panel under Edit body",
		gate.CodeVerdictSendBack: pageForce,
		gate.CodeNeedsBughunt:    pageForce,
		gate.CodeHuntUncommitted: pageForce,
	}
	in := gate.Violations{
		{Code: gate.CodeNotOwner, Message: "x belongs to eve — ask them, take it over, or override with --force"},
		{Code: gate.CodeNeedsReason, Message: `lane "blocked" needs to know what x is waiting on: pass --reason "<what>"`},
		{Code: gate.CodeNeedsSignal, Message: "no definition-of-done checklist to satisfy. Add one to the body, or pass --force to override deliberately"},
		{Code: gate.CodeStepNotChosen, Message: "x. Skip to the next step, or tick the option with 'jaira dod DF0YD6 --option x'"},
		{Code: gate.CodeVerdictSendBack, Message: "x" + or},
		{Code: gate.CodeNeedsBughunt, Message: "x" + or},
		{Code: gate.CodeHuntUncommitted, Message: "x" + or},
	}
	for _, v := range pageWords(in, &lane.Set{}, tk, pageAt{onRef: true}) {
		if !strings.Contains(v.Message, said[v.Code]) || regexp.MustCompile(`'jaira |--(force|reason|option)`).MatchString(v.Message) {
			t.Errorf("%s: %s", v.Code, v.Message)
		}
	}
}

// Every step a refusal names in the panel is taken there on a card without a
// current file, through the request the panel sends, and the next press is no
// longer refused for it.
func TestWebRefusalPanelStepsWork(t *testing.T) {
	for _, place := range []string{"ref", "behind"} {
		t.Run(place, func(t *testing.T) {
			d := newDecidable(t, place, "in-progress", "grace", true)
			// edit is one request of the panel, on the version it shows.
			edit := func(method, path, body string) {
				t.Helper()
				if method == "PATCH" {
					body = `{"version":` + quote(d.shown()["version"].(string)) + `,` + body + `}`
				} else {
					body = `{` + body + `}`
				}
				d.b.want(200, method, "/"+d.id+path, body)
			}
			// press moves the card and returns what each refusal says, by code.
			press := func(to string) map[string]string {
				t.Helper()
				now := d.shown()
				code, ans := d.b.call("POST", "/"+d.id+"/move", `{"to":`+quote(to)+`,"from":`+quote(now["status"].(string))+`,"version":`+quote(now["version"].(string))+`}`)
				said := map[string]string{}
				if code == 200 {
					return said
				}
				list, _ := ans["refused"].([]any)
				if code != 409 || len(list) == 0 {
					t.Fatalf("%s: %d %v", to, code, ans)
				}
				for _, v := range list {
					m := v.(map[string]any)
					said[m["code"].(string)] = m["message"].(string)
					if strings.Contains(m["message"].(string), "jaira pull") {
						t.Errorf("names a pull: %v", m["message"])
					}
				}
				return said
			}
			// step presses, checks the words, takes the step and presses again.
			step := func(to, code, words string, take func()) {
				t.Helper()
				if got := press(to)[code]; !strings.Contains(got, words) {
					t.Fatalf("%s: want %q in %q", code, words, got)
				}
				take()
				if got, still := press(to)[code]; still {
					t.Fatalf("%s still refused: %s", code, got)
				}
			}
			body := func(change func(string) string) {
				t.Helper()
				edit("PATCH", "", `"body":`+quote(change(d.shown()["body"].(string))))
			}

			edit("PATCH", "/dod/1", `"state":"todo"`)
			edit("POST", "/dod", `"section":"plan","items":["a step"]`)
			step("done", gate.CodeNotOwner, "set the assignee in the panel", func() { edit("PATCH", "", `"assignee":"ada"`) })
			step("done", gate.CodeNeedsSignal, "Tick it in the panel", func() { edit("PATCH", "/dod/1", `"state":"done"`) })
			body(func(b string) string {
				return regexp.MustCompile(`(?ms)^## Definition of [Dd]one\n.*?(^## |\z)`).ReplaceAllString(b, "${1}")
			})
			step("done", gate.CodeNeedsSignal, "Add one in the panel", func() {
				edit("POST", "/dod", `"items":["another"]`)
				edit("PATCH", "/dod/1", `"state":"done"`)
			})
			// Last of the refusals of done: the press after it moves the card.
			step("done", gate.CodePlanIncomplete, "tick the step in the panel", func() { edit("PATCH", "/dod/1", `"section":"plan","state":"done"`) })
			step("blocked", gate.CodeNeedsReason, "set waiting-on in the panel", func() { edit("PATCH", "", `"waiting_on":"a key"`) })
			step("pre-process", gate.CodeStepNotChosen, "tick the option in the panel under Edit body", func() {
				body(func(b string) string { return strings.Replace(b, "- [ ] planning", "- [x] planning", 1) })
			})
			d.untouched()
		})
		// Work committed without the handle: the named override moves the card.
		t.Run(place+" without commits", func(t *testing.T) {
			d := newDecidable(t, place, "signoff", "ada", false)
			press := func(more string) (int, map[string]any) {
				now := d.shown()
				return d.b.call("POST", "/"+d.id+"/move", `{"to":"done","from":"signoff","version":`+quote(now["version"].(string))+more+`}`)
			}
			code, ans := press("")
			if said := fmt.Sprint(ans["refused"]); code != 409 || !strings.Contains(said, pageForce+"; no commits are recorded then") {
				t.Fatalf("%d %s", code, said)
			}
			if code, ans = press(`,"force":true`); code != 200 {
				t.Fatalf("Move anyway: %d %v", code, ans)
			}
			if now := d.shown(); now["status"] != "done" || len(fmt.Sprint(now["commits"])) > len("<nil>") {
				t.Errorf("status %v, commits %v", now["status"], now["commits"])
			}
			d.untouched()
		})
	}
}

// A blocked card on its ref takes the reason with the move, as the words say.
func TestWebRefusedCardWithoutACurrentFileTakesTheReason(t *testing.T) {
	d := newDecidable(t, "ref", "in-progress", "ada", false)
	press := func(more string) (int, map[string]any) {
		return d.b.call("POST", "/"+d.id+"/move", `{"to":"blocked","from":"in-progress","version":`+quote(d.shown()["version"].(string))+more+`}`)
	}
	code, ans := press("")
	if said := fmt.Sprint(ans["refused"]); code != 409 || !strings.Contains(said, "give the reason when you move it") || strings.Contains(said, "jaira pull") {
		t.Fatalf("%d %s", code, said)
	}
	if code, ans = press(`,"reason":"a key"`); code != 200 {
		t.Fatalf("%d %v", code, ans)
	}
	d.untouched()
}

// What a refusal still names a pull for does need one, and works after it: a
// ticket only on its ref that somebody else holds takes --steal, a file older
// than the ref a plain pull.
func TestWebRefusalPullStepsWork(t *testing.T) {
	for place, steps := range map[string][]string{"ref": {"pull", "--steal"}, "behind": {"pull"}} {
		t.Run(place, func(t *testing.T) {
			d := newDecidable(t, place, "signoff", "grace", false)
			add := []string{"dod", d.id, "--add", "another"}
			if out, err := runAndSend(t, d.ada, add...); err == nil {
				t.Fatalf("dod without a pull: %s", out)
			}
			if out, err := runAndSend(t, d.ada, "pull", d.id); (err == nil) != (place == "behind") {
				t.Fatalf("plain pull: %v\n%s", err, out)
			}
			for _, args := range [][]string{append(steps, d.id), add} {
				if out, err := runAndSend(t, d.ada, args...); err != nil {
					t.Fatalf("%v: %v\n%s", args, err, out)
				}
			}
		})
	}
}

// Every refusal of a move says what the page can do. A new gate code needs a row.
func TestWebRefusalsNameThePage(t *testing.T) {
	ada, _ := twoBoards(t)
	id := createTicket(t, ada, "Refused")
	w := webSrc(t, ada)
	filed, err := w.s.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	env, err := w.moveGateEnv(filed)
	if err != nil {
		t.Fatal(err)
	}
	// The default board's lanes, with one that owes a hunt and one that is opted into.
	lanes := env.Lanes
	get := func(id string) *lane.Lane {
		l, ok := lanes.Get(id)
		if !ok {
			t.Fatalf("no lane %q among %v", id, lanes.IDs())
		}
		return l
	}
	get("review").OutputProduces = []string{"hunt-verdict"}
	get("brainstorm").RequiresOption = "brainstorm"
	open := []ticket.DoDItem{{Text: "c"}}
	gated := func(status, to string, tk ticket.Ticket, req gate.Request, hunt string) gate.Violations {
		tk.ID, tk.Status = "01M7WWZWSDHK37DGGHJFDF0YD6", status
		req.To = to
		return gate.CheckAdvance(gate.Env{
			Lanes:            lanes,
			CommitsElsewhere: func(*ticket.Ticket) []string { return []string{"feat/x"} },
			Hunt: func(*ticket.Ticket) gate.HuntReport {
				return gate.HuntReport{CodeChanged: true, State: hunt, At: "abc", Head: "def"}
			},
		}, &tk, req)
	}
	var all gate.Violations
	for _, vs := range []gate.Violations{
		gated("in-progress", "done", ticket.Ticket{Assignee: "eve", DoDItems: open, PlanItems: open}, gate.Request{}, ""),
		gated("signoff", "done", ticket.Ticket{DoDItems: open}, gate.Request{Interactive: true}, ""),
		gated("in-progress", "done", ticket.Ticket{}, gate.Request{}, ""),
		gated("in-progress", "blocked", ticket.Ticket{}, gate.Request{}, ""),
		gated("in-progress", "brainstorm", ticket.Ticket{}, gate.Request{}, ""),
		gated("in-progress", "signoff", ticket.Ticket{}, gate.Request{}, ""),
		gated("in-progress", "signoff", ticket.Ticket{}, gate.Request{}, "unknown"),
	} {
		all = append(all, vs...)
	}
	tk := &ticket.Ticket{ID: "01M7WWZWSDHK37DGGHJFDF0YD6", Status: "signoff"}
	// The one command each of these keeps is what the page cannot do.
	allowed := map[string]string{gate.CodeNeedsCommits: "'jaira set DF0YD6 commits=<sha>[,<sha>]'"}
	said := map[string]string{
		gate.CodeNotOwner:        "set the assignee in the panel",
		gate.CodeStepNotChosen:   "tick the option in the panel",
		gate.CodeNeedsReason:     "waiting-on in the panel",
		gate.CodeNeedsCommits:    "push that branch",
		gate.CodeNeedsSignal:     "Accept dialog",
		gate.CodePlanIncomplete:  "tick the step in the panel",
		gate.CodeNeedsBughunt:    "Move anyway",
		gate.CodeHuntUncommitted: "Move anyway",
	}
	seen := map[string]bool{}
	for _, v := range pageWords(all, lanes, tk, pageAt{}) {
		seen[v.Code] = true
		msg := strings.Replace(v.Message, allowed[v.Code], "", 1)
		if regexp.MustCompile(`'jaira |--(force|reason|done|option)`).MatchString(msg) {
			t.Errorf("%s names a command: %s", v.Code, v.Message)
		}
		want := said[v.Code]
		if strings.Contains(v.Message, "no definition-of-done checklist") {
			want = "Add one in the panel"
		}
		if want != "" && !strings.Contains(v.Message, want) {
			t.Errorf("%s: want %q in %s", v.Code, want, v.Message)
		}
	}
	for code := range said {
		if !seen[code] {
			t.Errorf("no violation %s was made", code)
		}
	}
	verdict := pageWords(gate.Violations{{Code: gate.CodeVerdictSendBack, Message: "x — or, as the person deciding, pass --force"}}, lanes, tk, pageAt{})
	if !strings.HasSuffix(verdict[0].Message, "press Move anyway") {
		t.Error(verdict[0].Message)
	}
	// Without a remote there is nothing to push.
	local := pageWords(gated("in-progress", "done", ticket.Ticket{}, gate.Request{}, ""), lanes, tk, pageAt{noRemote: true})
	if msg := codeSays(local, gate.CodeNeedsCommits); strings.Contains(msg, "push") || !strings.Contains(msg, "merge feat/x into the served checkout, or check it out in a worktree of the ticket") {
		t.Error(msg)
	}
	// 'jaira set' records no commit on a ticket with no current file.
	bare := pageWords(gated("in-progress", "done", ticket.Ticket{}, gate.Request{}, ""), lanes, tk, pageAt{onRef: true})
	if msg := codeSays(bare, gate.CodeNeedsSignal); !strings.Contains(msg, "Add one in the panel") {
		t.Error(msg)
	}
	if msg := codeSays(bare, gate.CodeNeedsCommits); strings.Contains(msg, "jaira") || !strings.Contains(msg, "then press again") || !strings.Contains(msg, pageForce) {
		t.Error(msg)
	}
	// A hunt owed elsewhere than the served checkout says where.
	for owed, want := range map[*gitrepo.Repo]string{
		{Dir: "/x", Revs: []string{"--remotes"}}: "push the hunted branch, then press again",
		{Dir: "/trees/own"}:                      "/trees/own",
	} {
		msg := codeSays(pageWords(gated("in-progress", "signoff", ticket.Ticket{}, gate.Request{}, "fail"), lanes, tk, pageAt{served: "/x", owed: owed}), gate.CodeNeedsBughunt)
		if !strings.Contains(msg, want) || strings.Index(msg, want) > strings.Index(msg, "Move anyway") {
			t.Errorf("want %q before Move anyway in %s", want, msg)
		}
	}
	// Codes the page shows as core/gate words them: no command in them, or one
	// only an agent meets (max_rounds: the page's move is a person's) or the
	// page cannot replace (a receipt).
	plain := []string{gate.CodeMissingField, gate.CodeBlocked, gate.CodeUnknownLane, gate.CodeNoSuchLane, gate.CodeMissingOutcome,
		gate.CodeNeedsQuestion, gate.CodeSelfBlock, gate.CodeWaitsOnPR, gate.CodeMissingProduces, gate.CodeNeedsHuman,
		gate.CodeNeedsReceipt, gate.CodeMaxRounds, gate.CodeVerdictSendBack, gate.CodeNeedsApproval}
	src, err := os.ReadFile("../../core/gate/gate.go")
	if err != nil {
		t.Fatal(err)
	}
	codes := regexp.MustCompile(`(?m)^\tCode\w+\s*= "(\w+)"`).FindAllStringSubmatch(string(src), -1)
	if len(codes) < 20 {
		t.Fatalf("read %d codes", len(codes))
	}
	for _, m := range codes {
		if said[m[1]] == "" && !slices.Contains(plain, m[1]) {
			t.Errorf("gate code %s has no row: say what the page does about it", m[1])
		}
	}
}
