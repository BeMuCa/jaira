package cli

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/milestone"
	"github.com/BeMuCa/jaira/core/web"
)

// roadmapBoard is a writeBoard that talks to the roadmap endpoints.
type roadmapBoard struct{ *writeBoard }

func newRoadmapBoard(t *testing.T) roadmapBoard {
	return roadmapBoard{newWriteBoard(t)}
}

func (b roadmapBoard) url(path string) string { return strings.TrimSuffix(b.base, "/tickets") + path }

func (b roadmapBoard) call(method, path, body string) (int, string) {
	b.t.Helper()
	w := webDo(b.t, b.h, method, b.url(path), body)
	return w.Code, w.Body.String()
}

func (b roadmapBoard) want(code int, method, path, body string) string {
	b.t.Helper()
	got, ans := b.call(method, path, body)
	if got != code {
		b.t.Fatalf("%s %s %s = %d %s; want %d", method, path, body, got, ans, code)
	}
	return ans
}

func (b roadmapBoard) roadmap() web.RoadmapData {
	b.t.Helper()
	var d web.RoadmapData
	if err := json.Unmarshal([]byte(b.want(200, "GET", "/roadmap", "")), &d); err != nil {
		b.t.Fatal(err)
	}
	return d
}

func (b roadmapBoard) ms(name string) web.RoadmapMilestone {
	b.t.Helper()
	for _, m := range b.roadmap().Milestones {
		if m.Name == name {
			return m
		}
	}
	b.t.Fatalf("no milestone %q on the roadmap", name)
	return web.RoadmapMilestone{}
}

// ls is 'jaira milestone ls --json' by name: what the command line sees.
func (b roadmapBoard) ls() map[string]map[string]any {
	out := map[string]map[string]any{}
	for _, m := range jsonCLI(b.t, b.dir, "milestone", "ls")["milestones"].([]any) {
		m := m.(map[string]any)
		out[m["name"].(string)] = m
	}
	return out
}

func (b roadmapBoard) create(name, goal string, after ...string) string {
	b.t.Helper()
	j, _ := json.Marshal(web.MilestoneInput{Name: name, Goal: goal, After: after})
	var ans struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(b.want(200, "POST", "/milestones", string(j))), &ans); err != nil || ans.ID == "" {
		b.t.Fatalf("create %s: %v", name, err)
	}
	return ans.ID
}

// twins writes two milestone files with one name, which only a hand edit or
// two machines can make: 'jaira milestone create' refuses the second.
func (b roadmapBoard) twins(name string) {
	b.t.Helper()
	for range 2 {
		if err := milestone.New(name, 45, time.Now()).Save(b.dir); err != nil {
			b.t.Fatal(err)
		}
	}
}

func afterOf(m map[string]any) []string {
	var out []string
	for _, a := range m["after"].([]any) {
		out = append(out, a.(string))
	}
	return out
}

