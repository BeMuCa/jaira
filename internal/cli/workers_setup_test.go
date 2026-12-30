package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/settings"
)

func TestSuggestedWorkers(t *testing.T) {
	for _, tc := range []struct {
		cores int
		free  float64
		want  int
	}{
		{16, 64, 8}, // cores decide
		{16, 6, 3},  // memory decides
		{1, 64, 1},  // never below one
		{8, 0, 1},   // unknown memory
		{4, 100, 2}, // cores decide again
	} {
		if got := suggestedWorkers(tc.cores, tc.free); got != tc.want {
			t.Errorf("suggestedWorkers(%d, %v) = %d, want %d", tc.cores, tc.free, got, tc.want)
		}
	}
}

func TestSetWorkerLimitKeepsOtherSettings(t *testing.T) {
	home := t.TempDir()
	t.Setenv("JAIRA_HOME", home)
	path := filepath.Join(home, "settings.json")
	if err := os.WriteFile(path, []byte(`{"remote": "upstream", "Custom": 1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := setWorkerLimit(3); err != nil {
		t.Fatal(err)
	}
	if limit, why := settings.WorkerLimit(); limit != 3 || why != "" {
		t.Fatalf("WorkerLimit() = %d, %q; want 3", limit, why)
	}
	b, _ := os.ReadFile(path)
	if !strings.Contains(string(b), `"remote": "upstream"`) || !strings.Contains(string(b), `"max-workers": 3`) {
		t.Fatalf("settings file lost a value:\n%s", b)
	}
	if err := setWorkerLimit(0); err == nil {
		t.Fatal("setWorkerLimit(0) accepted a limit below one")
	}
}
