package remote

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
)

// computers is what the laptop knows of the others after a fetch.
func (r *rig) computers() []Computer {
	r.t.Helper()
	must(r.t, r.laptop.Repo.Fetch())
	got, err := r.laptop.Computers()
	must(r.t, err)
	return got
}

// onRef is how many lines the server has on its ref to the laptop.
func (r *rig) onRef() (n int, content string) {
	r.t.Helper()
	for ref, v := range r.hub.refs {
		if strings.HasPrefix(ref, gitref.ControlPrefix+strings.ReplaceAll(self(r.t, r.laptop), "-", "")+"/") { //wintrap:ok a git refname
			_, content, _ = strings.Cut(v, "\n")
			return len(split([]byte(content))), content
		}
	}
	return 0, ""
}

func TestAComputerTellsOfAllItsWorkers(t *testing.T) {
	r := newRig(t)
	if c := r.computers(); len(c) != 1 || !c[0].Heard.IsZero() || !c[0].Quiet || c[0].Workers != nil {
		t.Fatalf("before it wrote anything: %+v", c)
	}
	// Seeing takes a confirmed key, not the permission to start workers.
	_, err := r.server.Allow(self(t, r.laptop), false)
	must(t, err)
	since := r.now.Add(-time.Hour)
	r.host.workers = []Worker{{Ticket: "MXTWXJ", Lane: "in-progress", Role: "worker", State: "working", Since: since}}
	r.tick()
	c := r.computers()
	if len(c) != 1 || c[0].Called() != "build" || !c[0].Heard.Equal(r.now) || c[0].Quiet || len(c[0].Workers) != 1 || c[0].Workers[0] != r.host.workers[0] {
		t.Fatalf("got %+v", c)
	}
	r.told() // it is no news for the inbox

	r.now = r.now.Add(QuietAfter)
	if c := r.computers(); c[0].Quiet {
		t.Error("quiet too early")
	}
	r.now = r.now.Add(time.Second)
	if c := r.computers(); !c[0].Quiet || len(c[0].Workers) != 1 {
		t.Errorf("after a silence: %+v", c)
	}
	// Any news is a sign of life.
	r.send(r.laptop, Command{Op: Status})
	r.tick()
	if c := r.computers(); c[0].Quiet || !c[0].Heard.Equal(r.now) {
		t.Errorf("after a new line: %+v", c)
	}
	r.host.workers = nil
	r.tick()
	if c := r.computers(); len(c[0].Workers) != 0 || c[0].Quiet {
		t.Errorf("with no worker left: %+v", c)
	}
}

func TestTheOverviewIsOneLineAndNotSentWithEveryTurn(t *testing.T) {
	r := newRig(t)
	w := Worker{Ticket: "MXTWXJ", Lane: "in-progress", Role: "worker", State: "working", Since: r.now}
	state := func() string { t.Helper(); return r.computers()[0].Workers[0].State }
	set := func(change func(*Worker)) { change(&w); r.host.workers = []Worker{w}; r.tick() }
	set(func(*Worker) {})
	lines, _ := r.onRef() // the greeting and the overview
	for i, c := range []struct {
		name  string
		after time.Duration
		do    func(*Worker)
		want  string
	}{
		{"a turn ends", time.Minute, func(w *Worker) { w.State = "idle" }, "working"},
		{"and ten minutes went by", flipEvery, func(*Worker) {}, "idle"},
		{"a new lane", time.Second, func(w *Worker) { w.Lane, w.State = "critique", "working" }, "working"},
		{"a dialog", time.Second, func(w *Worker) { w.State, w.Waits = "dialog", true }, "dialog"},
		{"the dialog is over", time.Second, func(w *Worker) { w.State, w.Waits = "working", false }, "working"},
	} {
		r.now = r.now.Add(c.after)
		set(c.do)
		if got := state(); got != c.want {
			t.Errorf("%d, %s: %s, want %s", i, c.name, got, c.want)
		}
		if n, _ := r.onRef(); n != lines {
			t.Errorf("%d, %s: %d lines on the ref, want %d", i, c.name, n, lines)
		}
	}
	_, before := r.onRef()
	r.now = r.now.Add(time.Hour)
	r.tick()
	if _, after := r.onRef(); after != before {
		t.Error("written although nothing changed")
	}
	// Unchanged for so long that the line would no longer be read.
	r.now = r.now.Add(eventFor - time.Hour)
	r.tick()
	if c := r.computers(); len(c[0].Workers) != 1 {
		t.Errorf("a worker that waits for a week is gone: %+v", c)
	}
}

