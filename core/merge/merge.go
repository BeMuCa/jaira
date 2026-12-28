// Package merge resolves concurrent edits to a ticket field by field.
//
// Git merges text line by line, which is wrong for this format in a specific and
// common way: when two people move the same ticket, both sides rewrite the same
// `status:` line and git reports a conflict on the single most frequent operation
// the whole system performs. Union-merging the file instead would produce two
// `status:` lines — invalid YAML rather than a resolved value.
//
// So the merge is structural. Lists union, `status` resolves by how far along the
// lane sequence each side got, other scalars resolve by recency, and only a
// genuine overlap in prose is escalated to a human — scoped to the field that
// actually conflicts rather than the whole ticket.
//
// The trade-off worth naming: this is the one place jaira does something
// non-obvious to a repository, since git has to be told the driver exists. That
// registration is visible rather than silent, and it buys the property the whole
// storage model depends on.
package merge

import (
	"bytes"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/ticket"
)

// listFields union rather than pick a side: adding a blocker or recording a
// commit is additive information, and losing either would be a silent data loss.
var listFields = map[string]bool{
	ticket.FieldBlockedBy: true,
	ticket.FieldCommits:   true,
	// Two sessions tagging the same ticket from two subjects are both right,
	// and picking a side would drop one of them silently — the failure mode a
	// union exists to rule out.
	ticket.FieldTags: true,
	// Two sessions relating the same ticket to two different neighbours are
	// both right, the same way two taggers are. parent is absent from this
	// list on purpose: a ticket is part of one thing, so there the newer
	// answer wins like any other scalar.
	ticket.FieldRelated: true,
}

// proseFields carry human writing. Two different rewrites of the same sentence
// cannot be reconciled by a rule, so these are the only fields that can produce
// a real conflict.
var proseFields = map[string]bool{
	ticket.FieldTitle:           true,
	ticket.FieldGoal:            true,
	ticket.FieldContext:         true,
	ticket.FieldDoD:             true,
	ticket.FieldQuestion:        true,
	ticket.FieldOutcomeWhat:     true,
	ticket.FieldOutcomeWhy:      true,
	ticket.FieldOutcomeResolves: true,
	ticket.FieldRejectedWhy:     true,
}

// emptyDoc is a ticket file with nothing in it, used to stand in for an absent
// merge base. It is the smallest thing ParseDoc accepts, so the merge rules see
// a base that simply has no fields rather than a parse failure.
var emptyDoc = []byte("---\n---\n")

// Conflict describes one unresolvable field.
type Conflict struct {
	Field  string
	Ours   string
	Theirs string
	Base   string
}

// Result is the outcome of a merge.
type Result struct {
	// Merged is the resulting file content.
	Merged []byte
	// Conflicts is empty on a clean merge.
	Conflicts []Conflict
	// Notes explains automatic resolutions, for the caller to log.
	Notes []string
	// Contested names the fields both sides changed to different values and a
	// rule settled, so one side's change is not in Merged. A caller that must
	// not lose either looks here as well as at Conflicts. updated-at and
	// updated-by are left out: every write changes them.
	Contested []string
}

// Clean reports whether the merge needs no human attention.
func (r *Result) Clean() bool { return len(r.Conflicts) == 0 }

