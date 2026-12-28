package session

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// RunningAgents are the ids of the Claude Code sessions that run on this machine:
// Claude Code keeps a file for each. nil where there are no such files, and nothing
// is known.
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
		files, _ := filepath.Glob(filepath.Join(dir, "sessions", "*.json"))
		for _, path := range files {
			var s struct {
				ID     string `json:"sessionId"`
				PID    int    `json:"pid"`
				Domain string `json:"pidDomain"`
			}
			b, err := os.ReadFile(path)
			if err != nil || json.Unmarshal(b, &s) != nil {
				continue
			}
			if running == nil {
				running = map[string]bool{}
			}
			isElsewhere := here != "" && s.Domain != "" && !strings.HasSuffix(s.Domain, here)
			if isElsewhere || s.PID > 0 && processRunning(s.PID) {
				running[s.ID] = true
			}
		}
	}
	return running
}
