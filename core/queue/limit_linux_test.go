package queue

import (
	"os/exec"
	"slices"
	"testing"
	"time"
)

func TestWhichMemoryRanOut(t *testing.T) {
	for peak, want := range map[string]OutOfMemory{
		"104857600": OverLimit, "104857600\n": OverLimit, "99000000": OverLimit,
		"52428800": MachineFull, "0": MachineFull,
		"[not set]": OverLimit, "": OverLimit, "18446744073709551615": OverLimit,
	} {
		if got := causeOf(peak, 100); got != want {
			t.Errorf("peak %q of 100 MB: %q, want %q", peak, got, want)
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
	flags := limiting(200)
	if flags == nil {
		t.Skip("no systemd here that limits a run")
	}
	s := &scope{unit: "jaira-test-" + time.Now().Format("150405.000000000") + ".scope", mb: 200}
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
			with.add(with.exact(look), s.spent(c.Process.Pid))
		}
	}
	if with.total < 0.3 || with.total < 2*tree.total {
		t.Errorf("%.2f s seen with the control group, %.2f s without", with.total, tree.total)
	}
	t.Logf("%.2f s seen with the control group, %.2f s without", with.total, tree.total)
}
