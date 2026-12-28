package session

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
)

// The folder the sessions lie in is a name, not a pattern.
func TestLoadReadsAFolderWhateverItsNameIs(t *testing.T) {
	for _, name := range []string{"home", "home [new]", "home[1"} {
		t.Run(name, func(t *testing.T) {
			parent := t.TempDir()
			t.Setenv("JAIRA_HOME", filepath.Join(parent, name))
			s, err := ticket.At(filepath.Join(parent, "app"))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(s.SessionsDir(), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(Path(s, "one"), []byte(`{"id":"one"}`), 0o644); err != nil {
				t.Fatal(err)
			}
			got, err := Load(s)
			if err != nil || len(got) != 1 || got[0].ID != "one" {
				t.Errorf("Load = %+v, %v, want session one", got, err)
			}
		})
	}
}
