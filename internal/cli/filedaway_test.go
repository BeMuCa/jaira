package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
)

// A ticket on the board is not filed away because of where the project lies.
func TestShowInAProjectBelowAnArchiveFolder(t *testing.T) {
	parent := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(parent, "home"))
	for _, project := range []string{"archive/app", "logbook/tickets/app"} {
		t.Run(project, func(t *testing.T) {
			dir := filepath.Join(parent, filepath.FromSlash(project))
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			s, err := ticket.At(dir)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.Init(); err != nil {
				t.Fatal(err)
			}
			tk, err := s.Create(map[string]string{
				ticket.FieldID: ticket.NewID(time.Now()), ticket.FieldTitle: "t", ticket.FieldStatus: "backlog",
			}, nil, "")
			if err != nil {
				t.Fatal(err)
			}
			filed := func() string {
				t.Helper()
				out, err := runCLIStdin(t, dir, "", "show", tk.ID, "--json")
				if err != nil {
					t.Fatalf("show: %v\n%s", err, out)
				}
				var got struct {
					FiledAway string `json:"filed_away"`
				}
				if err := json.Unmarshal([]byte(out), &got); err != nil {
					t.Fatalf("%v\n%s", err, out)
				}
				return got.FiledAway
			}
			if got := filed(); got != "" {
				t.Errorf("filed_away = %q for a ticket on the board", got)
			}
			dst, err := s.Logbook(tk.ID, "as-20260823")
			if err != nil {
				t.Fatal(err)
			}
			if got := filed(); got != dst {
				t.Errorf("filed_away = %q, want %q", got, dst)
			}
		})
	}
}
