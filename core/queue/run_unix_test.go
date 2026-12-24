//go:build !windows

package queue

import "testing"

func TestCPUSeconds(t *testing.T) {
	for in, want := range map[string]float64{
		"00:00:07": 7, "01:02:03": 3723, "2-01:00:00": 176400, "0:05.25": 5.25, "75:01,50": 4501.5, "": 0, "-": 0,
	} {
		if got := cpuSeconds(in); got != want {
			t.Errorf("%q: %v, want %v", in, got, want)
		}
	}
}
