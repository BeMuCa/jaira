package inbox

import (
	"maps"
	"slices"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"

	"github.com/BeMuCa/jaira/core/people"
)

// mentionPrefix starts the key of every Mentioned entry.
const mentionPrefix = string(Mentioned) + ":"

// MentionKey is the key of the entry about one note of a ticket. It is made from
// the note itself, so whichever fetch or worktree sees the note, it is one entry.
func MentionKey(id, note string) string {
	return mentionPrefix + id + ":" + shortHash(strings.Join(strings.Fields(note), " "))
}

// PeopleNames are all the names a text can point at a person with: every name on
// the people list and the others given.
func PeopleNames(l *people.List, others ...string) []string {
	var names []string
	for _, p := range l.Sorted() {
		names = append(names, l.Names(p.Name)...)
	}
	return append(names, others...)
}

// NamedPeople are the names of names that text points at with @, as text writes
// them, in the order they first appear, each once. Names may hold spaces; where
// several fit the longest is meant. An @ inside a word (an email address), in a
// URL or in code points at nobody.
func NamedPeople(text string, names []string) []string {
	var out []string
	for _, s := range PeopleSpans(text, names) {
		name := text[s[0]+1 : s[1]]
		if !slices.ContainsFunc(out, func(have string) bool { return strings.EqualFold(have, name) }) {
			out = append(out, name)
		}
	}
	return out
}

// PeopleSpans is where text does so: from each @ to the end of the name after it.
func PeopleSpans(text string, names []string) [][2]int {
	var out [][2]int
	for _, at := range peopleAts(text) {
		if n := nameAt(text[at+1:], names); n > 0 {
			out = append(out, [2]int{at, at + 1 + n})
		}
	}
	return out
}

// OpenMention is the @ a text being written ends in: its place, and what was
// typed after it so far.
func OpenMention(text string) (at int, typed string, ok bool) {
	ats := peopleAts(text)
	if len(ats) == 0 {
		return 0, "", false
	}
	at = ats[len(ats)-1]
	return at, text[at+1:], true
}

// NameLeads says whether text starts with one of names as a whole word.
func NameLeads(text string, names []string) bool { return nameAt(text, names) > 0 }

// nameAt is the length of the longest of names that text starts with, 0 for none.
// Case does not count, and a name must end where the word does: "alex" is not in
// "alexander" nor in "alex.sacharov".
func nameAt(text string, names []string) int {
	best := 0
	for _, name := range names {
		name = strings.TrimSpace(name)
		n := 0
		for range utf8.RuneCountInString(name) {
			_, size := utf8.DecodeRuneInString(text[n:])
			n += size
		}
		if n > best && strings.EqualFold(text[:n], name) && nameEnds(text[n:]) {
			best = n
		}
	}
	return best
}

// nameEnds says whether a name can end before rest: no letter or digit goes on
// after it, neither at once nor after the signs that join words.
func nameEnds(rest string) bool {
	if mail, ok := strings.CutPrefix(rest, "@"); ok {
		rest = mail
	} else if !strings.HasPrefix(rest, "..") {
		rest = strings.TrimLeft(strings.TrimPrefix(rest, "."), "_-")
	}
	next, _ := utf8.DecodeRuneInString(rest)
	return !unicode.In(next, unicode.L, unicode.N, unicode.M)
}

// peopleAts are the places of every @ in text that can point at a person.
func peopleAts(text string) []int {
	if !strings.Contains(text, "@") {
		return nil
	}
	text = withoutCode(text)
	var out []int
	for at := range len(text) {
		if text[at] != '@' {
			continue
		}
		// The signs an address can have before its @ are emphasis or a dash where
		// no word leads up to them: "_@alex_", "-@alex".
		before, _ := utf8.DecodeLastRuneInString(strings.TrimRight(text[:at], "_+-%"))
		if unicode.In(before, unicode.L, unicode.N, unicode.M) {
			continue
		}
		word := text[strings.LastIndexFunc(text[:at], unicode.IsSpace)+1 : at]
		if !strings.Contains(word, "://") {
			out = append(out, at)
		}
	}
	return out
}

const maxParsed = 16 << 10

// markdown reads the blocks and spans of a text as CommonMark does.
var markdown = sync.OnceValue(func() parser.Parser {
	return parser.NewParser(
		parser.WithBlockParsers(parser.DefaultBlockParsers()...),
		parser.WithInlineParsers(parser.DefaultInlineParsers()...),
		parser.WithParagraphTransformers(parser.DefaultParagraphTransformers()...),
	)
})

// withoutCode is text with the bytes of its markdown code, in blocks and in
// lines, replaced by NUL, so that every place in it stays. A text over maxParsed
// is all taken for prose: the parser is slow on long nested markdown, and whoever
// can write a note would hold up everybody's fetch.
func withoutCode(source string) string {
	if len(source) > maxParsed {
		return source
	}
	out := []byte(source)
	blank := func(at text.Segment) {
		for i := at.Start; i < at.Stop; i++ {
			out[i] = 0
		}
	}
	_ = ast.Walk(markdown().Parse(text.NewReader([]byte(source))), func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.FencedCodeBlock:
			if n.Info != nil {
				blank(n.Info.Segment)
			}
			for _, at := range n.Lines().Sliced(0, n.Lines().Len()) {
				blank(at)
			}
		case *ast.CodeBlock:
			for _, at := range n.Lines().Sliced(0, n.Lines().Len()) {
				blank(at)
			}
		case *ast.CodeSpan:
			for c := n.FirstChild(); c != nil; c = c.NextSibling() {
				if t, ok := c.(*ast.Text); ok {
					blank(t.Segment)
				}
			}
		}
		return ast.WalkContinue, nil
	})
	return string(out)
}

// PersonRefs are the people a message names with @, whom a chat can be opened
// with: everybody on the people list and in the circle, but not the reader.
func (c Circle) PersonRefs(l *people.List, text string, isMe func(string) bool) []Ref {
	var out []Ref
	for _, name := range NamedPeople(text, PeopleNames(l, slices.Collect(maps.Values(c.Names))...)) {
		who := l.Canonical(name)
		if isMe(who) {
			continue
		}
		partner := c.Slugs.Partner(Slug(who))
		out = append(out, Ref{Name: name, Person: partner, Label: "chat with " + Clean(c.Name(l, partner))})
	}
	return out
}
