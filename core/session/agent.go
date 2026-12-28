package session

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// AgentRunning says whether the Claude Code session with this id runs on this
// machine: Claude Code keeps a file for each that does. isKnown is false where that
// cannot be told, for an empty id or without such files.
func AgentRunning(id string) (isRunning, isKnown bool) {
	if id == "" {
		return false, false
	}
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
			isKnown = true
			isElsewhere := here != "" && s.Domain != "" && !strings.HasSuffix(s.Domain, here)
			if s.ID == id && (isElsewhere || s.PID > 0 && processRunning(s.PID)) {
				return true, true
			}
		}
	}
	return false, isKnown
}
