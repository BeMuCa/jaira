package refsync

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/journal"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/merge"
	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/ticket"
)

// What Lift did with a ticket file, or on a dry run would do.
const (
	LiftMerged  = "merged"  // the ref took over what only the file had
	LiftCreated = "created" // the file is the ticket's first state on a ref
	LiftOff     = "off"     // the ticket left the board, Why says how; nothing was done
	LiftLeft    = "left"    // nothing could be done, Why says why
)

// Lifted is one ticket file whose content its ref never had.
type Lifted struct {
	ID     string `json:"id"`
	Path   string `json:"path"`
	Action string `json:"action"`
	// Kept is the copy of the file made before the merge.
	Kept string `json:"kept,omitempty"`
	// Beside are the fields file and ref had both changed. One value stands on the
	// ticket, the other in a note on it.
	Beside []string `json:"beside,omitempty"`
	Why    string   `json:"why,omitempty"`
}

// Lift brings what only the ticket files of trees hold onto the tickets' refs. The
// trees are the checkouts of this clone: each has files of its own. A file is only
// read. It is part of the ref's history afterwards, so whoever meets it next - Lift
// again, an export, the CI - finds a mere copy.
//
// The remote is asked first: what its ref says, and whether a ticket without one was
// taken off it, cannot be known without. A dry run takes what this clone saw last.
func (y *Syncer) Lift(trees []string, dry bool) ([]Lifted, error) {
	if y == nil || y.Store == nil || y.Usable() != nil {
		return nil, nil
	}
	if err := y.adopted(); err != nil {
		return nil, err
	}
	if !dry {
		if err := y.fetch(); err != nil {
			return nil, err
		}
	}
	states, err := y.Repo.States()
	if err != nil {
		return nil, err
	}
	l := lifting{Syncer: y, dry: dry, filed: map[string]string{}, off: map[string]bool{}}
	hashes := map[string]string{}
	for id, s := range states {
		hashes[id] = s.Newest()
	}
	for _, root := range trees {
		if !ticket.HasBoard(root) {
			continue
		}
		o := y
		if root != y.Store.Root {
			o = y.inTree(root)
		}
		l.trees = append(l.trees, o)
		for id, at := range o.Store.FiledAwayIDs() {
			l.filed[id] = at
		}
	}
	var out []Lifted
	var errs []error
	done := map[string]bool{} // the worktrees mostly hold the same files
	for _, o := range l.trees {
		paths, err := o.Store.Paths()
		if err != nil {
			errs = append(errs, err)
			continue
		}
		files := map[string][]byte{}
		var ids []string
		for _, p := range paths {
			id := ticket.IDFromFilename(filepath.Base(p))
			if id == "" {
				continue
			}
			raw, err := os.ReadFile(p)
			if err == nil {
				err = ticket.InBoard(o.Store.Root, p)
			}
			if err != nil {
				errs = append(errs, err)
				continue
			}
			files[p] = raw
			if hashes[id] != "" && !slices.Contains(ids, id) {
				ids = append(ids, id)
			}
		}
		newest, err := y.Repo.ReadMany(ids, hashes)
		if err != nil {
			return out, err
		}
		for _, p := range paths {
			raw, ok := files[p]
			id := ticket.IDFromFilename(filepath.Base(p))
			key := id + string(toLF(raw))
			if !ok || done[key] || newest[id] != nil && sameText(newest[id], raw) {
				continue
			}
			done[key] = true
			got, err := l.file(o, id, p, raw)
			if err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", p, err))
			} else if got != nil {
				got.ID, got.Path = id, p
				out = append(out, *got)
			}
		}
	}
	return out, errors.Join(errs...)
}

type lifting struct {
	*Syncer
	dry   bool
	trees []*Syncer
	filed map[string]string // the tickets filed away in any of the trees, and where
	// off are the handles the journal saw leave the board, read once.
	off     map[string]bool
	offRead bool
	// branchesAsked says that the remote's branches were asked for, and what came of it.
	branchesAsked bool
	branchErr     error
}

// file lifts one file, nil when the ref has all of it.
func (l *lifting) file(o *Syncer, id, path string, raw []byte) (*Lifted, error) {
	content := toLF(raw)
	if ticketOf(id, content) == nil {
		return &Lifted{Action: LiftLeft, Why: "it cannot be read as this ticket"}, nil
	}
	for range rebaseAttempts {
		got, err := l.once(o, id, path, raw, content)
		if !errors.Is(err, ticket.ErrMoved) {
			return got, err
		}
	}
	return nil, ticket.ErrMoved
}

