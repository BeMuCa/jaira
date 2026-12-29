package queue

import "testing"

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
