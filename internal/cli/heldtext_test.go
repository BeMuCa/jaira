package cli

import (
	"cmp"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

func TestHeldTextNamesWhatSettlesIt(t *testing.T) {
	r := refsync.Report{Result: outbox.Result{ID: "01MAF1V76V6YBS2ZFQ5VR0FRJ0", Kind: outbox.KindTicket, Outcome: outbox.Held, Fields: []string{"goal"}}}
	const settle = "'jaira resolve R0FRJ0' shows both sides, 'jaira resolve R0FRJ0 --take-ours' keeps yours and sends it, 'jaira resolve R0FRJ0 --take-theirs' takes theirs"
	want := "R0FRJ0 is held, not sent: goal changed on both sides; " + settle
	if got := r.TicketLine(); got != want {
		t.Errorf("on the board:\n got %q\nwant %q", got, want)
	}
	r.Filed = "x.md"
	want = "R0FRJ0 is held, not sent: goal changed on both sides; it is filed away (if rejected, note the reason and kind first): 'jaira restore x.md', " +
		settle + ", then 'jaira reject R0FRJ0 --why \"reason\" --force' if it was rejected (a person's call; add '--kind obsolete' or '--duplicate-of <id>' if it had that), 'jaira logbook R0FRJ0' if finished, else 'jaira archive R0FRJ0'"
	if got := r.TicketLine(); got != want {
		t.Errorf("filed away:\n got %q\nwant %q", got, want)
	}
}

// Every command in the printed text is typed as it stands, in its order; of the
// two sides one is chosen, and of the ways to file again the one that fits.
func TestFollowingTheHeldTextSendsTheChange(t *testing.T) {
	quoted := regexp.MustCompile(`'jaira ([^']+)'`)
	for _, where := range []string{"board", "logbook", "archive", "reject", "reject obsolete", "reject duplicate"} {
		for _, side := range []string{"ours", "theirs"} {
			t.Run(where+" "+side, func(t *testing.T) {
				ada, grace, id := bothHoldATicket(t)
				// where is how it was filed, then the rejection's kind if not wontfix.
				where, kind, _ := strings.Cut(where, " ")
				var flag []string // what gives the kind back
				switch kind {
				case "obsolete":
					flag = []string{"--kind", "obsolete"}
				case "duplicate":
					flag = []string{"--duplicate-of", createTicket(t, ada, "Original", "--assignee", "ada")}
				}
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
					case "reject":
						say(t, ada, append([]string{"reject", id, "--why", "superseded", "--force"}, flag...)...)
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
					case (args[0] == "logbook" || args[0] == "archive" || args[0] == "reject") && args[0] != where:
						continue
					}
					if i := slices.Index(args, `"reason"`); i >= 0 {
						args[i] = "superseded"
						if flag != nil {
							if !strings.Contains(line, "'"+flag[0]+" ") {
								t.Fatalf("the text does not say how to give %s back:\n%s", flag[0], line)
							}
							args = append(args, flag...)
						}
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
				if where == "reject" && (got.Rejected.Kind != cmp.Or(kind, ticket.RejectWontfix) || got.Rejected.Why != "superseded" ||
					kind == "duplicate" && got.Rejected.DuplicateOf != flag[1]) {
					t.Errorf("the remote lost the rejection: %+v\n%s", got.Rejected, line)
				}
				if s, err := ticket.At(ada); err != nil || (s.FiledAwayIDs()[got.ID] != "") != (where != "board") {
					t.Errorf("filed away again: %v %v", s.FiledAwayIDs(), err)
				}
			})
		}
	}
}