// Merge performs a three-way merge of one ticket file.
//
// ours is used as the structural base for the output so its formatting, comments
// and key order survive; only resolved values are spliced in.
func Merge(base, ours, theirs []byte, lanes *lane.Set) (*Result, error) {
	// An empty base means there is no common ancestor, and it is not a broken
	// file: git hands the merge driver an empty %O for an add/add conflict,
	// which is what two branches that each created the same ticket file look
	// like — the normal shape once a ticket received on its ref lands here as
	// a file too.
	//
	// Rejecting it used to fail the driver, and the damage was silent: git left
	// "ours" in place with no conflict markers, so it read as a clean merge
	// while the other side's lane and updated-by were gone. An absent ancestor
	// is instead treated as one that said nothing, which makes every rule below
	// behave the way it does for a field neither side inherited: the further
	// lane wins, lists union, and prose that differs on both sides is a real
	// conflict.
	if len(bytes.TrimSpace(base)) == 0 {
		base = emptyDoc
	}
	bd, err := ticket.ParseDoc(base)
	if err != nil {
		return nil, fmt.Errorf("merge: base: %w", err)
	}
	od, err := ticket.ParseDoc(ours)
	if err != nil {
		return nil, fmt.Errorf("merge: ours: %w", err)
	}
	td, err := ticket.ParseDoc(theirs)
	if err != nil {
		return nil, fmt.Errorf("merge: theirs: %w", err)
	}

	res := &Result{}

	// Recency is decided once, from each side's own updated-at, and reused for
	// every contested scalar so the result is internally consistent rather than
	// a mix of both sides.
	ourTime := stampOf(od)
	theirTime := stampOf(td)
	// The fraction counts writes on one copy and says nothing between two copies.
	theirsIsNewer := theirTime.Truncate(time.Second).After(ourTime.Truncate(time.Second))

	// Read before the loop writes into od: which conflicts were already open.
	bo, _ := bd.List(FieldConflicts)
	oo, _ := od.List(FieldConflicts)
	to, _ := td.List(FieldConflicts)

	for _, key := range unionKeys(bd, od, td) {
		switch {
		case key == FieldConflicts:
			// Settled below, together with what this merge adds.
		case strings.HasPrefix(key, theirsPrefix):
			if err := mergeParked(key, bd, od, td); err != nil {
				return nil, err
			}
		case (listFields[key] || key == ticket.FieldApproved) && !isList(key, bd, od, td):
			// Edited by hand into something else: read as a list it is empty,
			// and that would take the good side's values away.
			if err := mergeOpaque(key, bd, od, td, res); err != nil {
				return nil, err
			}
		case key == ticket.FieldApproved:
			if err := mergeApproved(bd, od, td, theirsIsNewer); err != nil {
				return nil, err
			}
		case listFields[key]:
			if err := mergeList(key, bd, od, td, res); err != nil {
				return nil, err
			}
		case key == ticket.FieldStatus:
			if err := mergeStatus(bd, od, td, lanes, res); err != nil {
				return nil, err
			}
		case key == ticket.FieldUpdatedAt:
			// The later stamp wins, so the merged file reflects the most recent
			// edit rather than whichever side git happened to call "ours".
			newest := ourTime
			if theirTime.After(newest) {
				newest = theirTime
			}
			if !newest.IsZero() {
				if err := od.SetRaw(ticket.FieldUpdatedAt, ticket.FormatStamp(newest)); err != nil {
					return nil, err
				}
			}
		case key == ticket.FieldExternal, isCollection(key, bd, od, td):
			// Never interpreted, so never merged: whichever side changed it wins,
			// and if both did it is a conflict the tool has no basis to resolve.
			if err := mergeOpaque(key, bd, od, td, res); err != nil {
				return nil, err
			}
		default:
			if err := mergeScalar(key, bd, od, td, res, theirsIsNewer); err != nil {
				return nil, err
			}
		}
	}

	// The markdown body is ordinary prose; the same three-way rule applies.
	bb, ob, tb := bd.Body(), od.Body(), td.Body()
	if ob != tb {
		switch {
		case ob == bb:
			od.SetBody(tb)
		case tb == bb:
			// keep ours
		default:
			res.Conflicts = append(res.Conflicts, Conflict{Field: "body", Ours: ob, Theirs: tb, Base: bb})
		}
	}

	// Record any unresolved fields inside the file itself, as valid YAML rather
	// than as conflict markers. Markers would make the frontmatter unparseable,
	// which would blank the ticket on everyone's board until someone resolved it
	// — a worse outcome than a parseable ticket carrying a visible note that two
	// versions of one field are outstanding.
	// A conflict stays listed while both sides have it, or one side opened it;
	// one a side has settled (in base, gone there) stays settled. So a second
	// merge never orphans an open conflict.
	var names []string
	for _, n := range append(slices.Clone(oo), to...) {
		if contains(oo, n) && contains(to, n) || !contains(bo, n) {
			names = append(names, n)
		}
	}
	for _, c := range res.Conflicts {
		names = append(names, c.Field)
		if err := od.SetScalar(TheirsKey(c.Field), c.Theirs); err != nil {
			return nil, err
		}
	}
	sort.Strings(names)
	names = slices.Compact(names)
	if !slices.Equal(names, oo) {
		if len(names) == 0 {
			err = od.Remove(FieldConflicts)
		} else {
			err = od.SetList(FieldConflicts, names)
		}
		if err != nil {
			return nil, err
		}
	}

	res.Merged = od.Bytes()
	return res, nil
}

