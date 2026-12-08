package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/project"
)

func pipelineModel(t *testing.T, w, h int) *Model {
	t.Helper()
	m := newTestModel(t, w, h)
	m.mode, m.graph = modePipeline, true
	return m
}

// The compact view exists to be glanced at while several agents run, so the
// whole flow and its order must be on one screen.
func TestPipelineShowsEveryStepInOrder(t *testing.T) {
	out := stripANSI(pipelineModel(t, 130, 34).renderPipeline())
	// "Human Review" does not fit the compact view's cell whole (see
	// renderStep's truncation), so this checks the prefix that survives it.
	for _, want := range []string{"Backlog", "Todo", "Pre-process", "HITL", "Review", "Human Rev", "Done"} {
		if !strings.Contains(out, want) {
			t.Errorf("step %q missing:\n%s", want, out)
		}
	}
	if !strings.Contains(out, "▶") {
		t.Error("no arrows between steps")
	}
	if strings.Index(out, "Backlog") > strings.Index(out, "Done") {
		t.Error("steps are not in pipeline order")
	}
}

// A cell whose name wraps is taller than its neighbours and the row stops
// lining up, which is why names are truncated rather than wrapped.
func TestPipelineCellsStayOneRowTall(t *testing.T) {
	m := pipelineModel(t, 130, 34)
	for _, line := range strings.Split(stripANSI(m.renderPipeline()), "\n") {
		if strings.Count(line, "╭") > 0 && strings.Count(line, "╮") != strings.Count(line, "╭") {
			t.Errorf("a cell border is broken across the row: %q", line)
		}
	}
}

func TestPipelineNavigationAndOpening(t *testing.T) {
	m := pipelineModel(t, 130, 34)
	m.laneIdx = 0
	m.pipelineKey("d")
	if m.laneIdx != 1 {
		t.Errorf("d did not move right: %d", m.laneIdx)
	}
	m.pipelineKey("a")
	if m.laneIdx != 0 {
		t.Errorf("a did not move left: %d", m.laneIdx)
	}
	m.pipelineKey("enter")
	if m.mode != modeLaneFocus {
		t.Error("enter did not open the step as a single-lane view")
	}
}

func TestPipelineTogglesFromTheBoard(t *testing.T) {
	m := newTestModel(t, 130, 34)
	m.mode = modeBoard
	m.key(tea.KeyPressMsg{Code: 'v', Text: "v"})
	if m.mode != modePipeline {
		t.Fatalf("v did not open the compact view (mode=%v)", m.mode)
	}
	m.key(tea.KeyPressMsg{Code: 'v', Text: "v"})
	if m.mode != modeBoard {
		t.Errorf("v did not return to the board (mode=%v)", m.mode)
	}
}

// A step that just received a ticket lights its incoming arrow, so movement is
// visible without reading counts.
func TestPipelineLightsTheArrowOnAFreshMove(t *testing.T) {
	m := pipelineModel(t, 130, 34)
	steps := m.pipelineSteps()
	var anyFresh bool
	for _, s := range steps {
		if s.fresh {
			anyFresh = true
		}
	}
	if !anyFresh {
		t.Fatal("the fixture has just-created tickets, so some step should be fresh")
	}
	// Age every ticket past the window and it should go quiet.
	for _, tk := range m.tickets {
		tk.UpdatedAt = time.Now().Add(-2 * recentMove)
	}
	for _, s := range m.pipelineSteps() {
		if s.fresh {
			t.Errorf("step %q still reads as fresh after ageing", s.name)
		}
	}
}

func TestPipelineDoesNotOverflow(t *testing.T) {
	for _, w := range []int{40, 80, 130, 200} {
		m := pipelineModel(t, w, 34)
		for _, line := range strings.Split(stripANSI(m.renderPipeline()), "\n") {
			if lipgloss.Width(line) > w {
				t.Errorf("width %d: line is %d cols: %q", w, lipgloss.Width(line), line)
			}
		}
	}
}

