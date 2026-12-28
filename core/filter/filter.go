// Package filter is the board filter: one query language, evaluated here for
// the terminal board and the web board alike, so the two cannot disagree about
// what matches.
package filter

import (
	"slices"
	"strings"
	"unicode"

	"github.com/BeMuCa/jaira/core/milestone"
	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/tag"
	"github.com/BeMuCa/jaira/core/ticket"
)

// Env is what a condition needs beside the ticket. The zero value compares
// names as plain strings and knows no milestone and no epic.
type Env struct {
	People     *people.List
	Milestones milestone.Index
	// Epics says which epics count each ticket, by id (epic.Names). It is
	// asked only by an epic: condition, once a ticket, so it has to keep what
	// it read.
	Epics func() map[string][]string
}

// Match reports whether t passes the board filter q. Each word of q is a
// condition of its own and all of them must hold: "user:berk 7mg5gb" is
// berk's ticket 7MG5GB, not a ticket whose assignee is called "berk 7mg5gb".
// A plain phrase therefore finds the tickets that hold each of its words,
// which is never fewer than held it whole; a phrase or a field value that
// has to stay whole goes in double quotes.
func Match(t *ticket.Ticket, q string, env Env) bool {
	return Parse(q).Match(t, env)
}

// Query is a filter taken apart once, to run over many tickets.
type Query []condition

// condition is a field and the alternatives for it, or with no key a text to
// find anywhere.
type condition struct {
	key, text string
	vals      []string
}

// Parse reads the filter q. A condition typed twice is asked once.
func Parse(q string) Query {
	var out Query
	seen := map[string]bool{}
	for _, term := range filterTerms(strings.ToLower(q)) {
		if seen[term] {
			continue
		}
		seen[term] = true
		// A "key:value" query narrows the search to one field — "assignee:berk"
		// finds berk's tickets without also matching every ticket whose prose
		// mentions them. An unrecognized key is not an error: "http:" in a
		// pasted URL is a search term, not a field, so it falls through to
		// full text.
		if key, val, ok := strings.Cut(term, ":"); ok {
			if _, known := matchField(&ticket.Ticket{}, key, "", Env{}); known {
				vals := filterValues(val)
				slices.Sort(vals)
				// A key with no value yet leaves the board as it is, the way
				// an empty filter does.
				if len(vals) > 0 {
					out = append(out, condition{key: key, vals: slices.Compact(vals)})
				}
				continue
			}
		}
		out = append(out, condition{text: strings.ReplaceAll(term, `"`, "")})
	}
	return out
}

// Match reports whether t passes every condition of q.
func (q Query) Match(t *ticket.Ticket, env Env) bool {
	for _, c := range q {
		if !c.match(t, env) {
			return false
		}
	}
	return true
}

// Mark is a word a card that passed may highlight: in the field named, or
// anywhere it shows when Field is empty.
type Mark struct {
	Field string `json:"field"`
	Text  string `json:"text"`
}

// Marks is what the filter q asks a card to highlight, so no page has to parse
// the filter itself. A condition on something a card does not spell out (tag,
// milestone, lane, body) marks nothing.
func Marks(q string) []Mark {
	out := []Mark{}
	for _, term := range filterTerms(q) {
		key, val, ok := strings.Cut(term, ":")
		key = strings.ToLower(key)
		if ok {
			if _, known := matchField(&ticket.Ticket{}, key, "", Env{}); known {
				field := map[string]string{"title": "title", "goal": "goal", "id": "id", "ticket": "id", "assignee": "assignee", "user": "assignee"}[key]
				if field != "" {
					for _, v := range filterValues(val) {
						out = append(out, Mark{field, v})
					}
				}
				continue
			}
		}
		if word := strings.ReplaceAll(term, `"`, ""); word != "" {
			out = append(out, Mark{"", word})
		}
	}
	return out
}

// filterTerms splits a filter into its conditions at whitespace outside
// double quotes — user:"Alexander Sacharov" is one person, not a person and
// a word — keeping the quotes, so a filter put back together from its terms
// reads as it was typed. A key left waiting for its value takes the next
// word: "tag: ui" stays one condition.
func filterTerms(q string) []string {
	var out, run []string
	for _, part := range splitOutsideQuotes(q, unicode.IsSpace) {
		// Joined once, when the value has come: adding to a string word by
		// word costs the square of a long run of colons.
		run = append(run, part)
		if !strings.HasSuffix(part, ":") {
			// With the space: a known key trims its value, and a word that
			// only looks like one — "fix: crash" — is searched as written.
			out = append(out, strings.Join(run, " "))
			run = run[:0]
		}
	}
	if len(run) > 0 {
		out = append(out, strings.Join(run, " "))
	}
	return out
}

