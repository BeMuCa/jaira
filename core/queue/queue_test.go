package queue

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// box is a machine of 8 cores and 16 GB with nothing else on it.
var box = Machine{Cores: 8, MemMB: 16000, FreeMB: 15000, FloorMB: 2000}

func load(cores float64, mb, seconds int) Load {
	return Load{Cores: cores, MemMB: mb, Seconds: seconds}
}

func run(kind string, cores float64, mb int, runs bool) Entry {
	e := Entry{Kind: kind, Ticket: "AB12CD", Expect: Load{Cores: cores, MemMB: mb, Seconds: 100}, Queued: time.Now()}
	if runs {
		now := time.Now()
		e.Started = &now
	}
	return e
}

func away(e Entry) Entry { e.away = true; return e }

func TestAdmit(t *testing.T) {
	on := func(busy float64, free int) Machine { m := box; m.Busy, m.FreeMB = busy, free; return m }
	video, waitingVideo := run("video", 5, 3000, true), run("video", 5, 3000, false)
	suite, little := run("suite", 2, 2000, false), run("", 1, 512, false)
	used := video
	used.Used = Load{Cores: 5, MemMB: 3000, Seconds: 9}
	outer, inner := run("", 1, 512, true), run("video", 3, 1000, true)
	outer.PID, inner.Inside = 7, 7
	outer.Used, inner.Used = load(3, 1000, 9), load(3, 1000, 9)
	twin, twinRuns, other := run("suite", 1, 100, false), run("suite", 1, 100, true), run("suite", 1, 100, true)
	twin.Check, twinRuns.Check, other.Check = "a", "a", "b"
	// A small one that has run for three minutes and took that much.
	old := func(cores float64) Entry {
		e, began := run("", cores, 300, true), time.Now().Add(-3*time.Minute)
		e.Started, e.Measured, e.Used = &began, true, load(0.1, 300, 180) // idle just now
		return e
	}
	quiet, waits, comes := run("", 1, 512, true), run("", 1, 512, false), run("", 1, 512, false)
	quiet.Used, waits.Why = load(0.1, 50, 4), "all 8 cores are taken"
	littles := make([]Entry, 8)
	for i := range littles {
		littles[i] = run("", 1, 512, true)
	}
	for name, c := range map[string]struct {
		m      Machine
		line   []Entry // the last one asks
		waited time.Duration
		why    string // "" starts
	}{
		"a heavy one alone":                                   {box, []Entry{waitingVideo}, 0, ""},
		"two videos are too much together":                    {box, []Entry{video, waitingVideo}, 0, "cores"},
		"and stay so however long it takes":                   {box, []Entry{video, waitingVideo}, time.Hour, "cores"},
		"a suite fits beside a video":                         {box, []Entry{video, suite}, 0, ""},
		"nobody overtakes an earlier heavy one":               {box, []Entry{video, waitingVideo, suite}, time.Hour, "its turn comes after video of AB12CD"},
		"a small one goes past them all":                      {box, []Entry{video, waitingVideo, little}, 0, ""},
		"what a run uses is not counted twice":                {on(5, 12000), []Entry{used, suite}, 0, ""},
		"a heavy one's cores do not stop a small":             {on(8, 12000), []Entry{func() Entry { e := used; e.Used.Cores = 8; return e }(), little}, 0, ""},
		"programs outside the queue count":                    {on(5, 15000), []Entry{waitingVideo}, 0, "cores"},
		"but not for ever":                                    {on(8, 15000), []Entry{waitingVideo}, patience, ""},
		"memory taken outside counts":                         {on(0, 3000), []Entry{waitingVideo}, 0, "memory"},
		"memory a run will still take counts":                 {on(0, 5500), []Entry{run("build", 1, 3000, true), suite}, 0, "memory"},
		"a small one waits on a full machine":                 {on(8, 15000), []Entry{little}, 0, "all 8 cores"},
		"a small one waits for memory":                        {on(0, 2400), []Entry{little}, 0, "needs 512 MB"},
		"but not for ever either":                             {on(8, 2400), []Entry{little}, patienceSmall, ""},
		"under the floor a small one never starts":            {on(0, 1999), []Entry{little}, time.Hour, "below 2000 MB nothing starts"},
		"nor does a heavy one":                                {on(0, 1999), []Entry{waitingVideo}, time.Hour, "below 2000 MB nothing starts"},
		"nor one that takes next to nothing":                  {on(0, 1999), []Entry{run("", 0, 0, false)}, time.Hour, "below 2000 MB nothing starts"},
		"a program outside is not hidden by one just started": {on(5, 15000), []Entry{run("suite", 2, 500, true), run("suite", 2, 500, false)}, 0, "needs 2.0 cores, 1.0"},
		"a second small one needs room beside the heavy one":  {box, []Entry{run("video", 7, 500, true), run("", 1, 100, true), little}, 0, "all 8 cores"},
		"a small one counts as planned while it starts":       {on(0.4, 15000), []Entry{quiet, quiet, quiet, quiet, waitingVideo}, 0, "cores"},
		"a long small one counts with what it took":           {on(0.1, 15000), []Entry{old(4), waitingVideo}, 0, "cores"},
		"but not for ever, it may never end":                  {on(0.1, 15000), []Entry{old(4), waitingVideo}, patience, ""},
		"a long small one that idles is not in the way":       {on(8, 15000), []Entry{old(0.1), waitingVideo}, patience, ""},
		"small ones that wait keep their order":               {box, []Entry{waits, comes}, patienceSmall, "its turn comes after a run"},
		"but not for ever, that one may be frozen":            {box, []Entry{waits, comes}, patience, ""},
		"but not behind a suspended one":                      {box, []Entry{away(waits), comes}, 0, ""},
		"nor a heavy one behind one":                          {box, []Entry{away(waitingVideo), suite}, 0, ""},
		"a suspended one that runs takes no cores":            {box, []Entry{away(video), waitingVideo}, 0, ""},
		"but keeps the memory it has":                         {on(0, 4500), []Entry{away(video), waitingVideo}, 0, "memory"},
		"nobody waits for the result of a suspended check":    {box, []Entry{away(twinRuns), twin}, 0, ""},
		"one that has not looked yet holds nobody up":         {box, []Entry{comes, little}, 0, ""},
		"no patience when small ones fill the machine":        {on(8, 15000), append(slices.Clone(littles), little), patience - time.Second, "all 8 cores"},
		"but not for ever then either":                        {on(8, 15000), append(slices.Clone(littles), little), patience, ""},
		"many small ones at once fill it":                     {box, append(littles, little), 0, "all 8 cores"},
		"more than the machine has still starts":              {box, []Entry{run("suite", 40, 99999, false)}, 0, ""},
		"a run inside another is counted once":                {on(3, 12000), []Entry{outer, inner, run("suite", 5, 2000, false)}, 0, ""},
		"and hides no load from outside":                      {on(6, 12000), []Entry{outer, inner, run("suite", 3, 2000, false)}, 0, "cores"},
		"one just started is not from outside":                {on(5, 12000), []Entry{video, little}, 0, ""},
		"a machine that tells nothing":                        {Machine{Cores: 8}, []Entry{video, waitingVideo}, 0, "cores"},
		"the same check waits for its result":                 {box, []Entry{twinRuns, twin}, time.Hour, "the same check runs already"},
		"nobody waits for one that waits for it":              {box, []Entry{twinRuns, twin, suite}, 0, ""},
		"another check does not":                              {box, []Entry{other, twin}, 0, ""},
		"nor two that are no checks":                          {box, []Entry{run("suite", 1, 100, true), run("suite", 1, 100, false)}, 0, ""},
		"nothing known, nothing running":                      {Machine{Cores: 1}, []Entry{run("suite", 0.75, 0, false)}, 0, ""},
	} {
		why, _ := admit(c.m, c.line, len(c.line)-1, c.waited)
		if (why == "") != (c.why == "") || !strings.Contains(why, c.why) {
			t.Errorf("%s: %q, want %q", name, why, c.why)
		}
	}
}

