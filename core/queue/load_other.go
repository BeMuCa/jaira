//go:build !linux && !darwin && !windows

package queue

func ticks() (busy, total uint64, ok bool) { return 0, 0, false }

// spent is left to ps, which has fractions of a second here.
func spent(process) (float64, bool) { return 0, false }

// suspended is not known here.
func suspended(int) bool { return false }

func busyCores() (float64, bool) { return 0, false }

func memory() (totalMB, freeMB int, ok bool) { return 0, 0, false }