// FieldConflicts names the frontmatter key listing fields left unresolved.
const FieldConflicts = "merge-conflicts"

// TheirsKey is where the losing side of a conflict is parked so nothing is lost
// and a human can see both versions.
func TheirsKey(field string) string { return theirsPrefix + field }

const theirsPrefix = "conflict-theirs-"

// mergeParked merges a parked losing value. It is not an ordinary scalar:
// settling a conflict removes the key, and that removal must carry over
// rather than leave an empty one behind.
func mergeParked(key string, bd, od, td *ticket.Doc) error {
	b, inBase, _ := bd.Scalar(key)
	o, inOurs, _ := od.Scalar(key)
	t, inTheirs, _ := td.Scalar(key)
	switch {
	case inOurs == inBase && o == b: // only they can have changed it
		if !inTheirs {
			return od.Remove(key)
		}
	case inOurs || !inTheirs || t == b: // ours stands
		return nil
	}
	return od.SetScalar(key, t)
}

// BoardOf is the board a ticket runs on, read from our side. When the other
// side moved it to another board the two disagree, and ours is used: there is
// no one order to measure progress across two boards in.
func BoardOf(ours []byte) string {
	d, err := ticket.ParseDoc(ours)
	if err != nil {
		return ""
	}
	b, _, _ := d.Scalar(ticket.FieldBoard)
	return b
}

func stampOf(d *ticket.Doc) time.Time {
	v, _, err := d.Scalar(ticket.FieldUpdatedAt)
	if err != nil || v == "" {
		return time.Time{}
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05Z"} {
		if t, err := time.Parse(layout, v); err == nil {
			return t
		}
	}
	return time.Time{}
}

// unionKeys lists every top-level key appearing on any side, in a stable order
// that follows ours where possible so output ordering is predictable.
func unionKeys(bd, od, td *ticket.Doc) []string {
	seen := map[string]bool{}
	var out []string
	for _, d := range []*ticket.Doc{od, td, bd} {
		for _, k := range d.Keys() {
			if !seen[k] {
				seen[k] = true
				out = append(out, k)
			}
		}
	}
	return out
}

// isCollection reports whether any side holds a list or a mapping under a key
// no rule here knows.
func isCollection(key string, docs ...*ticket.Doc) bool {
	return slices.ContainsFunc(docs, func(d *ticket.Doc) bool {
		_, _, err := d.Scalar(key)
		return err != nil
	})
}

// isList reports whether every side that has the key holds a list under it, or
// nothing.
func isList(key string, docs ...*ticket.Doc) bool {
	return !slices.ContainsFunc(docs, func(d *ticket.Doc) bool {
		if _, err := d.List(key); err == nil {
			return false
		}
		v, _, err := d.Scalar(key)
		return err != nil || v != ""
	})
}

func scalarOf(d *ticket.Doc, key string) string {
	v, _, err := d.Scalar(key)
	if err != nil {
		return ""
	}
	return v
}

