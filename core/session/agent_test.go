package session

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAgentsRunning(t *testing.T) {
	home, other := t.TempDir(), t.TempDir()
	claude := filepath.Join(home, ".claude")
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	put := func(path, body string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	runs := func(dir, id string, pid int, more string) {
		t.Helper()
		put(filepath.Join(dir, "sessions", id+".json"), fmt.Sprintf(`{"sessionId":%q,"pid":%d%s}`, id, pid, more))
	}
	talked := func(dir, id string) { t.Helper(); put(filepath.Join(dir, "projects", "-some-where", id+".jsonl"), "") }
	is := func(id string, running, known bool) {
		t.Helper()
		if r, k := ReadAgents().Running(id); r != running || k != known {
			t.Errorf("%q: running %v, known %v; want %v, %v", id, r, k, running, known)
		}
	}
	const noPID = 2147483646

	is("ended", false, false) // no Claude Code here at all
	talked(claude, "ended")
	is("ended", false, false) // nor one that says which sessions run
	// Every session ended and took its file along.
	if err := os.MkdirAll(filepath.Join(claude, "sessions"), 0o755); err != nil {
		t.Fatal(err)
	}
	is("ended", false, true)
	is("never seen", false, false)
	is("", false, false)
	is("../-some-where/ended", false, false)

	put(filepath.Join(claude, "sessions", "broken.json"), "{")
	runs(claude, "here", os.Getpid(), "")
	is("here", true, true)
	// Its file is left behind by a session that was killed.
	runs(claude, "killed", noPID, "")
	talked(claude, "killed")
	is("killed", false, true)

	// One with a directory this process was not told of.
	runs(other, "elsewhere", os.Getpid(), "")
	talked(other, "elsewhere")
	is("elsewhere", false, false)
	t.Setenv("CLAUDE_CONFIG_DIR", other)
	is("elsewhere", true, true)
	is("here", true, true)

	b, err := os.ReadFile("/proc/self/stat")
	if err != nil {
		return
	}
	runs(other, "container", noPID, `,"pidDomain":"linux:x:pid:[1]"`)
	is("container", true, true)
	// Its number belongs to this process now.
	runs(other, "reused", os.Getpid(), `,"procStart":"1"`)
	talked(other, "reused")
	is("reused", false, true)
	start := strings.Fields(string(b[strings.LastIndexByte(string(b), ')')+1:]))[19]
	runs(other, "same", os.Getpid(), fmt.Sprintf(`,"procStart":%q`, start))
	is("same", true, true)
}