func TestSmallRunsLetAnOverdueHeavyOneGoFirst(t *testing.T) {
	since := func(e Entry, ago time.Duration) Entry { e.Queued = time.Now().Add(-ago); return e }
	video, little, running := run("video", 5, 3000, true), run("", 1, 512, false), run("", 1, 512, true)
	cockpit := run("cockpit", 3, 1000, false)
	script := Entry{Mistaken: true, Expect: load(3, 1000, 60)}
	inside := cockpit
	running.PID, inside.Inside = 7, 7
	full := box
	full.Busy, full.FreeMB = 8, 2100
	for name, c := range map[string]struct {
		m    Machine
		line []Entry // the last one asks
		here time.Duration
		held bool
	}{
		"not long enough":                       {box, []Entry{video, running, since(cockpit, overdue-time.Minute), little}, 0, false},
		"overdue beside a video":                {box, []Entry{video, running, since(cockpit, overdue), little}, 0, true},
		"overdue with small ones only":          {box, []Entry{running, since(cockpit, overdue), little}, 0, true},
		"overdue and suspended":                 {box, []Entry{running, away(since(cockpit, overdue)), little}, 0, false},
		"whatever the machine does just now":    {full, []Entry{video, running, since(cockpit, overdue), little}, patienceSmall, true},
		"however much the video takes just now": {box, []Entry{func() Entry { e := video; e.Used = load(6, 9000, 9); return e }(), running, since(cockpit, overdue), little}, 0, true},
		"the video steadily takes more cores":   {box, []Entry{func() Entry { e := video; e.Steady = load(6, 3000, 60); return e }(), running, since(cockpit, overdue), little}, 0, false},
		"the video steadily takes more memory":  {box, []Entry{func() Entry { e := video; e.Steady = load(5, 15500, 60); return e }(), running, since(cockpit, overdue), little}, 0, false},
		"the video steadily takes less":         {box, []Entry{func() Entry { e := video; e.Steady = load(1, 100, 60); return e }(), running, since(run("suite", 4, 1000, false), overdue), little}, 0, false},
		"a command remembered as heavy":         {box, []Entry{video, running, since(script, overdue), little}, 0, true},
		"one inside a small run":                {box, []Entry{video, running, since(inside, overdue), little}, 0, true},
		"no cores even without small ones":      {box, []Entry{video, running, since(run("suite", 4, 1000, false), overdue), little}, 0, false},
		"no memory even without small ones":     {box, []Entry{video, running, since(run("suite", 2, 12500, false), overdue), little}, 0, false},
		"only the first of the line counts":     {box, []Entry{video, since(run("video", 5, 0, false), overdue), since(cockpit, overdue), little}, 0, false},
		"another small one waiting is not that": {box, []Entry{video, since(little, time.Hour), little}, 0, false},
		"small ones do not wait for ever":       {box, []Entry{video, running, since(cockpit, time.Hour), little}, patience, false},
		"a platform that tells no memory":       {Machine{Cores: 8}, []Entry{video, running, since(cockpit, overdue), little}, 0, true},
	} {
		me := len(c.line) - 1
		c.line[me] = since(c.line[me], c.here)
		why, blocked := admit(c.m, c.line, me, 0)
		if blocked != c.held {
			t.Errorf("%s: blocked %v", name, blocked)
		}
		if held := strings.HasSuffix(why, "has waited long and goes first"); held != c.held || !held && why != "" {
			t.Errorf("%s: %q, held should be %v", name, why, c.held)
		}
	}
}

