package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/gate"
	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/ticket"
)

// Whoever may push writes a ticket's texts, so none of them may steer the
// terminal that shows it.
func TestShowPrintsNoControlCharacters(t *testing.T) {
	lanes, err := lane.Load(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	const bad = "a\x1b]0;x\x07b\x1b[2Jc\rd\u009b2Je\u007ff\u202eg"
	tk := &ticket.Ticket{ID: "01MB3JRJRTRFRSEXTAK1GR4D7T", Title: bad, Goal: bad, Context: bad + "\nsecond line", Body: "## Progress\n- " + bad + "\n"}
	var b bytes.Buffer
	printDetail(&b, tk, gate.Env{Lanes: lanes}, 0, "")
	for _, r := range b.String() {
		if r != '\n' && r != '\t' && (r < ' ' || r >= 0x7f && r <= 0x9f || r == 0x202e) {
			t.Fatalf("control character %U in:\n%q", r, b.String())
		}
	}
	if !strings.Contains(b.String(), "second line") {
		t.Errorf("text lost:\n%s", b.String())
	}
}

// A command for pasting holds a name only where no shell acts on it.
func TestPastedNamesCannotRunAnything(t *testing.T) {
	for _, name := range []string{`a"; calc; "`, "a\u201d; calc; \u201c", "a\u201e&calc", "$(calc)", "`calc`", "%COMSPEC%", "!x!", `a\`} {
		if got := inbox.TrustCommand(name, "fp"); got != "jaira people trust -- <name> fp" {
			t.Errorf("%q: %s", name, got)
		}
	}
	for _, name := range []string{"Ada Lovelace", "O'Brien", "O\u2019Brien", "x'; calc & | < > ^ '"} {
		if got, want := inbox.TrustCommand(name, "fp"), `jaira people trust -- "`+name+`" fp`; got != want {
			t.Errorf("%q: %s, want %s", name, got, want)
		}
	}
}

// The two places that wrote around the filter: the per-lane table and the
// warning about an abandoned claim.
func TestNextPrintsNoControlCharacters(t *testing.T) {
	t.Setenv("JAIRA_USER", "berk")
	dir := t.TempDir()
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	bad := "a\x1b]0;x\x07b"
	id := jsonOf(t, dir, "create", bad, "--goal", "g", "--context", "c", "--dod", "d")["id"].(string)
	for _, args := range [][]string{{"set", id, "claimed-by=" + bad}, {"move", id, "--to", "todo"}} {
		if out, err := runCLI(t, dir, args...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	for _, args := range [][]string{{"next"}, {"next", "--per-lane"}} {
		out, err := runCLI(t, dir, args...)
		if err != nil || !strings.Contains(out, "a]0;xb") || strings.ContainsAny(out, "\x1b\x07") {
			t.Errorf("%v: %v\n%q", args, err, out)
		}
	}
}

// encoding/json leaves DEL, C1 and bidi marks raw; escaped they read back the same.
func TestJSONCarriesNoRawControlCharacters(t *testing.T) {
	const bad = "a\u007fb\u009b2J\u202ec\u200cd"
	var b bytes.Buffer
	if err := emit(&b, map[string]string{"t": bad}); err != nil {
		t.Fatal(err)
	}
	line, err := compactJSON(map[string]string{"t": bad})
	if err != nil {
		t.Fatal(err)
	}
	for _, out := range []string{b.String(), line} {
		var got map[string]string
		if strings.ContainsAny(out, "\u007f\u009b\u202e") || json.Unmarshal([]byte(out), &got) != nil || got["t"] != bad {
			t.Errorf("%q", out)
		}
	}
}

// A name keeps its joiners in a command: without them it is another name.
func TestPastedNamesKeepTheirJoiners(t *testing.T) {
	const name = "Ali\u200cAhmadi"
	if got, want := inbox.TrustCommand(name, "fp"), `jaira people trust -- "`+name+`" fp`; got != want {
		t.Errorf("%q, want %q", got, want)
	}
}
