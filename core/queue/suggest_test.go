package queue

import "testing"

func TestSuggestedWorkers(t *testing.T) {
	for _, tc := range []struct{ cores, freeMB, want int }{
		{16, 64 << 10, 8}, // cores decide
		{16, 6 << 10, 3},  // memory decides
		{1, 64 << 10, 1},  // never below one
		{8, 0, 1},         // unknown memory
	} {
		if got := suggestFor(tc.cores, tc.freeMB); got != tc.want {
			t.Errorf("suggestFor(%d, %d) = %d, want %d", tc.cores, tc.freeMB, got, tc.want)
		}
	}
}
