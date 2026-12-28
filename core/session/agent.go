package session

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// RunningAgents are the ids of the Claude Code sessions that run on this machine:
// Claude Code keeps a file for each and removes it at the end. nil where it has no
// directory for them, and nothing is known.
func RunningAgents() map[string]bool {
	var running map[string]bool
	dirs := []string{os.Getenv("CLAUDE_CONFIG_DIR")}
	if home, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs, filepath.Join(home, ".claude"))
	}
	// A container may share the directory: its process ids mean nothing out here.
	here, _ := os.Readlink("/proc/self/ns/pid")
	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		dir = filepath.Join(dir, "sessions")
		files, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		if running == nil {
			running = map[string]bool{}
		}
		for _, f := range files {
			if filepath.Ext(f.Name()) != ".json" {
				continue
			}
			var s struct {
				ID     string `json:"sessionId"`
				PID    int    `json:"pid"`
				Domain string `json:"pidDomain"`
				Start  string `json:"procStart"`
			}
			b, err := os.ReadFile(filepath.Join(dir, f.Name()))
			if err != nil || json.Unmarshal(b, &s) != nil {
				continue
			}
			isElsewhere := here != "" && s.Domain != "" && !strings.HasSuffix(s.Domain, here)
			if isElsewhere || s.PID > 0 && processRunning(s.PID) && !isReused(s.PID, s.Start) {
				running[s.ID] = true
			}
		}
	}
	return running
}

// isReused says that the process with this id is another one than the one that
// started at start, in the ticks /proc counts. false where that cannot be told.
func isReused(pid int, start string) bool {
	b, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "stat"))
	if err != nil || start == "" {
		return false
	}
	// The name in brackets may hold spaces and brackets; the start is the 20th
	// field after it.
	f := strings.Fields(string(b[bytes.LastIndexByte(b, ')')+1:]))
	return len(f) > 19 && f[19] != start
}
