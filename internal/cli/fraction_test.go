package cli

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
)

// Two states of one second differ only in the fraction of updated-at: --json
// gives it, and the web page's fingerprint moves with it.
func TestTheFractionOfUpdatedAtReachesJSONAndTheWebFingerprint(t *testing.T) {
	dir, _ := twoBoards(t)
	id := createTicket(t, dir, "Fraction")
	onDisk(t, dir, id)
	src := webSrc(t, dir)
	tk, _, err := src.s.LoadAnywhere(id)
	if err != nil {
		t.Fatal(err)
	}
	// Later than the ref, so the board shows the file and not the ref.
	stamp := func(at string) {
		b, err := os.ReadFile(tk.Path)
		if err != nil {
			t.Fatal(err)
		}
		b = regexp.MustCompile(`(?m)^updated-at: .*$`).ReplaceAll(b, []byte("updated-at: "+at))
		if err := ticket.WriteAtomic(tk.Path, b); err != nil {
			t.Fatal(err)
		}
	}
	fp := func() string {
		sc, err := src.Scan()
		if err != nil {
			t.Fatal(err)
		}
		return sc.Fingerprint
	}
	stamp("2099-05-01T09:55:47Z")
	before := fp()
	stamp("2099-05-01T09:55:47.001Z")
	if fp() == before {
		t.Error("a write within the same second did not move the fingerprint")
	}
	out, err := runCLI(t, dir, "show", id, "--json")
	if err != nil || !strings.Contains(out, `"2099-05-01T09:55:47.001Z"`) {
		t.Errorf("show --json drops the fraction: %v\n%s", err, out)
	}
}
