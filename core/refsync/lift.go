package refsync

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/journal"
	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/ticket"
)

// What Lift did with a ticket file, or on a dry run would do.
const (
	LiftTaken   = "taken"   // the ref stood where the file was made from, and is the file now, with a note
	LiftNoted   = "noted"   // the ref stands, a note on the ticket has the difference
	LiftCreated = "created" // the file is the ticket's first state on a ref
	LiftOff     = "off"     // the ticket left the board, Why says how; nothing was done
	LiftLeft    = "left"    // nothing could be done, Why says why
)

// Lifted is one ticket file whose content its ref never had.
type Lifted struct {
	ID     string `json:"id"`
	Path   string `json:"path"`
	Action string `json:"action"`
	// Kept is the copy of the file, made before the ref is written.
	Kept string `json:"kept,omitempty"`
	Why  string `json:"why,omitempty"`
}

// Lift brings what only the ticket files of trees hold onto the tickets' refs. States
// are compared whole and never mixed: a file is taken over when its ref still stands
// where the file was made from, else the ref stands. A note has the difference either way. The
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
	l := lifting{Syncer: y, dry: dry, filed: map[string]string{}, off: map[string]bool{}, ahead: map[string][]byte{}}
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
	type found struct {
		tree     *Syncer
		id, path string
		raw      []byte
		at       time.Time
	}
	var all []found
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
			return nil, err
		}
		for _, p := range paths {
			raw, ok := files[p]
			id := ticket.IDFromFilename(filepath.Base(p))
			key := id + string(toLF(raw))
			if !ok || done[key] || newest[id] != nil && sameText(newest[id], raw) {
				continue
			}
			done[key] = true
			f := found{o, id, p, raw, time.Time{}}
			if t := ticketOf(id, toLF(raw)); t != nil {
				f.at = t.UpdatedAt
			}
			all = append(all, f)
		}
	}
	// The newest first: a ticket without a ref gets its newest file.
	slices.SortStableFunc(all, func(a, b found) int { return b.at.Compare(a.at) })
	var out []Lifted
	for _, f := range all {
		got, err := l.file(f.tree, f.id, f.path, f.raw)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", f.path, err))
		} else if got != nil {
			got.ID, got.Path = f.id, f.path
			out = append(out, *got)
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
	// ahead is where a dry run would have brought a ticket by now.
	ahead map[string][]byte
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
	ahead, foreseen := l.ahead[id]
	none := refs.Gone() || tip == "" || l.Repo.IsDeletion(tip)
	if none && !foreseen {
		why, err := l.takenOff(id, refs)
		if err != nil || why != "" {
			return &Lifted{Action: LiftOff, Why: why}, err
		}
		if l.dry {
			l.ahead[id] = content
		} else {
			l.judged.Store(id, approval{lease: refs.Confirmed, refs: refs, newest: true})
			err = l.recordRef(id, content)
		}
		return &Lifted{Action: LiftCreated}, err
	}
	ref, lease := ahead, refs.Confirmed
	if !none {
		if l.had(tip, raw, content) {
			return nil, nil
		}
		for _, tree := range []*Syncer{l.Syncer, o} {
			e, waits := tree.Box.Pending(id)
			if waits && (e.Op == outbox.OpDelete || !l.Repo.HadAt(tip, []byte(e.Content))) {
				// Whoever queued it knew nothing of the local refs. What becomes of it
				// is up to the send, or to a person where both sides changed a field.
				if len(e.Held()) > 0 {
					return &Lifted{Action: LiftLeft, Why: "a write made here is held on a conflict; run 'jaira resolve " + ticket.Handle(id) + "', then 'jaira update' again"}, nil
				}
				return &Lifted{Action: LiftLeft, Why: "a write made here has not been sent; run 'jaira fetch', then 'jaira update' again"}, nil
			}
			if waits && tree == l.Syncer {
				lease = e.Lease
			}
		}
		if !foreseen {
			if ref, err = l.Repo.ReadAt(id, tip); err != nil {
				return nil, err
			}
		}
	}
	if ticketOf(id, ref) == nil {
		return &Lifted{Action: LiftLeft, Why: "its ref does not hold a ticket"}, nil
	}
	takes, err := l.takes(o, id, path, ref, content)
	if err != nil {
		return nil, err
	}
	out, was := &Lifted{Action: LiftTaken}, ref
	if !takes {
		out.Action, was = LiftNoted, withoutNotes(ref, content)
	}
	if stampless(spaced(was)) == stampless(spaced(content)) {
		return nil, nil
	}
	if !l.dry {
		if out.Kept, err = l.Box.Keep(id, raw); err != nil {
			return nil, err
		}
	}
	now, err := noted(ref, content, takes, filepath.Base(o.Store.Root), out.Kept, l.Actor)
	if err != nil {
		return nil, err
	}
	if l.dry {
		l.ahead[id] = now
		return out, nil
	}
	beside, err := l.Repo.Beside(id, content)
	if err != nil {
		return nil, err
	}
	l.judged.Store(id, approval{lease: lease, refs: refs, file: ref, newest: true})
	return out, l.recordRef(id, now, beside)
}

