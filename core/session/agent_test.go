package session

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestAgentRunning(t *testing.T) {
	home, other := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	put := func(dir, name, body string) {
		t.Helper()
		dir = filepath.Join(dir, "sessions")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	is := func(id string, running, known bool) {
		t.Helper()
		if r, k := AgentRunning(id); r != running || k != known {
			t.Errorf("%q: running %v, known %v; want %v, %v", id, r, k, running, known)
		}
	}
	is("here", false, false) // no Claude Code here at all
	put(filepath.Join(home, ".claude"), "broken.json", "{")
	is("here", false, false)
	put(filepath.Join(home, ".claude"), "1.json", fmt.Sprintf(`{"sessionId":"here","pid":%d}`, os.Getpid()))
	// Left behind by a session that was killed.
	put(filepath.Join(home, ".claude"), "2.json", `{"sessionId":"killed","pid":2147483646}`)
	put(other, "3.json", fmt.Sprintf(`{"sessionId":"elsewhere","pid":%d}`, os.Getpid()))
	is("here", true, true)
	is("killed", false, true)
	is("never seen", false, true)
	is("", false, false)
	is("elsewhere", false, true)
	t.Setenv("CLAUDE_CONFIG_DIR", other)
	is("elsewhere", true, true)
	is("here", true, true)
	if _, err := os.Readlink("/proc/self/ns/pid"); err == nil {
		put(other, "4.json", `{"sessionId":"container","pid":2147483646,"pidDomain":"linux:x:pid:[1]"}`)
		is("container", true, true)
	}
}
