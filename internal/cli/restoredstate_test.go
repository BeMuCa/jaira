package cli

import (
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/ticket"
)

// R9D7JR: three writes in one second whose last brings the ticket back to an
// earlier state all land and exit 0. Green since WTHAEG; this pins it.
func TestAWriteThatRestoresAnEarlierStateInTheSameSecondLands(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	clone := cloneWithRemotes(t, "origin")
	h := ticketIn(t, clone, "restored state")
	if out, err := runAndSend(t, clone, "pull", h); err != nil {
		t.Fatalf("pull: %v\n%s", err, out)
	}
	s, err := ticket.At(clone)
	if err != nil {
		t.Fatal(err)
	}
	tk, err := s.Load(h)
	if err != nil {
		t.Fatal(err)
	}
	for range 5 {
		second := time.Now().Truncate(time.Second).Add(time.Second)
		time.Sleep(time.Until(second))
		for _, arg := range []string{"goal=g", "tags=ui", "tags="} {
			if out, err := runAndSend(t, clone, "set", h, arg); err != nil {
				t.Fatalf("set %s: %v\n%s", arg, err, out)
			}
		}
		if time.Now().Truncate(time.Second).Equal(second) {
			ref, _, err := (&gitref.Repo{Dir: clone}).Read(tk.ID)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(ref), "tags: []") {
				t.Fatalf("the ref does not hold the restored state:\n%s", ref)
			}
			return
		}
	}
	t.Skip("three writes never fit into one second")
}