func mergeScalar(key string, bd, od, td *ticket.Doc, res *Result, theirsIsNewer bool) error {
	b, o, t := scalarOf(bd, key), scalarOf(od, key), scalarOf(td, key)
	if o == t {
		return nil // both sides agree; ours already holds it
	}
	switch {
	case o == b:
		// Only they changed it.
		return set(od, key, t)
	case t == b:
		return nil // only we changed it
	}
	// Both changed it differently.
	if proseFields[key] {
		res.Conflicts = append(res.Conflicts, Conflict{Field: key, Ours: o, Theirs: t, Base: b})
		return nil
	}
	if key != ticket.FieldUpdatedBy {
		res.Contested = append(res.Contested, key)
	}
	if theirsIsNewer {
		res.Notes = append(res.Notes, fmt.Sprintf("%s: took the newer side (%q over %q)", key, t, o))
		return set(od, key, t)
	}
	res.Notes = append(res.Notes, fmt.Sprintf("%s: kept the newer side (%q over %q)", key, o, t))
	return nil
}

func mergeOpaque(key string, bd, od, td *ticket.Doc, res *Result) error {
	// Compared as written, since jaira does not know the value's shape. A
	// change on one side wins; a change on both is a conflict, because jaira
	// has no basis to choose between two values it never interprets.
	b, o, t := bd.Entry(key), od.Entry(key), td.Entry(key)
	if o == t || t == b {
		return nil
	}
	if o == b {
		if err := od.SetEntry(key, t); err != nil {
			res.Conflicts = append(res.Conflicts, Conflict{Field: key, Ours: o, Theirs: t, Base: b})
		}
		return nil
	}
	res.Conflicts = append(res.Conflicts, Conflict{Field: key, Ours: o, Theirs: t, Base: b})
	return nil
}

// ParkedEntry reports whether theirs, parked in d for key, is mergeOpaque's: the
// whole entry and not its value. ticket.Doc.SetEntry takes it.
func ParkedEntry(d *ticket.Doc, key, theirs string) bool {
	if key == ticket.FieldExternal || key == ticket.FieldApproved || listFields[key] || isCollection(key, d) {
		return true
	}
	// Plain text is no YAML mapping, and asked for a key it fails like a list does.
	if !strings.HasPrefix(theirs, key+":") {
		return false
	}
	t, err := ticket.ParseDoc([]byte("---\n" + theirs + "\n---\n"))
	return err == nil && isCollection(key, t)
}

func mergeList(key string, bd, od, td *ticket.Doc, res *Result) error {
	o, _ := od.List(key)
	t, _ := td.List(key)
	b, _ := bd.List(key)

	// Changed on one side only: that side's list is the answer, removals
	// included.
	switch {
	case equal(o, t), equal(t, b):
		return nil
	case equal(o, b):
		if td.Entry(key) == "" {
			return od.Remove(key)
		}
		return od.SetList(key, t)
	}

	// Changed on both: union, so a concurrent addition is never silently
	// discarded. What only one side removed comes back with that, and is
	// reported.
	removedByUs := diff(b, o)
	removedByThem := diff(b, t)

	set := map[string]bool{}
	for _, v := range append(append([]string{}, o...), t...) {
		set[v] = true
	}
	for _, v := range removedByUs {
		if !contains(t, v) || contains(removedByThem, v) {
			delete(set, v)
		}
	}
	for _, v := range removedByThem {
		if !contains(o, v) || contains(removedByUs, v) {
			delete(set, v)
		}
	}

	out := make([]string, 0, len(set))
	for v := range set {
		out = append(out, v)
	}
	sort.Strings(out)
	for _, v := range append(removedByUs, removedByThem...) {
		if set[v] {
			res.Contested = append(res.Contested, key)
			break
		}
	}

	if equal(out, o) {
		return nil
	}
	if added := diff(o, out); len(added) > 0 {
		res.Notes = append(res.Notes, fmt.Sprintf("%s: unioned, adding %s", key, strings.Join(added, ", ")))
	}
	return od.SetList(key, out)
}

