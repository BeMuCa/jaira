package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// cfgBoard is a board with a web hub in front of it and a catalogue of its
// own: the settings page and lane editor, answered by the handler a browser
// talks to.
type cfgBoard struct {
	t         *testing.T
	dir       string
	catalogue string
	h         http.Handler
	repo      string
}

func newCfgBoard(t *testing.T) *cfgBoard {
	t.Helper()
	b := newWriteBoard(t)
	cat := filepath.Join(t.TempDir(), "catalogue")
	t.Setenv("JAIRA_LANES_DIR", cat)
	var repos []web.RepoInfo
	webGet(t, b.h, "/api/repos", &repos)
	return &cfgBoard{t: t, dir: b.dir, catalogue: cat, h: b.h, repo: repos[0].Key}
}

func (b *cfgBoard) do(method, path string, body any) (int, map[string]any) {
	b.t.Helper()
	raw := ""
	if s, ok := body.(string); ok {
		raw = s
	} else if body != nil {
		j, _ := json.Marshal(body)
		raw = string(j)
	}
	w := webDo(b.t, b.h, method, "/api/repos/"+b.repo+path, raw)
	var got map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &got)
	return w.Code, got
}

func (b *cfgBoard) want(code int, method, path string, body any) map[string]any {
	b.t.Helper()
	got, ans := b.do(method, path, body)
	if got != code {
		b.t.Fatalf("%s %s %v = %d %v; want %d", method, path, body, got, ans, code)
	}
	return ans
}

// laneIDs are the ids 'jaira lanes' lists on the board, in order.
func (b *cfgBoard) laneIDs() []string {
	b.t.Helper()
	out, err := runLanes(b.t, b.dir, "--json")
	if err != nil {
		b.t.Fatalf("lanes: %v\n%s", err, out)
	}
	var p struct {
		Lanes []struct {
			ID string `json:"id"`
		} `json:"lanes"`
	}
	if err := json.Unmarshal([]byte(out), &p); err != nil {
		b.t.Fatal(err)
	}
	var ids []string
	for _, l := range p.Lanes {
		ids = append(ids, l.ID)
	}
	return ids
}

func (b *cfgBoard) pageIDs() []string {
	b.t.Helper()
	var ids []string
	for _, l := range b.want(200, "GET", "/lane-editor", nil)["lanes"].([]any) {
		ids = append(ids, l.(map[string]any)["id"].(string))
	}
	return ids
}

func (b *cfgBoard) laneFile(id string) string {
	b.t.Helper()
	return filepath.Join(lane.ProjectLanesDir(b.dir), id+".md")
}

// snapshot is every file of the dirs a lane write may touch, so a refused
// write can be shown to have changed nothing.
func (b *cfgBoard) snapshot() string {
	b.t.Helper()
	var sb strings.Builder
	for _, root := range []string{lane.ProjectLanesDir(b.dir), b.catalogue, filepath.Join(b.dir, ".jaira", "shared"), settings.Path(), lane.DefaultBoardPath()} {
		_ = filepath.Walk(root, func(p string, fi os.FileInfo, err error) error {
			if err == nil && !fi.IsDir() {
				raw, _ := os.ReadFile(p)
				sb.WriteString(p + "\x00" + string(raw) + "\x00")
			}
			return nil
		})
	}
	return sb.String()
}

const deployLane = `---
id: deploy-check
name: Deploy check
description: Check the deploy.
agentic: false
---

# Prompt

Look at the deploy.
`

func (b *cfgBoard) newLane(content string) map[string]any {
	return b.want(200, "POST", "/lane-editor/new", map[string]any{"content": content})
}