func (l *lifting) once(o *Syncer, id, path string, raw, content []byte) (*Lifted, error) {
	if !l.dry {
		unlock, err := l.lockTicket(id)
		if err != nil {
			return nil, err
		}
		defer unlock()
	}
	refs, err := l.Repo.Local(id)
	if err != nil {
		return nil, err
	}
	tip := refs.Newest()
	if refs.Gone() || tip == "" || l.Repo.IsDeletion(tip) {
		why, err := l.takenOff(id, refs)
		if err != nil || why != "" {
			return &Lifted{Action: LiftOff, Why: why}, err
		}
		if !l.dry {
			l.judged.Store(id, judgement{refs.Confirmed, refs})
			err = l.recordRef(id, content)
		}
		return &Lifted{Action: LiftCreated}, err
	}
	if l.Repo.HadAt(tip, content) || len(content) != len(raw) && l.Repo.HadAt(tip, raw) {
		return nil, nil
	}
	lease := refs.Confirmed
	for _, tree := range []*Syncer{l.Syncer, o} {
		e, waits := tree.Box.Pending(id)
		if waits && (e.Op == outbox.OpDelete || !l.Repo.HadAt(tip, []byte(e.Content))) {
			// Whoever queued it knew nothing of the local refs. What becomes of it
			// is up to the send.
			return &Lifted{Action: LiftLeft, Why: "a write made here has not been sent; run 'jaira fetch', then 'jaira update' again"}, nil
		}
		if waits && tree == l.Syncer {
			lease = e.Lease
		}
	}
	ref, err := l.Repo.ReadAt(id, tip)
	if err != nil {
		return nil, err
	}
	if ticketOf(id, ref) == nil {
		return &Lifted{Action: LiftLeft, Why: "its ref does not hold a ticket"}, nil
	}
	rel, err := filepath.Rel(o.Store.Root, path)
	if err != nil {
		return nil, err
	}
	head := toLF((&gitref.Repo{Dir: o.Store.Root}).AtHead(filepath.ToSlash(rel)))
	base, sure, err := l.ancestor(id, tip, content, head)
	if err != nil {
		return nil, err
	}
	merged, beside, err := l.bring(id, o.Store.Root, base, sure, ref, content)
	if err != nil || merged == nil {
		return nil, err
	}
	out := &Lifted{Action: LiftMerged, Beside: beside}
	if l.dry {
		return out, nil
	}
	if out.Kept, err = l.Box.Keep(id, raw); err != nil {
		return nil, err
	}
	was, err := l.Repo.Beside(id, content)
	if err != nil {
		return nil, err
	}
	l.judged.Store(id, judgement{lease, refs})
	return out, l.recordRef(id, merged, was)
}

// ancestor is the state of the ref a file was made from, nil when there is none. head
// is the file as committed where it lies.
//
// A change made by hand leaves the stamp of the state it was made in. Otherwise it is,
// of the states written no later than the file, the one that differs least. The newest
// of them would be wrong: where a teammate wrote and whoever wrote the file did not
// know yet, the file would look like the one that took their write back. Of two as
// near the older one is taken for the same reason: too old a base only means that a
// change is taken for one both made, and nothing is lost then. sure is false for a state
// found by likeness.
func (l *lifting) ancestor(id, tip string, file, head []byte) (best []byte, sure bool, err error) {
	chains, err := l.Repo.Chains(map[string]string{id: tip}, nil)
	if err != nil {
		return nil, false, err
	}
	of := ticketOf(id, file)
	least := 0
	for _, state := range chains[id] {
		t := ticketOf(id, state)
		if t == nil || t.UpdatedAt.After(of.UpdatedAt) {
			continue
		}
		if sameText(state, head) {
			best = nil // the file was in this state, so it was made from it or a later one
		}
		same := t.UpdatedAt.Equal(of.UpdatedAt)
		if sure && !same && best != nil {
			continue
		}
		if d := apart(t.Doc(), of.Doc()); best == nil || same && !sure || d < least {
			best, least, sure = state, d, same
		}
	}
	return best, sure, nil
}

// apart is how far two states of a ticket are from each other. A checklist item both
// have, ticked in one, counts less than one only one of them has: otherwise the state
// before the item was there would seem the nearer one. A field with another value counts
// as much as one that is missing: that both have some value says nothing.
func apart(a, b *ticket.Doc) (n int) {
	parts := func(d *ticket.Doc) (items map[string]string, lines map[string]int) {
		items, lines = map[string]string{}, map[string]int{}
		for _, l := range strings.Split(d.Body(), "\n") {
			if text, _ := merge.ItemOf(l); text != "" {
				items[text] = l
			} else {
				lines[l]++
			}
		}
		return items, lines
	}
	for _, k := range slices.Compact(slices.Sorted(slices.Values(append(a.Keys(), b.Keys()...)))) {
		// Every write changes the stamp.
		if k != ticket.FieldUpdatedAt && k != ticket.FieldUpdatedBy && a.Entry(k) != b.Entry(k) {
			n++
		}
	}
	an, al := parts(a)
	bn, bl := parts(b)
	for k, v := range an {
		if w, ok := bn[k]; !ok {
			n += 2
		} else if v != w {
			n++
		}
	}
	for k := range bn {
		if _, ok := an[k]; !ok {
			n += 2
		}
	}
	for l, c := range al {
		n += 2 * max(c-bl[l], bl[l]-c)
	}
	for l, c := range bl {
		if al[l] == 0 {
			n += 2 * c
		}
	}
	return n
}