// A predecessor picked in a dialog can be taken off the roadmap before the
// dialog is sent: refused, not made a swimlane of its own.
func TestWebRoadmapCreateAfterAnUnplacedMilestoneIsRefused(t *testing.T) {
	b := newRoadmapBoard(t)
	a := b.create("a", "")
	b.want(200, "POST", "/milestones/"+a+"/unplace", "")
	for _, after := range []string{a, "a", "gone"} {
		if code, ans := b.call("POST", "/milestones", `{"name":"n","after":["`+after+`"]}`); code != 409 && code != 404 {
			t.Errorf("after %s = %d %s", after, code, ans)
		}
	}
	if _, ok := b.ls()["n"]; ok {
		t.Error("a refused create wrote the milestone")
	}

	// Connecting an existing one there is the same stale choice.
	if out, err := runCLI(t, b.dir, "milestone", "create", "loose"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	b.want(409, "POST", "/milestones/loose/connect", `{"after":["`+a+`"]}`)
	if _, placed := b.ls()["loose"]["after"]; placed {
		t.Error("a refused connect placed the milestone")
	}
}

// The [+] beside a milestone never offers a predecessor that is off the
// roadmap, and both of its writes land where it said they would.
func TestWebRoadmapRightPlusSkipsUnplacedPredecessors(t *testing.T) {
	for _, tc := range []struct {
		name, after string
		want        []string
	}{
		{"only one, off the roadmap", "off", nil},
		{"first off, second on", "off,on", []string{"on"}},
		{"first on, second off", "on,off", []string{"on"}},
		{"all off", "off,off2", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newRoadmapBoard(t)
			ids := map[string]string{"on": b.create("on", "")}
			cli := func(args ...string) {
				t.Helper()
				if out, err := runCLI(t, b.dir, append([]string{"milestone"}, args...)...); err != nil {
					t.Fatalf("%v\n%s", err, out)
				}
			}
			for _, n := range []string{"off", "off2", "loose"} {
				cli("create", n)
			}
			cli("create", "b", "--after", tc.after)
			want := []string{}
			for _, n := range tc.want {
				want = append(want, ids[n])
			}

			var cn web.Connectable
			ans := b.want(200, "GET", "/roadmap/connectable?kind=right&id="+b.ms("b").ID, "")
			if err := json.Unmarshal([]byte(ans), &cn); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(cn.After, want) {
				t.Fatalf("right of b writes after %v; want %v", cn.After, want)
			}
			if !slices.ContainsFunc(cn.Choices, func(c web.RoadmapChoice) bool { return c.Label == "loose" }) {
				t.Fatalf("loose is not offered: %+v", cn.Choices)
			}
			b.create("made", "", cn.After...)
			j, _ := json.Marshal(map[string]any{"after": cn.After})
			b.want(200, "POST", "/milestones/loose/connect", string(j))
			for _, n := range []string{"made", "loose"} {
				m, ok := b.ls()[n]
				if !ok || m["after"] == nil {
					t.Fatalf("%s is not on the roadmap: %v", n, m)
				}
				if got := afterOf(m); !slices.Equal(got, want) {
					t.Errorf("%s after %v; want %v", n, got, want)
				}
			}
		})
	}
}

