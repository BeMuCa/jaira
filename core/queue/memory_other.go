//go:build !linux

package queue

// ReadMemory is Linux's alone.
func ReadMemory() (m Memory, ok bool) { return Memory{}, false }