func TestWebSettingsRoundTripAndKeepOtherKeys(t *testing.T) {
	b := newCfgBoard(t)
	if err := os.WriteFile(settings.Path(), []byte(`{"remote":"origin","future-key":{"a":1}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got := b.want(200, "GET", "/settings", nil)
	if got["logbook_days"] != float64(settings.DefaultLogbookDays) || got["dispatch"] != "worker" {
		t.Fatalf("defaults = %v", got)
	}
	ans := b.want(200, "PATCH", "/settings", `{"logbook_days":0,"dispatch":"worker","language":"English","chat_model":"opus"}`)
	if ans["logbook_days"] != float64(0) || ans["dispatch"] != "worker" || ans["language"] != "English" || ans["chat_model"] != "opus" || ans["chat_model_effective"] != "opus" {
		t.Fatalf("answer = %v", ans)
	}
	// What 'jaira' reads: the same settings.json and .jaira/chat-model.
	cur := settings.Load()
	if cur.LogbookWindow() != 0 || cur.DispatchMode() != "worker" || cur.Language != "English" || settings.BoardChatModel(b.dir) != "opus" {
		t.Errorf("settings read back = %+v", cur)
	}
	raw, _ := os.ReadFile(settings.Path())
	if !strings.Contains(string(raw), `"remote"`) || !strings.Contains(string(raw), `"future-key"`) {
		t.Errorf("other keys lost: %s", raw)
	}
	// none removes the board's chat model again.
	b.want(200, "PATCH", "/settings", `{"chat_model":"","language":""}`)
	if settings.BoardChatModel(b.dir) != "" || settings.Load().Language != "" {
		t.Error("none did not clear")
	}
}

func TestWebSettingsRefusalsWriteNothing(t *testing.T) {
	b := newCfgBoard(t)
	b.want(200, "PATCH", "/settings", `{"logbook_days":5}`)
	before := b.snapshot()
	for _, body := range []string{
		`{"logbook_days":-1}`, `{"logbook_days":10000}`, `{"logbook_days":"7"}`, `{"logbook_days":1.5}`, `{"logbook_days":null,"dispatch":"x"}`,
		`{"logbook_days":3,"dispatch":"swarm"}`, `{"nope":1}`, `{}`, `[]`, `{"language":"Klingon"}`, `{"chat_model":"a b"}`, `{"chat_model":"x; rm"}`,
		`{"logbook_days":3,"default_board":{"lanes":["no-such-lane"]}}`, `{"default_board":{"lanes":[],"options":["no-such-option"]}}`,
		`{"default_board":{"lanes":[],"extra":1}}`,
	} {
		b.want(400, "PATCH", "/settings", body)
	}
	if b.snapshot() != before {
		t.Error("a refused settings request wrote something")
	}
	if _, err := os.Stat(settings.BoardChatModelPath(b.dir)); err == nil {
		t.Error("chat-model written")
	}
}

func TestWebDefaultBoardSettingRoundTrip(t *testing.T) {
	b := newCfgBoard(t)
	db := b.want(200, "GET", "/settings", nil)["default_board"].(map[string]any)
	lanes := db["lanes"].([]any)
	if len(lanes) == 0 {
		t.Fatal("no lanes offered")
	}
	first := lanes[0].(map[string]any)["id"].(string)
	ans := b.want(200, "PATCH", "/settings", map[string]any{"default_board": map[string]any{"lanes": []string{first}, "options": []string{}, "version": db["version"]}})
	got, err := lane.LoadDefaultBoard()
	if err != nil || len(got.Lanes) != 1 || got.Lanes[0] != first {
		t.Fatalf("default board = %+v, %v", got, err)
	}
	for _, l := range ans["default_board"].(map[string]any)["lanes"].([]any) {
		m := l.(map[string]any)
		if m["on"] != (m["id"] == first) {
			t.Errorf("row %v", m)
		}
	}
}

// defaultBoard reads the default board as the page does.
func (b *cfgBoard) defaultBoard() map[string]any {
	b.t.Helper()
	return b.want(200, "GET", "/settings", nil)["default_board"].(map[string]any)
}

// onOf is the ids or names of rows that are on.
func onOf(rows any, key string) []string {
	out := []string{}
	for _, r := range rows.([]any) {
		if m := r.(map[string]any); m["on"] == true {
			out = append(out, m[key].(string))
		}
	}
	return out
}

func TestWebDefaultBoardSaveRefusedWhenChangedElsewhere(t *testing.T) {
	b := newCfgBoard(t)
	v0 := b.defaultBoard()
	lanes, options := onOf(v0["lanes"], "id"), onOf(v0["options"], "name")
	if len(lanes) < 2 {
		t.Fatalf("lanes on: %v", lanes)
	}
	var off []string
	for _, r := range v0["options"].([]any) {
		if m := r.(map[string]any); m["on"] != true {
			off = append(off, m["name"].(string))
		}
	}
	if len(off) == 0 {
		t.Fatal("no option is off to turn on")
	}
	patch := func(version any, extra ...string) map[string]any {
		db := map[string]any{"lanes": lanes, "options": options}
		if version != nil {
			db["version"] = version
		}
		p := map[string]any{"default_board": db}
		if len(extra) > 0 {
			p["logbook_days"] = 3
		}
		return p
	}
	elsewhere := func(t *testing.T, ls, os []string) {
		t.Helper()
		db := &lane.DefaultBoard{Path: lane.DefaultBoardPath(), Lanes: ls, Options: os, Body: "My own words."}
		if err := lane.SaveDefaultBoard(db); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		name   string
		change func(t *testing.T)
		body   map[string]any
	}{
		{"a lane fewer", func(t *testing.T) { elsewhere(t, lanes[1:], options) }, patch(v0["version"])},
		{"an option more", func(t *testing.T) { elsewhere(t, lanes, append([]string{off[0]}, options...)) }, patch(v0["version"])},
		{"a lane nobody has", func(t *testing.T) { elsewhere(t, append([]string{"no-such"}, lanes...), options) }, patch(v0["version"])},
		{"no version", func(*testing.T) {}, patch(nil)},
		{"another field beside it", func(t *testing.T) { elsewhere(t, lanes[1:], options) }, patch(v0["version"], "logbook_days")},
	} {
		t.Run(c.name, func(t *testing.T) {
			elsewhere(t, lanes, options)
			c.change(t)
			before := b.snapshot()
			code, ans := b.do("PATCH", "/settings", c.body)
			if code != 409 {
				t.Fatalf("= %d %v; want 409", code, ans)
			}
			if b.snapshot() != before {
				t.Error("a refused save wrote something")
			}
		})
	}
	elsewhere(t, lanes[1:], options)
	v1 := b.defaultBoard()["version"]
	ans := b.want(200, "PATCH", "/settings", patch(v1))
	got, err := lane.LoadDefaultBoard()
	if err != nil || got.Body != "My own words." || !slices.Equal(got.Lanes, lanes) {
		t.Fatalf("default board = %+v, %v", got, err)
	}
	b.want(200, "PATCH", "/settings", patch(ans["default_board"].(map[string]any)["version"]))
}

func TestWebDefaultBoardVersionIgnoresOtherWrites(t *testing.T) {
	b := newCfgBoard(t)
	v0 := b.defaultBoard()["version"]
	b.want(200, "PATCH", "/settings", map[string]any{"logbook_days": 3})
	b.newLane(deployLane) // offered, and off
	if v := b.defaultBoard()["version"]; v != v0 {
		t.Errorf("version %v became %v", v0, v)
	}
}

func TestWebDefaultBoardSaveWaitsForTheLock(t *testing.T) {
	b := newCfgBoard(t)
	db := b.defaultBoard()
	lanes := onOf(db["lanes"], "id")
	unlock, err := ticket.LockFile(lane.DefaultBoardPath() + ".lock")
	if err != nil {
		t.Fatal(err)
	}
	code := make(chan int, 1)
	go func() {
		c, _ := b.do("PATCH", "/settings", map[string]any{"default_board": map[string]any{"lanes": lanes, "options": []string{}, "version": db["version"]}})
		code <- c
	}()
	time.Sleep(50 * time.Millisecond)
	err = lane.SaveDefaultBoard(&lane.DefaultBoard{Path: lane.DefaultBoardPath(), Lanes: lanes[1:]})
	unlock()
	if err != nil {
		t.Fatal(err)
	}
	if c := <-code; c != 409 {
		t.Errorf("= %d; want 409", c)
	}
}

func TestWebLaneActionsAgreeWithTheCLI(t *testing.T) {
	b := newCfgBoard(t)
	before := b.laneIDs()
	if got := b.pageIDs(); strings.Join(got, ",") != strings.Join(before, ",") {
		t.Fatalf("page lanes %v, CLI %v", got, before)
	}
	// Add from the catalogue (a shipped lane not on the board).
	av := b.want(200, "GET", "/lane-editor", nil)["available"].([]any)
	if len(av) == 0 {
		t.Fatal("nothing to add")
	}
	add := av[0].(map[string]any)["id"].(string)
	b.want(200, "POST", "/lane-editor/lanes", map[string]any{"id": add})
	b.want(409, "POST", "/lane-editor/lanes", map[string]any{"id": add})
	if got := b.laneIDs(); !hasID(got, add) || strings.Join(got, ",") != strings.Join(b.pageIDs(), ",") {
		t.Fatalf("after add: CLI %v page %v", got, b.pageIDs())
	}
	// Move one step: the CLI sees the order the page set.
	ids := b.laneIDs()
	i := indexOf(ids, add)
	if i == 0 || i == len(ids)-1 {
		t.Fatalf("%s at %d of %d", add, i, len(ids))
	}
	b.want(200, "POST", "/lane-editor/lanes/"+add+"/move", `{"delta":-1}`)
	if got := b.laneIDs(); indexOf(got, add) != i-1 {
		t.Errorf("after move: %v", got)
	}
	b.want(400, "POST", "/lane-editor/lanes/"+add+"/move", `{"delta":2}`)
	// Past either end is refused, not a no-op.
	first, last := b.laneIDs()[0], b.laneIDs()[len(b.laneIDs())-1]
	b.want(409, "POST", "/lane-editor/lanes/"+first+"/move", `{"delta":-1}`)
	b.want(409, "POST", "/lane-editor/lanes/"+last+"/move", `{"delta":1}`)
	// Publish writes under .jaira/shared/<you>/ and the page lists it.
	ans := b.want(200, "POST", "/lane-editor/lanes/"+add+"/publish", nil)
	if len(ans["shared"].([]any)) != 1 {
		t.Errorf("shared = %v", ans["shared"])
	}
	b.want(409, "POST", "/lane-editor/lanes/"+add+"/publish", nil)
	// Remove.
	b.want(200, "DELETE", "/lane-editor/lanes/"+add, nil)
	if got := b.laneIDs(); hasID(got, add) {
		t.Errorf("after remove: %v", got)
	}
	b.want(404, "DELETE", "/lane-editor/lanes/"+add, nil)
}

func TestWebLaneEditorRowsSayKindAndAgentic(t *testing.T) {
	b := newCfgBoard(t)
	rows := func() map[string]string {
		ans := b.want(200, "GET", "/lane-editor", nil)
		out := map[string]string{}
		for _, list := range []string{"lanes", "available"} {
			for _, r := range ans[list].([]any) {
				row := r.(map[string]any)
				out[row["id"].(string)] = fmt.Sprint(row["kind"], " ", row["agentic"])
			}
		}
		return out
	}
	want := map[string]string{"todo": "work false", "in-progress": "work true", "human": "human false", "done": "terminal false", "blocked": "parking false"}
	check := func() {
		t.Helper()
		got := rows()
		for id, w := range want {
			if got[id] != w {
				t.Errorf("%s = %q, want %q", id, got[id], w)
			}
		}
	}
	check()
	// A lane taken off the board says the same from the list it can be added from.
	b.want(200, "DELETE", "/lane-editor/lanes/human", nil)
	check()
}

func TestWebLaneRemoveRefusesALaneHoldingTickets(t *testing.T) {
	b := newCfgBoard(t)
	wb := hubOver(t, b.dir)
	wb.create("held") // lands in the first lane of the board
	held := b.pageIDs()[0]
	for _, l := range b.pageIDs() {
		if out, _ := runCLI(t, b.dir, "list", "--status", l); strings.Contains(out, "held") {
			held = l
		}
	}
	before := b.snapshot()
	b.want(409, "DELETE", "/lane-editor/lanes/"+held, nil)
	if b.snapshot() != before {
		t.Error("a refused remove wrote something")
	}
}

func TestWebLaneRemoveRefusesALaneHeldByTwoFiles(t *testing.T) {
	b := newCfgBoard(t)
	b.laneIDs() // the board's lane files are written on first read
	dir := lane.ProjectLanesDir(b.dir)
	src, err := os.ReadFile(filepath.Join(dir, "blocked.md"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a-copy.md"), src, 0o644); err != nil {
		t.Fatal(err)
	}
	before := b.snapshot()
	ans := fmt.Sprint(b.want(409, "DELETE", "/lane-editor/lanes/blocked", nil))
	for _, name := range []string{"a-copy.md", "blocked.md"} {
		if !strings.Contains(ans, name) {
			t.Errorf("answer %s does not name %s", ans, name)
		}
	}
	if b.snapshot() != before {
		t.Error("a refused remove wrote something")
	}
}

// A lane id, a shared folder or a file name from the client is resolved against
// what core/lane lists: a path, an unknown id or an unknown folder is 404 and
// nothing is written.
func TestWebLaneEndpointsTakeIDsNeverPaths(t *testing.T) {
	b := newCfgBoard(t)
	b.newLane(deployLane)
	b.want(200, "POST", "/lane-editor/lanes/deploy-check/publish", nil)
	before := b.snapshot()
	// A literal ../ in the path never reaches a handler: the mux cleans it away.
	b.want(404, "POST", "/lane-editor/lanes", map[string]any{"id": "../x"})
	for _, id := range []string{"..%2Fx", "no-such-lane", "%2Fetc%2Fpasswd", "deploy-check.md", "Deploy-Check"} {
		for _, c := range []struct{ method, path string }{
			{"DELETE", "/lane-editor/lanes/" + id},
			{"POST", "/lane-editor/lanes/" + id + "/move"},
			{"POST", "/lane-editor/lanes/" + id + "/publish"},
			{"POST", "/lane-editor/lanes/" + id + "/refresh"},
			{"GET", "/lane-editor/lanes/" + id + "/file"},
			{"PUT", "/lane-editor/lanes/" + id + "/file"},
		} {
			body := any(nil)
			switch {
			case strings.HasSuffix(c.path, "/move"):
				body = `{"delta":1}`
			case c.method == "PUT":
				body = map[string]any{"content": deployLane, "version": "x"}
			}
			if code, ans := b.do(c.method, c.path, body); code != 404 {
				t.Errorf("%s %s = %d %v; want 404", c.method, c.path, code, ans)
			}
		}
		b.want(404, "POST", "/lane-editor/lanes", map[string]any{"id": id})
	}
	for _, in := range []map[string]any{
		{"folder": "../x", "id": "deploy-check"}, {"folder": "nobody", "id": "deploy-check"}, {"folder": "..", "id": "../x"},
		{"folder": "ada", "id": "no-such"}, {"folder": "ada/../ada", "id": "deploy-check"},
	} {
		b.want(404, "POST", "/lane-editor/adopt", in)
	}
	if b.snapshot() != before {
		t.Error("a refused request wrote something")
	}
	// The same refusals when the file's own text carries the path-like id.
	b.want(400, "POST", "/lane-editor/new", map[string]any{"content": strings.Replace(deployLane, "deploy-check", "../evil", 1)})
	if _, err := os.Stat(filepath.Join(b.dir, ".jaira", "evil.md")); err == nil {
		t.Error("a lane id escaped the lane directory")
	}
}

func TestWebLaneFileSaveRefusalsLeaveTheFileAlone(t *testing.T) {
	b := newCfgBoard(t)
	b.newLane(deployLane)
	f := b.want(200, "GET", "/lane-editor/lanes/deploy-check/file", nil)
	ver := f["version"].(string)
	if f["content"] != deployLane {
		t.Fatalf("content = %q", f["content"])
	}
	before := b.snapshot()
	save := func(content, version string) (int, map[string]any) {
		return b.do("PUT", "/lane-editor/lanes/deploy-check/file", map[string]any{"content": content, "version": version})
	}
	for name, content := range map[string]string{
		"empty":           "",
		"blank":           "\n\n",
		"no frontmatter":  "# just a prompt\n",
		"broken YAML":     "---\nid: deploy-check\nname: [unclosed\n---\n\nbody\n",
		"unterminated":    "---\nid: deploy-check\n",
		"no id":           "---\nname: x\n---\n\nbody\n",
		"over a megabyte": deployLane + strings.Repeat("x", 1<<20),
	} {
		if code, ans := save(content, ver); code != 400 {
			t.Errorf("%s: %d %v; want 400", name, code, ans)
		}
	}
	// A moved id: onto another lane's id and onto a free one are both refused.
	other := b.pageIDs()[0]
	for _, id := range []string{other, "something-else"} {
		if code, ans := save(strings.Replace(deployLane, "id: deploy-check", "id: "+id, 1), ver); code != 409 || ans["stale"] != nil {
			t.Errorf("id %s: %d %v; want 409 without stale", id, code, ans)
		}
	}
	// A stale version.
	if code, ans := save(deployLane+"\nmore\n", "stale"); code != 409 || ans["stale"] != true {
		t.Errorf("stale = %d %v", code, ans)
	}
	if b.snapshot() != before {
		t.Error("a refused save changed a file")
	}
	// The accepted save is a new version, and the old one is stale now.
	edited := strings.Replace(deployLane, "Check the deploy.", "Check the deploy twice.", 1)
	code, ans := save(edited, ver)
	if code != 200 || ans["version"] == ver {
		t.Fatalf("save = %d %v", code, ans)
	}
	if code, ans := save(deployLane, ver); code != 409 || ans["stale"] != true {
		t.Errorf("a second save with the old version = %d %v", code, ans)
	}
}

func TestWebLaneFileCRLFSavesAndLoadsLikeLF(t *testing.T) {
	b := newCfgBoard(t)
	b.newLane(deployLane)
	f := b.want(200, "GET", "/lane-editor/lanes/deploy-check/file", nil)
	crlf := strings.ReplaceAll(strings.Replace(deployLane, "Check the deploy.", "Windows saved this.", 1), "\n", "\r\n")
	b.want(200, "PUT", "/lane-editor/lanes/deploy-check/file", map[string]any{"content": crlf, "version": f["version"]})
	set, err := lane.Load(b.dir)
	if err != nil {
		t.Fatal(err)
	}
	l, ok := set.Get("deploy-check")
	if !ok || l.Description != "Windows saved this." || !strings.Contains(l.Prompt, "Look at the deploy.") {
		t.Fatalf("lane = %+v", l)
	}
	// A CRLF file loads on the page the way it does for the CLI.
	got := b.want(200, "GET", "/lane-editor/lanes/deploy-check/file", nil)
	if got["content"] != crlf {
		t.Errorf("content = %q", got["content"])
	}
	b.newLane(strings.ReplaceAll(strings.Replace(deployLane, "deploy-check", "second-check", 1), "\n", "\r\n"))
	if !hasID(b.laneIDs(), "second-check") {
		t.Errorf("CRLF new lane is not on the board: %v", b.laneIDs())
	}
}

func TestWebNewLaneRules(t *testing.T) {
	b := newCfgBoard(t)
	before := b.snapshot()
	b.want(400, "POST", "/lane-editor/new", map[string]any{"content": lane.Template}) // the placeholder id
	b.want(400, "POST", "/lane-editor/new", map[string]any{"content": ""})
	if ans := b.want(409, "POST", "/lane-editor/new", map[string]any{"content": strings.Replace(deployLane, "deploy-check", b.pageIDs()[0], 1)}); ans["stale"] != nil {
		t.Errorf("an id the board has is not a changed file: %v", ans)
	}
	if b.snapshot() != before {
		t.Error("a refused new lane wrote something")
	}
	ans := b.newLane(deployLane)
	if ans["id"] != "deploy-check" || !strings.Contains(ans["message"].(string), "catalogue") {
		t.Errorf("answer = %v %v", ans["id"], ans["message"])
	}
	if got, _ := os.ReadFile(b.laneFile("deploy-check")); string(got) != deployLane {
		t.Errorf("board file = %q", got)
	}
	if got, _ := os.ReadFile(filepath.Join(b.catalogue, "deploy-check.md")); string(got) != deployLane {
		t.Errorf("catalogue file = %q", got)
	}
	b.want(409, "POST", "/lane-editor/new", map[string]any{"content": deployLane})
	if !hasID(b.laneIDs(), "deploy-check") {
		t.Error("the CLI does not list the new lane")
	}
}

func TestWebLaneEditWritesThroughToTheCatalogueAndRefreshPullsBack(t *testing.T) {
	b := newCfgBoard(t)
	b.newLane(deployLane)
	f := b.want(200, "GET", "/lane-editor/lanes/deploy-check/file", nil)
	edited := strings.Replace(deployLane, "Check the deploy.", "Check it all.", 1)
	ans := b.want(200, "PUT", "/lane-editor/lanes/deploy-check/file", map[string]any{"content": edited, "version": f["version"]})
	if got, _ := os.ReadFile(filepath.Join(b.catalogue, "deploy-check.md")); string(got) != edited {
		t.Errorf("catalogue = %q; want the edit written through (%v)", got, ans["message"])
	}
	// The catalogue changes under the board: the lane is drifted, refresh pulls it.
	b.want(409, "POST", "/lane-editor/lanes/deploy-check/refresh", nil)
	cat := filepath.Join(b.catalogue, "deploy-check.md")
	newer := strings.Replace(edited, "Check it all.", "Check it by hand.", 1)
	if err := os.WriteFile(cat, []byte(newer), 0o644); err != nil {
		t.Fatal(err)
	}
	var drifted bool
	for _, l := range b.want(200, "GET", "/lane-editor", nil)["lanes"].([]any) {
		if m := l.(map[string]any); m["id"] == "deploy-check" {
			drifted = m["drifted"] == true
		}
	}
	if !drifted {
		t.Fatal("the lane does not show as drifted")
	}
	b.want(200, "POST", "/lane-editor/lanes/deploy-check/refresh", nil)
	if got, _ := os.ReadFile(b.laneFile("deploy-check")); string(got) != newer {
		t.Errorf("board file = %q", got)
	}
}

func TestWebEditOfAnAvailableBuiltinMakesACatalogueOverride(t *testing.T) {
	b := newCfgBoard(t)
	av := b.want(200, "GET", "/lane-editor", nil)["available"].([]any)
	id := av[0].(map[string]any)["id"].(string)
	f := b.want(200, "GET", "/lane-editor/lanes/"+id+"/file", nil)
	if f["builtin"] != true {
		t.Fatalf("file = %v", f)
	}
	if _, err := os.Stat(filepath.Join(b.catalogue, id+".md")); err == nil {
		t.Fatal("reading the file wrote an override")
	}
	edited := f["content"].(string) + "\nExtra line.\n"
	b.want(200, "PUT", "/lane-editor/lanes/"+id+"/file", map[string]any{"content": edited, "version": f["version"]})
	if got, _ := os.ReadFile(filepath.Join(b.catalogue, id+".md")); string(got) != edited {
		t.Errorf("override = %q", got)
	}
	// The built-in itself is untouched: another read answers the override.
	if got := b.want(200, "GET", "/lane-editor/lanes/"+id+"/file", nil); got["content"] != edited {
		t.Errorf("read back = %v", got["content"])
	}
}

func TestWebAdoptASharedLane(t *testing.T) {
	b := newCfgBoard(t)
	dir := filepath.Join(b.dir, ".jaira", "shared", "ben")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "x.md"), []byte(deployLane), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "broken.md"), []byte("not a lane"), 0o644); err != nil {
		t.Fatal(err)
	}
	ed := b.want(200, "GET", "/lane-editor", nil)
	sh := ed["shared"].([]any)
	if len(sh) != 1 || sh[0].(map[string]any)["prompt"] == "" || sh[0].(map[string]any)["folder"] != "ben" {
		t.Fatalf("shared = %v", sh)
	}
	if len(ed["warnings"].([]any)) == 0 {
		t.Error("the broken shared file is not warned about")
	}
	in := map[string]any{"folder": "ben", "id": "deploy-check"}
	b.want(200, "POST", "/lane-editor/adopt", in)
	if got, _ := os.ReadFile(filepath.Join(b.catalogue, "deploy-check.md")); string(got) != deployLane {
		t.Errorf("catalogue = %q", got)
	}
	b.want(409, "POST", "/lane-editor/adopt", in)
	in["overwrite"] = true
	b.want(200, "POST", "/lane-editor/adopt", in)
}

func TestWebConfigRoutesWriteOnlyJSON(t *testing.T) {
	b := newCfgBoard(t)
	r := webDo(t, b.h, "PATCH", "/api/repos/"+b.repo+"/settings", `{"logbook_days":3}`)
	if r.Code != 200 {
		t.Fatal(r.Code)
	}
	// A body over the limit is refused before anything is parsed.
	big := `{"content":"` + strings.Repeat("a", 2<<20) + `"}`
	if r := webDo(t, b.h, "POST", "/api/repos/"+b.repo+"/lane-editor/new", big); r.Code != 400 {
		t.Errorf("oversized = %d", r.Code)
	}
}

func hasID(ids []string, id string) bool { return indexOf(ids, id) >= 0 }

func indexOf(ids []string, id string) int {
	for i, v := range ids {
		if v == id {
			return i
		}
	}
	return -1
}

func TestWebLaneEditorOpensWhenSharedLanesCannotBeListed(t *testing.T) {
	b := newCfgBoard(t)
	if err := os.WriteFile(filepath.Join(b.dir, ".jaira", "shared"), []byte("not a folder\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	b.want(200, "GET", "/lane-editor", nil)
}
