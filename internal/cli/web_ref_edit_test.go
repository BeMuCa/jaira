package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/gitref"
)

// pageEdit is one write of the panel: what it sends, given the version the page
// shows, and what the ticket holds after it.
type pageEdit struct {
	name, method, path string
	body               func(version string) string
	// shows reads the written value off the shown ticket.
	shows func(map[string]any) string
	want  string
}

func itemsShown(t map[string]any, section string, part string) string {
	key := map[string]string{"dod": "dod_items", "plan": "plan_items", "after-done": "after_done_items"}[section]
	items, _ := t[key].([]any)
	var out []string
	for _, i := range items {
		v, _ := i.(map[string]any)[part].(string)
		out = append(out, v)
	}
	return strings.Join(out, "|")
}

func pageEdits() []pageEdit {
	field := func(name, key, value string) pageEdit {
		return pageEdit{name, "PATCH", "",
			func(v string) string { return `{` + quote(name) + `:` + quote(value) + `,"version":` + quote(v) + `}` },
			func(t map[string]any) string { s, _ := t[key].(string); return s }, value}
	}
	item := func(name, part, send, want string) pageEdit {
		return pageEdit{name, "PATCH", "/dod/1",
			func(v string) string { return `{"section":"dod",` + quote(part) + `:` + quote(send) + `,"version":` + quote(v) + `}` },
			func(t map[string]any) string {
				key := part
				if part == "state" {
					key = "state"
				}
				return itemsShown(t, "dod", key)
			}, want}
	}
	add := func(section, want string) pageEdit {
		return pageEdit{"new " + section + " item", "POST", "/dod",
			func(string) string { return `{"section":` + quote(section) + `,"items":["added"]}` },
			func(t map[string]any) string { return itemsShown(t, section, "text") }, want}
	}
	tags := func(t map[string]any) string { return fmt.Sprint(t["tags"]) }
	return []pageEdit{
		field("title", "title", `Ümlaut "quoted" title`),
		field("goal", "goal", "line one\nline two"),
		field("context", "context", strings.Repeat("long ", 2000)+"end"),
		field("tier", "model_tier", "strong"),
		field("question", "question", "which?"),
		field("mode", "mode", "conversational"),
		field("waiting_on", "blocked_reason", "a key"),
		{"body", "PATCH", "",
			func(v string) string {
				return `{"body":"# Decide me\n\n## Definition of Done\n\n- [ ] redone\n","version":` + quote(v) + `}`
			},
			func(t map[string]any) string { return itemsShown(t, "dod", "text") }, "redone"},
		item("item state", "state", "todo", "todo"),
		item("item text", "text", "reworded", "reworded"),
		item("item proof", "proof", "seen it", "seen it"),
		add("dod", "reworded|added"),
		add("plan", "added"),
		add("after-done", "added"),
		{"tag on", "POST", "/tags", func(string) string { return `{"add":["web"]}` }, tags, "[web]"},
		{"tag off", "POST", "/tags", func(string) string { return `{"remove":["web"]}` }, tags, "[]"},
	}
}

func tagList(t *testing.T, dir string) string {
	t.Helper()
	b, _ := os.ReadFile(filepath.Join(dir, ".jaira", "tags"))
	return string(b)
}

func TestWebEditsATicketWithoutACurrentFile(t *testing.T) {
	for _, place := range []string{"ref", "behind", "file"} {
		t.Run(place, func(t *testing.T) {
			d := newDecidable(t, place, "in-progress", "grace", false)
			was := d.shown()
			by := func(t map[string]any) string { return fmt.Sprint(t["assignee"], "/", t["assigned_by"]) }
			for _, e := range pageEdits() {
				before, ref := d.shown(), d.sha()
				ans := d.b.want(200, e.method, "/"+d.id+e.path, e.body(before["version"].(string)))
				got := d.shown()
				if v := e.shows(got); v != e.want {
					t.Errorf("%s: ticket holds %.80q, want %.80q", e.name, v, e.want)
				}
				if ans["version"] != got["version"] || got["version"] == before["version"] {
					t.Errorf("%s: answered version %v, ticket %v, before %v", e.name, ans["version"], got["version"], before["version"])
				}
				if e.method == "POST" {
					noted, _ := ans["noted"].(map[string]any)
					if noted["from"] != before["version"] || noted["to"] != got["version"] {
						t.Errorf("%s: noted %v", e.name, noted)
					}
				}
				if by(got) != by(was) {
					t.Errorf("%s: assignee %s, was %s", e.name, by(got), by(was))
				}
				if place == "file" {
					continue
				}
				if d.sha() == ref {
					t.Errorf("%s: the ref was not written", e.name)
				}
				d.untouched()
			}
			if !strings.Contains(tagList(t, d.ada), "web") {
				t.Errorf("tag list: %q", tagList(t, d.ada))
			}
		})
	}
}