// had reports whether the ref has or had a file, line endings and the newlines at its end
// aside. A state ends in one of them, or in two while the ticket has no note.
func (l *lifting) had(tip string, raw, content []byte) bool {
	text := strings.TrimRight(string(content), "\n")
	return l.Repo.HadAt(tip, content) || len(content) != len(raw) && l.Repo.HadAt(tip, raw) ||
		l.Repo.HadAt(tip, []byte(text+"\n")) || l.Repo.HadAt(tip, []byte(text+"\n\n"))
}

// takes reports whether file was surely made from the state its ref is in: that state is
// the one committed where the file lies, and the file was not written before it. The
// stamps prove nothing: a change by hand leaves them, and so do two of them, and a state
// made of two has the stamp of one.
func (l *lifting) takes(o *Syncer, id, path string, ref, file []byte) (bool, error) {
	r, f := ticketOf(id, ref), ticketOf(id, file)
	if l.filed[id] != "" && r.Status != f.Status {
		return false, nil // it is off the board, and no file left behind puts it back
	}
	rel, err := filepath.Rel(o.Store.Root, path)
	if err != nil {
		return false, err
	}
	head := (&gitref.Repo{Dir: o.Store.Root}).AtHead(filepath.ToSlash(rel))
	return sameText(ref, head) && !f.UpdatedAt.Before(r.UpdatedAt), nil
}

const notedHead = "jaira update found a ticket file in the checkout "

// noted is ref, or file where that is taken over, with a note that shows how the two
// differ. So nothing update does to a ticket goes without a word, whatever it took for
// the newer side.
func noted(ref, file []byte, taken bool, checkout, kept, actor string) ([]byte, error) {
	now, was, is := file, ref, file
	head := " and took it over.\n"
	legend := "  '-' is what stood here before, '+' came with the file:"
	if !taken {
		now, was, is = ref, withoutNotes(ref, file), spaced(file)
		head = " that says something else, and left this ticket as it is.\n"
		legend = "  '-' is only here, '+' only in the file; notes like this one that only stand here are left out:"
	}
	diff, err := gitrepo.TextDiff("ticket.md", was, is)
	if err != nil {
		return nil, err
	}
	if at := strings.Index(diff, "\n@@"); at >= 0 {
		diff = diff[at+1:]
	}
	diff = strings.ReplaceAll(diff, "\r", "\n") // AppendNote would, and leave the rest unquoted
	// Quoted, so that no line of it is a heading, an item or a note of this ticket.
	lines := strings.Split(notedHead+checkout+head+"  A copy of the file: "+kept+"\n"+legend+"\n  > "+
		strings.ReplaceAll(strings.TrimRight(diff, "\n"), "\n", "\n  > "), "\n")
	for i, l := range lines {
		lines[i] = ticket.HideHomeIn(l) // the ticket is public
	}
	d, err := ticket.ParseDoc(now)
	if err != nil {
		return nil, err
	}
	if err := errors.Join(ticket.AppendNote(d, strings.Join(lines, "\n"), time.Now(), actor),
		ticket.Touch(d, time.Now()), ticket.TouchBy(d, actor)); err != nil {
		return nil, err
	}
	return d.Bytes(), nil
}

// ownNote is a note as noted writes it, and nothing somebody typed below it.
var ownNote = regexp.MustCompile(`(?m)^- \*\*.*\*\* — ` + notedHead + `.*\n  A copy of the file: .*\n  '-' .*\n(?:  >.*(?:\n|\z))+`)

// withoutNotes is ref, spaced, without the notes of noted that file does not have. They
// are no difference to show: each note would have all those before it, and double the
// ticket. Of file nothing is left out: what looks like such a note there and is none the
// ref has was changed by somebody.
func withoutNotes(ref, file []byte) []byte {
	has := string(spaced(file))
	return []byte(ownNote.ReplaceAllStringFunc(string(spaced(ref)), func(n string) string {
		if strings.Contains(has, n) {
			return n
		}
		return ""
	}))
}

var spacer = regexp.MustCompile(`(?m)^- \*\*0001-01-01 00:00 · jaira\*\* — spacer\n`)

// spaced is a state with the blank lines AppendNote leaves behind, so that two which
// differ in no more come out the same.
func spaced(content []byte) []byte {
	d, err := ticket.ParseDoc(content)
	if err != nil || ticket.AppendNote(d, "spacer", time.Time{}, "jaira") != nil {
		return content
	}
	d.SetBody(spacer.ReplaceAllString(d.Body(), ""))
	return d.Bytes()
}

// stampless is a state without who wrote it last and when.
func stampless(content []byte) string {
	d, err := ticket.ParseDoc(content)
	if err == nil {
		err = errors.Join(d.Remove(ticket.FieldUpdatedAt), d.Remove(ticket.FieldUpdatedBy))
	}
	if err != nil {
		return string(content)
	}
	return d.String()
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
		l.branchesAsked, l.branchErr = true, l.Repo.FetchBranches(context.Background(), l.Repo.RemoteName())
	}
	if l.branchErr != nil {
		// Not as ErrOffline: that says of Lift that it looked at nothing.
		return "", fmt.Errorf("whether it left the board is not known, the remote's branches could not be fetched: %v", l.branchErr)
	}
	return l.Repo.TakenOff(id)
}