// The time a small run was held for a heavy one is no patience with the machine:
// the heavy one fills it, and all those held would start on top at once.
func TestSmallRunsHeldBackStillWaitForTheMachine(t *testing.T) {
	t.Setenv(machineEnv, "8 0 16000 15000")
	dir := t.TempDir()
	ago := time.Now().Add(-overdue)
	heavy := &Slot{dir: dir, e: Entry{PID: 1, Kind: "suite", Queued: ago, Expect: load(6, 100, 100)}}
	small := &Slot{dir: dir, e: Entry{PID: 2, Queued: ago.Add(time.Minute)}, next: ago.Add(time.Minute)}
	for _, s := range []*Slot{heavy, small} {
		if err := s.join(s.e); err != nil {
			t.Fatal(err)
		}
		defer s.Release()
	}
	try := func(what, why string) {
		t.Helper()
		if _, _, err := small.try(); err != nil || !strings.Contains(small.e.Why, why) || (small.e.Started != nil) != (why == "") {
			t.Errorf("%s: %q, started %v, %v", what, small.e.Why, small.e.Started, err)
		}
	}
	try("the heavy one is overdue", "goes first")
	now := time.Now()
	heavy.e.Started = &now
	heavy.report(load(1, 100, 9))
	t.Setenv(machineEnv, "8 8 16000 100")
	try("it runs and has filled the machine", "of memory")
	t.Setenv(machineEnv, "8 0 16000 15000")
	try("there is room", "")
}

// What a run steadily takes is the least of its last looks: neither a peak nor
// the first looks count.
func TestSteadyIsWithoutPeaks(t *testing.T) {
	t.Setenv(machineEnv, "8 0 16000 15000")
	s := &Slot{dir: t.TempDir(), e: Entry{PID: 1, Kind: "video", Queued: time.Now()}}
	if err := s.join(s.e); err != nil {
		t.Fatal(err)
	}
	defer s.Release()
	at := 0
	look := func(seconds int, cores float64, mb int) { // one every two seconds
		for end := at + seconds; at < end; {
			at += 2
			s.report(load(cores, mb, at))
		}
	}
	want := func(what string, cores float64, mb int) {
		t.Helper()
		line, err := List(s.dir)
		if err != nil || len(line) != 1 || line[0].Steady.Cores != cores || line[0].Steady.MemMB != mb {
			t.Errorf("%s: %+v, %v; want %v cores, %d MB", what, line, err, cores, mb)
		}
	}
	look(steadyFor, 6, 900)
	want("not long enough", 0, 0)
	look(2, 6, 900)
	want("above the plan all the time", 6, 900)
	look(2, 8, 100)
	want("a peak of cores, a dip of memory", 6, 100)
	look(2, 2, 900)
	want("a dip of cores", 2, 100)
	look(steadyFor+2, 7, 1000)
	want("the dips are long ago", 7, 1000)
}

// Small runs held back together run out of patience together. On a machine that
// stays full they start one after the other all the same.
func TestSmallRunsOutOfPatienceStartOneByOne(t *testing.T) {
	t.Setenv(machineEnv, "8 8 16000 2100")
	dir := t.TempDir()
	ago := time.Now().Add(-patienceSmall)
	var small []*Slot
	for i := range 12 {
		s := &Slot{dir: dir, e: Entry{PID: i + 1, Queued: ago.Add(time.Duration(i))}, next: ago}
		if err := s.join(s.e); err != nil {
			t.Fatal(err)
		}
		defer s.Release()
		small = append(small, s)
	}
	for round := 1; round <= 3; round++ {
		started := 0
		for _, s := range small {
			if s.e.Started == nil {
				if _, _, err := s.try(); err != nil {
					t.Fatal(err)
				}
			}
			if s.e.Started != nil {
				started++
			}
		}
		if started != round {
			t.Fatalf("round %d: %d have started", round, started)
		}
		for _, s := range small { // the next round is later
			if s.e.Started != nil {
				before := s.e.Started.Add(-apart)
				s.e.Started, s.e.Queued = &before, s.e.Queued.Add(-apart)
				s.report(load(1, 10, 5))
			}
		}
	}
}