// mergeApproved merges the approvals a requires-approval gate reads. Unlike
// mergeList it honours a removal made on one side alone: a send-back takes
// an approval off, and the union would bring it back on the next merge,
// letting a ticket into a lane whose approval was withdrawn. An entry
// either side added stays, so a person's approval made on the other side is
// never lost. Merged as a scalar, one side's list would win whole.
func mergeApproved(bd, od, td *ticket.Doc, theirsIsNewer bool) error {
	o, _ := od.List(ticket.FieldApproved)
	t, _ := td.List(ticket.FieldApproved)
	b, _ := bd.List(ticket.FieldApproved)
	// The newer side first: where both approved the same lane, one approval
	// per lane stands, as ticket.WithApproval keeps it, and it is the newer.
	first, second := o, t
	if theirsIsNewer {
		first, second = t, o
	}
	out := []string{}
	for _, v := range append(append([]string{}, first...), second...) {
		if contains(out, v) || contains(b, v) && (!contains(o, v) || !contains(t, v)) {
			continue
		}
		if l := ticket.ApprovalLane(v); l != "" && slices.ContainsFunc(out, func(x string) bool { return ticket.ApprovalLane(x) == l }) {
			continue
		}
		out = append(out, v)
	}
	if equal(out, o) {
		return nil
	}
	if len(out) == 0 {
		return od.Remove(ticket.FieldApproved)
	}
	return od.SetList(ticket.FieldApproved, out)
}

// mergeStatus resolves a lane collision by progress rather than by recency.
//
// Reverting forward progress is a worse failure than keeping a slightly
// optimistic lane: if one side moved a ticket to review and another moved it back
// to todo, silently discarding the review would lose real work.
func mergeStatus(bd, od, td *ticket.Doc, lanes *lane.Set, res *Result) error {
	b, o, t := scalarOf(bd, ticket.FieldStatus), scalarOf(od, ticket.FieldStatus), scalarOf(td, ticket.FieldStatus)
	if o == t {
		return nil
	}
	if o == b {
		return set(od, ticket.FieldStatus, t)
	}
	if t == b {
		return nil
	}
	res.Contested = append(res.Contested, ticket.FieldStatus)
	po, pt := lanes.Precedence(o), lanes.Precedence(t)
	if pt > po {
		res.Notes = append(res.Notes, fmt.Sprintf("status: %q is further along than %q", t, o))
		return set(od, ticket.FieldStatus, t)
	}
	res.Notes = append(res.Notes, fmt.Sprintf("status: kept %q, which is at least as far along as %q", o, t))
	return nil
}

func set(d *ticket.Doc, key, val string) error {
	if val == "" {
		// Writing an empty scalar is preferable to deleting the key: a missing
		// field and an empty field mean different things to the gates.
		return d.SetScalar(key, "")
	}
	return d.SetScalar(key, val)
}

func diff(from, to []string) []string {
	in := map[string]bool{}
	for _, v := range to {
		in[v] = true
	}
	var out []string
	for _, v := range from {
		if !in[v] {
			out = append(out, v)
		}
	}
	return out
}

func contains(xs []string, v string) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// RenderConflicts describes what a human needs to resolve, scoped to the fields
// that actually clashed rather than dumping the whole file.
func RenderConflicts(cs []Conflict) string {
	var b strings.Builder
	for _, c := range cs {
		fmt.Fprintf(&b, "field %s changed on both sides:\n", c.Field)
		fmt.Fprintf(&b, "  ours:   %s\n", oneLine(c.Ours))
		fmt.Fprintf(&b, "  theirs: %s\n", oneLine(c.Theirs))
		if c.Base != "" {
			fmt.Fprintf(&b, "  was:    %s\n", oneLine(c.Base))
		}
	}
	return b.String()
}

func oneLine(s string) string {
	s = strings.ReplaceAll(strings.TrimSpace(s), "\n", " ⏎ ")
	if len(s) > 120 {
		s = s[:119] + "…"
	}
	if s == "" {
		return "(empty)"
	}
	return s
}
