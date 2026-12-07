package session

import (
	"fmt"
	"os"
	"path/filepath"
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
	b, err := os.ReadFile(filepath.Join(home, "machine-id"))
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
	negatives := []string{"host-a-1234", "", "ABC234-4242"}
	if len(sanitize(host)) <= 43 { // a longer host is cut so short that these become the accepted form
		negatives = append(negatives, sanitize(host+"-"), sanitize(host+"-12x4"))
	}
	for _, id := range negatives {
		if LegacyLocal(id) {
			t.Errorf("LegacyLocal(%q) = true, want false", id)
		}
	}
}
