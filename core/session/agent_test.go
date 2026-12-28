package session

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunningAgents(t *testing.T) {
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
		if all := RunningAgents(); all[id] != running || (all != nil) != known {
			t.Errorf("%q: %v; want running %v, known %v", id, all, running, known)
		}
	}
	is("here", false, false) // no Claude Code here at all
	// Every session ended and took its file along.
	if err := os.MkdirAll(filepath.Join(home, ".claude", "sessions"), 0o755); err != nil {
		t.Fatal(err)
	}
	is("here", false, true)
	put(filepath.Join(home, ".claude"), "broken.json", "{")
	is("here", false, true)
	put(filepath.Join(home, ".claude"), "1.json", fmt.Sprintf(`{"sessionId":"here","pid":%d}`, os.Getpid()))
	// Left behind by a session that was killed.
	put(filepath.Join(home, ".claude"), "2.json", `{"sessionId":"killed","pid":2147483646}`)
	put(other, "3.json", fmt.Sprintf(`{"sessionId":"elsewhere","pid":%d}`, os.Getpid()))
	is("here", true, true)
	is("killed", false, true)
	is("never seen", false, true)
	is("elsewhere", false, true)
	t.Setenv("CLAUDE_CONFIG_DIR", other)
	is("elsewhere", true, true)
	is("here", true, true)
	if _, err := os.Readlink("/proc/self/ns/pid"); err == nil {
		put(other, "4.json", `{"sessionId":"container","pid":2147483646,"pidDomain":"linux:x:pid:[1]"}`)
		is("container", true, true)
		// Its number belongs to this process now.
		put(other, "5.json", fmt.Sprintf(`{"sessionId":"reused","pid":%d,"procStart":"1"}`, os.Getpid()))
		is("reused", false, true)
		b, err := os.ReadFile("/proc/self/stat")
		if err != nil {
			t.Fatal(err)
		}
		f := strings.Fields(string(b[strings.LastIndexByte(string(b), ')')+1:]))
		put(other, "6.json", fmt.Sprintf(`{"sessionId":"same","pid":%d,"procStart":%q}`, os.Getpid(), f[19]))
		is("same", true, true)
	}
}