// Number keys switch project — in place, inside the running program. Quitting
// and restarting per switch dropped the alternate screen for a frame, which
// flashed the terminal through on every switch.
func TestPipelineSwitchesProjectByNumber(t *testing.T) {
	m := pipelineModel(t, 130, 34)
	other := newTestStore(t)
	m.projects = []project.Project{
		{Root: m.store.Root, Name: "current"},
		{Root: other.Root, Name: "other"},
	}
	quit, _ := m.pipelineKey("2")
	if quit {
		t.Fatal("switching boards must not quit the program")
	}
	if m.store.Root != other.Root {
		t.Errorf("store root = %q, want the other board %q", m.store.Root, other.Root)
	}
	if m.mode != modePipeline {
		t.Error("switching boards changed the view mode")
	}

	// Choosing the project already open is a no-op, not a pointless reload.
	m2 := pipelineModel(t, 130, 34)
	m2.projects = []project.Project{{Root: m2.store.Root, Name: "current"}}
	before := m2.store
	if _, cmd := m2.pipelineKey("1"); cmd != nil {
		t.Error("selecting the current project produced a command")
	}
	if m2.store != before {
		t.Error("selecting the current project swapped the store")
	}

	// A number with no project behind it does nothing.
	if quit, cmd := m2.pipelineKey("9"); quit || cmd != nil {
		t.Error("an unused number asked to switch")
	}
}

// The hints belong at the bottom of the terminal. Sitting them directly under
// the diagram left the rest of the screen blank beneath them, which reads as the
// view having failed to fill the space.
func TestPipelineFillsTheHeight(t *testing.T) {
	for _, h := range []int{20, 30, 44} {
		m := pipelineModel(t, 120, h)
		lines := strings.Split(m.renderPipeline(), "\n")
		if len(lines) < h-2 {
			t.Errorf("height %d: rendered only %d lines, leaving a gap below the hints", h, len(lines))
		}
		if len(lines) > h {
			t.Errorf("height %d: rendered %d lines, more than the terminal has", h, len(lines))
		}
	}
}

// The flow runs as a serpentine, so a wrapped row continues the path instead of
// jumping back to the left edge.
func TestPipelineSnakesBackOnTheSecondRow(t *testing.T) {
	out := stripANSI(pipelineModel(t, 60, 30).renderPipeline())
	if !strings.Contains(out, "◀") {
		t.Errorf("the second row does not run backwards:\n%s", out)
	}
	if !strings.Contains(out, "▼") {
		t.Errorf("no connector between rows:\n%s", out)
	}
}

// pipelineLane returns the lane with the given id from the model's lanes, so a
// test can set the fields the compact view reads.
func pipelineLane(t *testing.T, m *Model, id string) *lane.Lane {
	t.Helper()
	for _, l := range m.lanes.Lanes {
		if l.ID == id {
			return l
		}
	}
	t.Fatalf("no lane %q in the fixture", id)
	return nil
}

// Each box names who runs its lane: the tier for an agentic lane, Person for a
// lane a person leaves, and nothing for a lane with no agent step.
func TestPipelineStepsNameWhoRunsTheLane(t *testing.T) {
	m := pipelineModel(t, 130, 34)
	pipelineLane(t, m, "in-progress").Agentic = true
	pipelineLane(t, m, "in-progress").ModelTier = "cheap"
	pipelineLane(t, m, "review").ModelTier = "" // agentic with no tier: shows nothing
	pipelineLane(t, m, "human").RequiresHumanExit = true
	pipelineLane(t, m, "backlog").Agentic = false
	pipelineLane(t, m, "backlog").RequiresHumanExit = false

	who := map[string]string{}
	for _, s := range m.pipelineSteps() {
		who[s.id] = s.who
	}
	want := map[string]string{"in-progress": "cheap", "review": "", "human": "Person", "backlog": ""}
	for id, w := range want {
		if who[id] != w {
			t.Errorf("lane %q: who = %q, want %q", id, who[id], w)
		}
	}
}

// A lane a person answers in is a lane a person runs, as much as one a person
// leaves.
func TestPipelineQuestionLaneShowsPerson(t *testing.T) {
	m := pipelineModel(t, 130, 34)
	h := pipelineLane(t, m, "human")
	h.RequiresHumanExit = false
	h.RequiresQuestion = true
	for _, s := range m.pipelineSteps() {
		if s.id == "human" && s.who != "Person" {
			t.Errorf("human lane with requires-question: who = %q, want Person", s.who)
		}
	}
}

