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
	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/journal"
	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/ticket"
)

// What Lift did with a ticket file, or on a dry run would do.
const (
	LiftTaken   = "taken"   // the ref stood where the file was made from, and is the file now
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
// where the file was made from; else the ref stands, and a note has the difference. The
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
	l := lifting{Syncer: y, dry: dry, filed: map[string]string{}, off: map[string]bool{}, made: map[string]bool{}}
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
	made    map[string]bool // the tickets a dry run would have put on a ref by now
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
		if l.made[id] {
			return &Lifted{Action: LiftNoted}, nil
		}
		if l.dry {
			l.made[id] = true
		} else {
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
	if stampless(content) == stampless(ref) {
		return nil, nil
	}
	takes, err := l.takes(o, id, path, tip, ref, content)
	if err != nil {
		return nil, err
	}
	out := &Lifted{Action: LiftNoted}
	if takes {
		out.Action = LiftTaken
	}
	if l.dry {
		return out, nil
	}
	if out.Kept, err = l.Box.Keep(id, raw); err != nil {
		return nil, err
	}
	now := content
	if !takes {
		if now, err = noted(ref, content, filepath.Base(o.Store.Root), out.Kept, l.Actor); err != nil {
			return nil, err
		}
	}
	if now, err = stamped(now, l.Actor); err != nil {
		return nil, err
	}
	was, err := l.Repo.Beside(id, content)
	if err != nil {
		return nil, err
	}
	l.judged.Store(id, judgement{lease, refs})
	return out, l.recordRef(id, now, was)
}

// takes reports whether file was surely made from the state its ref is in, ref at tip.
// Either git says so: that state is the one committed where the file lies, and the
// file was written later. Or the file has its stamp, as after a change by hand, and no
// other state of the ref has it too. A state made of two has the stamp of one of them.
func (l *lifting) takes(o *Syncer, id, path, tip string, ref, file []byte) (bool, error) {
	r, f := ticketOf(id, ref), ticketOf(id, file)
	if l.filed[id] != "" && r.Status != f.Status {
		return false, nil // it is off the board, and no file left behind puts it back
	}
	rel, err := filepath.Rel(o.Store.Root, path)
	if err != nil {
		return false, err
	}
	if head := (&gitref.Repo{Dir: o.Store.Root}).AtHead(filepath.ToSlash(rel)); sameText(ref, head) && !f.UpdatedAt.Before(r.UpdatedAt) {
		return true, nil
	}
	if !f.UpdatedAt.Equal(r.UpdatedAt) || f.UpdatedBy != r.UpdatedBy {
		return false, nil
	}
	if merged, err := l.Repo.IsMerge(tip); err != nil || merged {
		return false, err
	}
	chains, err := l.Repo.Chains(map[string]string{id: tip}, nil)
	if err != nil {
		return false, err
	}
	same := 0
	for _, state := range chains[id] {
		if t := ticketOf(id, state); t == nil || t.UpdatedAt.Equal(f.UpdatedAt) {
			same++
		}
	}
	return same == 1, nil
}

const notedHead = "jaira update found a ticket file in the checkout "

// noted is ref with a note that shows how file differs from it.
func noted(ref, file []byte, checkout, kept, actor string) ([]byte, error) {
	d, err := ticket.ParseDoc(ref)
	if err != nil {
		return nil, err
	}
	// What this wrote for another file is no difference to show: each note would have
	// all those before it, and double the ticket.
	was := string(ref)
	for _, n := range ticket.Notes(d.Body()) {
		if strings.HasPrefix(n.Text, notedHead) && !strings.Contains(string(file), n.Raw) {
			was = strings.Replace(was, n.Raw+"\n", "", 1)
		}
	}
	diff, err := gitrepo.TextDiff("ticket.md", []byte(was), file)
	if err != nil {
		return nil, err
	}
	if at := strings.Index(diff, "\n@@"); at >= 0 {
		diff = diff[at+1:]
	}
	// Quoted, so that no line of it is a heading, an item or a note of this ticket.
	note := notedHead + checkout + " that says something else, and left this ticket as it is.\n" +
		"  A copy of the file: " + kept + "\n" +
		"  '-' is only here, '+' only in the file:\n  > " +
		strings.ReplaceAll(strings.TrimRight(diff, "\n"), "\n", "\n  > ")
	lines := strings.Split(note, "\n")
	for i, l := range lines {
		lines[i] = ticket.HideHomeIn(l) // the ticket is public
	}
	note = strings.Join(lines, "\n")
	if err := ticket.AppendNote(d, note, time.Now(), actor); err != nil {
		return nil, err
	}
	return d.Bytes(), nil
}

func stamped(content []byte, actor string) ([]byte, error) {
	d, err := ticket.ParseDoc(content)
	if err != nil {
		return nil, err
	}
	if err := errors.Join(ticket.Touch(d, time.Now()), ticket.TouchBy(d, actor)); err != nil {
		return nil, err
	}
	return d.Bytes(), nil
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
		l.branchesAsked, l.branchErr = true, l.Repo.FetchBranches()
	}
	if l.branchErr != nil {
		// Not as ErrOffline: that says of Lift that it looked at nothing.
		return "", fmt.Errorf("whether it left the board is not known, the remote's branches could not be fetched: %v", l.branchErr)
	}
	return l.Repo.TakenOff(id)
}
