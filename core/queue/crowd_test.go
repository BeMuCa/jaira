package queue

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"
)

// job is a run of the simulation: it wants cores for that many seconds and
// takes longer when it gets less.
type job struct {
	kind    string
	cores   float64
	seconds float64
	after   time.Duration // when it comes

	slot       *Slot
	began      time.Time
	left       float64 // seconds of processor time
	seen, used float64 // the time it had, up to the last look and until now
	looked     time.Time
	done       bool
}

// simulate runs jobs through the queue on a machine of 4 cores, outside of them
// taken by other programs, in the time of a synctest bubble. It returns the most
// cores all runs wanted at once, the most runs at once and how long it took.
func simulate(t *testing.T, dir string, outside float64, jobs []*job) (wanted float64, runs int, took time.Duration) {
	const cores, tick = 4.0, 2 * time.Second
	start, busy := time.Now(), outside
	for left := len(jobs); left > 0; {
		os.Setenv(machineEnv, fmt.Sprintf("%v %v 16000 12000", cores, busy))
		now := time.Now()
		if took = now.Sub(start); took > 4*time.Hour {
			t.Fatalf("%d runs never got their turn", left)
		}
		for i, j := range jobs {
			if j.done || took < j.after {
				continue
			}
			if j.slot == nil {
				j.left = j.cores * j.seconds
				j.slot = &Slot{dir: dir, e: Entry{PID: i + 1, Kind: j.kind, Command: fmt.Sprint(i), Queued: now.Add(time.Duration(i - len(jobs)))}}
				if err := j.slot.join(j.slot.e); err != nil {
					t.Fatal(err)
				}
			}
			if j.slot.e.Started == nil {
				if _, _, err := j.slot.try(); err != nil {
					t.Fatal(err)
				}
				j.began, j.looked = now, now
			}
		}
		want, n := outside, 0
		for _, j := range jobs {
			if j.slot != nil && j.slot.e.Started != nil && !j.done {
				want += j.cores
				n++
			}
		}
		wanted, runs, busy = max(wanted, want-outside), max(runs, n), min(cores, want)
		time.Sleep(tick)
		os.Setenv(machineEnv, fmt.Sprintf("%v %v 16000 12000", cores, busy))
		now = time.Now()
		for _, j := range jobs {
			if j.slot == nil || j.slot.e.Started == nil || j.done {
				continue
			}
			had := j.cores * min(1, cores/want) * tick.Seconds()
			j.used, j.left = j.used+had, j.left-had
			seconds := now.Sub(j.began).Seconds()
			if since := now.Sub(j.looked); since > 0 {
				j.slot.report(Load{Cores: (j.used - j.seen) / since.Seconds(), MemMB: 300, Seconds: int(seconds)})
				j.seen, j.looked = j.used, now
			}
			if j.left <= 0 {
				j.slot.learn(Load{Cores: j.used / seconds, MemMB: 300, Seconds: int(seconds)}, true)
				j.slot.Release()
				j.done = true
				left--
			}
		}
	}
	return wanted, runs, took
}

// What a server of 4 cores showed: suites planned with one core each, as tiny
// runs had taught it, and long small runs beside them, eight at once.
func TestASmallMachineIsNotOverrun(t *testing.T) {
	t.Setenv(machineEnv, "4 0 16000 12000")
	suites := func(n int, cores float64) (jobs []*job) {
		for i := range n {
			jobs = append(jobs, &job{kind: "suite", cores: cores, seconds: 120, after: time.Duration(i) * time.Second})
		}
		return jobs
	}
	smalls := func(n int, seconds float64, after time.Duration) (jobs []*job) {
		for i := range n {
			jobs = append(jobs, &job{cores: 1.2, seconds: seconds, after: after + time.Duration(i)*time.Second})
		}
		return jobs
	}
	for name, c := range map[string]struct {
		outside float64
		jobs    []*job
	}{
		"suites and long small runs":      {0.3, append(suites(4, 2.5), smalls(5, 240, 10*time.Second)...)},
		"suites and short small runs":     {0.3, append(suites(4, 2.5), smalls(12, 20, 10*time.Second)...)},
		"small runs were there first":     {0.3, append(smalls(6, 240, 0), suites(3, 2.5)...)},
		"half the machine is taken":       {2, append(suites(2, 2.5), smalls(4, 180, 10*time.Second)...)},
		"light suites beside one another": {0.3, suites(6, 1)},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			learned := `{"kinds": {"suite": {"cores": 0.98, "mem_mb": 616, "seconds": 60}}}`
			if err := os.WriteFile(filepath.Join(dir, "loads.json"), []byte(learned), 0o600); err != nil {
				t.Fatal(err)
			}
			synctest.Test(t, func(t *testing.T) {
				wanted, runs, took := simulate(t, dir, c.outside, c.jobs)
				t.Logf("at most %d runs that wanted %.1f of 4 cores, all done after %v", runs, wanted, took)
				if wanted > 6.5 {
					t.Errorf("%d runs at once wanted %.1f cores of 4", runs, wanted)
				}
			})
		})
	}
}
