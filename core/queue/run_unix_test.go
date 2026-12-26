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
			u.add(look)
		}
		if math.Abs(u.spent-c.want) > 1e-9 {
			t.Errorf("%s: %v seconds, want %v", name, u.spent, c.want)
		}
	}
}
