package filter

import (
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
)

// The page's own split and set (shared/lib/filterterm.ts) run the same table,
// so the two cannot drift.
func TestSplitAndSetShareTheTableWithThePage(t *testing.T) {
	raw, err := os.ReadFile("testdata/terms.json")
	if err != nil {
		t.Fatal(err)
	}
	var table struct {
		Split []struct {
			Name, Filter, Key string
			Rest, Values      []string
		}
		Set []struct {
			Name, Filter, Key, Out string
			Values                 []string
		}
	}
	if err := json.Unmarshal(raw, &table); err != nil {
		t.Fatal(err)
	}
	for _, c := range table.Split {
		rest, values := Split(c.Filter, c.Key)
		if !slices.Equal(rest, c.Rest) || !slices.Equal(values, c.Values) {
			t.Errorf("%s: Split = %q %q, want %q %q", c.Name, rest, values, c.Rest, c.Values)
		}
	}
	for _, c := range table.Set {
		if got := Set(c.Filter, c.Key, c.Values...); got != c.Out {
			t.Errorf("%s: Set = %q, want %q", c.Name, got, c.Out)
		}
	}
}

// The page draws one chip per known key from the table's list, so the list has
// to be exactly what matchField's switch names.
func TestKeysShareTheTableWithThePage(t *testing.T) {
	raw, err := os.ReadFile("testdata/terms.json")
	if err != nil {
		t.Fatal(err)
	}
	var table struct{ Keys []string }
	if err := json.Unmarshal(raw, &table); err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile("filter.go")
	if err != nil {
		t.Fatal(err)
	}
	_, body, _ := strings.Cut(string(src), "func matchField(")
	body, _, _ = strings.Cut(body, "\n}")
	var known []string
	for _, c := range regexp.MustCompile(`(?m)^\s*case (".*):`).FindAllStringSubmatch(body, -1) {
		for _, k := range regexp.MustCompile(`"([^"]*)"`).FindAllStringSubmatch(c[1], -1) {
			known = append(known, k[1])
		}
	}
	slices.Sort(known)
	slices.Sort(table.Keys)
	if !slices.Equal(known, table.Keys) {
		t.Errorf("matchField knows %q, testdata/terms.json lists %q", known, table.Keys)
	}
}

func TestMatchEdgeInputs(t *testing.T) {
	tk := &ticket.Ticket{Title: "İstanbul <b>bold</b> a.*b (x) 🎉", Tags: []string{"ui"}}
	for q, want := range map[string]bool{
		"": true, "   ": true, "<b>": true, "a.*b": true, "(x)": true, "🎉": true, "İstanbul": true,
		"title:İSTANBUL": true, "a+b": false, "nothing-like-it": false, "tag: ui": true, "TAG:UI": true,
		"tag:": true, `"bold`: true,
	} {
		if got := Match(tk, q, Env{}); got != want {
			t.Errorf("Match(%q) = %v, want %v", q, got, want)
		}
	}
}

func TestMarks(t *testing.T) {
	for q, want := range map[string]string{
		"":                           "",
		"Crash":                      "=Crash",
		`"session cookie" fix: bug`:  "=session cookie =fix: bug",
		"title:a,b goal:c":           "title=a title=b goal=c",
		"ID:7vb ticket:x":            "id=7vb id=x",
		"user:Sam assignee:al":       "assignee=Sam assignee=al",
		"tag:ui milestone:q lane:x":  "",
		"title: http://example.test": "title=http://example.test",
		`user: ""`:                   "",
	} {
		var got []string
		for _, m := range Marks(q) {
			got = append(got, m.Field+"="+m.Text)
		}
		if strings.Join(got, " ") != want {
			t.Errorf("Marks(%q) = %q, want %q", q, strings.Join(got, " "), want)
		}
	}
}

// A query is a request's to choose: a long run of words ending in a colon is
// one condition, joined once and not word by word.
func TestParseTakesALongQueryInLinearTime(t *testing.T) {
	start := time.Now()
	if got := len(Parse(strings.Repeat("a: ", 300000))); got != 1 {
		t.Fatalf("conditions = %d, want 1", got)
	}
	if got := len(Parse(strings.Repeat("b tag:x ", 100000))); got != 2 {
		t.Fatalf("conditions = %d, want the two that differ", got)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("parsing took %s", d)
	}
}

// epic:<name> is exact on the name, whatever its case, and reads the epics only
// when it is asked for.
func TestEpicKey(t *testing.T) {
	read := 0
	env := Env{Epics: func() map[string][]string {
		read++
		return map[string][]string{"A": {"magic-login", "Big Thing"}}
	}}
	a, b := &ticket.Ticket{ID: "A", Title: "a"}, &ticket.Ticket{ID: "B", Title: "b"}
	for q, want := range map[string]bool{
		"epic:magic-login": true, "EPIC:Magic-Login": true, "epic: magic-login": true, `epic:"big thing"`: true,
		"epic:other,magic-login": true, "epic:magic": false, `epic:"magic login"`: false, "epic:big": false,
		"epic:": true, "epic:magic-login b": false,
	} {
		if got := Match(a, q, env); got != want {
			t.Errorf("%q = %v, want %v", q, got, want)
		}
	}
	if Match(b, "epic:magic-login", env) {
		t.Error("a ticket no epic counts matched")
	}
	read = 0
	if !Match(a, "title:a", env) || read != 0 {
		t.Errorf("the epics were read %d times for a filter that names none", read)
	}
	if Match(a, "epic:magic-login", Env{}) {
		t.Error("an Env with no epics matched one")
	}
	if m := Marks("epic:magic-login"); len(m) != 0 {
		t.Errorf("marks = %v, want none", m)
	}
}
