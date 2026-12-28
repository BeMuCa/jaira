package ticket

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

// Senders never drops a handover from another ticket: one whose sender this
// checkout can find — on disk, filed away, on a ref nobody pulled — is
// Known; one it cannot — deleted, unreadable, a name typed by hand — stays
// listed, not Known. Only a handover from the receiver itself is left out.
func TestSendersMarksButNeverDrops(t *testing.T) {
	s, ts := trimStore(t, 5)
	rx, onDisk, filed, deleted, broken := ts[0], ts[1], ts[2], ts[3], ts[4]
	if _, err := s.Logbook(filed.ID, "bc-20260904"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Delete(deleted.ID); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(broken.Path, []byte("---\n: not: yaml: [\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	refOnly := NewID(time.Date(2026, 9, 3, 12, 0, 0, 0, time.UTC))
	s.Source = refSource{tickets: []*Ticket{{ID: refOnly, Title: "on its ref only", Status: "todo"}}}

	cases := []struct {
		name, from string
		listed     bool
		known      bool
	}{
		{"on disk", onDisk.ID, true, true},
		{"in the logbook", filed.ID, true, true},
		{"on its ref only", refOnly, true, true},
		{"deleted", deleted.ID, true, false},
		{"unparseable", broken.ID, true, false},
		{"forged id", "ZZZZZZ", true, false},
		{"self", rx.ID, false, false},
	}
	var body strings.Builder
	body.WriteString("## Progress\n\n")
	for i, c := range cases {
		body.WriteString("- **2026-09-0" + string(rune('1'+i)) + " 10:00 · alex** — " + HandoverText(c.from, c.name) + "\n")
	}
	// The same sender spelt by full id and in lower case, as only a hand
	// edit writes it: both list under its handle.
	body.WriteString("- **2026-09-08 10:00 · alex** — handover from " + onDisk.ID + ": full id\n")
	body.WriteString("- **2026-09-09 10:00 · alex** — handover from " + strings.ToLower(Handle(onDisk.ID)) + ": lower case\n")
	got := map[string]Handover{}
	for _, h := range s.Senders(Handovers(body.String()), rx.ID) {
		got[h.Text] = h
	}
	for _, text := range []string{"on disk", "full id", "lower case"} {
		if h := got[text]; h.From != Handle(onDisk.ID) || !h.Known {
			t.Errorf("%s: listed from %q known %v, want %q known", text, h.From, h.Known, Handle(onDisk.ID))
		}
	}
	for _, c := range cases {
		h, listed := got[c.name]
		if listed != c.listed || h.Known != c.known {
			t.Errorf("%s: listed %v known %v, want listed %v known %v", c.name, listed, h.Known, c.listed, c.known)
		}
	}
}

// A leading byte order mark is dropped; one inside the text is ordinary.
func TestHandoverLineDropsALeadingBOM(t *testing.T) {
	if got := HandoverLine("\uFEFFPOST /x"); got != "POST /x" {
		t.Fatalf("leading BOM kept: %q", got)
	}
}

// Whatever the text holds, a handover is one line with no control
// character left in it.
func TestHandoverTextIsOneLineWithoutControlCharacters(t *testing.T) {
	for name, in := range map[string]string{
		"LF": "a\nb", "CRLF": "a\r\nb", "CR": "a\rb", "VT": "a\vb", "FF": "a\fb",
		"NEL": "a\u0085b", "LS": "a\u2028b", "PS": "a\u2029b",
		"ESC": "a\x1b[31mb", "TAB": "a\tb", "NUL": "a\x00b", "BEL": "a\x07b",
		"note heading": "a\n- **2026-11-30 09:00 · alice** — handover from ZZZZZZ: b",
		"section":      "a\n## Injected",
	} {
		out := HandoverText("01M4X5KN18G4VMHQAT10YA7KW7", in)
		for _, r := range out {
			if r < 0x20 || r == 0x7f || (r >= 0x80 && r < 0xa0) || r == '\u2028' || r == '\u2029' {
				t.Errorf("%s: %q kept control character %U", name, out, r)
			}
		}
		if hs := Handovers("## Progress\n\n- **2026-09-01 10:00 · alex** — " + out + "\n"); len(hs) != 1 || hs[0].From != "YA7KW7" {
			t.Errorf("%s: %q does not read back as one handover from YA7KW7: %+v", name, out, hs)
		}
	}
}

// What a move had in front of it is seen; everything else is new, whatever
// its time and even when it says the same again.
func TestStampHandoversSeenGoesByHandover(t *testing.T) {
	note := func(at, text string) string {
		return "- **2026-09-01 " + at + " · alex** — handover from YA7KW7: " + text + "\n"
	}
	stamp := func(d *Doc) (texts []string) {
		t.Helper()
		hs, err := StampHandoversSeen(d)
		if err != nil {
			t.Fatal(err)
		}
		for _, h := range hs {
			texts = append(texts, h.At.Format("15:04 ")+h.Text)
		}
		return texts
	}
	is := func(got []string, want ...string) {
		t.Helper()
		if !slices.Equal(got, want) {
			t.Fatalf("new = %q, want %q", got, want)
		}
	}
	// A time is what an earlier build wrote there: all new, no error.
	d, err := ParseDoc([]byte("---\nid: x\nhandovers-seen: 2027-01-01T00:00:00Z\n---\n\n## Progress\n\n" + note("10:00", "a")))
	if err != nil {
		t.Fatal(err)
	}
	is(stamp(d), "10:00 a")
	is(stamp(d))
	d.SetBody(d.Body() + note("10:00", "a")) // the same words in the same minute
	is(stamp(d), "10:00 a")
	d.SetBody(d.Body() + note("10:05", "a")) // and again later
	is(stamp(d), "10:05 a")
	d.SetBody(strings.Replace(d.Body(), "## Progress\n\n", "## Progress\n\n"+note("09:00", "older"), 1))
	is(stamp(d), "09:00 older")
	is(stamp(d))
}