// bring merges a file into the ref's state. beside names what both had changed: one
// value stands, and a note carries the other. nil when the ref has it all.
func (l *lifting) bring(id, root string, base []byte, sure bool, ref, file []byte) (merged []byte, beside []string, err error) {
	t := ticketOf(id, ref)
	lanes, err := lane.LoadBoard(l.Store.Root, t.Board)
	if err != nil {
		lanes = &lane.Set{}
	}
	res, err := merge.Merge(base, ref, file, lanes)
	if err != nil {
		return nil, nil, err
	}
	var docs [4]*ticket.Doc
	for i, b := range [][]byte{base, ref, file, res.Merged} {
		if b == nil {
			continue
		}
		if docs[i], err = ticket.ParseDoc(b); err != nil {
			return nil, nil, err
		}
	}
	bd, rd, fd, d := docs[0], docs[1], docs[2], docs[3]
	put := func(key string, from *ticket.Doc) error {
		if e := from.Entry(key); e != "" {
			return d.SetEntry(key, e)
		}
		return d.Remove(key)
	}
	// What a merge by git left open is one thing, a list and a key per field, and
	// stands as one side has it. The merge above opened conflicts of its own; for
	// those the note below has the value, or the file of a second worktree would write
	// over it.
	open := rd
	if parked(rd) == parked(bd) {
		open = fd
	}
	for _, key := range slices.Concat(d.Keys(), open.Keys()) {
		if isParked(key) {
			if err := put(key, open); err != nil {
				return nil, nil, err
			}
		}
	}
	if l.filed[id] != "" {
		// It is off the board, and no file left behind puts it back.
		if err := put(ticket.FieldStatus, rd); err != nil {
			return nil, nil, err
		}
	}
	// Whatever a side had changed and the result does not say goes into the note. A
	// base found by likeness may be too new: that the ref is as it was there is then no
	// proof that the file knew it.
	var lines []string
	for _, key := range slices.Compact(slices.Sorted(slices.Values(append(rd.Keys(), fd.Keys()...)))) {
		if key == ticket.FieldUpdatedAt || key == ticket.FieldUpdatedBy || key == merge.FieldConflicts {
			continue
		}
		for _, side := range []struct {
			name string
			doc  *ticket.Doc
			sure bool
		}{{"file", fd, true}, {"ref", rd, sure}} {
			if lacks(key, side.doc, d, bd, side.sure) {
				e := strings.TrimRight(side.doc.Entry(key), "\n")
				if e == "" {
					e = key + ": (taken out)"
				}
				lines = append(lines, "in the "+side.name+":")
				lines = append(lines, strings.Split(e, "\n")...)
				if !slices.Contains(beside, key) {
					beside = append(beside, key)
				}
			}
		}
	}
	// A comment belongs to no field, and the merge keeps the ref's.
	var remarks []string
	for _, r := range strings.Split(fd.Frontmatter(), "\n") {
		if strings.HasPrefix(strings.TrimSpace(r), "#") && !slices.Contains(slices.Concat(lines, strings.Split(d.Frontmatter()+"\n"+frontmatter(bd), "\n")), r) {
			remarks = append(remarks, r)
		}
	}
	if len(remarks) > 0 {
		beside = append(beside, "comments")
		lines = append(append(lines, "in the file:"), remarks...)
	}
	bodyBase := ""
	if bd != nil {
		bodyBase = bd.Body()
	}
	body, lost := merge.Body(bodyBase, rd.Body(), fd.Body())
	d.SetBody(body)
	if len(lost) > 0 {
		lines = append(append(lines, "in the text of the file:"), lost...)
	}
	var gone []string
	if !sure {
		gone = merge.Gone(rd.Body(), body)
	}
	if len(gone) > 0 {
		lines = append(append(lines, "in the text of the ref:"), gone...)
	}
	if len(lost)+len(gone) > 0 {
		beside = append(beside, "text")
	}
	for _, key := range []string{ticket.FieldUpdatedAt, ticket.FieldUpdatedBy} {
		if err := put(key, rd); err != nil {
			return nil, nil, err
		}
	}
	if len(lines) == 0 && string(d.Bytes()) == string(ref) {
		return nil, nil, nil
	}
	if len(lines) > 0 {
		// Quoted, so that no line of it is a heading or an item of this ticket.
		note := "jaira update merged the ticket file of the checkout " + filepath.Base(root) +
			" into this ticket. Both had changed the same thing; what does not stand above any more:\n  > " +
			strings.Join(lines, "\n  > ")
		if err := ticket.AppendNote(d, note, time.Now(), l.Actor); err != nil {
			return nil, nil, err
		}
	}
	if err := ticket.Touch(d, time.Now()); err != nil {
		return nil, nil, err
	}
	if err := ticket.TouchBy(d, l.Actor); err != nil {
		return nil, nil, err
	}
	return d.Bytes(), beside, nil
}