func TestTooLong(t *testing.T) {
	for name, c := range map[string]struct {
		e      Entry
		waited time.Duration
		want   bool
	}{
		"three times as long":  {Entry{Measured: true, Expect: load(1, 1, 100)}, 300 * time.Second, true},
		"not yet":              {Entry{Measured: true, Expect: load(1, 1, 100)}, 299 * time.Second, false},
		"never measured":       {Entry{Expect: load(1, 1, 100)}, time.Hour, false},
		"measured, no seconds": {Entry{Measured: true}, time.Hour, false},
	} {
		if got := tooLong(c.e, c.waited); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}

func TestAhead(t *testing.T) {
	line := []Entry{run("suite", 2, 0, true), run("", 1, 0, true), run("video", 5, 0, false), run("build", 5, 0, false)}
	if ahead, s := Ahead(box, line, 3); len(ahead) != 2 || s < 198 || s > 200 {
		t.Errorf("%d ahead, %d s; want 2 and about 200", len(ahead), s)
	}
	line[2].Expect.Seconds = 0
	if _, s := Ahead(box, line, 3); s != -1 {
		t.Errorf("a kind never measured: %d s, want -1", s)
	}

	runs, twin := run("suite", 2, 0, true), run("suite", 2, 0, false)
	runs.Check, twin.Check = "a", "a"
	if ahead, _ := Ahead(box, []Entry{runs, twin, run("build", 5, 0, false)}, 2); len(ahead) != 1 {
		t.Errorf("one that waits for its twin counts as ahead: %d", len(ahead))
	}

	// A small one counts the heavy one it is held back for, wherever that stands.
	late := run("suite", 2, 0, false)
	late.Queued = time.Now().Add(-overdue)
	small, video := run("", 1, 0, false), run("video", 5, 0, true)
	for name, c := range map[string]struct {
		line []Entry
		want []string
	}{
		"held back":          {[]Entry{video, late, small}, []string{"suite"}},
		"beside a small one": {[]Entry{video, run("", 1, 0, true), late, small}, []string{"", "suite"}},
		"not overdue":        {[]Entry{video, run("suite", 2, 0, false), small}, nil},
		"no heavy one waits": {[]Entry{video, run("", 1, 0, true), small}, []string{""}},
	} {
		ahead, _ := Ahead(box, c.line, len(c.line)-1)
		var got []string
		for _, e := range ahead {
			got = append(got, e.Kind)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: %q ahead, want %q", name, got, c.want)
		}
	}
}

func TestLearn(t *testing.T) {
	k := readKnown(t.TempDir())
	plan := func(e Entry) Entry { k.expect(&e, box); return e }
	video, script := Entry{Kind: "video"}, Entry{Repo: "/r", Command: "./all.sh"}

	if e := plan(video); e.Measured || e.Expect != start(box) {
		t.Errorf("before the first run: %+v", e)
	}
	k.learn(plan(video), load(1, 10, 2), box, false, false)
	if e := plan(video); e.Measured {
		t.Errorf("a failed first run that took little was learned: %+v", e.Expect)
	}
	for _, c := range []struct {
		took  Load
		clean bool
		want  Load
	}{
		{load(4, 2000, 100), true, load(4, 2000, 100)},
		{load(6, 3000, 200), true, load(6, 3000, 150)},
		{load(2, 1000, 150), true, load(5, 2500, 150)},
		{load(1, 5000, 3), false, load(5, 5000, 150)}, // failed: only more counts
	} {
		k.learn(plan(video), c.took, box, c.clean, false)
		if e := plan(video); e.Expect != c.want || !e.Measured {
			t.Errorf("after %+v: %+v, want %+v", c.took, e.Expect, c.want)
		}
	}

	// Given one core of a full machine, it still wants five, or all of it.
	k.learn(plan(video), load(1, 5000, 150), box, true, true)
	if e := plan(video); e.Expect.Cores != 5 {
		t.Errorf("a crowded run is learned as %+v", e.Expect)
	}
	k.learn(plan(Entry{Kind: "render"}), load(1, 900, 150), box, true, true)
	if e := plan(Entry{Kind: "render"}); e.Expect != (Load{Cores: start(box).Cores, MemMB: 900, Seconds: 150, Assumed: true}) {
		t.Errorf("a crowded first run is learned as %+v", e.Expect)
	}

	k.learn(plan(Entry{Kind: "render"}), load(2, 900, 150), box, true, false)
	if e := plan(Entry{Kind: "render"}); e.Expect != load(2, 900, 150) {
		t.Errorf("the first real measurement counts as %+v", e.Expect)
	}
	// Out of the test cache: the next one is the real one.
	k.learn(plan(Entry{Kind: "cached"}), load(0.1, 40, 3), box, true, false)
	if e := plan(Entry{Kind: "cached"}); e.Expect.Cores < start(box).Cores/2 || e.Expect.MemMB < start(box).MemMB/2 {
		t.Errorf("three seconds plan the next run with %+v", e.Expect)
	}
	k.learn(plan(Entry{Kind: "cached"}), load(2, 900, 150), box, true, false)
	if e := plan(Entry{Kind: "cached"}); e.Expect != load(2, 900, 77) {
		t.Errorf("the first real one after a cached one is learned as %+v", e.Expect)
	}
	k.learn(plan(Entry{Kind: "burst"}), load(7, 40, 3), box, true, false)
	if e := plan(Entry{Kind: "burst"}); !e.Expect.Assumed {
		t.Errorf("a brief first run with many cores passes for a measurement: %+v", e.Expect)
	}
	k.learn(plan(Entry{Kind: "burst"}), load(2, 900, 150), box, true, false)
	if e := plan(Entry{Kind: "burst"}); e.Expect.Cores != 2 || e.Expect.MemMB != 900 {
		t.Errorf("the first real one after a brief one is learned as %+v", e.Expect)
	}
	k.learn(plan(Entry{Kind: "shared"}), load(1, 9000, 150), box, true, true)
	k.learn(plan(Entry{Kind: "shared"}), load(2, 900, 150), box, true, false)
	if e := plan(Entry{Kind: "shared"}); e.Expect.Cores != 2 || e.Expect.MemMB < 6000 {
		t.Errorf("memory measured on a full machine is gone after one lighter run: %+v", e.Expect)
	}
	k.learn(plan(Entry{Kind: "failed"}), load(0.1, 40, 3), box, true, false)
	k.learn(plan(Entry{Kind: "failed"}), load(1, 9000, 150), box, false, false)
	k.learn(plan(Entry{Kind: "failed"}), load(2, 900, 150), box, true, false)
	if e := plan(Entry{Kind: "failed"}); e.Expect.MemMB < 6000 {
		t.Errorf("memory a failed run took is gone after one lighter run: %+v", e.Expect)
	}
	// Whatever a long run has shown goes down by a quarter, below the start value
	// too, and what none has shown goes at once: each number for itself.
	brief, light := load(0.1, 40, 3), load(2, 900, 150)
	for name, c := range map[string]struct {
		first            []Load
		clean, crowded   bool // the last of them
		cores            float64
		mem              int
		coresGo, memGoes bool // still assumed before the light one
	}{
		"memory on a full machine":     {[]Load{load(1, 3500, 150)}, true, true, 2, 2850, true, false},
		"a failed one after a brief":   {[]Load{brief, load(1, 3500, 150)}, false, false, 2, 2850, true, false},
		"more than assumed in a brief": {[]Load{load(1, 9000, 4)}, true, false, 2, 6975, true, false},
		"cores of a failed one":        {[]Load{brief, load(7.5, 100, 150)}, false, false, 6.125, 900, false, true},
		"only brief ones":              {[]Load{brief, brief}, true, false, 2, 900, true, true},
		"a full machine after a brief": {[]Load{brief, load(1, 900, 150)}, true, true, 2, 900, true, false},
	} {
		for i, took := range c.first {
			last := i == len(c.first)-1
			k.learn(plan(Entry{Kind: name}), took, box, c.clean || !last, c.crowded && last)
		}
		if e := plan(Entry{Kind: name}); e.Expect.Assumed != c.coresGo || e.Expect.MemAssumed != c.memGoes {
			t.Errorf("%s: %+v before the light one", name, e.Expect)
		}
		k.learn(plan(Entry{Kind: name}), light, box, true, false)
		if e := plan(Entry{Kind: name}); e.Expect.Cores != c.cores || e.Expect.MemMB != c.mem || e.Expect.Assumed || e.Expect.MemAssumed {
			t.Errorf("%s: %+v after the light one, want %v cores, %d MB", name, e.Expect, c.cores, c.mem)
		}
	}
	for range 20 {
		k.learn(plan(Entry{Kind: "short"}), load(0.1, 40, 3), box, true, false)
	}
	if e := plan(Entry{Kind: "short"}); e.Expect.Cores > 0.2 {
		t.Errorf("a kind that is always short is planned with %+v", e.Expect)
	}
	k.learn(plan(Entry{Kind: "big"}), load(1, 9000, 3), box, false, false)
	if e := plan(Entry{Kind: "big"}); e.Measured {
		t.Errorf("a failed first run is taken for a measurement: %+v", e.Expect)
	}

	k.learn(plan(script), load(7, 100, 5), box, true, false)
	if e := plan(script); e.Heavy() {
		t.Error("five busy seconds made a small run heavy")
	}
	k.learn(plan(script), load(7, 100, 60), box, true, false)
	if e := plan(script); !e.Heavy() || e.Expect.Cores != 7 {
		t.Errorf("a small run that was heavy is planned as %+v", e)
	}
	for i := 0; i < 9; i++ {
		k.learn(plan(script), load(0.1, 10, 60), box, true, false)
	}
	if e := plan(script); e.Heavy() {
		t.Errorf("light nine times over and still heavy: %+v", e.Expect)
	}
	for i := 0; i < maxCommands+5; i++ {
		k.learn(Entry{Command: fmt.Sprint(i)}, load(7, 100, 60), box, true, false)
	}
	if len(k.Commands) != maxCommands {
		t.Errorf("%d commands kept, want %d", len(k.Commands), maxCommands)
	}
}

// What a kind takes is learned for each repository. What an older version learned
// for all of them together still says how much memory and time, but its cores
// only count when they are more than an unknown run gets.
func TestLearnedForEachRepository(t *testing.T) {
	dir, big, tiny := t.TempDir(), t.TempDir(), t.TempDir()
	old := `{"kinds": {"suite": {"cores": 0.98, "mem_mb": 9000, "seconds": 60}, "video": {"cores": 7, "mem_mb": 100, "seconds": 9}}}`
	if err := os.WriteFile(filepath.Join(dir, "loads.json"), []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	plan := func(repo, kind string) Entry {
		e := Entry{Repo: repo, Kind: kind}
		readKnown(dir).expect(&e, box)
		return e
	}
	learn := func(repo string, took Load) {
		t.Helper()
		k := readKnown(dir)
		k.learn(plan(repo, "suite"), took, box, true, false)
		if err := k.write(dir); err != nil {
			t.Fatal(err)
		}
	}
	if e := plan(big, "suite"); !e.Measured || e.Expect != (Load{Cores: 6, MemMB: 9000, Seconds: 60, Assumed: true}) {
		t.Errorf("an old entry is planned as %+v", e)
	}
	if e := plan(big, "video"); e.Expect != load(7, 100, 9) {
		t.Errorf("an old entry above the start is planned as %+v", e)
	}
	learn(big, load(5, 9000, 60))
	for range 5 {
		learn(tiny, load(0.1, 10, 20))
	}
	if e := plan(big, "suite"); e.Expect != load(5, 9000, 60) {
		t.Errorf("tiny runs elsewhere made it %+v", e.Expect)
	}
	if e := plan(tiny, "suite"); e.Expect.Cores != 0.1 {
		t.Errorf("the first measurement in a repository counts as %+v", e.Expect)
	}
	if kinds := readKnown(dir).kinds(); kinds["suite"] != load(5, 9000, 60) || kinds["video"].Cores != 7 {
		t.Errorf("the most of each kind: %+v", kinds)
	}
	learn(tiny, load(1, 9500, 900))
	if kinds := readKnown(dir).kinds(); kinds["suite"].Cores != 5 || kinds["suite"].MemMB != 9500 || kinds["suite"].Seconds <= 60 {
		t.Errorf("the most of each kind is the most of each number: %+v", kinds["suite"])
	}
	k := readKnown(dir)
	k.Repos[tiny]["suite"] = dated{load(1, 1, 1), time.Now().Add(-keep - time.Hour)}
	if err := k.write(dir); err != nil {
		t.Fatal(err)
	}
	if repos := readKnown(dir).Repos; len(repos) != 1 || len(repos[big]) != 1 {
		t.Errorf("one nobody ran for long is kept: %+v", repos)
	}
}

// Whatever part of a run shared a full machine, the plan does not sink for it.
func TestAFullMachineTeachesNoLightRuns(t *testing.T) {
	const free, full = "8 2 16000 15000", "8 8 16000 15000"
	for name, c := range map[string]struct {
		looks []string // the machine at each
		took  []float64
		want  float64
	}{
		"full all the time":      {[]string{full, full, full}, []float64{1, 1, 1}, 4},
		"full for a third of it": {[]string{free, free, full}, []float64{4, 4, 0.1}, 4},
		"never full":             {[]string{free, free, free}, []float64{2, 2, 2}, 3.5},
		"light where it could":   {[]string{free, free, full}, []float64{2, 2, 1}, 3.5},
		"full, over at once":     {[]string{full}, nil, 4},
		"free, over at once":     {[]string{free}, nil, 3.05},
		"peaks alone where free": {[]string{free, full, full}, []float64{7.5, 0.5, 0.5}, 4},
		"peaks for half of it":   {[]string{free, full}, []float64{7.5, 0.5}, 4},
		"more than planned":      {[]string{full, full, full}, []float64{5, 5, 5}, 5},
	} {
		dir := t.TempDir()
		t.Setenv(machineEnv, free)
		k := readKnown(dir)
		k.Repos[""] = map[string]dated{"suite": {Load: load(4, 1000, 6)}}
		if err := k.write(dir); err != nil {
			t.Fatal(err)
		}
		s, err := Acquire(dir, Entry{PID: 1, Kind: "suite", Queued: time.Now()}, func(Entry) {}, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		sum := 0.0
		for i, m := range c.looks {
			t.Setenv(machineEnv, m)
			if c.took != nil {
				s.report(load(c.took[i], 1000, 2*(i+1)))
				sum += c.took[i]
			}
		}
		s.learn(load(max(0.2, sum/float64(len(c.looks))), 1000, 6), true)
		s.Release()
		if got := readKnown(dir).Repos[""]["suite"]; got.Cores != c.want || got.MemMB != 1000 {
			t.Errorf("%s: planned with %+v, want %v cores", name, got, c.want)
		}
	}
}

// A small run counts with what it took once it has run for patienceSmall.
func TestALongSmallRunCountsWithWhatItTook(t *testing.T) {
	t.Setenv(machineEnv, "4 2 16000 12000")
	dir := t.TempDir()
	s, err := Acquire(dir, Entry{PID: 1, Command: "go test ./core/role", Queued: time.Now()}, func(Entry) {}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Release()
	end := int(patienceSmall.Seconds())
	for at := 2; at < end; at += 2 {
		s.report(load(2, 700, at))
	}
	if s.e.Expect != small {
		t.Errorf("before that it counts as %+v", s.e.Expect)
	}
	s.report(load(0, 100, end))
	line, err := List(dir)
	if err != nil || len(line) != 1 || !line[0].Measured || line[0].Expect.Cores < 1.8 || line[0].Expect.MemMB != 700 || line[0].Heavy() {
		t.Fatalf("%+v, %v", line, err)
	}
	if why, _ := admit(s.meter.last, append(line, run("suite", 3, 500, false)), 1, patience-time.Second); !strings.Contains(why, "cores") {
		t.Errorf("a heavy one starts beside it: %q", why)
	}
}

// Two seconds of compiling on a free machine and a light minute on a full one do
// not make a small run a heavy one.
func TestAPeakDoesNotMakeASmallRunHeavy(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(machineEnv, "4 0 16000 12000")
	s, err := Acquire(dir, Entry{PID: 1, Command: "go test ./x", Queued: time.Now()}, func(Entry) {}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	s.report(load(3.6, 100, 2))
	t.Setenv(machineEnv, "4 4 16000 12000")
	for at := 4; at <= 62; at += 2 {
		s.report(load(0.5, 100, at))
	}
	s.learn(load(0.6, 100, 62), true)
	s.Release()
	if k := readKnown(dir); len(k.Commands) != 0 {
		t.Errorf("remembered as heavy: %+v", k.Commands)
	}
}

// A script that runs one queued command after the other only sits there while
// the next one waits: that one must not wait for what the script or the command
// before it took.
func TestARunInsideASmallOneDoesNotWaitForIt(t *testing.T) {
	for _, m := range []Machine{{Cores: 4, MemMB: 16000, FreeMB: 12000}, {Cores: 2, MemMB: 16000, FreeMB: 12000}} {
		for _, minutes := range []int{0, 1, 3} {
			outer, began := run("", 3, 6000, true), time.Now().Add(-time.Duration(minutes)*time.Minute)
			outer.PID, outer.Started, outer.Used = 7, &began, load(0, 10, 60*minutes)
			inner := run("suite", start(m).Cores, 6500, false)
			inner.Inside = 7
			if why, _ := admit(m, []Entry{outer, inner}, 1, 0); why != "" {
				t.Errorf("%d cores, after %d minutes: %s", m.Cores, minutes, why)
			}
		}
	}
}

// The outer run ends only after the one inside it: when it keeps cores busy and
// leaves too little room, the inner one still starts once it is out of patience.
func TestARunInsideABusySmallOneStartsInTheEnd(t *testing.T) {
	for _, m := range []Machine{{Cores: 2, Busy: 2}, {Cores: 4, Busy: 1.1}, {Cores: 4, Busy: 4}, {Cores: 8, Busy: 8}} {
		outer, began := run("", 1, 500, true), time.Now().Add(-time.Hour)
		outer.PID, outer.Started, outer.Measured = 7, &began, true
		outer.Used = load(m.Busy, 500, 3600)
		outer.Expect = outer.Used
		inner := run("suite", start(m).Cores, 500, false)
		inner.Inside = 7
		line := []Entry{outer, inner}
		if why, blocked := admit(m, line, 1, 0); why == "" || blocked {
			t.Errorf("%+v: %q, blocked %v: want it to wait for the machine only", m, why, blocked)
		}
		if why, _ := admit(m, line, 1, patience); why != "" {
			t.Errorf("%+v: it never starts: %s", m, why)
		}
	}
}

// When a run ends, those waiting look one after the other: each has to see what
// the ones before it are going to take, though the machine does not show it yet.
func TestOnlyWhatFitsTogetherStartsInOneRound(t *testing.T) {
	t.Setenv(machineEnv, "4 1 16000 12000") // one core is taken outside
	dir := t.TempDir()
	k := readKnown(dir)
	k.Repos[""] = map[string]dated{"suite": {Load: load(1.5, 500, 100)}}
	if err := k.write(dir); err != nil {
		t.Fatal(err)
	}
	started := map[string]int{}
	for i := range 10 {
		kind := []string{"suite", ""}[i%2]
		s := &Slot{dir: dir, e: Entry{PID: i + 1, Kind: kind, Queued: time.Now()}}
		if err := s.join(s.e); err != nil {
			t.Fatal(err)
		}
		defer s.Release()
		if _, _, err := s.try(); err != nil {
			t.Fatal(err)
		}
		if s.e.Started != nil {
			started[kind]++
		}
	}
	if started["suite"] != 1 || started[""] != 2 {
		t.Errorf("into 3 free cores went %d suites of 1.5 and %d small ones", started["suite"], started[""])
	}
}

func TestCrowded(t *testing.T) {
	for _, c := range []struct {
		busy, cores float64
		want        bool
	}{{8, 1, true}, {8, 7, false}, {4, 1, false}} {
		if got := crowded(Machine{Cores: 8, Busy: c.busy}, Load{Cores: c.cores}); got != c.want {
			t.Errorf("%+v: %v", c, got)
		}
	}
}

func TestReadKnownSurvivesABrokenFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "loads.json"), []byte(`{"kinds": [`), 0o600); err != nil {
		t.Fatal(err)
	}
	k := readKnown(dir)
	k.Kinds["suite"] = load(1, 2, 3)
	if err := k.write(dir); err != nil || readKnown(dir).Kinds["suite"] != load(1, 2, 3) {
		t.Errorf("%v, %+v", err, readKnown(dir))
	}
}

func TestTheMachineIsRead(t *testing.T) {
	var m meter
	got := m.read()
	if got.Cores < 1 || got.Busy < 0 || got.Busy > float64(got.Cores) {
		t.Errorf("%+v", got)
	}
	switch runtime.GOOS {
	case "linux", "darwin", "windows":
		if got.MemMB < 256 || got.FreeMB < 1 || got.FreeMB > got.MemMB {
			t.Errorf("memory: %+v", got)
		}
	}
}

// leastSpent is what the children of the next test's command use at least, in
// seconds of processor time: 30 times what Linux counts in.
const leastSpent = 0.3

// The command of the next test. Its children work for 5 seconds and, on a
// machine that gives them little, on until they had leastSpent. Then it idles
// past one more look, which comes every 2 seconds, so that all the work is seen.
func TestBurnHelper(t *testing.T) {
	child := ""
	switch os.Getenv("JAIRA_TEST_BURN") {
	case "":
		t.Skip("only as the command of another test")
	case "parent":
		child = "child"
	case "short": // one after the other, each gone before anybody looks
		child = "nothing"
	case "nothing":
		return
	case "child": // keeps a core and 100 MB busy, for 5 seconds once it has them
		held := make([]byte, 100<<20)
		for i := 0; i < len(held); i += 512 {
			held[i]++
		}
		for end := time.Now().Add(5 * time.Second); time.Now().Before(end); {
			for i := 0; i < len(held); i += 512 {
				held[i]++
			}
		}
		return
	}
	spent := 0.0
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end) || spent < leastSpent; {
		c := exec.Command(os.Args[0], "-test.run=^TestBurnHelper$")
		c.Env = append(os.Environ(), "JAIRA_TEST_BURN="+child)
		if err := c.Run(); err != nil {
			t.Fatal(err)
		}
		spent += (c.ProcessState.UserTime() + c.ProcessState.SystemTime()).Seconds()
	}
	time.Sleep(3 * time.Second)
}

func TestARunIsMeasuredWithItsChildren(t *testing.T) {
	t.Setenv(machineEnv, "8 0 16000 15000")
	for what, mb := range map[string]int{"parent": 90, "short": 1} {
		t.Run(what, func(t *testing.T) { measured(t, what, mb) })
	}
}

func measured(t *testing.T, what string, mb int) {
	dir := t.TempDir()
	slot, err := Acquire(dir, Entry{PID: os.Getpid(), Kind: "burn", Queued: time.Now()}, func(Entry) {}, func(Entry, []Entry, int) {}, nil)
	if err != nil {
		t.Fatal(err)
	}
	c := exec.Command(os.Args[0], "-test.run=^TestBurnHelper$")
	c.Env = append(os.Environ(), "JAIRA_TEST_BURN="+what)
	type seen struct {
		work           float64 // seconds of processor time, of all looks together
		memMB, seconds int     // the most of any look
	}
	live, ended := make(chan seen, 1), make(chan struct{})
	go func() {
		var all seen
		for {
			select {
			case <-ended:
				live <- all
				return
			case <-time.After(100 * time.Millisecond):
			}
			if line, err := List(dir); err == nil && len(line) == 1 {
				used := line[0].Used
				all.work += used.Cores * float64(used.Seconds-all.seconds)
				all.memMB, all.seconds = max(all.memMB, used.MemMB), used.Seconds
			}
		}
	}()
	code, err := Run(c, nil, slot)
	close(ended)
	if code != 0 || err != nil {
		t.Fatal(code, err)
	}
	slot.Release()
	if line, err := List(dir); err != nil || len(line) != 0 { // clears up the dead, and only them
		t.Errorf("%+v, %v", line, err)
	}
	// How many cores a busy machine gives it is open, how much work was done is
	// not, and the looks saw all of it. Half leaves room for whole seconds. The
	// highest look would not do: on a full machine that of the command alone,
	// without its children, comes near the average.
	took, shown := readKnown(dir).Repos[""]["burn"], <-live
	work := took.Cores * float64(took.Seconds)
	if took.MemMB < mb || took.Cores > 3 || took.Seconds < 4 || work < leastSpent/2 {
		t.Errorf("learned: %+v", took)
	}
	if shown.memMB < mb || shown.work < work/2 {
		t.Errorf("shown while it ran: %+v, learned %+v", shown, took)
	}
}

// What an earlier run teaches counts for those already waiting, both ways.
func TestThePlanFollowsWhatIsLearnedWhileWaiting(t *testing.T) {
	t.Setenv(machineEnv, "8 0 16000 15000")
	dir := t.TempDir()
	first, err := Acquire(dir, Entry{PID: 1, Kind: "suite", Queued: time.Now()}, func(Entry) {}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	s := &Slot{dir: dir, e: Entry{PID: 2, Kind: "suite", Queued: time.Now()}}
	if err := s.join(s.e); err != nil {
		t.Fatal(err)
	}
	defer s.Release()
	for _, c := range []struct {
		learned Load
		starts  bool
	}{{load(7, 100, 9), false}, {load(1, 100, 9), true}} {
		k := readKnown(dir)
		k.Repos[""] = map[string]dated{"suite": {Load: c.learned}}
		if err := k.write(dir); err != nil {
			t.Fatal(err)
		}
		first.e.Expect = c.learned
		first.report(c.learned)
		if _, _, err := s.try(); err != nil || (s.e.Started != nil) != c.starts || s.e.Expect != c.learned {
			t.Errorf("learned %+v: %+v, %v", c.learned, s.e, err)
		}
	}
	first.Release()
}

func TestNoCommandIsKept(t *testing.T) {
	dir := t.TempDir()
	k := readKnown(dir)
	k.learn(Entry{Repo: "/home/x/shop", Command: "TOKEN=hunter2 ./e2e.sh"}, load(7, 100, 60), box, true, false)
	if err := k.write(dir); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "loads.json"))
	if len(k.Commands) != 1 || strings.Contains(string(b), "hunter2") || strings.Contains(string(b), "shop") {
		t.Errorf("%s", b)
	}
}

