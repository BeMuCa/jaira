package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
)

// newTwoBoards is a repository with today's board and a second board,
// "video", whose lanes are script, render and done — none of them on today's
// board but done.
func newTwoBoards(t *testing.T) string {
	t.Helper()
	return addVideoBoard(t, t.TempDir())
}

// addVideoBoard sets up both boards of newTwoBoards in dir.
func addVideoBoard(t *testing.T, dir string) string {
	t.Helper()
	t.Setenv("JAIRA_USER", "berk")
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	lanes := filepath.Join(dir, ticket.DirName, "boards", "video", "lanes")
	if err := os.MkdirAll(lanes, 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"script.md": "---\nid: script\nname: Script\nprecedence: 10\nrequires-specified: true\n---\n",
		"render.md": "---\nid: render\nname: Render\nafter: script\nprecedence: 20\n---\n",
		"done.md":   "---\nid: done\nname: Done\nafter: render\nprecedence: 60\nterminal: true\n---\n",
		"order":     "script\nrender\ndone\n",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(lanes, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func listed(t *testing.T, m map[string]any) []string {
	t.Helper()
	var out []string
	for _, row := range m["tickets"].([]any) {
		out = append(out, row.(map[string]any)["handle"].(string))
	}
	return out
}

// A ticket created on a board runs through that board's lanes and is listed
// there, and only there: list and next without --board are today's board,
// exactly as before there were several.
func TestCreateListNextTakeABoard(t *testing.T) {
	dir := newTwoBoards(t)

	v := jsonCLI(t, dir, "create", "intro", "--board", "video", "--goal", "g", "--context", "c", "--dod", "d", "--assignee", "berk")
	if v["board"] != "video" || v["status"] != "script" {
		t.Fatalf("created on video: board %v, status %v; want video, script", v["board"], v["status"])
	}
	d := jsonCLI(t, dir, "create", "code", "--goal", "g", "--context", "c", "--dod", "d", "--assignee", "berk")
	if d["board"] != "" || d["status"] != "backlog" {
		t.Fatalf("created without --board: board %v, status %v; want today's board, backlog", d["board"], d["status"])
	}
	raw, err := os.ReadFile(jsonCLI(t, dir, "show", d["handle"].(string))["path"].(string))
	if err != nil || strings.Contains(string(raw), "board:") {
		t.Errorf("a ticket on today's board carries a board: line:\n%s", raw)
	}

	vh, dh := v["handle"].(string), d["handle"].(string)
	if got := listed(t, jsonCLI(t, dir, "list")); len(got) != 1 || got[0] != dh {
		t.Errorf("list: %v, want only %s", got, dh)
	}
	if got := listed(t, jsonCLI(t, dir, "list", "--board", "video")); len(got) != 1 || got[0] != vh {
		t.Errorf("list --board video: %v, want only %s", got, vh)
	}
	if got := listed(t, jsonCLI(t, dir, "next", "--board", "video")); len(got) != 1 || got[0] != vh {
		t.Errorf("next --board video: %v, want %s", got, vh)
	}
	if got := listed(t, jsonCLI(t, dir, "next", "--all")); len(got) != 0 && got[0] == vh {
		t.Errorf("next on today's board handed out the video ticket: %v", got)
	}

	// show needs no --board: it reads the board off the ticket, and judges
	// the ticket by that board's lanes.
	sh := jsonCLI(t, dir, "show", vh)
	if sh["board"] != "video" || sh["status_known"] != true || sh["next_lane"] != "render" {
		t.Errorf("show: board %v, status_known %v, next_lane %v; want video, true, render",
			sh["board"], sh["status_known"], sh["next_lane"])
	}
	if out, err := runCLI(t, dir, "move", vh, "--to", "render"); err != nil {
		t.Fatalf("move on the video board: %v\n%s", err, out)
	}
}

// A board name with nothing behind it is a mistake, not a new board.
func TestUnknownBoardIsRefused(t *testing.T) {
	dir := newTwoBoards(t)
	for _, args := range [][]string{
		{"create", "x", "--board", "vidoe"},
		{"list", "--board", "vidoe"},
		{"next", "--board", "vidoe"},
	} {
		_, err := runCLI(t, dir, args...)
		if exitCode(err) != ExitUsage || !strings.Contains(err.Error(), "default, video") {
			t.Errorf("%v: exit %d (%v), want %d naming the boards there", args, exitCode(err), err, ExitUsage)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, ticket.DirName, "boards", "vidoe")); !os.IsNotExist(err) {
		t.Errorf("a mistyped --board left a directory behind: %v", err)
	}
}

// Changing boards is one line; a lane the new board lacks puts the ticket in
// its first lane, and jaira says so.
func TestSetBoardMovesToFirstLaneWhenItsLaneIsMissing(t *testing.T) {
	dir := newTwoBoards(t)
	d := jsonCLI(t, dir, "create", "code", "--goal", "g", "--context", "c", "--dod", "d")
	h := d["handle"].(string)

	out, err := runCLI(t, dir, "set", h, "board=video")
	if err != nil {
		t.Fatalf("set board=video: %v\n%s", err, out)
	}
	if !strings.Contains(out, `no lane "backlog"`) || !strings.Contains(out, "now in script") {
		t.Errorf("set board did not say where the ticket landed:\n%s", out)
	}
	sh := jsonCLI(t, dir, "show", h)
	if sh["board"] != "video" || sh["status"] != "script" {
		t.Errorf("after set board=video: board %v, status %v; want video, script", sh["board"], sh["status"])
	}

	// done is on both boards, so a ticket in done keeps its lane and is not
	// told anything; back on today's board through its name.
	if out, err := runCLI(t, dir, "move", h, "--to", "done", "--force"); err != nil {
		t.Fatalf("move to done: %v\n%s", err, out)
	}
	out, err = runCLI(t, dir, "set", h, "board=default")
	if err != nil || strings.Contains(out, "first lane") {
		t.Fatalf("set board=default: %v\n%s", err, out)
	}
	sh = jsonCLI(t, dir, "show", h)
	if sh["board"] != "" || sh["status"] != "done" {
		t.Errorf("after set board=default: board %v, status %v; want today's board, done", sh["board"], sh["status"])
	}

	if out, err := runCLI(t, dir, "set", h, "board=vidoe"); exitCode(err) != ExitUsage {
		t.Errorf("set board to a board that does not exist: exit %d\n%s", exitCode(err), out)
	}
}

// A board from before there were several has no boards/ directory and no
// ticket with a board: line, and runs exactly as it did.
func TestSingleBoardRunsUnchanged(t *testing.T) {
	t.Setenv("JAIRA_USER", "berk")
	dir := t.TempDir()
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	c := jsonCLI(t, dir, "create", "old", "--goal", "g", "--context", "c", "--dod", "d", "--assignee", "berk")
	h := c["handle"].(string)
	if got := listed(t, jsonCLI(t, dir, "list")); len(got) != 1 || got[0] != h {
		t.Errorf("list: %v, want %s", got, h)
	}
	if got := listed(t, jsonCLI(t, dir, "list", "--board", "default")); len(got) != 1 || got[0] != h {
		t.Errorf("list --board default: %v, want %s", got, h)
	}
	if out, err := runCLI(t, dir, "move", h, "--to", "todo"); err != nil {
		t.Fatalf("move: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(dir, ticket.DirName, "boards")); !os.IsNotExist(err) {
		t.Errorf("a single board grew a boards/ directory: %v", err)
	}
}

// jaira boards is what a teamlead reads to choose a board: every board, today's
// as "default", with its open tickets and its description — today's board set
// up from the built-ins says it is for code, a description wrapped by hand
// reads back as one line, a missing one says where it goes.
func TestBoardsListsEveryBoardWithItsDescription(t *testing.T) {
	dir := newTwoBoards(t)
	desc := filepath.Join(dir, ticket.DirName, "boards", "video", "lanes", "description")
	if err := os.WriteFile(desc, []byte("Videos made from demos:\n  script, render.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	jsonCLI(t, dir, "create", "intro", "--board", "video", "--goal", "g", "--context", "c", "--dod", "d")

	v := jsonCLI(t, dir, "boards")
	rows := v["boards"].([]any)
	if len(rows) != 2 {
		t.Fatalf("boards: %v, want default and video", rows)
	}
	def, vid := rows[0].(map[string]any), rows[1].(map[string]any)
	if def["name"] != "default" || def["description"] != "Changes to this repository's code: features, fixes, refactors, tests and docs." || def["open"] != float64(0) {
		t.Errorf("default row: %v", def)
	}
	if vid["name"] != "video" || vid["description"] != "Videos made from demos: script, render." || vid["open"] != float64(1) || vid["description_file"] != desc {
		t.Errorf("video row: %v", vid)
	}

	if err := os.Remove(desc); err != nil {
		t.Fatal(err)
	}
	out, err := runCLI(t, dir, "boards")
	if err != nil {
		t.Fatalf("boards: %v\n%s", err, out)
	}
	if !strings.Contains(out, "no description yet — write one into .jaira/boards/video/lanes/description") {
		t.Errorf("a board without a description does not say where it goes:\n%s", out)
	}
}

// What a worker or a dispatcher runs on a ticket of another board works that
// board's lanes: next --per-lane --board finds it in its own lane, and the
// lane's brief and the move come from the ticket's board without --board.
func TestWorkerPathRunsTheTicketsBoard(t *testing.T) {
	dir := newTwoBoards(t)
	render := filepath.Join(dir, ticket.DirName, "boards", "video", "lanes", "render.md")
	body := "---\nid: render\nname: Render\nafter: script\nprecedence: 20\nagentic: true\nmodel-tier: cheap\noutput-produces: [outcome-what]\n---\n\n# Prompt\n\nRender the film.\n"
	if err := os.WriteFile(render, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	h := jsonCLI(t, dir, "create", "intro", "--board", "video", "--goal", "g", "--context", "c", "--dod", "d", "--assignee", "berk")["handle"].(string)
	if out, err := runCLI(t, dir, "move", h, "--to", "render"); err != nil {
		t.Fatalf("move to render: %v\n%s", err, out)
	}

	per := jsonCLI(t, dir, "next", "--per-lane", "--board", "video")
	if per["count"] != float64(1) || per["lanes"].([]any)[0].(map[string]any)["lane"] != "render" {
		t.Errorf("next --per-lane --board video: %v, want the ticket in render", per)
	}
	if per := jsonCLI(t, dir, "next", "--per-lane"); per["count"] != float64(0) {
		t.Errorf("next --per-lane on today's board handed out the video ticket: %v", per)
	}
	brief := jsonCLI(t, dir, "show", h, "--for-lane", "render")
	if !strings.Contains(brief["prompt"].(string), "Render the film.") || brief["model_tier"] != "cheap" {
		t.Errorf("--for-lane render: %v, want the video board's render lane", brief)
	}
}

// validate judges each ticket by its own board's lanes: a ticket in a lane
// only its board has is valid, not read-only.
func TestValidateChecksEachTicketAgainstItsBoard(t *testing.T) {
	dir := newTwoBoards(t)
	jsonCLI(t, dir, "create", "intro", "--board", "video", "--goal", "g", "--context", "c", "--dod", "d", "--assignee", "berk")
	v := jsonCLI(t, dir, "validate")
	for _, p := range v["problems"].([]any) {
		if p.(map[string]any)["code"] == "unknown_lane" {
			t.Errorf("validate calls a video ticket's lane unknown: %v", p)
		}
	}
}

// The merge driver measures progress in the ticket's own board's lanes:
// today's board knows neither script nor render, and would keep ours however
// far the other side got.
func TestMergeDriverUsesTheTicketsBoard(t *testing.T) {
	dir := newTwoBoards(t)
	doc := func(status string) string {
		return "---\nid: 01M4X5JKRN4AV3KX56SES0EG0M\ntitle: t\nboard: video\nstatus: " + status +
			"\ncreated-at: 2026-10-17T12:00:00Z\nupdated-at: 2026-10-17T12:00:00Z\n---\n"
	}
	paths := map[string]string{}
	for side, status := range map[string]string{"base": "done", "ours": "script", "theirs": "render"} {
		p := filepath.Join(t.TempDir(), side+".md")
		if err := os.WriteFile(p, []byte(doc(status)), 0o644); err != nil {
			t.Fatal(err)
		}
		paths[side] = p
	}
	if out, err := runCLI(t, dir, "merge-driver", paths["base"], paths["ours"], paths["theirs"]); err != nil {
		t.Fatalf("merge-driver: %v\n%s", err, out)
	}
	got, _ := os.ReadFile(paths["ours"])
	if !strings.Contains(string(got), "status: render") {
		t.Errorf("the further lane on the video board did not win:\n%s", got)
	}
}

// lanes --board reads another board's lanes, which is how the cockpit tells
// whose lane a ticket there waits in; a board with nothing behind it is a
// usage error, as on list. requires_question names the human lane, which
// human_exit does not.
func TestLanesTakeABoard(t *testing.T) {
	dir := newTwoBoards(t)
	ids := func(v map[string]any) map[string]map[string]any {
		out := map[string]map[string]any{}
		for _, row := range v["lanes"].([]any) {
			l := row.(map[string]any)
			out[l["id"].(string)] = l
		}
		return out
	}
	video := ids(jsonCLI(t, dir, "lanes", "--board", "video"))
	if len(video) != 3 || video["script"] == nil || video["render"] == nil || video["done"] == nil {
		t.Errorf("lanes --board video: %v, want script, render and done", video)
	}
	today := ids(jsonCLI(t, dir, "lanes"))
	if today["script"] != nil || today["human"]["requires_question"] != true || today["signoff"]["requires_question"] != false {
		t.Errorf("lanes: script %v, human %v, signoff %v; want no script, requires_question on human only", today["script"], today["human"], today["signoff"])
	}
	if _, err := runCLI(t, dir, "lanes", "--board", "vidoe"); exitCode(err) != ExitUsage {
		t.Errorf("lanes --board vidoe: exit %d (%v), want %d", exitCode(err), err, ExitUsage)
	}
}

// 'boards create' is the whole of setting a board up, for an agent too: it
// needs a description, refuses a board that exists and a type that does not,
// and the board it writes takes tickets at once.
func TestBoardsCreate(t *testing.T) {
	dir := newTwoBoards(t)

	if _, err := runCLI(t, dir, "boards", "create", "research"); exitCode(err) != ExitUsage || !strings.Contains(err.Error(), "--description") {
		t.Errorf("create without --description: exit %d (%v), want %d naming --description", exitCode(err), err, ExitUsage)
	}
	if _, err := runCLI(t, dir, "boards", "create", "research", "--type", "nope", "--description", "x"); exitCode(err) != ExitUsage {
		t.Errorf("create with an unknown type: exit %d (%v), want %d", exitCode(err), err, ExitUsage)
	}
	for _, name := range []string{"video", "default"} {
		if _, err := runCLI(t, dir, "boards", "create", name, "--description", "x"); exitCode(err) != ExitValidation {
			t.Errorf("create %s, which exists: exit %d (%v), want %d", name, exitCode(err), err, ExitValidation)
		}
	}
	if d, _ := os.ReadFile(filepath.Join(dir, ticket.DirName, "boards", "video", "lanes", "order")); string(d) != "script\nrender\ndone\n" {
		t.Errorf("refused create changed video's order file: %q", d)
	}

	v := jsonCLI(t, dir, "boards", "create", "research", "--description", "Questions to find out before building")
	if v["name"] != "research" || v["type"] != "code" || v["lanes"].([]any)[0] != "backlog" {
		t.Errorf("create without --type: %v, want the code lanes", v)
	}
	rows := jsonCLI(t, dir, "boards")["boards"].([]any)
	if r := rows[1].(map[string]any); r["name"] != "research" || r["description"] != "Questions to find out before building" {
		t.Errorf("boards lists the new board as %v", r)
	}
	c := jsonCLI(t, dir, "create", "q", "--board", "research", "--goal", "g", "--context", "c", "--dod", "d", "--assignee", "berk")
	if c["board"] != "research" || c["status"] != "backlog" {
		t.Errorf("ticket on the new board: board %v, status %v", c["board"], c["status"])
	}

	types := jsonCLI(t, dir, "boards", "types")["types"].([]any)
	if len(types) == 0 || types[0].(map[string]any)["name"] != "code" || types[0].(map[string]any)["description"] == "" {
		t.Errorf("boards types: %v, want code with a description", types)
	}
}

// An idea runs through a project-idea board to signoff without a single
// commit — with the value check, which a new ticket starts with, and without
// it once unticked — and an agent cannot take it on into done; a person's
// acceptance without commits is TestAgentCannotStepOverAHumanExitLane.
func TestProjectIdeaRunsToSignoffWithoutCommits(t *testing.T) {
	t.Setenv("JAIRA_USER", "berk")
	dir := t.TempDir()
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	if out, err := runCLI(t, dir, "boards", "types"); err != nil || !strings.Contains(out, "project-idea") {
		t.Fatalf("boards types: %v\n%s", err, out)
	}
	if out, err := runCLI(t, dir, "boards", "create", "ideas", "--type", "project-idea", "--description", "Ideas"); err != nil {
		t.Fatalf("boards create: %v\n%s", err, out)
	}
	for _, value := range []bool{true, false} {
		v := jsonCLI(t, dir, "create", "an idea", "--board", "ideas", "--context", "c")
		h := v["handle"].(string)
		if v["status"] != "ideas" {
			t.Fatalf("created in %v, want ideas", v["status"])
		}
		step := func(args ...string) {
			t.Helper()
			if out, err := runCLI(t, dir, args...); err != nil {
				t.Fatalf("value=%v: %v: %v\n%s", value, args, err, out)
			}
		}
		if !value {
			step("dod", h, "--option", "value", "--todo")
		}
		step("move", h, "--to", "sharpen")
		step("set", h, "goal=g")
		step("dod", h, "1", "--text", "checked: a")
		step("move", h, "--to", "research")
		step("set", h, "prior-art=none")
		want := map[bool]string{true: "value", false: "cut"}[value]
		if got := jsonCLI(t, dir, "show", h)["next_lane"]; got != want {
			t.Fatalf("value=%v: next after research = %v, want %s", value, got, want)
		}
		if value {
			step("move", h, "--to", "value")
			step("set", h, "value-verdict=weak")
		}
		step("move", h, "--to", "cut")
		step("dod", h, "1", "--done", "--proof", "held")
		if _, err := runCLI(t, dir, "move", h, "--to", "done", "--what", "no-go", "--why", "exists", "--resolves", "a"); err == nil {
			t.Fatalf("value=%v: an agent moved the idea from cut past signoff into done", value)
		}
		// Nor by way of the default board, which has a parking lane.
		step("set", h, "board=default")
		step("move", h, "--to", "blocked", "--reason", "w")
		out, err := runCLI(t, dir, "move", h, "--to", "done", "--what", "no-go", "--why", "exists", "--resolves", "a", "--commits", "abc1234", "--dry-run")
		var coded *codedError
		if !errors.As(err, &coded) || coded.code != ExitValidation || !strings.Contains(err.Error(), "human checkpoint on the way") {
			t.Fatalf("value=%v: blocked -> done on the default board: %v\n%s", value, err, out)
		}
		step("set", h, "board=ideas")
		step("move", h, "--to", "cut")
		step("move", h, "--to", "signoff", "--what", "no-go", "--why", "exists", "--resolves", "a")
		if _, err := runCLI(t, dir, "move", h, "--to", "done"); err == nil {
			t.Fatalf("value=%v: an agent moved the idea on out of signoff", value)
		}
		if sh := jsonCLI(t, dir, "show", h); sh["status"] != "signoff" || len(sh["commits"].([]any)) != 0 {
			t.Errorf("value=%v: status %v, commits %v; want signoff, none", value, sh["status"], sh["commits"])
		}
	}
}

// A follow-up does not inherit the board of the ticket it follows, so create
// says where it went whenever the two differ, on stderr, --json included.
func TestCreateSaysWhichBoardAFollowUpIsOn(t *testing.T) {
	dir := newTwoBoards(t)
	onVideo := jsonCLI(t, dir, "create", "intro", "--board", "video")["handle"].(string)
	onDefault := jsonCLI(t, dir, "create", "code")["handle"].(string)

	const noBoard = "because no --board was given"
	for _, c := range []struct {
		name, follows string
		args          []string
		board         string // where the new ticket must be
		says          string // what stderr must hold; "" for silence
		noReason      bool
	}{
		{"parent on another board", onVideo, nil, "default", noBoard, false},
		{"parent on another board, --json", onVideo, []string{"--json"}, "default", noBoard, false},
		{"board named, parent on today's", onDefault, []string{"--board", "video"}, "video", "is on default", true},
		{"today's board named, parent on video", onVideo, []string{"--board", "default"}, "default", "is on video", true},
		{"both on today's", onDefault, nil, "default", "", true},
		{"both on video", onVideo, []string{"--board", "video"}, "video", "", true},
		{"no parent", "none", nil, "default", "", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			var out, errOut strings.Builder
			root := newRoot("test")
			root.SetOut(&out)
			root.SetErr(&errOut)
			root.SetArgs(append([]string{"-C", dir, "create", "found", "--follows", c.follows}, c.args...))
			if err := root.Execute(); err != nil {
				t.Fatalf("create: %v\n%s", err, errOut.String())
			}
			if !strings.Contains(out.String(), "[board "+c.board+"]") && !strings.Contains(out.String(), `"handle"`) {
				t.Errorf("the confirmation does not name board %s:\n%s", c.board, out.String())
			}
			if c.says == "" {
				if strings.Contains(errOut.String(), "which it follows") {
					t.Errorf("said something about the board with nothing to say:\n%s", errOut.String())
				}
				return
			}
			if !strings.Contains(errOut.String(), c.says) || !strings.Contains(errOut.String(), "is on board "+c.board) {
				t.Errorf("stderr: %q; want board %s and %q", errOut.String(), c.board, c.says)
			}
			if c.noReason && strings.Contains(errOut.String(), noBoard) {
				t.Errorf("claims no --board was given: %q", errOut.String())
			}
		})
	}
}

// With one board there is nothing to choose, and create says nothing about it.
func TestCreateNamesNoBoardWhereThereIsOne(t *testing.T) {
	dir := newTwoBoards(t)
	if err := os.RemoveAll(filepath.Join(dir, ticket.DirName, "boards")); err != nil {
		t.Fatal(err)
	}
	parent := jsonCLI(t, dir, "create", "code")["handle"].(string)
	out, err := runCLI(t, dir, "create", "found", "--follows", parent)
	if err != nil || strings.Contains(out, "board default") {
		t.Errorf("err %v, output:\n%s", err, out)
	}
}

// The followed ticket's file can be older than its ref; its board is the
// ref's, as list and show give it.
func TestCreateReadsTheFollowedTicketsBoardFromItsRef(t *testing.T) {
	dir := addVideoBoard(t, cloneWithRemotes(t, ""))
	parent := createTicket(t, dir, "intro")
	if out, err := runAndSend(t, dir, "pull", parent); err != nil {
		t.Fatalf("pull: %v\n%s", err, out)
	}
	path := jsonOf(t, dir, "show", parent)["path"].(string)
	old, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if out, err := runAndSend(t, dir, "set", parent, "board=video"); err != nil {
		t.Fatalf("set board=video: %v\n%s", err, out)
	}
	if err := os.WriteFile(path, old, 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := runAndSend(t, dir, "create", "found", "--follows", parent)
	if err != nil || !strings.Contains(out, "which it follows, is on video") {
		t.Errorf("err %v; create read the board off the stale file:\n%s", err, out)
	}
}
