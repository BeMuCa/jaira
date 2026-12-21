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
// names as plain strings and knows no milestone.
type Env struct {
	People     *people.List
	Milestones milestone.Index
}

// Match reports whether t passes the board filter q. Each word of q is a
// condition of its own and all of them must hold: "user:berk 7mg5gb" is
// berk's ticket 7MG5GB, not a ticket whose assignee is called "berk 7mg5gb".
// A plain phrase therefore finds the tickets that hold each of its words,
// which is never fewer than held it whole; a phrase or a field value that
// has to stay whole goes in double quotes.
func Match(t *ticket.Ticket, q string, env Env) bool {
	for _, term := range filterTerms(strings.ToLower(q)) {
		if !matchesTerm(t, term, env) {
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
	var out []string
	for _, part := range splitOutsideQuotes(q, unicode.IsSpace) {
		if n := len(out); n > 0 && strings.HasSuffix(out[n-1], ":") {
			// With the space: a known key trims its value, and a word that
			// only looks like one — "fix: crash" — is searched as written.
			out[n-1] += " " + part
			continue
		}
		out = append(out, part)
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
		rest = append(rest, key+":"+strings.Join(quoted, ","))
	}
	return strings.Join(rest, " ")
}

// matchesTerm is one condition of the filter, already lower-cased.
func matchesTerm(t *ticket.Ticket, q string, env Env) bool {
	// A "key:value" query narrows the search to one field — "assignee:berk"
	// finds berk's tickets without also matching every ticket whose prose
	// mentions them. An unrecognized key is not an error: "http:" in a pasted
	// URL is a search term, not a field, so it falls through to full text.
	if key, val, ok := strings.Cut(q, ":"); ok {
		if _, known := matchField(t, key, "", env); known {
			vals := filterValues(val)
			// A key with no value yet leaves the board as it is, the way an
			// empty filter does.
			if len(vals) == 0 {
				return true
			}
			// A comma lists alternatives for one field: "user:berk,sam" is
			// either of them.
			return slices.ContainsFunc(vals, func(v string) bool {
				hit, _ := matchField(t, key, v, env)
				return hit
			})
		}
	}
	q = strings.ReplaceAll(q, `"`, "")

	// The body is included because half of what a ticket says lives there — the
	// description and both checklists — and searching only the frontmatter meant
	// the thing you remembered reading was the thing you could not find.
	fields := []string{t.ID, t.Title, t.Goal, t.Context, t.DoD, t.Assignee, t.Status, t.ModelTier, t.Body}
	fields = append(fields, t.Tags...)
	for _, it := range append(append([]ticket.DoDItem{}, t.DoDItems...), t.PlanItems...) {
		fields = append(fields, it.Text)
	}
	for _, f := range fields {
		if strings.Contains(strings.ToLower(f), q) {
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
	case "lane", "status":
		field = t.Status
	case "body":
		field = t.Body
	default:
		return false, false
	}
	return strings.Contains(strings.ToLower(field), val), true
}
