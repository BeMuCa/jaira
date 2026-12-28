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

// nameEnds says whether a name can end before rest.
func nameEnds(rest string) bool {
	r, size := utf8.DecodeRuneInString(rest)
	switch {
	case r == '.' || r == '-' || r == '@':
		next, _ := utf8.DecodeRuneInString(rest[size:])
		return !unicode.IsLetter(next) && !unicode.IsDigit(next)
	case size == 0:
		return true
	}
	return !unicode.In(r, unicode.L, unicode.N, unicode.M) && r != '_'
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
		before, _ := utf8.DecodeLastRuneInString(text[:at])
		if at > 0 && (unicode.In(before, unicode.L, unicode.N, unicode.M) || strings.ContainsRune("_+-%", before)) {
			continue
		}
		word := text[strings.LastIndexFunc(text[:at], unicode.IsSpace)+1 : at]
		if !strings.Contains(word, "://") {
			out = append(out, at)
		}
	}
	return out
}

var (
	fence     = regexp.MustCompile("^[ \t]*(`{3,}|~{3,})(.*)$")
	backticks = regexp.MustCompile("`+")
)

// withoutCode is text with the bytes of its markdown code replaced by NUL, so
// that every place in it stays: fenced blocks, a block indented by four spaces or
// a tab after a blank line, and `code` in a line. A fence nobody closes runs to
// the end; a backtick nobody closes is a backtick.
func withoutCode(text string) string {
	out := []byte(text)
	blank := func(from, to int) {
		for i := from; i < to; i++ {
			if out[i] != '\n' {
				out[i] = 0
			}
		}
	}
	open, indented, afterBlank := "", false, false
	para := 0 // where the paragraph being read starts
	inline := func(to int) {
		marks := backticks.FindAllStringIndex(string(out[para:to]), -1)
		for i := 0; i < len(marks); i++ {
			for j := i + 1; j < len(marks); j++ {
				if marks[j][1]-marks[j][0] == marks[i][1]-marks[i][0] {
					blank(para+marks[i][0], para+marks[j][1])
					i = j
					break
				}
			}
		}
	}
	for start := 0; start < len(text); {
		end := len(text)
		if i := strings.IndexByte(text[start:], '\n'); i >= 0 {
			end = start + i + 1
		}
		line := strings.TrimRight(text[start:end], "\r\n")
		m := fence.FindStringSubmatch(line)
		isBlank := strings.TrimSpace(line) == ""
		deep := strings.HasPrefix(line, "    ") || strings.HasPrefix(line, "\t")
		switch {
		case open != "":
			blank(start, end)
			if m != nil && strings.HasPrefix(m[1], open) && strings.TrimSpace(m[2]) == "" {
				open = ""
			}
			para = end
		case m != nil && !(m[1][0] == '`' && strings.Contains(m[2], "`")):
			inline(start)
			blank(start, end)
			open, indented = m[1], false
			para = end
		case isBlank:
			inline(start)
			para = end
		case deep && (afterBlank || indented):
			blank(start, end)
			indented = true
			para = end
		default:
			indented = false
		}
		afterBlank = isBlank
		start = end
	}
	inline(len(text))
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