func TestTheLimitOfARun(t *testing.T) {
	for name, c := range map[string]struct {
		e    Entry
		m    Machine
		want int
	}{
		"half of the machine":               {run("suite", 2, 3000, false), box, 8000},
		"what the caller says":              {Entry{LimitMB: 500}, box, 500},
		"a kind that is known to need more": {Entry{Kind: "suite", Measured: true, Expect: load(2, 8000, 9)}, box, 10000},
		"but never the whole machine":       {Entry{Kind: "suite", Measured: true, Expect: load(2, 15000, 9)}, box, 12800},
		"an assumption is no measurement":   {Entry{Kind: "suite", Expect: load(2, 9000, 9)}, box, 8000},
		"a platform that tells no memory":   {run("suite", 2, 0, false), Machine{Cores: 8}, 0},
	} {
		s := Slot{e: c.e}
		s.meter.last = c.m
		if got := s.limitMB(); got != c.want {
			t.Errorf("%s: %d, want %d", name, got, c.want)
		}
	}
	// One that goes over its limit every time gets no more the next time.
	s := Slot{e: Entry{Kind: "suite", Measured: true, Expect: load(2, 8000, 9)}}
	s.meter.last = box
	s.e.LimitMB = s.limitMB()
	again := Slot{e: Entry{Kind: "suite", Measured: true, Expect: load(2, s.stoppedAt(), 9)}, meter: s.meter}
	if got := again.limitMB(); got > s.e.LimitMB {
		t.Errorf("the limit grew from %d to %d", s.e.LimitMB, got)
	}
}