// isParked says that a key holds what a merge by git could not decide.
func isParked(key string) bool {
	return key == merge.FieldConflicts || strings.HasPrefix(key, "conflict-theirs-")
}

func parked(d *ticket.Doc) string {
	var b strings.Builder
	if d != nil {
		for _, key := range slices.Sorted(slices.Values(d.Keys())) {
			if isParked(key) {
				b.WriteString(d.Entry(key) + "\n")
			}
		}
	}
	return b.String()
}

func frontmatter(d *ticket.Doc) string {
	if d == nil {
		return ""
	}
	return d.Frontmatter()
}

// lacks reports whether side had changed what is under key, and merged does not say
// the same. sure is false when side being as base is does not prove that the other
// side knew it. base may be nil.
func lacks(key string, side, merged, base *ticket.Doc, sure bool) bool {
	entry := func(d *ticket.Doc) string {
		if d == nil {
			return ""
		}
		return strings.TrimRight(d.Entry(key), "\n")
	}
	blank := func(d *ticket.Doc) bool {
		if d == nil || entry(d) == "" {
			return true
		}
		if v, _, err := d.Scalar(key); err == nil {
			return v == ""
		}
		v, err := d.List(key)
		return err == nil && len(v) == 0
	}
	e := entry(side)
	if e == entry(merged) || sure && e == entry(base) || blank(side) && (blank(merged) || blank(base)) {
		return false
	}
	// Of two lists the merge has what either added, and that takes nothing away. Only
	// an item that is gone, or is back, does. One that is not plain text is not looked
	// into.
	list := func(d *ticket.Doc) ([]string, bool) {
		if d == nil {
			return nil, true
		}
		v, err := d.List(key)
		return v, err == nil && !strings.ContainsAny(entry(d), "#{") && !strings.Contains(strings.TrimPrefix(entry(d), key+":"), ": ")
	}
	is, ok := list(side)
	now, ok2 := list(merged)
	was, ok3 := list(base)
	if !ok || !ok2 || !ok3 {
		return true
	}
	return slices.ContainsFunc(is, func(i string) bool { return !slices.Contains(now, i) }) ||
		slices.ContainsFunc(was, func(i string) bool { return !slices.Contains(is, i) && slices.Contains(now, i) })
}

// takenOff says why a ticket without a ref must not get one: something shows that it
// left the board. "" when nothing does.
func (l *lifting) takenOff(id string, refs gitref.Local) (string, error) {
	const gone = "it was taken off its ref"
	if at := l.filed[id]; at != "" {
		return "filed away: " + at, nil
	}
	if refs != (gitref.Local{}) {
		return gone, nil // deleted here, or on the remote with a change waiting here
	}
	for _, o := range l.trees {
		if _, seen := o.loadSeen()[id]; seen || o.Box.Refused(id) != "" {
			return gone, nil
		}
		if e, waits := o.Box.Pending(id); waits && e.Op == outbox.OpDelete {
			return gone, nil
		}
	}
	if !l.offRead {
		j, err := journal.In(l.Store, l.RepoState())
		if err != nil {
			return "", err
		}
		entries, err := j.All()
		if err != nil {
			return "", err
		}
		for _, e := range entries {
			if e.To == journal.OffBoard {
				for _, h := range e.Tickets {
					l.off[h] = true
				}
			}
		}
		l.offRead = true
	}
	if l.off[ticket.Handle(id)] {
		return gone, nil
	}
	if why, err := l.Repo.TakenOff(id); err != nil || why != "" || l.dry {
		return why, err
	}
	// Nothing here says so, but the branches here may be old.
	if !l.branchesAsked {
		l.branchesAsked, l.branchErr = true, l.Repo.FetchBranches()
	}
	if l.branchErr != nil {
		// Not as ErrOffline: that says of Lift that it looked at nothing.
		return "", fmt.Errorf("whether it left the board is not known, the remote's branches could not be fetched: %v", l.branchErr)
	}
	return l.Repo.TakenOff(id)
}
