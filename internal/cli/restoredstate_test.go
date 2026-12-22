package cli

import (
	"testing"
	"time"
)

// Three writes in one second whose last brings the ticket back to an earlier
// state all land and exit 0.
func TestAWriteThatRestoresAnEarlierStateInTheSameSecondLands(t *testing.T) {
	t.Setenv("JAIRA_USER", "ada")
	clone := cloneWithRemotes(t, "origin")
	h := ticketIn(t, clone, "restored state")
	if out, err := runAndSend(t, clone, "pull", h); err != nil {
		t.Fatalf("pull: %v\n%s", err, out)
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
			if tags := remoteTicket(t, clone, onlyRefID(t, clone)).Tags; len(tags) != 0 {
				t.Fatalf("the ref does not hold the restored state: tags %v", tags)
			}
			return
		}
	}
	t.Skip("three writes never fit into one second")
}
