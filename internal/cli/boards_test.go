package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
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

// newBoardRepo is an initialised repository with only today's board.
func newBoardRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	return dir
}

// Everything a board can do, without the TUI: pick lanes, land in the
// catalogue, be built in another repository from it, be published, listed and
// adopted on a teammate's machine — each with --json.
func TestBoardsPickSaveShareAndAdoptFromTheCLI(t *testing.T) {
	t.Setenv("JAIRA_USER", "berk")
	t.Setenv("JAIRA_HOME", t.TempDir())
	a, b := newBoardRepo(t), newBoardRepo(t)

	v := jsonCLI(t, a, "boards", "create", "video", "--lanes", "backlog,review,done", "--description", "Video work")
	if v["catalogue_saved"] != true || v["type"] != "" || len(v["lanes"].([]any)) != 3 {
		t.Fatalf("create --lanes: %v", v)
	}
	for _, args := range [][]string{
		{"boards", "create", "x", "--lanes", "backlog,nope", "--description", "d"},
		{"boards", "create", "x", "--lanes", "backlog", "--type", "code", "--description", "d"},
	} {
		if _, err := runCLI(t, a, args...); exitCode(err) != ExitUsage {
			t.Errorf("%v: exit %d (%v), want %d", args, exitCode(err), err, ExitUsage)
		}
	}

	types := jsonCLI(t, b, "boards", "types")
	found := false
	for _, row := range types["types"].([]any) {
		r := row.(map[string]any)
		if r["name"] == "video" {
			found = r["source"] == "catalogue" && r["description"] == "Video work"
		}
	}
	if !found {
		t.Fatalf("another repository's boards types does not offer the catalogue board: %v", types)
	}
	if c := jsonCLI(t, b, "boards", "create", "clips", "--type", "video", "--description", "Clips"); len(c["lanes"].([]any)) != 3 || c["catalogue_saved"] != true {
		t.Errorf("create from the catalogue type: %v", c)
	}

	p := jsonCLI(t, a, "boards", "publish", "video")
	if p["who"] != "berk" || !strings.HasSuffix(filepath.ToSlash(p["path"].(string)), ".jaira/shared/berk/boards/video") {
		t.Fatalf("publish: %v", p)
	}
	if _, err := runCLI(t, a, "boards", "publish", "video"); exitCode(err) != ExitValidation {
		t.Errorf("second publish: exit %d, want %d", exitCode(err), ExitValidation)
	}
	sh := jsonCLI(t, a, "boards", "shared")
	if sh["count"] != float64(1) {
		t.Fatalf("shared: %v", sh)
	}
	path := sh["boards"].([]any)[0].(map[string]any)["path"].(string)

	t.Setenv("JAIRA_HOME", t.TempDir()) // a teammate's machine
	ad := jsonCLI(t, a, "boards", "adopt", path)
	if ad["name"] != "video" || len(ad["lanes"].([]any)) != 3 {
		t.Fatalf("adopt: %v", ad)
	}
	if _, err := runCLI(t, a, "boards", "adopt", path); exitCode(err) != ExitValidation {
		t.Errorf("second adopt: exit %d, want %d", exitCode(err), ExitValidation)
	}
}