func TestWarnings(t *testing.T) {
	good := Memory{SwapMB: 4000, RunLimit: true, Container: &Container{ID: "0123456789ab", MemMB: 9000, Limited: true}}
	for name, c := range map[string]struct {
		change func(*Memory, *Machine)
		want   string // "" for none
	}{
		"all is well":                 {func(*Memory, *Machine) {}, ""},
		"little memory free":          {func(_ *Memory, m *Machine) { m.FreeMB = 1999 }, "only 1999 MB of memory are free"},
		"files in memory":             {func(m *Memory, _ *Machine) { m.TmpfsMB, m.Tmpfs = 3300, []Tmpfs{{"/tmp", 3200}, {"/run", 100}} }, "/tmp (3200 MB)"},
		"no swap":                     {func(m *Memory, _ *Machine) { m.SwapMB = 0 }, "no swap"},
		"no systemd":                  {func(m *Memory, _ *Machine) { m.RunLimit = false }, "no memory limit here"},
		"a big container unlimited":   {func(m *Memory, _ *Machine) { m.Container = &Container{ID: "0123456789ab", MemMB: 2500} }, "container 0123456789ab"},
		"a small container unlimited": {func(m *Memory, _ *Machine) { m.Container = &Container{ID: "0123456789ab", MemMB: 50} }, ""},
		"no container":                {func(m *Memory, _ *Machine) { m.Container = nil }, ""},
	} {
		mem, on := good, box
		c.change(&mem, &on)
		got := mem.Warnings(on)
		if c.want == "" && len(got) != 0 || c.want != "" && (len(got) != 1 || !strings.Contains(got[0], c.want)) {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}
