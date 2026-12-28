package inbox

import (
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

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
	inURL := false
	for at, r := range text {
		switch {
		case unicode.IsSpace(r):
			inURL = false
		case strings.HasPrefix(text[at:], "://"):
			inURL = true
		case r == '@' && !inURL:
			// The signs an address can have before its @ are emphasis or a dash
			// where no word leads up to them: "_@alex_", "-@alex".
			before, _ := utf8.DecodeLastRuneInString(strings.TrimRight(text[:at], "_+-%"))
			if !unicode.In(before, unicode.L, unicode.N, unicode.M) {
				out = append(out, at)
			}
		}
	}
	return out
}

// fence is a line that starts with a code fence, and is not all of it `code`.
var fence = regexp.MustCompile("^[ \t]*(```|~~~)`*[^`]*$")

// withoutCode is text with the bytes of its code replaced by NUL, so that every
// place in it stays. Code is what stands between two lines that start with the same
// fence, and between two backticks in one line. It is not all that markdown calls
// code, on purpose: a person told once too often is better than one not told.
// codeless in the page's model/text.ts does the same.
func withoutCode(text string) string {
	out := []byte(text)
	blank := func(from, to int) {
		for i := from; i < to; i++ {
			out[i] = 0
		}
	}
	lines := strings.SplitAfter(text, "\n")
	kinds, last := make([]string, len(lines)), map[string]int{}
	for i, line := range lines {
		if m := fence.FindStringSubmatch(strings.TrimRight(line, "\r\n")); m != nil {
			kinds[i] = m[1]
			last[m[1]] = i
		}
	}
	open, at := "", 0
	for i, line := range lines {
		switch {
		case open != "" && kinds[i] == open:
			open = ""
		case open != "":
			blank(at, at+len(line))
		case kinds[i] != "" && last[kinds[i]] > i:
			open = kinds[i]
		default:
			from := -1
			for j := range len(line) {
				if line[j] != '`' {
					continue
				}
				if from < 0 {
					from = j
				} else {
					blank(at+from, at+j)
					from = -1
				}
			}
		}
		at += len(line)
	}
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
