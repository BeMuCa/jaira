package cli

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
)

// A goal that leans on another ticket is warned about, one that says itself what is wanted
// is not, also where it names a ticket.
func TestAGoalThatPointsAwayIsWarnedAbout(t *testing.T) {
	known := func(h string) bool { return h == "ZX93X2" }
	for goal, points := range map[string]string{
		"Dasselbe wie Ticket 8 ohne Herdr, als Gegenstueck zu claude --bg": "Ticket 8",
		"das gleiche wie #8":                      "#8",
		"Wie Ticket 8, nur fuer die Webseite":     "Ticket 8",
		"So wie Punkt 3":                          "Punkt 3",
		"Same as ZX93X2 for epics":                "ZX93X2",
		"same as\nticket ZX93X2":                  "ticket ZX93X2",
		"The web page does the same as ticket 12": "ticket 12",
		"Like the last ticket, for Windows":       "last ticket",
		"See issue #40":                           "issue #40",

		"Wie in Ticket 8, nur ohne Herdr":        "Ticket 8",
		"Analog zu Ticket 8":                     "Ticket 8",
		"Just like in ticket 8, but for Windows": "ticket 8",

		"Wie Ticket 8, nur für Epics.": "Ticket 8",

		"": "",
		"Wie in Ticket 8 beschrieben, uebersteht die Anmeldung einen Neustart": "",
		"As in ticket 8, only admins can delete a board":                       "",
		"Wie in ZX93X2 gefunden, geht beim Speichern nichts mehr verloren":     "",
		"As #12 asked, everybody can start a worker in a plain window":         "",
		"As in ticket 8, for guests the board is read-only":                    "",
		"Wie in Ticket 8, ohne Passwort kommt niemand mehr hinein":             "",
		"Like ticket 8, for epics: closing the last one closes the epic":       "",
		"See #12 and its follow-ups in one view":                               "",
		"Sub-tickets close at the same time as ticket 8 closes":                "",
		"Users see ticket 12 and its follow-ups in one view":                   "",
		"People see the last ticket they opened when the board opens":          "",
		"Links like #12 open the ticket in the browser":                        "",
		"Readers see issue #40 linked from the board":                          "",
		"Search accepts handles like ZX93X2 in any case":                       "",
		"The page shows the same as the terminal":                              "",
		"Dasselbe wie im Terminal steht auch auf der Webseite":                 "",
		"Login works again after ZX93X2 broke it":                              "",
		"Nobody can take another person's key along, found in ZX93X2":          "",
		"Der Export zaehlt leere Zeilen nicht mehr mit, wie in ZX93X2":         "",
		"People see at once who has a mailbox (see ZX93X2)":                    "",
		"The list looks the same as SHA256 sums do":                            "",
		"Search works the same as in other ticket systems":                     "",
		"A gift card costs the same as item 12 in the cart":                    "",
		"Dates look the same as README says":                                   "",
		"Ticket 8 des Berichts: die Anmeldung uebersteht einen Neustart":       "",
		"A ticket opens as fast as 100 others":                                 "",
		"Somebody without Herdr can start a worker too, in a plain window":     "",
	} {
		got := goalPointsAway(&ticket.Ticket{ID: "01MB271RZZA239P2Y1DS0PME2J", Goal: goal}, known)
		if points == "" && got != "" || points != "" && !strings.Contains(got, strings.ReplaceAll(`"`+points+`"`, "\n", `\n`)) {
			t.Errorf("%q: %q, want %q", goal, got, points)
		}
	}
}

// Both commands warn on stderr, beside --json too, and write all the same.
func TestCreateAndSetWarnOfAGoalThatPointsAway(t *testing.T) {
	dir := repoWithCommit(t)
	if out, err := runCLI(t, dir, "init"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	run := func(args ...string) (map[string]any, string) {
		t.Helper()
		root := newRoot("test")
		var out, said strings.Builder
		root.SetOut(&out)
		root.SetErr(&said)
		root.SetArgs(append([]string{"-C", dir, "--json"}, args...))
		if err := root.Execute(); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		var got map[string]any
		if err := json.Unmarshal([]byte(out.String()), &got); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out.String())
		}
		return got, said.String()
	}
	created, said := run("create", "Worker", "--goal", "Dasselbe wie Ticket 8 ohne Herdr")
	id, _ := created["handle"].(string)
	if id == "" || !strings.Contains(said, `"Ticket 8"`) || !strings.Contains(said, "jaira set "+id+" goal=") {
		t.Fatalf("create: %q, said %q", id, said)
	}
	for _, c := range []struct {
		field string
		warns bool
	}{{"goal=Wie Ticket 8", true}, {"context=found today", false}, {"goal=Same as " + id, true}, {"goal=Everybody can start a worker", false}} {
		if got, said := run("set", id, c.field); strings.Contains(said, "points at") != c.warns || strings.HasPrefix(c.field, "goal=") && "goal="+got["goal"].(string) != c.field {
			t.Errorf("set %s: goal %v, said %q", c.field, got["goal"], said)
		}
	}
}