func TestWebRoadmapCreateConnectEditColourUnplace(t *testing.T) {
	b := newRoadmapBoard(t)

	// An empty roadmap is data, not null: the page draws only the far [+].
	if raw := b.want(200, "GET", "/roadmap", ""); !strings.Contains(raw, `"bubbles":[]`) || !strings.Contains(raw, `"milestones":[]`) {
		t.Errorf("empty roadmap = %s", raw)
	}

	a := b.create("alpha", "first round")
	var cn web.Connectable
	json.Unmarshal([]byte(b.want(200, "GET", "/roadmap/connectable?kind=below&id="+a, "")), &cn)
	if !slices.Equal(cn.After, []string{a}) {
		t.Fatalf("below alpha writes after %v", cn.After)
	}
	bID := b.create("beta", "", cn.After...)
	c := b.create("gamma", "", a) // a second child of alpha
	_ = c
	ls := b.ls()
	if !slices.Equal(afterOf(ls["beta"]), []string{a}) || ls["alpha"]["goal"] != "first round" || ls["alpha"]["id"] != a {
		t.Errorf("milestone ls = %v", ls)
	}
	// The placement the roadmap reads is the one the terminal draws.
	d := b.roadmap()
	if len(d.Grid.Bubbles) != 3 || len(d.Grid.Lanes) != 1 || len(d.Grid.Arrows) != 2 {
		t.Errorf("grid = %+v", d.Grid)
	}
	if m := b.ms("beta"); !slices.Equal(m.AfterLabels, []string{"alpha"}) || !m.Placed {
		t.Errorf("beta = %+v", m)
	}

	// Beside beta is a sibling under alpha; the far [+] offers only what is off the roadmap.
	json.Unmarshal([]byte(b.want(200, "GET", "/roadmap/connectable?kind=right&id="+bID, "")), &cn)
	if !slices.Equal(cn.After, []string{a}) {
		t.Errorf("right of beta writes after %v", cn.After)
	}
	if out, err := runCLI(t, b.dir, "milestone", "create", "loose"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	json.Unmarshal([]byte(b.want(200, "GET", "/roadmap/connectable?kind=far", "")), &cn)
	if len(cn.After) != 0 || len(cn.Choices) != 1 || cn.Choices[0].Label != "loose" {
		t.Errorf("far offers %+v", cn)
	}

	// Connect places the loose one at the far [+] and gives a placed one an arrow.
	b.want(200, "POST", "/milestones/loose/connect", `{"after":["`+bID+`"]}`)
	if got := afterOf(b.ls()["loose"]); !slices.Equal(got, []string{bID}) {
		t.Errorf("loose after %v", got)
	}
	b.want(200, "POST", "/milestones/gamma/connect", `{"after":["loose"]}`)
	if got := afterOf(b.ls()["gamma"]); !slices.Equal(got, []string{a, b.ls()["loose"]["id"].(string)}) {
		t.Errorf("gamma after %v; want its place kept and an arrow added", got)
	}

	// Edit: a new name renames everywhere, the goal is one line however it came.
	b.want(200, "PATCH", "/milestones/beta", `{"name":"Beta Two","goal":"line one\r\nline two\nline three","after":["alpha"]}`)
	ls = b.ls()
	if _, old := ls["beta"]; old || ls["beta-two"]["goal"] != "line one line two line three" || ls["beta-two"]["id"] != bID {
		t.Errorf("after the rename: %v", ls)
	}
	if got := afterOf(ls["loose"]); !slices.Equal(got, []string{bID}) {
		t.Errorf("a rename must leave who follows it alone: %v", got)
	}

	// Next colour: the next one no other milestone wears.
	before := b.ms("alpha").Colour
	b.want(200, "POST", "/milestones/alpha/colour", ``)
	if after := b.ms("alpha").Colour; after == before {
		t.Errorf("colour stayed %d", after)
	}
	if int(b.ls()["alpha"]["color"].(float64)) != b.ms("alpha").Colour {
		t.Error("the colour the page reads is not the one in the file")
	}

	// Remove from the roadmap: its successors come after what it came after.
	b.want(200, "POST", "/milestones/beta-two/unplace", ``)
	ls = b.ls()
	if _, placed := ls["beta-two"]["after"]; placed {
		t.Error("beta-two is still on the roadmap")
	}
	if got := afterOf(ls["loose"]); !slices.Equal(got, []string{a}) {
		t.Errorf("loose after %v; want it re-attached to alpha", got)
	}
}

// Every refusal answers its class and writes nothing: the files are the same
// after as before.
func TestWebRoadmapRefusalsWriteNothing(t *testing.T) {
	b := newRoadmapBoard(t)
	a := b.create("alpha", "")
	bb := b.create("beta", "", a)
	// two milestones with one name make "twin" ambiguous
	b.twins("twin")
	gone := milestone.New("gone", 45, time.Now())
	gone.SetStatus(milestone.StatusFiled)
	if err := gone.Save(b.dir); err != nil {
		t.Fatal(err)
	}

	snapshot := func() string { j, _ := json.Marshal(b.ls()); return string(j) }
	before := snapshot()
	for _, c := range []struct {
		class              string
		code               int
		method, path, body string
	}{
		{"empty name", 400, "POST", "/milestones", `{"name":"  "}`},
		{"invalid name", 400, "POST", "/milestones", `{"name":"a/b"}`},
		{"invalid name on edit", 400, "PATCH", "/milestones/alpha", `{"name":"a/b"}`},
		{"empty name on edit", 400, "PATCH", "/milestones/alpha", `{"name":""}`},
		{"no body", 400, "POST", "/milestones", ``},
		{"unknown field", 400, "POST", "/milestones", `{"name":"x","colour":1}`},
		{"unknown kind", 400, "GET", "/roadmap/connectable?kind=up&id=" + a, ``},
		{"unknown milestone, edit", 404, "PATCH", "/milestones/nope", `{"name":"nope"}`},
		{"unknown milestone, connect", 404, "POST", "/milestones/nope/connect", `{"after":["alpha"]}`},
		{"unknown milestone, colour", 404, "POST", "/milestones/nope/colour", ``},
		{"unknown milestone, unplace", 404, "POST", "/milestones/nope/unplace", ``},
		{"unknown milestone, connectable", 404, "GET", "/roadmap/connectable?kind=below&id=nope", ``},
		{"unknown predecessor", 404, "POST", "/milestones", `{"name":"x","after":["nope"]}`},
		{"taken name", 409, "POST", "/milestones", `{"name":"Alpha"}`},
		{"taken name on rename", 409, "PATCH", "/milestones/beta", `{"name":"alpha"}`},
		{"loop on edit", 409, "PATCH", "/milestones/alpha", `{"name":"alpha","after":["beta"]}`},
		{"loop on connect", 409, "POST", "/milestones/alpha/connect", `{"after":["` + bb + `"]}`},
		{"itself as predecessor", 409, "POST", "/milestones/alpha/connect", `{"after":["alpha"]}`},
		{"ambiguous name", 409, "POST", "/milestones/twin/colour", ``},
		{"ambiguous predecessor", 409, "POST", "/milestones", `{"name":"x","after":["twin"]}`},
	} {
		if got, ans := b.call(c.method, c.path, c.body); got != c.code {
			t.Errorf("%s: %d %s; want %d", c.class, got, ans, c.code)
		}
		if after := snapshot(); after != before {
			t.Errorf("%s changed the board:\n%s\n%s", c.class, before, after)
			before = after
		}
	}
	for _, c := range [][3]string{
		{"PATCH", "/milestones/gone", `{"name":"gone"}`},
		{"POST", "/milestones/gone/colour", ``},
		{"POST", "/milestones/gone/connect", `{"after":["alpha"]}`},
		{"POST", "/milestones/gone/unplace", ``},
	} {
		if got, ans := b.call(c[0], c[1], c[2]); got != 409 {
			t.Errorf("filed milestone %s %s: %d %s; want 409", c[0], c[1], got, ans)
		}
	}
	if got := snapshot(); got != before {
		t.Errorf("a filed milestone was written:\n%s\n%s", before, got)
	}
}

// A rename that lands stays when the rest of the form is refused; the answer
// says so with its status and the page re-reads.
func TestWebRoadmapRenameThatLandsStaysWhenTheRestIsRefused(t *testing.T) {
	b := newRoadmapBoard(t)
	a := b.create("alpha", "")
	b.create("beta", "", a)
	// alpha after beta would close a loop; the checks run before the rename,
	// so nothing is written.
	b.want(409, "PATCH", "/milestones/alpha", `{"name":"first","after":["beta"]}`)
	if _, ok := b.ls()["alpha"]; !ok {
		t.Error("a form refused by its checks renamed the milestone")
	}
	// A refusal only the write itself finds — the milestone was filed after the
	// checks — is made by core/milestone's own tests; here the form that passes
	// its checks renames and writes the rest.
	b.want(200, "PATCH", "/milestones/alpha", `{"name":"first","goal":"g","after":[]}`)
	if m := b.ls()["first"]; m["id"] != a || m["goal"] != "g" {
		t.Errorf("first = %v", m)
	}
}

// The counts and the member rows are the terminal's: a ticket filed into the
// logbook is done and says where it is.
func TestWebRoadmapCountsALogbookTicketAsDone(t *testing.T) {
	b := newRoadmapBoard(t)
	b.create("round", "")
	open := b.writeBoard.create("Open one")
	filed := b.writeBoard.create("Filed one")
	for _, id := range []string{open, filed} {
		if out, err := runCLI(t, b.dir, "milestone", "add", "round", id); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
	}
	if out, err := runCLI(t, b.dir, "move", filed, "--to", "done", "--force"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	b.writeBoard.want(200, "POST", "/"+filed+"/logbook", ``)

	m := b.ms("round")
	if m.Done != 1 || m.Total != 2 || len(m.Members) != 2 {
		t.Fatalf("round = %+v", m)
	}
	where := map[string]string{}
	for _, r := range m.Members {
		where[r.ID] = r.Where
		if r.Handle == "" || r.Title == "" {
			t.Errorf("member %+v lacks its handle or title", r)
		}
	}
	if where[filed] != "logbook" || where[open] == "logbook" || where[open] == "" {
		t.Errorf("where = %v", where)
	}
}

// Two milestones with one name are told apart by their label, which carries
// the ID; names and goals travel as plain text.
func TestWebRoadmapTwinLabelsAndPlainText(t *testing.T) {
	b := newRoadmapBoard(t)
	html := `<img src=x onerror=alert(1)>`
	b.create("solo", html)
	b.twins("twin")
	var twins []string
	for _, m := range b.roadmap().Milestones {
		switch m.Name {
		case "twin":
			if m.Label != "twin-"+m.ID {
				t.Errorf("twin label %q", m.Label)
			}
			twins = append(twins, m.Label)
		case "solo":
			if m.Label != "solo" || m.Goal != html {
				t.Errorf("solo = %+v", m)
			}
		}
	}
	if len(twins) != 2 {
		t.Errorf("twins = %v", twins)
	}
	// A goal comes back exactly as typed (a flattened line), never interpreted.
	if g := b.ls()["solo"]["goal"]; g != html {
		t.Errorf("goal %v", g)
	}
}

// None given is not none chosen: connecting at the far [+] sends after [] and
// places the loose milestone as a swimlane top, as the terminal does; an edit
// that names no predecessors changes neither the place nor the arrows, and
// only an explicit [] makes a placed milestone a swimlane top.
func TestWebRoadmapEmptyPredecessorsClass(t *testing.T) {
	b := newRoadmapBoard(t)
	a := b.create("alpha", "")
	b.create("beta", "", a)
	for _, n := range []string{"loose", "loose2"} {
		if out, err := runCLI(t, b.dir, "milestone", "create", n); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
	}
	placed := func(n string) bool { _, ok := b.ls()[n]["after"]; return ok }

	// far [+]: connect with [] places it as its own swimlane.
	b.want(200, "POST", "/milestones/loose/connect", `{"after":[]}`)
	if !placed("loose") || len(afterOf(b.ls()["loose"])) != 0 {
		t.Errorf("far connect: %v", b.ls()["loose"])
	}

	// goal-only edit of an unplaced milestone, with and without an after key.
	for _, body := range []string{`{"name":"loose2","goal":"why"}`, `{"name":"loose2","goal":"why","after":null}`} {
		b.want(200, "PATCH", "/milestones/loose2", body)
		if placed("loose2") || b.ls()["loose2"]["goal"] != "why" {
			t.Errorf("%s re-placed it or lost the goal: %v", body, b.ls()["loose2"])
		}
	}

	// PATCH without after keeps predecessors; after [] drops them.
	b.want(200, "PATCH", "/milestones/beta", `{"name":"beta","goal":"g"}`)
	if got := afterOf(b.ls()["beta"]); !slices.Equal(got, []string{a}) {
		t.Errorf("PATCH without after: %v", got)
	}
	b.want(200, "PATCH", "/milestones/beta", `{"name":"beta","goal":"g","after":[]}`)
	if got := afterOf(b.ls()["beta"]); len(got) != 0 || !placed("beta") {
		t.Errorf("PATCH with after []: %v", got)
	}
}

// The terminal's key hint belongs to the terminal: the page's refusal of a
// taken name says only that it exists.
func TestWebRoadmapTakenNameRefusalCarriesNoTerminalKey(t *testing.T) {
	b := newRoadmapBoard(t)
	b.create("alpha", "")
	_, ans := b.call("POST", "/milestones", `{"name":"alpha"}`)
	if !strings.Contains(ans, "already exists") || strings.Contains(ans, "[+]") {
		t.Errorf("answer %s", ans)
	}
}
