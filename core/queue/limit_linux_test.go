package queue

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// The files are what Linux writes: a kill at a limit counts as oom in the group
// with the limit and all above it, one on a full machine only as oom_kill. The
// group of the run is gone right after either.
func TestWhichMemoryRanOut(t *testing.T) {
	const cached = "max 912\noom 0\noom_kill 0\n" // at its limit all the time, with files
	for name, c := range map[string]struct {
		own, above []string // at each look; "" once the group is gone
		want       OutOfMemory
	}{
		"its limit":                            {[]string{cached, ""}, []string{"oom 3\noom_kill 3\n", "oom 4\noom_kill 4\n"}, OverLimit},
		"its limit, before the first look":     {[]string{""}, []string{"oom 4\noom_kill 4\n"}, OverLimit},
		"its limit, and one look since":        {[]string{cached, "", ""}, []string{"oom 3\n", "oom 4\n", "oom 4\n"}, OverLimit},
		"its limit, long before the end":       {[]string{"oom 1\noom_kill 1\n", cached, ""}, []string{"oom 4\n", "oom 4\n", "oom 4\n"}, OverLimit},
		"the machine, full of its files":       {[]string{cached, ""}, []string{"oom 3\noom_kill 3\n", "oom 3\noom_kill 4\n"}, MachineFull},
		"the machine, another at a limit once": {[]string{cached, cached, ""}, []string{"oom 3\n", "oom 9\n", "oom 9\noom_kill 9\n"}, MachineFull},
		"the machine, before the first look":   {[]string{""}, []string{"oom 3\noom_kill 4\n"}, MachineFull},
	} {
		above := t.TempDir()
		s := &scope{group: filepath.Join(above, "run.scope"), limitKills: 3}
		for i := range c.own {
			_ = os.RemoveAll(s.group)
			if c.own[i] != "" {
				_ = os.Mkdir(s.group, 0o755)
				_ = os.WriteFile(filepath.Join(s.group, "memory.events"), []byte(c.own[i]), 0o644)
			}
			_ = os.WriteFile(filepath.Join(above, "memory.events"), []byte(c.above[i]), 0o644)
			if i < len(c.own)-1 {
				s.look()
			}
		}
		if got := s.cause(); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}

// systemd writes the description of a scope into the journal, and without one
// that is the whole command line, passwords included.
func TestTheJournalGetsNoCommand(t *testing.T) {
	for _, flags := range scopeFlags(100) {
		if !slices.Contains(flags, "--description=a run of jaira queue") {
			t.Errorf("no description in %q", flags)
		}
	}
}

// Processes that nobody in the tree waits for, each gone before anybody looks:
// ps never sees them, the control group does.
func TestTheControlGroupSeesShortLivedOrphans(t *testing.T) {
	flags, above := limiting(200)
	if flags == nil {
		t.Skip("no systemd here that limits a run")
	}
	unit := "jaira-test-" + time.Now().Format("150405.000000000") + ".scope"
	s := &scope{unit: unit, group: filepath.Join(above, unit)}
	// Each burner is started in the background by a shell that ends at once.
	const work = `i=0; while [ $i -lt 40 ]; do i=$((i+1)); (sh -c 'n=0; while [ $n -lt 40000 ]; do n=$((n+1)); done' &); sleep 0.05; done; sleep 1`
	c := exec.Command("systemd-run", append(slices.Clone(flags), "--collect", "--unit", s.unit, "--", "sh", "-c", work)...)
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	ended := make(chan struct{})
	go func() { _ = c.Wait(); close(ended) }()
	tree, with, seen := usage{began: time.Now()}, usage{began: time.Now()}, map[int]bool{c.Process.Pid: true}
	for running := true; running; {
		select {
		case <-ended:
			running = false
		case <-time.After(500 * time.Millisecond):
			look := below(c.Process.Pid, seen)
			tree.add(tree.exact(look), 0)
			with.add(with.exact(look), s.spent())
		}
	}
	if with.total < 0.3 || with.total < 2*tree.total {
		t.Errorf("%.2f s seen with the control group, %.2f s without", with.total, tree.total)
	}
	t.Logf("%.2f s seen with the control group, %.2f s without", with.total, tree.total)
}
