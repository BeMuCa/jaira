//go:build !linux && !windows

package queue

// inMemory: /var/tmp is on disk on macOS and the BSDs.
func inMemory(string) bool { return false }
