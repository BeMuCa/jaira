package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/lane"
)

// openForNew writes the board's new-tickets file.
func openForNew(t *testing.T, dir, rule string) {
	t.Helper()
	if _, err := lane.Load(dir); err != nil { // writes the board's lane files
		t.Fatal(err)
	}
	if err := os.WriteFile(lane.NewTicketsPath(dir, ""), []byte(rule), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCreateRefusesALaneThatTakesNoNewTickets(t *testing.T) {
	dir := emptyStore(t)
	for _, id := range []string{"todo", "in-progress", "review", "signoff", "done", "blocked"} {
		out, err := runCLI(t, dir, "create", "probe", "--lane", id,
			"--assignee", "t", "--goal", "g", "--context", "c", "--dod", "d")
		if err == nil || !strings.Contains(err.Error(), "create it in: backlog") {
			t.Errorf("create --lane %s: err = %v, want a refusal naming backlog\n%s", id, err, out)
		}
		var ce *codedError
		if !errors.As(err, &ce) || ce.code != ExitValidation {
			t.Errorf("create --lane %s: %v, want exit %d", id, err, ExitValidation)
		}
	}
	// No flag gets past it.
	if _, err := runCLI(t, dir, "create", "probe", "--lane", "done", "--force"); err == nil {
		t.Error("create --lane done --force was accepted")
	}
	if n := len(ticketFiles(t, dir)); n != 0 {
		t.Errorf("%d ticket file(s) written by refused creates", n)
	}
}

// An idea needs its description and nothing else; what else is known already
// is kept.
func TestCreateAnIdea(t *testing.T) {
	dir := emptyStore(t)
	openForNew(t, dir, "")
	lanes := lane.ProjectLanesDir(dir)
	if err := os.WriteFile(filepath.Join(lanes, "ideas.md"),
		[]byte("---\nid: ideas\nname: Ideas\nprecedence: -5\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := runCLI(t, dir, "create", "bare", "--lane", "ideas")
	if err == nil || !strings.Contains(err.Error(), "--context") {
		t.Errorf("an idea without a description: err = %v, want one naming --context", err)
	}
	if n := len(ticketFiles(t, dir)); n != 0 {
		t.Errorf("%d ticket file(s) written by a refused create", n)
	}
	if out, err := runCLI(t, dir, "create", "described", "--lane", "ideas", "--context", "what if"); err != nil || strings.Contains(out, "Skipped") {
		t.Errorf("an idea with a description, which skips no lane: %v\n%s", err, out)
	}
	p := jsonCLI(t, dir, "create", "known", "--lane", "ideas", "--context", "c", "--goal", "g", "--dod", "d")
	if p["status"] != "ideas" || p["goal"] != "g" || p["definition_of_done"] != "d" {
		t.Errorf("status %v, goal %v, dod %v; want ideas, g, d", p["status"], p["goal"], p["definition_of_done"])
	}
}

func TestLanesSayWhichTakeNewTickets(t *testing.T) {
	dir := emptyStore(t)
	openForNew(t, dir, "todo: goal, context\n")
	for _, l := range jsonCLI(t, dir, "lanes")["lanes"].([]any) {
		m := l.(map[string]any)
		if m["takes_new"] != (m["id"] == "todo") {
			t.Errorf("lane %v: takes_new = %v", m["id"], m["takes_new"])
		}
	}
	out, err := runCLI(t, dir, "lanes")
	if err != nil || !strings.Contains(out, "New tickets: todo (needs goal, context)\n") {
		t.Errorf("lanes: %v\n%s", err, out)
	}
}

// The task mirror creates under the same rule: a task it refuses is named and
// left out, the others are mirrored, and the same payload is tried again.
func TestSyncTasksFollowsTheRuleForNewTickets(t *testing.T) {
	dir := emptyStore(t)
	openForNew(t, dir, "todo: goal\n")
	payload := filepath.Join(t.TempDir(), "tasks.json")
	if err := os.WriteFile(payload, []byte(`{"tasks":[{"id":"1","subject":"bare"},{"id":"2","subject":"full","description":"g"}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	p := jsonCLI(t, dir, "sync-tasks", "--file", payload)
	created, _ := p["created"].([]any)
	refused, _ := p["refused"].([]any)
	if len(created) != 1 || len(refused) != 1 || len(ticketFiles(t, dir)) != 1 {
		t.Fatalf("created %v, refused %v, %d file(s); want one each", created, refused, len(ticketFiles(t, dir)))
	}
	openForNew(t, dir, "todo\n")
	if p = jsonCLI(t, dir, "sync-tasks", "--file", payload); len(p["created"].([]any)) != 1 || len(ticketFiles(t, dir)) != 2 {
		t.Errorf("after the lane was opened further: %v, %d file(s); want the refused task mirrored", p, len(ticketFiles(t, dir)))
	}
}

// An empty lane refused because it is the last open one is not "occupied".
func TestRemoveTheLastLaneForNewTickets(t *testing.T) {
	dir := emptyStore(t)
	openForNew(t, dir, "review\n")
	_, err := runCLI(t, dir, "lanes", "remove", "review")
	var ce *codedError
	if !errors.As(err, &ce) || ce.code != ExitValidation || ce.reason != "last_new_ticket_lane" {
		t.Errorf("lanes remove review: %#v, want reason last_new_ticket_lane", err)
	}
}

// On a board with ideas and no backlog a task's text is the idea.
func TestSyncTasksIntoIdeas(t *testing.T) {
	dir := emptyStore(t)
	openForNew(t, dir, "todo: context\n")
	payload := filepath.Join(t.TempDir(), "tasks.json")
	if err := os.WriteFile(payload, []byte(`{"tasks":[{"id":"1","subject":"s","description":"what if"}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if p := jsonCLI(t, dir, "sync-tasks", "--file", payload); len(p["created"].([]any)) != 1 {
		t.Errorf("sync-tasks = %v, want the task mirrored", p)
	}
}

// A template's board decides the lanes like --board does, and --board wins.
func TestCreateTakesTheBoardFromTheTemplate(t *testing.T) {
	dir := emptyStore(t)
	openForNew(t, dir, "")
	video := filepath.Join(dir, ".jaira", "boards", "video", "lanes")
	if err := os.MkdirAll(video, 0o755); err != nil {
		t.Fatal(err)
	}
	for p, body := range map[string]string{
		filepath.Join(video, "script.md"):           "---\nid: script\n---\n",
		filepath.Join(dir, ".jaira", "template.md"): "---\nboard: video\n---\n# x\n",
	} {
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if p := jsonCLI(t, dir, "create", "a film"); p["board"] != "video" || p["status"] != "script" {
		t.Errorf("board %v, lane %v; want video, script", p["board"], p["status"])
	}
	if p := jsonCLI(t, dir, "create", "a fix", "--board", "default"); p["board"] != "" || p["status"] != "backlog" {
		t.Errorf("board %v, lane %v; want today's, backlog", p["board"], p["status"])
	}
}

// Creating straight into a later lane needs the board to open it, and it has to say what it
// skipped and which of the target lane's inputs are empty because of it: a
// ticket created into in-progress has no plan, and in-progress is told to
// carry out the plan.
func TestCreateIntoALaterLaneNamesWhatItSkipped(t *testing.T) {
	dir := emptyStore(t)
	openForNew(t, dir, "in-progress\n")
	out, err := runCLI(t, dir, "create", "probe", "--lane", "in-progress",
		"--assignee", "t", "--goal", "g", "--context", "c", "--dod", "d")
	if err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	// pre-process is option-gated and this ticket ticks no option, but it is
	// the lane that writes the plan reported empty below, so it is named;
	// brainstorm writes only the goal, which a flag gave, so it is not.
	skipped := ""
	for _, line := range strings.Split(out, "\n") {
		if s, ok := strings.CutPrefix(line, "Skipped on the way to in-progress: "); ok {
			skipped = ", " + s + ","
		}
	}
	if !strings.Contains(skipped, ", todo,") || !strings.Contains(skipped, ", pre-process,") || strings.Contains(skipped, "brainstorm") {
		t.Errorf("create --lane in-progress should name todo and pre-process but not brainstorm as skipped:\n%s", out)
	}
	// Only plan: goal, context and the definition of done were given as
	// flags, and a field a flag could have filled is not the skip's doing.
	if !strings.Contains(out, "Empty, though in-progress takes it as input: plan\n") {
		t.Errorf("create --lane in-progress did not say exactly the plan is empty:\n%s", out)
	}
}

func TestCreateIntoALaterLaneReportsItInJSON(t *testing.T) {
	dir := emptyStore(t)
	openForNew(t, dir, "in-progress\n")
	out, err := runCLI(t, dir, "--json", "create", "probe", "--lane", "in-progress",
		"--assignee", "t", "--goal", "g", "--context", "c", "--dod", "d")
	if err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	var payload struct {
		Skipped []string `json:"skipped_lanes"`
		Empty   []string `json:"empty_inputs"`
	}
	if err := json.Unmarshal([]byte(out), &payload); err != nil {
		t.Fatalf("decode: %v\n%s", err, out)
	}
	if len(payload.Skipped) == 0 {
		t.Errorf("skipped_lanes is empty:\n%s", out)
	}
	if len(payload.Empty) != 1 || payload.Empty[0] != "plan" {
		t.Errorf("empty_inputs = %v, want [plan]", payload.Empty)
	}
}

// Without --lane nothing changes: no skip report in the text and no new keys
// in the payload.
func TestCreateWithoutLaneReportsNoSkip(t *testing.T) {
	dir := emptyStore(t)
	out, err := runCLI(t, dir, "create", "probe",
		"--assignee", "t", "--goal", "g", "--context", "c", "--dod", "d")
	if err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	if strings.Contains(out, "Skipped") || strings.Contains(out, "takes it as input") {
		t.Errorf("an ordinary create reported a skip:\n%s", out)
	}
	out, err = runCLI(t, dir, "--json", "create", "probe2",
		"--assignee", "t", "--goal", "g", "--context", "c", "--dod", "d")
	if err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	if strings.Contains(out, "skipped_lanes") || strings.Contains(out, "empty_inputs") {
		t.Errorf("an ordinary create's payload carries skip keys:\n%s", out)
	}
}
