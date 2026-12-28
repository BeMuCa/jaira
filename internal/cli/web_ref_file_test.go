package cli

import (
	"bytes"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// filing is one press of Archive, File away or Delete: what the page sends,
// naming the version it shows.
type filing struct{ name, method, path, lane string }

var filings = []filing{
	{"archive", "POST", "/archive", "in-progress"},
	{"file away", "POST", "/logbook", "done"},
	{"delete", "DELETE", "", "in-progress"},
}

func (f filing) body(d *decidable, version string) string {
	if f.name == "delete" {
		return `{"confirm":` + quote(strings.ToLower(d.h)) + `,"version":` + quote(version) + `}`
	}
	return `{"version":` + quote(version) + `}`
}

// press is the press of the page as it stands now.
func (f filing) press(d *decidable) (int, map[string]any) {
	return d.b.call(f.method, "/"+d.id+f.path, f.body(d, d.shown()["version"].(string)))
}

// filed are the copies under .jaira/archive and .jaira/logbook.
func (d *decidable) filed() []string {
	d.t.Helper()
	all, _ := filepath.Glob(filepath.Join(d.ada, ".jaira", "archive", "*.md"))
	more, err := filepath.Glob(filepath.Join(d.ada, ".jaira", "logbook", "*", "*.md"))
	if err != nil {
		d.t.Fatal(err)
	}
	return append(all, more...)
}

// standing says whether the ticket's ref is still on the remote.
func (d *decidable) standing() bool {
	return gitOut(d.t, d.bare, "for-each-ref", gitref.RefName(d.id)) != ""
}

// kept are the texts in replaced/.
func (d *decidable) kept() []string {
	d.t.Helper()
	s, err := ticket.At(d.ada)
	if err != nil {
		d.t.Fatal(err)
	}
	files, _ := filepath.Glob(filepath.Join(s.StateDir(), "replaced", d.id+"-*.md"))
	var out []string
	for _, f := range files {
		b, _ := os.ReadFile(f)
		out = append(out, string(b))
	}
	return out
}

// gone says the old file left tickets/ and a copy of it lies in replaced/.
func (d *decidable) gone() {
	d.t.Helper()
	if files := ticketFiles(d.t, d.ada); len(files) != 0 {
		d.t.Errorf("ticket files %v", files)
	}
	if kept := d.kept(); d.path != "" && !slices.Contains(kept, string(d.old)) {
		d.t.Errorf("no copy of the old file among %q", kept)
	}
}

func TestWebFilesATicketWithoutACurrentFile(t *testing.T) {
	for _, place := range []string{"ref", "behind"} {
		for _, f := range filings[:2] {
			t.Run(place+"/"+f.name, func(t *testing.T) {
				d := newDecidable(t, place, f.lane, "grace", true)
				code, ans := f.press(d)
				if code != 200 {
					t.Fatalf("%d %v", code, ans)
				}
				d.gone()
				files := d.filed()
				if len(files) != 1 || !d.standing() {
					t.Fatalf("filed %v, ref standing %v", files, d.standing())
				}
				got, _ := os.ReadFile(files[0])
				if strings.TrimSpace(string(got)) != strings.TrimSpace(d.onRef()) {
					t.Errorf("the copy is not what the ref holds:\n%s\nref:\n%s", got, d.onRef())
				}
				if head := strings.TrimSpace(gitOut(t, d.ada, "rev-parse", "HEAD")); !strings.Contains(string(got), head) || !strings.Contains(string(got), "\nassignee: grace\n") {
					t.Errorf("commit %s or the assignee is missing:\n%s", head, got)
				}
				// A hand edit nobody sent is named, with where it went.
				if warned := fmt.Sprint(ans["not_queued"]); (place == "behind") != strings.Contains(warned, "replaced") {
					t.Errorf("warning %q", warned)
				}
				if code, _ := d.b.call("GET", "/"+d.id, ``); code != 200 {
					t.Errorf("the filed ticket is not shown: %d", code)
				}
			})
		}
		for _, c := range []struct {
			name, says string
			meanwhile  []string
		}{
			{"not in the last lane", "terminal lane", nil},
			{"open after-done step", "after-done", []string{"dod", "", "--after-done", "--add", "tell them"}},
		} {
			t.Run(place+"/file away/"+c.name, func(t *testing.T) {
				lane := "done"
				if c.meanwhile == nil {
					lane = "in-progress"
				}
				d := newDecidable(t, place, lane, "grace", true)
				if c.meanwhile != nil {
					c.meanwhile[1] = d.id
					t.Setenv("JAIRA_USER", "grace")
					if out, err := runAndSend(t, d.grace, c.meanwhile...); err != nil {
						t.Fatalf("%v\n%s", err, out)
					}
					t.Setenv("JAIRA_USER", "")
					if out, err := runCLI(t, d.ada, "fetch"); err != nil {
						t.Fatalf("%v\n%s", err, out)
					}
				}
				before := d.sha()
				code, ans := filings[1].press(d)
				if code != 409 || !strings.Contains(fmt.Sprint(ans["error"]), c.says) || d.sha() != before || len(d.filed()) != 0 {
					t.Errorf("%d %v, filed %v", code, ans["error"], d.filed())
				}
				// 'jaira dod' refuses on such a card: the page names the panel.
				if said := fmt.Sprint(ans["error"]); c.meanwhile != nil && (strings.Contains(said, "jaira ") || !strings.Contains(said, "in the panel")) {
					t.Errorf("words %q", said)
				}
				d.untouched()
			})
		}
	}
}

// A hand-named filed copy is not the ticket's: Restore of the card says so.
func TestWebRestoreOfAHandNamedCopy(t *testing.T) {
	d := newDecidable(t, "ref", "in-progress", "grace", false)
	if code, ans := filings[0].press(d); code != 200 {
		t.Fatalf("%d %v", code, ans)
	}
	hand := filepath.Join(d.ada, ".jaira", "archive", "by-hand.md")
	if err := os.Rename(d.filed()[0], hand); err != nil {
		t.Fatal(err)
	}
	code, ans := d.b.call("POST", "/"+d.id+"/restore", ``)
	if code != 409 || !strings.Contains(fmt.Sprint(ans["error"]), "is not filed away") {
		t.Errorf("%d %v", code, ans)
	}
	if _, err := os.Stat(hand); err != nil || len(ticketFiles(t, d.ada)) != 0 {
		t.Errorf("copy %v, ticket files %v", err, ticketFiles(t, d.ada))
	}
}

func TestWebDeleteKeepsAnOldFileWrittenDuringThePush(t *testing.T) {
	d := newDecidable(t, "behind", "in-progress", "grace", false)
	hook := "#!/bin/sh\necho 'late line' >> '" + d.path + "'\n"
	if err := os.WriteFile(filepath.Join(d.bare, "hooks", "pre-receive"), []byte(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	code, ans := filings[2].press(d)
	if said := fmt.Sprint(ans["error"]); code == 200 || !strings.Contains(said, "written to meanwhile") || !strings.Contains(said, d.path) {
		t.Errorf("%d %v", code, ans)
	}
	if got, err := os.ReadFile(d.path); err != nil || string(got) != string(d.old)+"late line\n" {
		t.Errorf("old file: %v\n%s", err, got)
	}
}

func TestWebDeletesATicketWithoutACurrentFile(t *testing.T) {
	for _, place := range []string{"ref", "behind"} {
		t.Run(place, func(t *testing.T) {
			d := newDecidable(t, place, "in-progress", "grace", false)
			last := strings.TrimSpace(d.onRef())
			code, ans := filings[2].press(d)
			if code != 200 {
				t.Fatalf("%d %v", code, ans)
			}
			d.gone()
			if d.standing() || len(d.filed()) != 0 {
				t.Errorf("ref standing %v, filed %v", d.standing(), d.filed())
			}
			if kept := d.kept(); !slices.ContainsFunc(kept, func(k string) bool { return strings.TrimSpace(k) == last }) {
				t.Errorf("no copy of the last text among %q", kept)
			}
			d.b.want(404, "GET", "/"+d.id, ``)
		})
		t.Run(place+"/wrong handle", func(t *testing.T) {
			d := newDecidable(t, place, "in-progress", "grace", false)
			before := d.sha()
			code, ans := d.b.call("DELETE", "/"+d.id, `{"confirm":"nope","version":`+quote(d.shown()["version"].(string))+`}`)
			if code != 409 || d.sha() != before {
				t.Errorf("%d %v", code, ans)
			}
			d.untouched()
		})
		t.Run(place+"/referenced by a ticket the fetch brings", func(t *testing.T) {
			d := newDecidable(t, place, "in-progress", "grace", false)
			version := d.shown()["version"].(string)
			t.Setenv("JAIRA_USER", "grace")
			other := createTicket(t, d.grace, "Waits")
			if out, err := runAndSend(t, d.grace, "pull", other, "--steal"); err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			if out, err := runAndSend(t, d.grace, "set", other, "blocked-by="+d.id); err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			t.Setenv("JAIRA_USER", "")
			before := d.sha()
			code, ans := d.b.call("DELETE", "/"+d.id, filings[2].body(d, version))
			if code != 409 || !strings.Contains(fmt.Sprint(ans["error"]), "still referenced") || d.sha() != before {
				t.Errorf("%d %v", code, ans)
			}
			d.untouched()
		})
	}
}

// The three name what the person was shown: a ticket that changed since, also
// one not fetched yet, is left alone.
func TestWebFilingAndDeletingNameTheVersion(t *testing.T) {
	for _, place := range []string{"ref", "behind", "file"} {
		for _, f := range filings {
			for _, c := range []string{"none", "old", "teammate wrote", "current"} {
				if place == "file" && (c == "none" || c == "teammate wrote") {
					// A current file needs no version, and what is on a ref it
					// has not seen is judged by unseen and the delete's queue.
					continue
				}
				t.Run(place+"/"+f.name+"/"+c, func(t *testing.T) {
					d := newDecidable(t, place, f.lane, "grace", true)
					version := d.shown()["version"].(string)
					switch c {
					case "none":
						version = ""
					case "old":
						version = "000000000000"
					case "teammate wrote":
						d.teammate("context=theirs")
					}
					before := d.sha()
					code, ans := d.b.call(f.method, "/"+d.id+f.path, f.body(d, version))
					if c == "current" {
						if code != 200 {
							t.Errorf("%d %v", code, ans)
						}
						return
					}
					if code != 409 || d.sha() != before || len(d.filed()) != 0 {
						t.Errorf("%d %v, ref moved %v, filed %v", code, ans, d.sha() != before, d.filed())
					}
					if place != "file" {
						d.untouched()
					}
				})
			}
		}
	}
	t.Run("through the allowed host", func(t *testing.T) {
		const phone = "board.example.ts.net"
		d := newDecidable(t, "ref", "done", "grace", true)
		hub := webHubFor(d.ada)
		hub.Start, hub.AllowHost = d.ada, phone
		t.Cleanup(hub.Close)
		hub.Reconcile()
		h := hub.Handler()
		at := d.b.base
		before := d.sha()
		v := quote(d.shown()["version"].(string))
		for _, c := range [][3]string{
			{"PATCH", "", `{"goal":"x","version":` + v + `}`},
			{"PATCH", "/dod/1", `{"section":"dod","state":"todo","version":` + v + `}`},
			{"POST", "/dod", `{"section":"dod","items":["x"]}`},
			{"POST", "/tags", `{"add":["x"]}`},
			{"POST", "/archive", `{"version":` + v + `}`},
			{"POST", "/logbook", `{"version":` + v + `}`},
			{"POST", "/restore", ``},
			{"DELETE", "", `{"confirm":` + quote(d.h) + `,"version":` + v + `}`},
		} {
			r := httptest.NewRequest(c[0], at+"/"+d.id+c[1], strings.NewReader(c[2]))
			r.Host = phone
			r.Header.Set("Content-Type", "application/json")
			r.Header.Set("Origin", "https://"+phone)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != 403 {
				t.Errorf("%s %s = %d %s; want 403", c[0], c[1], w.Code, w.Body)
			}
		}
		if d.sha() != before || len(d.filed()) != 0 {
			t.Error("a refused write was made")
		}
	})
}

// Half a way off the board: no ref is lost, no text is lost, the page says
// what happened.
func TestWebFilingHalfFailures(t *testing.T) {
	for _, place := range []string{"ref", "behind"} {
		for _, f := range filings {
			for _, c := range []struct {
				name, says string
				code       int
				// only names the filings the case is for.
				only      string
				meanwhile func(d *decidable)
			}{
				{"offline", "nothing was written", 500, "", func(d *decidable) { gitRun(d.t, d.ada, "remote", "set-url", "origin", d.bare+"-gone") }},
				{"push denied", "you may only read here", 409, "", func(d *decidable) { denyPushes(d.t, d.ada) }},
				{"lost race", "press again", 409, "", raceOnPush},
				{"ref gone", "no longer on the remote", 404, "", func(d *decidable) { gitRun(d.t, d.bare, "update-ref", "-d", gitref.RefName(d.id)) }},
				{"name taken", "already", 409, "archive", func(d *decidable) {
					dir := filepath.Join(d.ada, ".jaira", "archive")
					if err := os.MkdirAll(dir, 0o755); err != nil {
						d.t.Fatal(err)
					}
					if err := os.WriteFile(filepath.Join(dir, ticket.Filename(d.id, "Decide me")), []byte("another"), 0o644); err != nil {
						d.t.Fatal(err)
					}
				}},
				{"copy not writable", "", 500, "", func(d *decidable) {
					s, err := ticket.At(d.ada)
					if err != nil {
						d.t.Fatal(err)
					}
					if f := filepath.Join(d.ada, ".jaira", "archive"); d.path == "" {
						// No old file to keep: the filed copy is what fails.
						if err := os.WriteFile(f, nil, 0o644); err != nil {
							d.t.Fatal(err)
						}
					}
					os.RemoveAll(filepath.Join(s.StateDir(), "replaced"))
					if err := os.MkdirAll(s.StateDir(), 0o755); err != nil {
						d.t.Fatal(err)
					}
					if err := os.WriteFile(filepath.Join(s.StateDir(), "replaced"), nil, 0o644); err != nil {
						d.t.Fatal(err)
					}
				}},
			} {
				if c.only != "" && c.only != f.name || c.name == "copy not writable" && (f.name == "file away" || place == "ref" && f.name == "delete") {
					continue
				}
				t.Run(place+"/"+f.name+"/"+c.name, func(t *testing.T) {
					d := newDecidable(t, place, f.lane, "grace", true)
					version := d.shown()["version"].(string)
					c.meanwhile(d)
					code, ans := d.b.call(f.method, "/"+d.id+f.path, f.body(d, version))
					says := fmt.Sprint(ans["error"])
					// With a filed copy there a ticket with no file here is no
					// longer on the board at all.
					if c.name == "name taken" && place == "ref" {
						c.code, c.says = 404, "not found"
					}
					if code != c.code || !strings.Contains(says, c.says) {
						t.Errorf("%d %v; want %d with %q", code, says, c.code, c.says)
					}
					if c.name != "ref gone" && !d.standing() {
						t.Error("the ref is gone")
					}
					for _, p := range d.filed() {
						if b, _ := os.ReadFile(p); string(b) != "another" {
							t.Errorf("filed: %s", p)
						}
					}
					d.untouched()
				})
			}
		}
	}
}

// What a file takes a ref takes, and refuses alike.
func TestWebInputsOnARefAsOnAFile(t *testing.T) {
	long := strings.Repeat("y", 20000)
	for _, place := range []string{"ref", "behind", "file"} {
		t.Run(place, func(t *testing.T) {
			d := newDecidable(t, place, "in-progress", "grace", false)
			patch := func(code int, field, value string) map[string]any {
				t.Helper()
				return d.b.want(code, "PATCH", "/"+d.id, `{`+quote(field)+`:`+quote(value)+`,"version":`+quote(d.shown()["version"].(string))+`}`)
			}
			for _, c := range []struct{ in, want string }{
				{"", ""}, {"a\r\nb", "a\nb"}, {`Ümlaut "q" 'a' #`, `Ümlaut "q" 'a' #`}, {long, long},
			} {
				if got := patch(200, "goal", c.in)["goal"]; got != c.want {
					t.Errorf("goal %.40q holds %.40q", c.in, got)
				}
			}
			before := d.sha()
			patch(400, "goal", "a\x00b")
			patch(400, "title", "")
			if d.sha() != before {
				t.Error("a refused value wrote the ref")
			}
			// Two items with the same text are told apart by their number.
			d.b.want(200, "POST", "/"+d.id+"/dod", `{"section":"dod","items":["d"]}`)
			got := d.b.want(200, "PATCH", "/"+d.id+"/dod/2", `{"section":"dod","proof":"the second","version":`+quote(d.shown()["version"].(string))+`}`)
			if v := itemsShown(got, "dod", "proof"); v != "x|the second" {
				t.Errorf("proofs %q", v)
			}
			if got := patch(200, "title", "Renamed")["title"]; got != "Renamed" {
				t.Errorf("title %v", got)
			}
			if d.path != "" {
				d.untouched()
			}
		})
	}
}

// Filed, but the old file stays: the answer says so, names the file and keeps
// the hint where its unsent text lies.
func TestWebFilingNamesAnOldFileItCannotRemove(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs a folder that refuses a removal")
	}
	for _, f := range filings[:2] {
		t.Run(f.name, func(t *testing.T) {
			d := newDecidable(t, "behind", f.lane, "grace", true)
			dir := filepath.Dir(d.path)
			if err := os.Chmod(dir, 0o555); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
			code, ans := f.press(d)
			said := fmt.Sprint(ans["not_queued"])
			if code != 200 || len(d.filed()) != 1 {
				t.Fatalf("%d %v, filed %v", code, ans, d.filed())
			}
			for _, want := range []string{"is " + map[string]string{"archive": "archived", "file away": "filed away"}[f.name], "by hand", d.path, "replaced"} {
				if !strings.Contains(said, want) {
					t.Errorf("want %q in %q", want, said)
				}
			}
			if strings.Contains(said, "is not ") {
				t.Error(said)
			}
		})
	}
}

// A receipt is written on a file, so for a ticket on its ref the refusal names
// what the page can do, and that works.
func TestWebRefMoveHeldByAReceiptNamesThePage(t *testing.T) {
	d := newDecidable(t, "ref", "in-progress", "grace", true)
	src, err := newWebSource(d.ada)
	if err != nil {
		t.Fatal(err)
	}
	f, err := src.LaneFile("in-progress")
	if err != nil {
		t.Fatal(err)
	}
	content := strings.Replace(f.Content, "---\n", "---\nreceipt: required\n", 1)
	if _, err := src.SaveLaneFile("in-progress", web.LaneFileSave{Content: content, Version: f.Version}); err != nil {
		t.Fatal(err)
	}
	move := func(force bool) (int, map[string]any) {
		return d.b.call("POST", "/"+d.id+"/move", fmt.Sprintf(`{"to":"review","from":"in-progress","force":%t,"version":%s}`, force, quote(d.shown()["version"].(string))))
	}
	code, ans := move(false)
	if said := fmt.Sprint(ans); code != 409 || !strings.Contains(said, "receipt") || strings.Contains(said, "jaira ") || !strings.Contains(said, "Move anyway") {
		t.Fatalf("%d %v", code, ans)
	}
	if code, ans := move(true); code != 200 {
		t.Fatalf("%d %v", code, ans)
	}
	d.untouched()
}

// Undo of an Archive leaves no ticket file where there was none.
func TestWebRestoreAfterArchive(t *testing.T) {
	for _, c := range []struct {
		name, place string
		file        bool
		reaped      bool
		meanwhile   func(d *decidable)
	}{
		{name: "ref only", place: "ref"},
		{name: "behind", place: "behind"},
		{name: "CRLF copy", place: "ref", meanwhile: func(d *decidable) {
			p := d.filed()[0]
			b, _ := os.ReadFile(p)
			if err := os.WriteFile(p, bytes.ReplaceAll(b, []byte("\n"), []byte("\r\n")), 0o644); err != nil {
				d.t.Fatal(err)
			}
		}},
		{name: "pulled ticket", place: "file", file: true},
		{name: "ref gone meanwhile", place: "ref", file: true, meanwhile: func(d *decidable) {
			gitRun(d.t, d.bare, "update-ref", "-d", gitref.RefName(d.id))
			gitRun(d.t, d.ada, "update-ref", "-d", gitref.RefName(d.id))
		}},
		// A copy git tracks is somebody's record: merged, the snapshot run
		// takes the ref down, and the restored file is all that is left.
		{name: "committed copy", place: "ref", file: true, reaped: true, meanwhile: func(d *decidable) {
			gitRun(d.t, d.ada, "add", "-f", d.filed()[0])
			gitRun(d.t, d.ada, "commit", "--quiet", "-m", "file away")
		}},
		{name: "staged copy", place: "behind", file: true, meanwhile: func(d *decidable) {
			gitRun(d.t, d.ada, "add", "-f", d.filed()[0])
		}},
		// Without a fetch the ref here may be one the remote no longer has.
		{name: "offline, deleted by a teammate", place: "ref", file: true, meanwhile: func(d *decidable) {
			gitRun(d.t, d.bare, "update-ref", "-d", gitref.RefName(d.id))
			gitRun(d.t, d.ada, "remote", "set-url", "origin", d.bare+"-gone")
		}},
		{name: "fetch fails otherwise", place: "ref", file: true, meanwhile: func(d *decidable) {
			gitRun(d.t, d.ada, "remote", "set-url", "origin", "nosuch://remote")
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := newDecidable(t, c.place, "in-progress", "grace", false)
			if code, ans := filings[0].press(d); code != 200 {
				t.Fatalf("%d %v", code, ans)
			}
			if c.meanwhile != nil {
				c.meanwhile(d)
			}
			d.b.want(200, "POST", "/"+d.id+"/restore", ``)
			if files := ticketFiles(t, d.ada); (len(files) == 1) != c.file {
				t.Errorf("ticket files %v", files)
			}
			if left := d.filed(); len(left) != 0 {
				t.Errorf("still filed: %v", left)
			}
			if c.reaped {
				gitRun(t, d.bare, "update-ref", "-d", gitref.RefName(d.id))
				gitRun(t, d.ada, "update-ref", "-d", gitref.RefName(d.id))
			}
			if got := d.shown(); got["title"] != "Decide me" || got["status"] != "in-progress" {
				t.Errorf("card: %v %v", got["title"], got["status"])
			}
		})
	}
}

// Whatever state a ticket is in, no answer to a write of the page sends the
// person to 'jaira pull'.
func TestWebNoAnswerNamesJairaPull(t *testing.T) {
	writes := [][3]string{
		{"PATCH", "", `{"goal":"x"}`},
		{"PATCH", "", `{"assignee":"ada"}`},
		{"PATCH", "/dod/1", `{"state":"todo"}`},
		{"POST", "/dod", `{"items":["x"]}`},
		{"POST", "/tags", `{"add":["x"]}`},
		{"POST", "/notes", `{"text":"x"}`},
		{"POST", "/claim", ``},
		{"POST", "/release", ``},
		{"POST", "/move", `{"to":"blocked","reason":"x"}`},
		{"POST", "/reject", `{"why":"x"}`},
		{"POST", "/archive", ``},
		{"POST", "/logbook", ``},
		{"POST", "/restore", ``},
		{"DELETE", "", `{"confirm":"HANDLE"}`},
		{"LANE", "", ``},
	}
	remote := func(d *decidable, url string) { gitRun(d.t, d.ada, "remote", "set-url", "origin", url) }
	states := map[string]func(t *testing.T) *decidable{
		"on a ref": func(t *testing.T) *decidable { return newDecidable(t, "ref", "done", "ada", true) },
		"behind":   func(t *testing.T) *decidable { return newDecidable(t, "behind", "done", "ada", true) },
		"left behind": func(t *testing.T) *decidable {
			d := newDecidable(t, "file", "done", "ada", true)
			path := filepath.Join(d.ada, ".jaira", "tickets", ticket.Filename(d.id, "Decide me"))
			old, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if out, err := runCLI(t, d.ada, "archive", d.id); err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			old = regexp.MustCompile(`(?m)^updated-at: .*$`).ReplaceAll(old, []byte("updated-at: 2026-09-10T08:00:00Z"))
			if err := os.WriteFile(path, old, 0o644); err != nil {
				t.Fatal(err)
			}
			return d
		},
		"queued and overtaken": func(t *testing.T) *decidable {
			d := newDecidable(t, "file", "done", "ada", true)
			remote(d, d.bare+"-gone")
			d.b.want(200, "POST", "/"+d.id+"/notes", `{"text":"queued here"}`)
			remote(d, d.bare)
			time.Sleep(1100 * time.Millisecond)
			t.Setenv("JAIRA_USER", "grace")
			for _, args := range [][]string{{"pull", d.id, "--steal"}, {"note", d.id, "theirs"}} {
				if out, err := runAndSend(t, d.grace, args...); err != nil {
					t.Fatalf("%v: %v\n%s", args, err, out)
				}
			}
			t.Setenv("JAIRA_USER", "")
			ref := gitref.RefName(d.id)
			gitRun(t, d.ada, "fetch", "--quiet", "origin", "+"+ref+":"+ref)
			return d
		},
		"lost the race": lostRace,
		"rejected": func(t *testing.T) *decidable {
			d := newDecidable(t, "ref", "done", "ada", true)
			if out, err := runAndSend(t, d.grace, "reject", d.id, "--why", "no", "--force"); err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			if out, err := runCLI(t, d.ada, "fetch"); err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			return d
		},
		"not queued": func(t *testing.T) *decidable {
			d := newDecidable(t, "file", "done", "ada", true)
			denyQueue(t, d.ada, "")
			return d
		},
	}
	for name, make := range states {
		for _, w := range writes {
			t.Run(name+"/"+w[0]+w[1]+w[2], func(t *testing.T) {
				d := make(t)
				method, path, body := w[0], d.b.base+"/"+d.id+w[1], strings.Replace(w[2], "HANDLE", d.h, 1)
				if method == "LANE" {
					method, path, body = "POST", strings.TrimSuffix(d.b.base, "/tickets")+"/logbook", `{"board":"","ids":[`+quote(d.id)+`]}`
				} else if code, shown := d.b.call("GET", "/"+d.id, ``); code == 200 && w[1] != "/dod" && w[1] != "/tags" {
					v := `"version":` + quote(shown["version"].(string))
					switch {
					case body == "":
						if w[1] == "/archive" || w[1] == "/logbook" {
							body = `{` + v + `}`
						}
					case w[1] != "/notes":
						body = strings.TrimSuffix(body, "}") + `,` + v + `}`
					}
				}
				got := webDo(t, d.b.h, method, path, body)
				if said := got.Body.String(); strings.Contains(said, "jaira pull") {
					t.Errorf("%d %s", got.Code, said)
				}
			})
		}
	}
}

// lostRace is a ticket whose file here holds a write the remote refused,
// because a teammate had written the ticket.
func lostRace(t *testing.T) *decidable {
	t.Helper()
	d := newDecidable(t, "file", "done", "ada", true)
	gitRun(t, d.ada, "remote", "set-url", "origin", d.bare+"-gone")
	d.b.want(200, "POST", "/"+d.id+"/notes", `{"text":"queued here"}`)
	gitRun(t, d.ada, "remote", "set-url", "origin", d.bare)
	time.Sleep(1100 * time.Millisecond)
	t.Setenv("JAIRA_USER", "grace")
	for _, args := range [][]string{{"pull", d.id, "--steal"}, {"set", d.id, "goal=theirs"}} {
		if out, err := runAndSend(t, d.grace, args...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	t.Setenv("JAIRA_USER", "")
	if out, err := runCLI(t, d.ada, "fetch"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	return d
}