func TestTheOverviewSurvivesWhatGoesWrong(t *testing.T) {
	r := newRig(t)
	r.host.workers = []Worker{{Ticket: "MXTWXJ", Lane: "in-progress", Role: "worker", State: "working", Since: r.now}}
	r.tick()

	r.host.blind = errors.New("no Herdr")
	r.tick()
	if c := r.computers(); len(c[0].Workers) != 1 {
		t.Errorf("a look that failed took the workers away: %+v", c)
	}
	r.host.blind = nil

	r.host.workers[0].Lane = "review"
	r.hub.down = true
	if err := r.l.Tick(t.Context()); !errors.Is(err, gitref.ErrOffline) {
		t.Fatalf("offline: %v", err)
	}
	r.hub.down = false
	// A listener that was ended meanwhile knows what it told, and what not.
	r.l = &Listener{Node: r.server, Host: r.host, Name: "build"}
	must(t, r.l.Open())
	r.tick()
	if c := r.computers(); c[0].Workers[0].Lane != "review" {
		t.Errorf("not sent once the remote was back: %+v", c)
	}

	// More workers and longer questions than a line holds.
	r.host.workers = nil
	for range maxWorkers + 3 {
		r.host.workers = append(r.host.workers, Worker{Ticket: "MXTWXJ", Role: "worker", State: "question", Question: strings.Repeat("<\u202e😀", 2000), Since: r.now})
	}
	r.tick()
	c := r.computers()
	if len(c[0].Workers) != maxWorkers || !strings.Contains(c[0].Problem, "3 more") {
		t.Errorf("%d workers, problem %q", len(c[0].Workers), c[0].Problem)
	}
	if strings.Contains(c[0].Workers[0].Question, "\u202e") {
		t.Error("a control character came through")
	}
}

func TestAClockThatIsAheadIsNotTakenForNews(t *testing.T) {
	r := newRig(t)
	r.host.workers = []Worker{{Ticket: "MXTWXJ", Role: "worker", State: "working", Since: r.now}}
	r.now = r.now.Add(3 * time.Hour)
	r.tick()
	r.now = r.now.Add(-3 * time.Hour)
	if c := r.computers(); !c[0].Quiet || !strings.Contains(c[0].Problem, "3h0m0s ahead") {
		t.Errorf("got %+v", c)
	}
}

func TestOnlyThePersonReadsTheOverview(t *testing.T) {
	r := newRig(t)
	grace := r.computer("grace", "grace", t.TempDir())
	unsure := r.computer("third", "ada", t.TempDir()) // hers, but nobody confirmed it
	r.host.workers = []Worker{{Ticket: "MXTWXJ", Lane: "in-progress", Role: "worker", State: "question", Question: "red or blue?", Since: r.now}}
	r.tick()
	for ref, v := range r.hub.refs {
		for _, word := range []string{"MXTWXJ", "in-progress", "red or blue", "build"} {
			if strings.Contains(v, word) || strings.Contains(ref, word) {
				t.Errorf("%q in the clear on %s", word, ref)
			}
		}
	}
	for _, n := range []*Node{grace, unsure} {
		must(t, n.Repo.Fetch())
		if got, err := n.Computers(); err != nil || slices.ContainsFunc(got, func(c Computer) bool { return c.Workers != nil }) {
			t.Errorf("%s sees %+v, %v", n.Box.Dir, got, err)
		}
	}
	if len(r.computers()[0].Workers) != 1 {
		t.Error("the laptop does not see it")
	}
}