// --catalogue-only leaves the repository as it was; putting the board on a
// repository and publishing it are later steps of their own.
func TestBoardsCreateInTheCatalogueOnly(t *testing.T) {
	home := t.TempDir()
	t.Setenv("JAIRA_HOME", home)
	t.Setenv("JAIRA_USER", "berk")
	dir := newBoardRepo(t)
	files := func() (all []string) {
		t.Helper()
		err := filepath.WalkDir(filepath.Join(dir, ticket.DirName), func(p string, _ os.DirEntry, err error) error {
			all = append(all, p)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		return all
	}
	// The first command to read today's lanes sets them up, and says so.
	if out, err := runCLI(t, dir, "boards", "create", "first", "--lanes", "backlog,done", "--catalogue-only", "--description", "d"); err != nil || !strings.Contains(out, "warning: set up") {
		t.Errorf("the set-up of today's board was not said: %v\n%s", err, out)
	}
	before := files()
	v := jsonCLI(t, dir, "boards", "create", "video", "--lanes", "backlog,review,done", "--catalogue-only", "--description", "Video work")
	if v["catalogue"] != filepath.Join(home, "boards", "video") || v["catalogue_saved"] != true || v["lanes_dir"] != "" {
		t.Errorf("create --lanes --catalogue-only: %v", v)
	}
	// From a type it needs no repository at all.
	if out, err := runCLI(t, t.TempDir(), "boards", "create", "mine", "--catalogue-only", "--description", "Mine"); err != nil || !strings.Contains(out, "--type mine") {
		t.Errorf("create --type --catalogue-only outside a repository: %v\n%s", err, out)
	}
	for _, name := range []string{"video", "code", "default"} {
		if _, err := runCLI(t, dir, "boards", "create", name, "--catalogue-only", "--description", "other"); exitCode(err) != ExitValidation {
			t.Errorf("%s: exit %d (%v), want %d", name, exitCode(err), err, ExitValidation)
		}
	}
	if b, err := os.ReadFile(filepath.Join(home, "boards", "video", "description")); err != nil || string(b) != "Video work\n" {
		t.Errorf("the refused create changed the catalogue board: %q, %v", b, err)
	}
	if _, err := runCLI(t, dir, "boards", "publish", "video"); exitCode(err) != ExitUsage {
		t.Errorf("publish before the board is on the repository: exit %d (%v)", exitCode(err), err)
	}
	if after := files(); !slices.Equal(after, before) {
		t.Errorf("the repository changed:\n%v\nwant\n%v", after, before)
	}

	jsonCLI(t, dir, "boards", "create", "video", "--type", "video", "--description", "Video work")
	if p := jsonCLI(t, dir, "boards", "publish", "video"); p["name"] != "video" {
		t.Errorf("publish: %v", p)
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

// The board is written before it is saved to the catalogue, so a catalogue
// that cannot be written is a warning beside a board that is there.
func TestBoardsCreateSurvivesACatalogueItCannotWrite(t *testing.T) {
	home := t.TempDir()
	t.Setenv("JAIRA_HOME", home)
	if err := os.WriteFile(filepath.Join(home, "boards"), []byte("not a directory"), 0o644); err != nil {
		t.Fatal(err)
	}
	dir := newBoardRepo(t)
	out, err := runCLI(t, dir, "boards", "create", "video", "--description", "Video work")
	if err != nil || !strings.Contains(out, "not saved to your catalogue") {
		t.Errorf("err %v, output:\n%s", err, out)
	}
	var stdout, stderr strings.Builder
	root := newRoot("test")
	root.SetOut(&stdout)
	root.SetErr(&stderr)
	root.SetArgs([]string{"-C", dir, "--json", "boards", "create", "clips", "--description", "Clips"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	var v map[string]any
	if err := json.Unmarshal([]byte(stdout.String()), &v); err != nil {
		t.Fatalf("%v in %s", err, stdout.String())
	}
	if v["catalogue_saved"] != false || v["catalogue_error"] == "" || !strings.Contains(stderr.String(), "warning") {
		t.Errorf("--json: %v, stderr %q", v, stderr.String())
	}
}

// --lanes counts as given even when it is empty, as an unset shell variable
// makes it; and a refusal --force cannot lift does not advise it.
func TestBoardsRefusalsSayWhatHelps(t *testing.T) {
	t.Setenv("JAIRA_HOME", t.TempDir())
	t.Setenv("JAIRA_USER", "berk")
	dir := newBoardRepo(t)
	for _, empty := range []string{"", ",", " "} {
		if _, err := runCLI(t, dir, "boards", "create", "em", "--lanes", empty, "--description", "d"); exitCode(err) != ExitUsage {
			t.Errorf("--lanes %q: exit %d (%v), want %d", empty, exitCode(err), err, ExitUsage)
		}
	}
	// A board that cannot be written is no usage error about its lanes.
	if err := os.WriteFile(filepath.Join(dir, ticket.DirName, "boards"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := runCLI(t, dir, "boards", "create", "em", "--lanes", "backlog,done", "--description", "d"); exitCode(err) == ExitUsage || err == nil {
		t.Errorf("a failed write: exit %d (%v), want no usage error", exitCode(err), err)
	}
	if err := os.Remove(filepath.Join(dir, ticket.DirName, "boards")); err != nil {
		t.Fatal(err)
	}
	jsonCLI(t, dir, "boards", "create", "code", "--description", "d")
	path := jsonCLI(t, dir, "boards", "publish", "code")["path"].(string)
	for _, args := range [][]string{{"boards", "adopt", path}, {"boards", "adopt", path, "--force"}} {
		if _, err := runCLI(t, dir, args...); exitCode(err) != ExitValidation || strings.Contains(err.Error(), "--force") {
			t.Errorf("%v: exit %d, %v; want %d and no word of --force", args, exitCode(err), err, ExitValidation)
		}
	}
}
