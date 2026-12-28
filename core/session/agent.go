package session

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Agents are the Claude Code sessions of this machine, as its files tell them.
type Agents struct {
	dirs    []string // of Claude Code, those that say which sessions run
	running map[string]bool
}

// ReadAgents reads which sessions run: Claude Code keeps a file for each and
// removes it at the end.
func ReadAgents() Agents {
	a := Agents{running: map[string]bool{}}
	dirs := []string{os.Getenv("CLAUDE_CONFIG_DIR")}
	if home, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs, filepath.Join(home, ".claude"))
	}
	// A pid from another container says nothing here: such a session counts as running.
	here, _ := os.Readlink("/proc/self/ns/pid")
	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		files, err := os.ReadDir(filepath.Join(dir, "sessions"))
		if err != nil {
			continue
		}
		a.dirs = append(a.dirs, dir)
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
			b, err := os.ReadFile(filepath.Join(dir, "sessions", f.Name()))
			if err != nil || json.Unmarshal(b, &s) != nil {
				continue
			}
			isElsewhere := here != "" && s.Domain != "" && !strings.HasSuffix(s.Domain, here)
			if isElsewhere || s.PID > 0 && processRunning(s.PID) && !isReused(s.PID, s.Start) {
				a.running[s.ID] = true
			}
		}
	}
	return a
}

// Running says whether the session with this id runs. isKnown is false for one
// that left no conversation in the directories read: it may run with another
// CLAUDE_CONFIG_DIR.
func (a Agents) Running(id string) (isRunning, isKnown bool) {
	if a.running[id] {
		return true, true
	}
	if id == "" || filepath.Base(id) != id {
		return false, false
	}
	for _, dir := range a.dirs {
		projects, _ := os.ReadDir(filepath.Join(dir, "projects"))
		for _, p := range projects {
			if _, err := os.Stat(filepath.Join(dir, "projects", p.Name(), id+".jsonl")); err == nil {
				return false, true
			}
		}
	}
	return false, false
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