// filterValues is the alternatives of one field's value: split at commas
// outside quotes, unquoted, and with the empty ones dropped — "user:sam,"
// while the next name is being typed is sam alone, not sam and nobody.
func filterValues(val string) []string {
	var out []string
	for _, v := range splitOutsideQuotes(val, func(r rune) bool { return r == ',' }) {
		if v = strings.TrimSpace(strings.ReplaceAll(v, `"`, "")); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// splitOutsideQuotes cuts s at every rune sep matches outside double quotes,
// keeping the quotes on the parts and dropping empty ones.
func splitOutsideQuotes(s string, sep func(rune) bool) []string {
	var out []string
	start, quoted := -1, false
	for i, r := range s {
		switch {
		case r == '"':
			quoted = !quoted
		case sep(r) && !quoted:
			if start >= 0 {
				out = append(out, s[start:i])
				start = -1
			}
			continue
		}
		if start < 0 {
			start = i
		}
	}
	if start >= 0 {
		out = append(out, s[start:])
	}
	return out
}

// Split takes one key's condition out of a filter: the other conditions
// as they were typed, and the values it held, lower-cased. The pickers use
// it to own their key of the filter and leave the rest alone.
func Split(filter, key string) (rest, values []string) {
	for _, term := range filterTerms(filter) {
		k, val, ok := strings.Cut(term, ":")
		if !ok || !strings.EqualFold(k, key) {
			rest = append(rest, term)
			continue
		}
		for _, v := range filterValues(val) {
			values = append(values, strings.ToLower(v))
		}
	}
	return rest, values
}

// Set puts key's condition into filter with values as its alternatives, or
// takes it out when there are none, and keeps every other condition as typed.
// A value is quoted where the filter would otherwise cut it apart: at a space
// between words, or at a comma between alternatives.
func Set(filter, key string, values ...string) string {
	rest, _ := Split(filter, key)
	var quoted []string
	for _, v := range values {
		if strings.ContainsFunc(v, func(r rune) bool { return unicode.IsSpace(r) || r == ',' }) {
			v = `"` + v + `"`
		}
		quoted = append(quoted, v)
	}
	if len(quoted) > 0 {
		// Before a last condition still waiting for its value or its closing
		// quote, which would take anything behind it as its own.
		at := len(rest)
		if at > 0 && (strings.HasSuffix(rest[at-1], ":") || strings.Count(rest[at-1], `"`)%2 == 1) {
			at--
		}
		rest = slices.Insert(rest, at, key+":"+strings.Join(quoted, ","))
	}
	return strings.Join(rest, " ")
}

func (c condition) match(t *ticket.Ticket, env Env) bool {
	if c.key != "" {
		// A comma lists alternatives for one field: "user:berk,sam" is
		// either of them.
		return slices.ContainsFunc(c.vals, func(v string) bool {
			hit, _ := matchField(t, c.key, v, env)
			return hit
		})
	}

	// The body is included because half of what a ticket says lives there — the
	// description and both checklists — and searching only the frontmatter meant
	// the thing you remembered reading was the thing you could not find.
	fields := []string{t.ID, t.Title, t.Goal, t.Context, t.DoD, t.Assignee, t.Status, t.ModelTier, t.Body}
	fields = append(fields, t.Tags...)
	for _, it := range append(append([]ticket.DoDItem{}, t.DoDItems...), t.PlanItems...) {
		fields = append(fields, it.Text)
	}
	for _, f := range fields {
		if strings.Contains(strings.ToLower(f), c.text) {
			return true
		}
	}
	return false
}

// matchField answers one "key:value" condition. known is false for a key
// that names no field.
func matchField(t *ticket.Ticket, key, val string, env Env) (hit, known bool) {
	var field string
	switch key {
	case "id", "ticket":
		field = t.ID
	case "title":
		field = t.Title
	case "goal":
		field = t.Goal
	case "context":
		field = t.Context
	case "assignee":
		field = env.People.Canonical(t.Assignee)
	case "user":
		// A person, so exact like tag below — "user:be" is nobody — and
		// either end of the ticket: the one it is assigned to and the one
		// who wrote it. The board's user picker writes this key.
		return env.People.Same(t.Assignee, val) || env.People.Same(t.Creator, val), true
	case "tag", "tags":
		// Exact, unlike every other key here, and deliberately: a tag is a
		// name from a closed vocabulary, not prose. Substring matching made
		// "tag:cur" answer with every ticket tagged "security", which is a
		// wrong answer rather than a loose one — and it would have made the
		// board filter disagree with 'jaira list --tag', which is exact.
		return tag.Matches(t.Tags, val), true
	case "milestone":
		// Exact on the name, like tag above and for the same reason: a
		// milestone is a name from a closed set, and this is the key the
		// board's own gesture writes into the filter, so a loose match
		// would quietly widen a filter nobody typed.
		return env.Milestones.Matches(t.ID, val), true
	case "epic":
		// Exact on the epic's name, like milestone and tag: an epic is a
		// name from a closed set. A ticket an epic counts through a follow-up
		// or a parent is in it too, as 'jaira epic show' lists it.
		if env.Epics == nil {
			return false, true
		}
		return slices.ContainsFunc(env.Epics()[t.ID], func(n string) bool { return strings.EqualFold(n, val) }), true
	case "lane", "status":
		field = t.Status
	case "body":
		field = t.Body
	default:
		return false, false
	}
	return strings.Contains(strings.ToLower(field), val), true
}
