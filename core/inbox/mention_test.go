package inbox

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/people"
)

func TestNamedPeople(t *testing.T) {
	names := []string{"alex", "Alex Berg", "berk", "bob@example.test", "Jürgen Groß", "", "J."}
	for _, c := range []struct{ what, text, want string }{
		{"a name", "@alex please", "alex"},
		{"in any case", "ask @BERK", "BERK"},
		{"with a space, the longest", "@Alex Berg, look", "Alex Berg"},
		{"the short one when the long one is not there", "@Alex Bergmann", "Alex"},
		{"not ASCII", "(@jürgen groß)", "jürgen groß"},
		{"an alias that is an email", "@bob@example.test", "bob@example.test"},
		{"a name ending in a dot", "@J. or not", "J."},
		{"at the end of a sentence", "ask @alex. Or @berk!", "alex,berk"},
		{"twice is once", "@alex @Alex", "alex"},
		{"two side by side", "@alex/@berk", "alex,berk"},
		{"over lines", "one\n@alex\ntwo", "alex"},
		{"no text", "", ""},
		{"an @ alone", "@ alex @", ""},
		{"nobody's name", "@nobody", ""},
		{"a longer word", "@alexander @alex_1 @alex.berg @alex-berg", ""},
		{"an email address", "alex@berk.de x.y+z@alex a_@alex", ""},
		{"an address after an @", "@alex@mail.de", ""},
		{"a URL", "https://example.test/@alex", ""},
		{"code in a line", "run `npm i @alex/x` now", ""},
		{"code with a backtick in it", "``a ` @alex``", ""},
		{"a backtick nobody closes", "a ` @alex", "alex"},
		{"backticks of two paragraphs", "a `\n\n@alex `", "alex"},
		{"a fenced block", "see\n```go\n@alex\n```\n@berk", "berk"},
		{"a tilde fence with backticks in it", "~~~\n```\n@alex\n~~~\n@berk", "berk"},
		{"a fence nobody closes", "```\n@alex\n\n@berk", "alex,berk"},
		{"a fence with CRLF", "```\r\n@alex\r\n```\r\n@berk", "berk"},
		{"an indented paragraph", "so:\n\n    @alex and `@berk`\n\n\t@berk", "alex,berk"},
		{"an indented paragraph after a fence", "```\n@alex\n```\n\n    @berk", "berk"},
		{"fences inside a fence", "```diff\n- ```\n> ```\n1. ```\n@alex\n```\n@berk", "berk"},
		{"a fence that ends with its list item", "- ```\n  @alex\n- @berk look", "alex,berk"},
		{"a fence that ends with its quote", "> ```\n> @alex\n\n@berk look", "alex,berk"},
		{"a backtick open before a quote", "set `x\n> @alex look at `y`", "alex"},
		{"a number sign is no heading", "`a\n#79 @alex`", "alex"},
		{"the word after a fence", "```@alex\n```", "alex"},
		{"a word that goes on after signs", "@alex__dev @alex--dev @alex.-dev", ""},
		{"an ellipsis", "asked @alex...no answer, @berk.", "alex,berk"},
		{"a long text", strings.Repeat("- `_@", 1<<16) + "\n@alex", "alex"},
		{"a fence with text after its code", "```x``` @alex\n```\n@berk\n```", "alex"},
		{"signs and the next name", "@alex...@berk", "alex,berk"},
		{"nested in a list", "- one\n\n    - @alex which?\n1. two\n\n    @berk look", "alex,berk"},
		{"a backtick open in each list item", "- set `x\n- @alex look at `y\n", "alex"},
		{"a backtick open before a heading", "a ` b\n# @alex `", "alex"},
		{"code over two lines", "`a\n@alex`", "alex"},
		{"a fence in a list item", "- ```\n  @alex\n  ```\n- @berk", "alex,berk"},
		{"a fence in a quote", "> ```\n> @alex\n> ```\n@berk", "alex,berk"},
		{"emphasis", "_@alex_ and __@berk__", "alex,berk"},
		{"bold and struck", "**@alex** ~~@berk~~", "alex,berk"},
		{"after a dash", "-@alex", "alex"},
		{"a line that only hangs in", "so\n    @alex", "alex"},
	} {
		if got := strings.Join(NamedPeople(c.text, names), ","); got != c.want {
			t.Errorf("%s: %q names %q, want %q", c.what, c.text, got, c.want)
		}
	}
}

func TestPersonRefs(t *testing.T) {
	l := people.Parse([]byte("Berk: bemuca, Berk Can\nAda: ada@example.test\n"))
	c := Circle{Names: map[string]string{Slug("carol"): "carol"}, Slugs: Slugs{Slug("bemuca"): Slug("Berk")}}
	refs := c.PersonRefs(l, "@ada @bemuca @berk can @carol @nobody", func(who string) bool { return who == "Ada" })
	var got []string
	for _, r := range refs {
		got = append(got, r.Name+"="+r.Person)
	}
	want := []string{"bemuca=" + Slug("Berk"), "berk can=" + Slug("Berk"), "carol=" + Slug("carol")}
	if !slices.Equal(got, want) {
		t.Errorf("refs %q, want %q", got, want)
	}
}

// A ticket that comes back from the logbook brings its old notes: a mention that
// was acknowledged long ago stays so.
func TestAnAcknowledgedMentionIsNeverForgotten(t *testing.T) {
	dir := t.TempDir()
	mention, message := MentionKey("t", "note"), "msg:x"
	if err := Ack(dir, mention, message); err != nil {
		t.Fatal(err)
	}
	if err := update(dir, func(st *State, now time.Time) {
		for k := range st.Acked {
			st.Acked[k] = now.Add(-2 * pruneAfter)
		}
	}); err != nil {
		t.Fatal(err)
	}
	added, err := Record(dir, Entry{Key: mention, Kind: Mentioned}, Entry{Key: message, Kind: Message})
	if err != nil || len(added) != 1 || added[0].Key != message {
		t.Errorf("added %+v (%v), want the message alone", added, err)
	}
}
