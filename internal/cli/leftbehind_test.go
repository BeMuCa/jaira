package cli

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
)

// 8PSE04 hunt, round 2: a copy left behind in tickets/ is off the board and
// refuses every write, so the commands that judge a ticket before they write
// must not read it as the live ticket. Filing the ticket again is refused as
// left behind - not as "not in the terminal lane", whose advice is a move that
// is refused too - and a milestone holding the filed ticket counts it as
// finished.
func TestCommandsThatJudgeATicketSeeACopyLeftBehindAsFiled(t *testing.T) {
	dir := emptyStore(t)
	h := mkTicket(t, dir, "filed elsewhere")
	if out, err := runCLI(t, dir, "milestone", "create", "m4", h); err != nil {
		t.Fatalf("milestone create: %v\n%s", err, out)
	}
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	tk, err := s.Load(h)
	if err != nil {
		t.Fatal(err)
	}
	old, err := os.ReadFile(tk.Path)
	if err != nil {
		t.Fatal(err)
	}
	if out, err := runCLI(t, dir, "move", h, "--to", "done", "--force"); err != nil {
		t.Fatalf("move: %v\n%s", err, out)
	}
	if out, err := runCLI(t, dir, "logbook", h); err != nil {
		t.Fatalf("logbook: %v\n%s", err, out)
	}
	// The copy pulled here before the filing, back in tickets/ with its
	// earlier stamp.
	var lines []string
	for _, line := range strings.Split(string(old), "\n") {
		if strings.HasPrefix(line, "updated-at:") {
			line = "updated-at: 2020-01-01T00:00:00Z"
		}
		lines = append(lines, line)
	}
	if err := os.WriteFile(tk.Path, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := runCLI(t, dir, "logbook", h); !errors.Is(err, ticket.ErrLeftBehind) {
		t.Errorf("filing the copy left behind was not refused as left behind: %v", err)
	}
	if out, err := runCLI(t, dir, "logbook", "m4"); err != nil && strings.Contains(err.Error(), "still holds work") {
		t.Errorf("the milestone counts its filed ticket as unfinished: %v\n%s", err, out)
	}
	if _, err := os.Stat(tk.Path); err != nil {
		t.Errorf("the copy left behind went: %v", err)
	}
}