// A loop may name several lanes; every one of them is highlighted.
func TestPipelineFocusedLoopHighlightsEveryTarget(t *testing.T) {
	m := pipelineModel(t, 130, 34)
	pipelineLane(t, m, "review").RejectsTo = []string{"in-progress", "todo"}
	for i, l := range m.lanes.Lanes {
		if l.ID == "review" {
			m.laneIdx = i
		}
	}
	steps := m.pipelineSteps()
	var ids []string
	for _, i := range loopTargets(steps, m.laneIdx) {
		ids = append(ids, steps[i].id)
	}
	if strings.Join(ids, ",") != "todo,in-progress" {
		t.Errorf("loop targets = %q, want todo,in-progress (board order)", ids)
	}
	if n := strings.Count(m.renderPipeline(), "╔"); n != 2 {
		t.Errorf("%d boxes drawn as the loop target, want 2", n)
	}
}

// A loop lane names its target and its limit. Without max-rounds there is no
// number, only the arrow.
func TestPipelineStepsCarryTheLoop(t *testing.T) {
	m := pipelineModel(t, 130, 34)
	c := pipelineLane(t, m, "review")
	c.RejectsTo = []string{"in-progress"}
	c.MaxRounds = 3
	o := pipelineLane(t, m, "pre-process")
	o.RejectsTo = []string{"in-progress"}

	for _, s := range m.pipelineSteps() {
		switch s.id {
		case "review":
			if strings.Join(s.loopTo, ",") != "in-progress" || s.loopMax != 3 {
				t.Errorf("review loop = %q x%d, want in-progress x3", s.loopTo, s.loopMax)
			}
		case "pre-process":
			if strings.Join(s.loopTo, ",") != "in-progress" || s.loopMax != 0 {
				t.Errorf("pre-process loop = %q x%d, want in-progress with no limit", s.loopTo, s.loopMax)
			}
		case "backlog":
			if len(s.loopTo) != 0 {
				t.Errorf("backlog has no rejects-to but loopTo = %q", s.loopTo)
			}
		}
	}
	out := stripANSI(m.renderPipeline())
	for _, want := range []string{"↺ ×3", "Review → in-progress ×3", "Pre-process → in-progress"} {
		if !strings.Contains(out, want) {
			t.Errorf("compact view does not show %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "Pre-process → in-progress ×") {
		t.Errorf("optimize has no max-rounds but shows a number:\n%s", out)
	}
}

// Focusing a loop lane lights its target and names the loop in words under the
// graph.
func TestPipelineFocusedLoopHighlightsTarget(t *testing.T) {
	m := pipelineModel(t, 130, 34)
	c := pipelineLane(t, m, "review")
	c.RejectsTo = []string{"in-progress"}
	c.MaxRounds = 3
	for i, l := range m.lanes.Lanes {
		if l.ID == "review" {
			m.laneIdx = i
		}
	}
	steps := m.pipelineSteps()
	targets := loopTargets(steps, m.laneIdx)
	if len(targets) != 1 || steps[targets[0]].id != "in-progress" {
		t.Fatalf("loop targets = %v, want the in-progress step", targets)
	}
	out := stripANSI(m.renderPipeline())
	if !strings.Contains(out, "Review sends work back to in-progress, at most 3 in a row") {
		t.Errorf("the line under the graph does not name the loop:\n%s", out)
	}

	m.laneIdx = 0 // backlog is no loop
	if got := loopTargets(m.pipelineSteps(), m.laneIdx); len(got) != 0 {
		t.Errorf("a non-loop focus highlights steps %v", got)
	}
}

// Every box in a row must be as tall as its neighbours, whatever it carries.
func TestPipelineEveryBoxIsTheSameHeight(t *testing.T) {
	m := pipelineModel(t, 130, 34)
	pipelineLane(t, m, "review").RejectsTo = []string{"in-progress"}
	pipelineLane(t, m, "review").MaxRounds = 3
	pipelineLane(t, m, "in-progress").Agentic = true
	pipelineLane(t, m, "in-progress").ModelTier = "cheap"
	for _, s := range m.pipelineSteps() {
		if h := lipgloss.Height(renderStep(s, false, false, true)); h != 5 {
			t.Errorf("step %q is %d lines tall, want 5", s.id, h)
		}
	}
}

// A lane id longer than the box is cut, never wrapped, so the row stays level.
func TestPipelineLongLaneNameStaysOneLine(t *testing.T) {
	s := pipelineStep{id: "x", name: "a very long lane name that cannot fit", tickets: 1, who: "cheap", loopTo: []string{"elsewhere-entirely"}, loopMax: 12}
	if h := lipgloss.Height(renderStep(s, false, false, true)); h != 5 {
		t.Errorf("long name made the box %d lines tall, want 5", h)
	}
}

// A rejects-to naming a lane that is not on the board is still named in the
// legend, though no box is highlighted for it.
func TestPipelineLoopToMissingLaneIsStillNamed(t *testing.T) {
	m := pipelineModel(t, 130, 34)
	c := pipelineLane(t, m, "review")
	c.RejectsTo = []string{"nowhere"}
	out := stripANSI(m.renderPipeline())
	if !strings.Contains(out, "Review → nowhere") {
		t.Errorf("the legend drops a loop to a missing lane:\n%s", out)
	}
	m.laneIdx = 0
	for i, l := range m.lanes.Lanes {
		if l.ID == "review" {
			m.laneIdx = i
		}
	}
	if got := loopTargets(m.pipelineSteps(), m.laneIdx); len(got) != 0 {
		t.Errorf("a loop to a missing lane highlights steps %v", got)
	}
}

// The loop legend and the new marks stay inside 80 columns and the rows stay
// level there too.
func TestPipelineLoopsFitEightyColumns(t *testing.T) {
	m := pipelineModel(t, 80, 30)
	for _, id := range []string{"review", "pre-process", "brainstorm"} {
		l := pipelineLane(t, m, id)
		l.RejectsTo = []string{"in-progress"}
		l.MaxRounds = 3
	}
	for _, line := range strings.Split(stripANSI(m.renderPipeline()), "\n") {
		if lipgloss.Width(line) > 80 {
			t.Errorf("line is %d cols: %q", lipgloss.Width(line), line)
		}
	}
}

// The tier gives way before the loop limit does: a max-rounds of 12 keeps its
// number in the box.
func TestPipelineLoopLimitIsNeverCut(t *testing.T) {
	s := pipelineStep{id: "x", name: "Review", who: "strong", loopTo: []string{"in-progress"}, loopMax: 12}
	out := stripANSI(renderStep(s, false, false, true))
	if !strings.Contains(out, "↺ ×12") {
		t.Errorf("the limit of 12 is cut in the box:\n%s", out)
	}
	if lipgloss.Height(renderStep(s, false, false, true)) != 5 {
		t.Errorf("the box changed height with a two-digit limit")
	}
}

// A lane name is the board's own text. A long one must not push the loop
// legend or the line under the graph past the terminal's width. (The focused
// step's title line is not covered: it already overflowed before loops.)
func TestPipelineLoopTextNeverOverflows(t *testing.T) {
	m := pipelineModel(t, 30, 30)
	l := pipelineLane(t, m, "review")
	l.RejectsTo = []string{"in-progress"}
	l.MaxRounds = 3
	l.Name = "A very long review lane name indeed"
	m.laneIdx = 0
	for i, x := range m.lanes.Lanes {
		if x.ID == "review" {
			m.laneIdx = i
		}
	}
	for _, line := range strings.Split(stripANSI(m.renderPipeline()), "\n") {
		loop := strings.Contains(line, "↺") || strings.Contains(line, "sends work back")
		if loop && lipgloss.Width(line) > 30 {
			t.Errorf("line is %d cols: %q", lipgloss.Width(line), line)
		}
	}
}

// focusLane puts the compact view's focus on the lane with this id.
func focusLane(t *testing.T, m *Model, id string) *lane.Lane {
	t.Helper()
	for i, l := range m.lanes.Lanes {
		if l.ID == id {
			m.laneIdx = i
			return l
		}
	}
	t.Fatalf("no lane %q on the test board", id)
	return nil
}

// Setting a lane in the graph is an edit of its lane file: the key writes the
// file, and the graph then shows what the file says.
func TestPipelineSetsTierAndAgentsInTheLaneFile(t *testing.T) {
	m := pipelineModel(t, 130, 40)
	l := focusLane(t, m, "review")
	before, err := os.ReadFile(l.Source)
	if err != nil {
		t.Fatal(err)
	}
	if l.ModelTier != "strong" || l.Agents != 1 {
		t.Fatalf("the shipped review lane is tier %q with %d agents", l.ModelTier, l.Agents)
	}

	m.pipelineKey("t")
	m.pipelineKey("+")
	m.pipelineKey("=")
	got, _ := os.ReadFile(l.Source)
	want := strings.Replace(string(before), "model-tier: strong", "model-tier: cheap", 1)
	want = strings.Replace(want, "\n---\n", "\nagents: 3\n---\n", 1)
	if string(got) != want {
		t.Errorf("lane file is\n%s\nwant\n%s", got, want)
	}
	out := stripANSI(m.renderPipeline())
	for _, s := range []string{"3×cheap", "runs on tier cheap with 3 agent(s) at once", "Review: tier cheap, 3 agent(s), written to " + filepath.Join(".jaira", "lanes", "review.md")} {
		if !strings.Contains(out, s) {
			t.Errorf("%q missing:\n%s", s, out)
		}
	}

	m.pipelineKey("-")
	m.pipelineKey("-")
	m.pipelineKey("-") // already at 1: nothing to write, nothing to report
	if m.tuned != "" || m.mode != modePipeline {
		t.Errorf("a key that changed nothing reported %q, mode %v", m.tuned, m.mode)
	}
	m.pipelineKey("t")
	if got, _ := os.ReadFile(l.Source); string(got) != string(before) {
		t.Errorf("stepping back did not restore the file:\n%s", got)
	}
}

// agents above 1 is accepted and written on a lane that writes the outcome.
func TestPipelineAcceptsAgentsOnAnOutcomeLane(t *testing.T) {
	m := pipelineModel(t, 130, 40)
	l := focusLane(t, m, "in-progress")
	m.pipelineKey("+")
	if m.isErr {
		t.Fatalf("refused: %q", m.message)
	}
	if got, _ := os.ReadFile(l.Source); !strings.Contains(string(got), "agents: 2") {
		t.Errorf("agents: 2 was not written:\n%s", got)
	}
}

// A setting the loader would refuse, or one on a lane nobody's agent runs,
// says why and writes nothing.
func TestPipelineRefusedSettingSaysWhy(t *testing.T) {
	for _, c := range []struct{ lane, key, want string }{
		{"backlog", "t", "no agent step"},
		{"backlog", "+", "no agent step"},
		{"backlog", "-", "no agent step"},
	} {
		t.Run(c.lane+" "+c.key, func(t *testing.T) {
			m := pipelineModel(t, 130, 40)
			l := focusLane(t, m, c.lane)
			before, _ := os.ReadFile(l.Source)
			m.pipelineKey(c.key)
			if m.mode != modeMessage || !m.isErr || !strings.Contains(m.message, c.want) {
				t.Errorf("mode %v, message %q; want an error naming %q", m.mode, m.message, c.want)
			}
			if got, _ := os.ReadFile(l.Source); string(got) != string(before) {
				t.Errorf("a refused setting changed the file")
			}
		})
	}
}

// Nine is the most a lane file may name; the key stops there instead of
// writing a file that does not load.
func TestPipelineAgentsStopAtNine(t *testing.T) {
	m := pipelineModel(t, 130, 40)
	focusLane(t, m, "review")
	for range 12 {
		m.pipelineKey("+")
	}
	if l := m.lanes.Lanes[m.laneIdx]; l.Agents != 9 || m.mode != modePipeline {
		t.Errorf("agents %d, mode %v", l.Agents, m.mode)
	}
}

func TestNextTierWalksTheBoardsOwnTiers(t *testing.T) {
	lanes := []*lane.Lane{{ModelTier: "strong"}, {ModelTier: "local"}, {}}
	for cur, want := range map[string]string{"cheap": "local", "local": "strong", "strong": "cheap", "gone": "cheap"} {
		if got := nextTier(lanes, cur); got != want {
			t.Errorf("after %q comes %q, want %q", cur, got, want)
		}
	}
}

// A lane of one's own that the catalogue holds byte for byte is set in both
// files, as an E edit in the lane settings is; otherwise that screen calls the
// lane drifted and R pulls the old copy back over the setting.
func TestPipelineSettingReachesTheCatalogueTwin(t *testing.T) {
	catalogue := catalogueHome(t)
	s := initBoard(t)
	own := strings.Replace(deployLane, "precedence: 41\n", "precedence: 41\nagentic: true\nmodel-tier: strong\n", 1)
	board := filepath.Join(lane.ProjectLanesDir(s.Root), "deploy-check.md")
	twin := filepath.Join(catalogue, "deploy-check.md")
	if err := os.MkdirAll(catalogue, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{board, twin} {
		if err := os.WriteFile(p, []byte(own), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	m, err := New(s)
	if err != nil {
		t.Fatal(err)
	}
	m.width, m.height, m.mode, m.graph = 130, 40, modePipeline, true
	focusLane(t, m, "deploy-check")

	m.pipelineKey("t")
	want := strings.Replace(own, "model-tier: strong", "model-tier: cheap", 1)
	for _, p := range []string{board, twin} {
		if got, _ := os.ReadFile(p); string(got) != want {
			t.Errorf("%s is\n%s", p, got)
		}
	}
	if !strings.Contains(m.tuned, twin) {
		t.Errorf("the line does not name the catalogue copy: %q", m.tuned)
	}
}

// The count belongs to an agent step. A lane file may say agents: 2 on a lane
// a person works, and that step must not read "2×Person".
func TestPipelineStepCountsAgentsOnlyOnAnAgentStep(t *testing.T) {
	for _, c := range []struct {
		step pipelineStep
		want string
		not  string
	}{
		{pipelineStep{name: "Review", who: "strong", agentic: true, planned: 2}, "2×strong", ""},
		{pipelineStep{name: "Review", who: "strong", agentic: true, planned: 1}, "strong", "×"},
		{pipelineStep{name: "Desk", who: "Person", planned: 2}, "Person", "×"},
		{pipelineStep{name: "Loop", who: "strong", agentic: true, planned: 9, loopTo: []string{"x"}, loopMax: 12}, "9×", ""},
	} {
		out := stripANSI(renderStep(c.step, false, false, true))
		if !strings.Contains(out, c.want) || (c.not != "" && strings.Contains(out, c.not)) {
			t.Errorf("%+v renders\n%s", c.step, out)
		}
		if n := strings.Count(out, "\n"); n != 4 {
			t.Errorf("%s is %d lines tall, want 5:\n%s", c.step.name, n+1, out)
		}
	}
}

// G opens the graph view, v the plain compact view: the graph's extras (who
// runs a step, the loop list, t + -) belong to G only.
func TestGOpensTheGraphViewAndVThePlainCompactView(t *testing.T) {
	m := newTestModel(t, 130, 40)
	m.mode = modeBoard
	m.key(tea.KeyPressMsg{Code: 'v', Text: "v"})
	if m.mode != modePipeline || m.graph {
		t.Fatalf("v: mode=%v graph=%v, want the plain compact view", m.mode, m.graph)
	}
	plain := stripANSI(m.renderPipeline())
	if strings.Contains(plain, "↺") || strings.Contains(plain, "t tier") {
		t.Errorf("v shows graph extras:\n%s", plain)
	}
	before := m.lanes.Lanes[m.laneIdx].ModelTier
	m.pipelineKey("t")
	m.pipelineKey("+")
	if m.lanes.Lanes[m.laneIdx].ModelTier != before || m.tuned != "" {
		t.Error("t and + wrote a lane from the plain compact view")
	}
	m.key(tea.KeyPressMsg{Code: 'v', Text: "v"})
	m.key(tea.KeyPressMsg{Code: 'G', Text: "G"})
	if m.mode != modePipeline || !m.graph {
		t.Fatalf("G: mode=%v graph=%v, want the graph view", m.mode, m.graph)
	}
	if out := stripANSI(m.renderPipeline()); !strings.Contains(out, "t tier") {
		t.Errorf("G view lacks its key hints:\n%s", out)
	}
}

// End is the last card, Home the first; G no longer jumps there.
func TestEndJumpsToTheLastCard(t *testing.T) {
	m := newTestModel(t, 130, 40)
	m.mode = modeBoard
	for i, c := range m.cols {
		if len(c.tickets) > 1 {
			m.laneIdx = i
			break
		}
	}
	n := len(m.cols[m.laneIdx].tickets)
	if n < 2 {
		t.Skip("no lane with two tickets")
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyEnd})
	if m.cardIdx != n-1 {
		t.Errorf("End: cardIdx=%d, want %d", m.cardIdx, n-1)
	}
	m.key(tea.KeyPressMsg{Code: tea.KeyHome})
	if m.cardIdx != 0 {
		t.Errorf("Home: cardIdx=%d, want 0", m.cardIdx)
	}
	m.key(tea.KeyPressMsg{Code: 'G', Text: "G"})
	if m.mode != modePipeline {
		t.Errorf("G left mode %v, want the graph view", m.mode)
	}
}
