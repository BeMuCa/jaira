package session

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestDefaultIDCarriesNoHostname(t *testing.T) {
	for _, k := range []string{"CLAUDE_SESSION_ID", "JAIRA_SESSION_ID", "TERM_SESSION_ID"} {
		t.Setenv(k, "")
	}
	home := t.TempDir()
	t.Setenv("JAIRA_HOME", home)

	id := DefaultID()
	name, _ := os.Hostname()
	if host := sanitize(name); len(host) >= 4 && strings.Contains(strings.ToLower(id), strings.ToLower(host)) {
		t.Errorf("id %q contains the hostname", id)
	}
	b, err := os.ReadFile(home + "/machine-id")
	if err != nil {
		t.Fatalf("token not persisted: %v", err)
	}
	want := fmt.Sprintf("%s-%d", strings.TrimSpace(string(b)), os.Getppid())
	if id != want {
		t.Errorf("id = %q, want %q", id, want)
	}
	if again := DefaultID(); again != id {
		t.Errorf("second call = %q, want %q", again, id)
	}
}

func TestLegacyLocal(t *testing.T) {
	host, _ := os.Hostname()
	if host == "" {
		t.Skip("no hostname")
	}
	if !LegacyLocal(sanitize(host + "-1234")) {
		t.Error("this machine's old-format id not recognised")
	}
	for _, id := range []string{"host-a-1234", "", sanitize(host + "-"), sanitize(host + "-12x4"), "ABC234-4242"} {
		if LegacyLocal(id) {
			t.Errorf("LegacyLocal(%q) = true, want false", id)
		}
	}
}
