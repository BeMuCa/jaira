package queue

import "runtime"

// SuggestedWorkers is how many workers this computer can carry now: half its cores
// or half its free memory in GiB, whichever is less, and never below one. Where the
// memory cannot be read it is one.
func SuggestedWorkers() int {
	_, free, _ := memory()
	return suggestFor(runtime.NumCPU(), free)
}

func suggestFor(cores, freeMB int) int { return max(1, min(cores/2, freeMB/2048)) }
