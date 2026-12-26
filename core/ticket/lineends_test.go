package ticket

import (
	"strings"
	"testing"
	"time"
)

// Every line end a caller's text can come with, and what the ticket holds.
var lineEnds = []struct{ name, in, want string }{
	{"CRLF", "one\r\ntwo", "one\ntwo"},
	{"CR", "one\rtwo", "one\ntwo"},
	{"mixed", "one\r\ntwo\rthree\nfour", "one\ntwo\nthree\nfour"},
	{"blank line", "one\r\n\r\ntwo", "one\n\ntwo"},
	{"trailing space", "one \r\ntwo", "one \ntwo"},
	{"at the end", "one\r\n", "one\n"},
	{"quotes", "say \"a\": 'b' \\n # c\r\ntwo", "say \"a\": 'b' \\n # c\ntwo"},
}

// changeAll writes every kind of field behind goal and checks that nothing but
// them changed: a value that ends its line early sends these to the wrong line.
func changeAll(t *testing.T, d *Doc, goal string) *Doc {
	t.Helper()
	for _, err := range []error{
		d.SetScalar("assignee", "berk"),
		d.SetRaw(FieldUpdatedAt, "2027-01-01T00:00:00Z"),
		d.SetList("tags", []string{"x"}),
	} {
		if err != nil {
			t.Fatalf("%v\n%q", err, d)
		}
	}
	got, err := ParseDoc(d.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	for k, want := range map[string]string{"goal": goal, "assignee": "berk", FieldUpdatedAt: "2027-01-01T00:00:00Z"} {
		if v, _, err := got.Scalar(k); err != nil || v != want {
			t.Errorf("%s = %q, %v; want %q\n%q", k, v, err, want, d)
		}
	}
	return got
}

func TestEveryLineEndIsStoredAsLF(t *testing.T) {
	for _, c := range lineEnds {
		t.Run(c.name, func(t *testing.T) {
			d := NewDoc(map[string]string{FieldID: "01AAA", "goal": c.in, "assignee": "al", FieldUpdatedAt: "2026-12-26T15:16:30Z"},
				map[string][]string{"tags": {c.in}}, NewBody("t", []string{c.in}, nil))
			body, err := AddItem(d.Body(), SectionPlan, c.in)
			if err != nil {
				t.Fatal(err)
			}
			d.SetBody(body)
			if err := AppendNote(d, c.in, time.Now(), "al"); err != nil {
				t.Fatal(err)
			}
			if tags, err := d.List("tags"); err != nil || len(tags) != 1 || tags[0] != c.want {
				t.Errorf("tags = %q, %v", tags, err)
			}
			if strings.Contains(d.String(), "\r") {
				t.Errorf("a carriage return is left:\n%q", d)
			}
			changeAll(t, d, c.want)

			for _, old := range []string{"short", `"short"`, `'short'`, "|-\n  a\n  b"} {
				d, err := ParseDoc([]byte("---\ngoal: " + old + "\nassignee: al\nupdated-at: 2026-12-26T15:16:30Z\ntags: []\n---\n"))
				if err != nil {
					t.Fatal(err)
				}
				if err := d.SetScalar("goal", c.in); err != nil {
					t.Fatalf("over %s: %v", old, err)
				}
				changeAll(t, d, c.want)
			}
		})
	}
}

// The goal lines are what jaira 0.7.2 wrote for each text.
func TestATicketWrittenWithCarriageReturnsIsMended(t *testing.T) {
	for _, c := range []struct{ name, line, want string }{
		{"CRLF", "\"one\r\\ntwo\"", "one\ntwo"},
		{"CR", "one\rtwo", "one\ntwo"},
		{"CR in a quoted value", "\"a: 1\rtwo\"", "a: 1\ntwo"},
		{"CR before a written backslash n", "\"one\r\\\\n two\"", "one\n\\n two"},
		{"CRLF at the end", "\"one\r\\n\"", "one\n"},
		{"CR at the end", "\"one\r\"", "one\n"},
		{"single quotes", "'it''s\rtwo'", "it's\ntwo"},
		{"comment", "one\rtwo # why", "one\ntwo"},
		{"CR before a comment", "one\r # why", "one"},
		{"CR before a comment, quoted", "\"a: 1\"\r\t # why", "a: 1"},
		{"CR before a comment, single quotes", "'one'\r # why", "one"},
		{"CR before a comment and in the value", "\"say \\\" # 1\r\\ntwo\" \r # why", "say \" # 1\ntwo"},
	} {
		for _, eol := range []string{"\n", "\r\n", "\r\r\n"} {
			t.Run(c.name, func(t *testing.T) {
				src := strings.Join([]string{"---", "id: 01AAA", "goal: " + c.line, "assignee: al", "updated-at: 2026-12-26T15:16:30Z", "tags: []", "---", "", "body", ""}, eol)
				d, err := ParseDoc([]byte(src))
				if err != nil {
					t.Fatal(err)
				}
				if got, _, err := d.Scalar("goal"); err != nil || got != c.want {
					t.Fatalf("goal = %q, %v; want %q", got, err, c.want)
				}
				if d.String() != src {
					t.Errorf("unchanged it is not the file any more:\n%q", d)
				}
				got := changeAll(t, d, c.want)
				if err := got.SetScalar("goal", "new"); err != nil {
					t.Fatal(err)
				}
				if v, _, err := got.Scalar("goal"); err != nil || v != "new" {
					t.Errorf("goal = %q, %v after a write\n%q", v, err, got)
				}
				if strings.Contains(c.line, "# why") && !strings.Contains(got.Frontmatter(), " # why") {
					t.Errorf("the comment is gone:\n%q", got)
				}
				if got.Body() != eol+"body"+eol {
					t.Errorf("body = %q", got.Body())
				}
			})
		}
	}
}

// A file saved with CRLF, comments in it or not, takes a write on the right
// line and keeps its line ends.
func TestAFileWithCRLFIsChangedInPlace(t *testing.T) {
	src := "---\r\nid: 01AAA # a\r\ngoal: |\r\n  one\r\n  two\r\n# b\r\nempty:\r\nassignee: al # c\r\nupdated-at: 2026-12-26T15:16:30Z\r\ntags: [] # d\r\n---\r\n\r\nbody\r\n"
	d, err := ParseDoc([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetScalar("assignee", "berk"); err != nil {
		t.Fatal(err)
	}
	if want := strings.Replace(src, "al # c", "berk # c", 1); d.String() != want {
		t.Errorf("got  %q\nwant %q", d, want)
	}
	changeAll(t, d, "one\ntwo\n")
}

// What is not such an entry is carried byte for byte.
func TestOtherCarriageReturnsStay(t *testing.T) {
	for _, src := range []string{
		"---\r\ngoal: \"a\"\r\ncontext: |\r\n  one\r\n  two\r\n---\r\n\r\nbody\r\n",
		"---\r\r\ngoal: a\r\r\nassignee: al\r\r\nupdated-at: 2026-12-26T15:16:30Z\r\r\ncontext: |\r\r\n  one\r\r\ntags: []\r\r\nrelated: [a, b]\r\r\n---\r\r\nbody\r\r\n",
		"---\ngoal: a\nassignee: al\nupdated-at: 2026-12-26T15:16:30Z\nrelated: [a,\rb]\nx: {a: 1,\rb: 2}\n---\nbody\n",
		"---\ngoal: a\ncontext: |\n  key: one\rtwo\nassignee: al\nupdated-at: 2026-12-26T15:16:30Z\n---\n\na\rb\n",
	} {
		d, err := ParseDoc([]byte(src))
		if err != nil {
			t.Fatal(err)
		}
		if d.Frontmatter() != d.read || d.String() != src {
			t.Errorf("got  %q\nwant %q", d, src)
		}
		got := changeAll(t, d, "a")
		if related, err := got.List("related"); got.Has("related") && (err != nil || len(related) != 2) {
			t.Errorf("related = %q, %v", related, err)
		}
	}
}