// A write on a ref fetches first: the answer is the ticket that write left,
// with what a teammate wrote before it.
func TestWebAnswerOfARefWriteIsThatWrite(t *testing.T) {
	for _, place := range []string{"ref", "behind"} {
		t.Run(place, func(t *testing.T) {
			d := newDecidable(t, place, "in-progress", "grace", false)
			d.teammate("context=theirs")
			ans := d.b.want(200, "PATCH", "/"+d.id, `{"goal":"mine"}`)
			if ans["goal"] != "mine" || ans["context"] != "theirs" || ans["version"] != d.shown()["version"] {
				t.Errorf("answered goal %v, context %v, version %v", ans["goal"], ans["context"], ans["version"])
			}
			d.untouched()
		})
	}
}

// teammate writes a field as grace, who has the file, and sends it.
func (d *decidable) teammate(assignment string) {
	d.t.Helper()
	d.t.Setenv("JAIRA_USER", "grace")
	if out, err := runAndSend(d.t, d.grace, "set", d.id, assignment); err != nil {
		d.t.Fatalf("set: %v\n%s", err, out)
	}
	d.t.Setenv("JAIRA_USER", "")
}

func TestWebEditThatCannotBeWrittenWritesNothing(t *testing.T) {
	writes := map[string]func(version string) (method, path, body string){
		"field": func(v string) (string, string, string) { return "PATCH", "", `{"goal":"mine","version":` + quote(v) + `}` },
		"item": func(v string) (string, string, string) {
			return "PATCH", "/dod/1", `{"section":"dod","state":"todo","version":` + quote(v) + `}`
		},
		"new item": func(string) (string, string, string) { return "POST", "/dod", `{"section":"dod","items":["added"]}` },
		"tag":      func(string) (string, string, string) { return "POST", "/tags", `{"add":["unwritten"]}` },
	}
	for _, place := range []string{"ref", "behind"} {
		for _, c := range []struct {
			name string
			code int
			says string
			// only names the writes that name a version.
			only      []string
			meanwhile func(d *decidable)
		}{
			{"offline", 500, "nothing was written", nil, func(d *decidable) { gitRun(d.t, d.ada, "remote", "set-url", "origin", d.bare+"-gone") }},
			{"push denied", 409, "you may only read here", nil, func(d *decidable) { denyPushes(d.t, d.ada) }},
			{"lost race", 409, "press again", nil, func(d *decidable) { raceOnPush(d) }},
			{"other version", 409, "read it again", []string{"field", "item"}, func(d *decidable) { d.teammate("context=theirs") }},
			{"ref gone", 404, "no longer on the remote", nil, func(d *decidable) { gitRun(d.t, d.bare, "update-ref", "-d", gitref.RefName(d.id)) }},
			{"rejected", 409, "rejected", nil, func(d *decidable) {
				if out, err := runAndSend(d.t, d.grace, "reject", d.id, "--why", "no", "--force"); err != nil {
					d.t.Fatalf("%v\n%s", err, out)
				}
				if out, err := runCLI(d.t, d.ada, "fetch"); err != nil {
					d.t.Fatalf("%v\n%s", err, out)
				}
			}},
		} {
			for name, w := range writes {
				if c.only != nil && !slices.Contains(c.only, name) {
					continue
				}
				t.Run(place+"/"+name+"/"+c.name, func(t *testing.T) {
					d := newDecidable(t, place, "in-progress", "grace", false)
					method, path, body := w(d.shown()["version"].(string))
					c.meanwhile(d)
					before := ""
					if c.name != "ref gone" && c.name != "lost race" {
						before = d.sha()
					}
					list := tagList(t, d.ada)
					code, ans := d.b.call(method, "/"+d.id+path, body)
					if code != c.code || !strings.Contains(fmt.Sprint(ans["error"]), c.says) {
						t.Errorf("%d %v; want %d with %q", code, ans["error"], c.code, c.says)
					}
					if before != "" && d.sha() != before {
						t.Error("the ref was written")
					}
					if c.name == "lost race" {
						if on := d.onRef(); strings.Contains(on, "mine") || strings.Contains(on, "added") || strings.Contains(on, "unwritten") {
							t.Errorf("the ref took the refused write:\n%s", on)
						}
					}
					if tagList(t, d.ada) != list {
						t.Errorf("tag list: %q, was %q", tagList(t, d.ada), list)
					}
					d.untouched()
				})
			}
		}
	}
}

// raceOnPush moves the ref on the remote while ada's push is being received, so
// the push meets a ref that is no longer the one it was made from.
func raceOnPush(d *decidable) {
	d.t.Helper()
	ref := gitref.RefName(d.id)
	hook := filepath.Join(d.bare, "hooks", "pre-receive")
	script := "#!/bin/sh\nunset GIT_QUARANTINE_PATH\ngit update-ref " + ref + " " + ref + "~1\nrm -- \"$0\"\n"
	if err := os.MkdirAll(filepath.Dir(hook), 0o755); err != nil {
		d.t.Fatal(err)
	}
	if err := os.WriteFile(hook, []byte(script), 0o755); err != nil {
		d.t.Fatal(err)
	}
}
