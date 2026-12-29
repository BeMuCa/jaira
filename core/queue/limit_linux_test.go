package queue

import (
	"slices"
	"testing"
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
