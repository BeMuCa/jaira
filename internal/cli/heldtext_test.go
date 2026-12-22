package cli

import (
	"os/exec"
	"regexp"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

func TestHeldTextNamesWhatSettlesIt(t *testing.T) {
	r := refsync.Report{Result: outbox.Result{ID: "01MAF1V76V6YBS2ZFQ5VR0FRJ0", Kind: outbox.KindTicket, Outcome: outbox.Held, Fields: []string{"goal"}}}
	const settle = "'jaira resolve R0FRJ0' shows both, 'jaira resolve R0FRJ0 --take-ours' sends this one, 'jaira resolve R0FRJ0 --take-theirs' takes the other"
	want := "R0FRJ0 is held, not sent: goal changed on both sides; " + settle
	if got := r.TicketLine(); got != want {
		t.Errorf("on the board:\n got %q\nwant %q", got, want)
	}
	r.Filed = "x.md"
	want = "R0FRJ0 is held, not sent: goal changed on both sides; it is filed away: 'jaira restore x.md', " +
		settle + ", then 'jaira logbook R0FRJ0' if finished, else 'jaira archive R0FRJ0'"
	if got := r.TicketLine(); got != want {
		t.Errorf("filed away:\n got %q\nwant %q", got, want)
	}
}

// Every command in the printed text is typed as it stands, in its order; of the
// two sides one is chosen, and of the two ways to file again the one that fits.
func TestFollowingTheHeldTextSendsTheChange(t *testing.T) {
	quoted := regexp.MustCompile(`'jaira ([^']+)'`)
	for _, where := range []string{"board", "logbook", "archive"} {
		for _, side := range []string{"ours", "theirs"} {
			t.Run(where+" "+side, func(t *testing.T) {
				ada, grace, id := bothHoldATicket(t)
				offline(t, ada, func() {
					say(t, ada, "set", id, "goal=MINE")
					say(t, ada, "set", id, "context=more")
					switch where {
					case "logbook":
						if out, err := exec.Command("git", "-C", ada, "-c", "user.name=ada", "-c", "user.email=a@x", "commit", "-q", "--allow-empty", "-m", "work").CombinedOutput(); err != nil {
							t.Fatalf("%v\n%s", err, out)
						}
						sha, err := exec.Command("git", "-C", ada, "rev-parse", "HEAD").Output()
						if err != nil {
							t.Fatal(err)
						}
						say(t, ada, "move", id, "--to", "done", "--force", "--commits", strings.TrimSpace(string(sha)),
							"--what", "w", "--why", "y", "--resolves", "r")
						say(t, ada, "logbook", id)
					case "archive":
						say(t, ada, "archive", id)
					}
				})
				say(t, grace, "set", id, "goal=TEAM")
				var line string
				for _, l := range strings.Split(typedFetch(t, ada), "\n") {
					if strings.Contains(l, "is held, not sent") {
						line = l
					}
				}
				ran := map[string]bool{}
				for _, m := range quoted.FindAllStringSubmatch(line, -1) {
					args := strings.Fields(m[1])
					switch {
					case strings.HasPrefix(args[len(args)-1], "--take-") && args[len(args)-1] != "--take-"+side:
						continue
					case (args[0] == "logbook" || args[0] == "archive") && args[0] != where:
						continue
					}
					say(t, ada, args...)
					ran[args[0]] = true
				}
				if !ran["resolve"] || where != "board" && (!ran["restore"] || !ran[where]) {
					t.Fatalf("the text does not name every step: ran %v\n%s", ran, line)
				}
				want := map[string]string{"ours": "MINE", "theirs": "TEAM"}[side]
				got := remoteTicket(t, grace, id)
				if got.Goal != want || got.Context != "more" {
					t.Errorf("second clone has goal %q context %q, want %q\n%s", got.Goal, got.Context, want, line)
				}
				if s, err := ticket.At(ada); err != nil || (s.FiledAwayIDs()[got.ID] != "") != (where != "board") {
					t.Errorf("filed away again: %v %v", s.FiledAwayIDs(), err)
				}
			})
		}
	}
}
