//go:build !windows

package queue

import (
	"math"
	"testing"
)

func TestCPUSeconds(t *testing.T) {
	for in, want := range map[string]float64{
		"00:00:07": 7, "01:02:03": 3723, "2-01:00:00": 176400, "0:05.25": 5.25, "75:01,50": 4501.5, "": 0, "-": 0,
	} {
		if got := cpuSeconds(in); got != want {
			t.Errorf("%q: %v, want %v", in, got, want)
		}
	}
}

// Every second counts once, whoever ends when and whoever waits for it.
func TestUsageCountsEverySecondOnce(t *testing.T) {
	p := func(pid, parent int, cpu float64) process { return process{pid: pid, parent: parent, cpu: cpu} }
	for name, c := range map[string]struct {
		looks [][]process
		want  float64
	}{
		"a child waited for":             {[][]process{{p(10, 1, 1), p(11, 10, 5)}, {p(10, 1, 7)}}, 7},
		"short ones never seen":          {[][]process{{p(10, 1, 1)}, {p(10, 1, 4)}, {p(10, 1, 9)}}, 9},
		"orphans one after the other":    {[][]process{{p(10, 1, 0), p(11, 1, 3)}, {p(10, 1, 0), p(12, 1, 3)}, {p(10, 1, 0), p(13, 1, 3)}}, 9},
		"an orphan beside one at work":   {[][]process{{p(10, 1, 0), p(11, 1, 6), p(12, 10, 1)}, {p(10, 1, 0), p(12, 10, 3)}}, 9},
		"child and grandchild at once":   {[][]process{{p(10, 1, 1), p(11, 10, 2), p(12, 11, 4)}, {p(10, 1, 8)}}, 8},
		"a parent that waits for nobody": {[][]process{{p(10, 1, 1), p(11, 10, 5)}, {p(10, 1, 1)}}, 6},
		"handed on while others work":    {[][]process{{p(10, 1, 0), p(11, 10, 2), p(12, 10, 2)}, {p(10, 1, 3), p(12, 10, 4)}}, 7},
	} {
		var u usage
		for _, look := range c.looks {
			u.add(look, 0)
		}
		if math.Abs(u.spent-c.want) > 1e-9 {
			t.Errorf("%s: %v seconds, want %v", name, u.spent, c.want)
		}
	}
}

// The control group counts what the tree cannot see, the tree what runs in a
// group of its own; whoever has seen more is right, and nothing counts twice.
func TestUsageTakesWhatTheControlGroupSaw(t *testing.T) {
	p := func(cpu float64) []process { return []process{{pid: 10, parent: 1, cpu: cpu}} }
	for name, c := range map[string]struct {
		tree, group []float64
		want        float64
	}{
		"children nobody waited for":   {[]float64{1, 1, 1}, []float64{3, 6, 9}, 9},
		"a run inside this one":        {[]float64{2, 4, 6}, []float64{0.1, 0.1, 0.1}, 6},
		"no control group":             {[]float64{2, 4, 6}, []float64{0, 0, 0}, 6},
		"waited for one look later":    {[]float64{0, 5, 5}, []float64{5, 5, 5}, 5},
		"the group cannot be read now": {[]float64{1, 1, 1}, []float64{3, 0, 4}, 4},
	} {
		u := usage{}
		for i := range c.tree {
			if u.add(p(c.tree[i]), c.group[i]); u.now.Cores < 0 {
				t.Errorf("%s: %v cores", name, u.now.Cores)
			}
		}
		if math.Abs(u.total-c.want) > 1e-9 {
			t.Errorf("%s: %v seconds, want %v", name, u.total, c.want)
		}
	}
}
