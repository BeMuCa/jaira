package refsync

import (
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/ticket"
)

// LostRace is a write the remote refused, on file until somebody has been told.
type LostRace struct {
	Report
	file string
}

// Unsent reports whether something of the write is not on its way any more. What
// was merged stays queued, or the ref says all of it.
func (l LostRace) Unsent() bool {
	if l.Kind == outbox.KindTicket {
		return !l.Merged && l.Outcome != outbox.Sent
	}
	return l.Kept != ""
}

// lostDir holds the refused writes of every working tree of this clone, each in
// a file of its own. Filed by the send that met them, whoever runs it — a
// command, the board, the web page, a detached fetch — because a write that
// leaves the queue untold is a lost write. Files rather than one list: a list
// needs a lock, and the lock would be held while a line is printed to an output
// that may stand still.
func (y *Syncer) lostDir() string { return filepath.Join(y.RepoState(), "lost-races") }

// lostSeq keeps two refusals of one process apart where the clock is coarse.
var lostSeq atomic.Int64

// fileLost files one refusal. It runs before the entry leaves the queue, so a
// process that dies in between tells it twice rather than never. A merged ticket
// write keeps its outcome (Report.TicketLine words it), and is filed once merged.
func (y *Syncer) fileLost(r Report) error {
	r.Outcome, r.Root, r.Gone = cmp.Or(r.Outcome, outbox.Rejected), y.root, y.Store == nil
	r.Err = nil // an error does not survive JSON, and Winner says it
	b, err := json.Marshal(r)
	if err != nil {
		return err
	}
	var earlier []LostRace
	if r.Kind != outbox.KindTicket {
		// It stays queued and may be refused at every send: one line is enough.
		for _, l := range y.LostRaces() {
			if l.Kind == r.Kind && l.ID == r.ID && l.Root == r.Root && l.Kept == "" {
				earlier = append(earlier, l)
			}
		}
	}
	if err := os.MkdirAll(y.lostDir(), 0o755); err != nil {
		return err
	}
	// Sorted by name they are told in the order they happened.
	name := fmt.Sprintf("%020d-%d-%06d.json", time.Now().UnixNano(), os.Getpid(), lostSeq.Add(1))
	file := filepath.Join(y.lostDir(), name)
	if err := ticket.WriteAtomic(file, b); err != nil {
		return err
	}
	if y.filed != nil {
		y.filed.Store(file, true)
	}
	y.Told(earlier)
	return nil
}

// LostRaces lists the refused writes nobody has been told about, oldest first.
func (y *Syncer) LostRaces() []LostRace {
	if y == nil || y.Usable() != nil {
		return nil
	}
	files, err := os.ReadDir(y.lostDir())
	if err != nil {
		return nil // nothing was ever filed here
	}
	var out []LostRace
	for _, e := range files {
		if filepath.Ext(e.Name()) != ".json" {
			continue // one that is being written
		}
		l := LostRace{file: filepath.Join(y.lostDir(), e.Name())}
		if b, err := os.ReadFile(l.file); err == nil && json.Unmarshal(b, &l.Report) == nil {
			out = append(out, l)
		}
	}
	return out
}

// HeldTickets are the queued ticket writes that wait for 'jaira resolve', as
// Flush reports them, without asking the remote.
func (y *Syncer) HeldTickets() []Report {
	if y == nil || y.Usable() != nil {
		return nil
	}
	entries, err := y.Box.List()
	if err != nil {
		return nil // the next flush says why
	}
	var out []Report
	for _, e := range entries {
		if fields := e.Held(); len(fields) > 0 {
			out = append(out, Report{Filed: y.filedAs(e.ID),
				Result: outbox.Result{ID: e.ID, Kind: outbox.KindTicket, Op: e.Op, Outcome: outbox.Held, Fields: fields}})
		}
	}
	return out
}

// filedAs is the file name of a ticket that is filed away and not on the board,
// "" for any other.
func (y *Syncer) filedAs(id string) string {
	if y.Store == nil {
		return ""
	}
	if _, here := y.localPath(id); here {
		return ""
	}
	if p, ok := y.Store.FiledAwayIDs()[id]; ok {
		return filepath.Base(p)
	}
	return ""
}

// Settled reports that a hold on file is over: the ticket is no longer held in
// the working tree that met it, so telling people to resolve it would be wrong.
func (y *Syncer) Settled(l LostRace) bool {
	if l.Kind != outbox.KindTicket || l.Outcome != outbox.Held {
		return false
	}
	tree := y
	if l.Root != "" {
		tree = y.inTree(l.Root)
	}
	e, queued := tree.Box.Pending(l.ID)
	return !queued || len(e.Held()) == 0
}

// Told removes refused writes from file. It is called after they were shown.
func (y *Syncer) Told(ls []LostRace) {
	for _, l := range ls {
		_ = os.Remove(l.file) // gone already, or told once more
	}
}

// FiledHere reports whether this process met the refusal itself.
func (y *Syncer) FiledHere(l LostRace) bool {
	if y == nil || y.filed == nil {
		return false
	}
	_, ok := y.filed.Load(l.file)
	return ok
}

// lostError is a sender's answer for a ticket write somebody else beat, with
// what was put on file about it.
type lostError struct{ Report }

func (e lostError) Error() string { return gitref.ErrRaceLost.Error() + ": somebody else wrote it" }

func (e lostError) Unwrap() error { return gitref.ErrRaceLost }

// lost is what a sender answers for a ticket write somebody else beat: filed,
// and only then given up. When filing fails the entry stays queued and is
// judged again. ours is the commit the write stands on here, or was leased on.
func (s sender) lost(id string, op outbox.Op, content []byte, ours string) error {
	e, ok := s.y.Box.Pending(id)
	if !ok || e.Op != op || e.Content != string(content) {
		return s.elsewhere(id, op, content)
	}
	r := Report{Result: outbox.Result{ID: id, Kind: outbox.KindTicket, Op: op}}
	if op == outbox.OpWrite {
		var err error
		if r.Kept, err = s.y.Box.Refuse(id, content); err != nil {
			return err
		}
	}
	if w, err := s.y.beatenBy(id, ours); err == nil {
		r.Winner = w
	}
	told, err := s.y.Box.SettleTold(e, true, func() error { return s.y.fileLost(r) })
	switch {
	case err != nil:
		return fmt.Errorf("somebody else wrote it, and that could not be put on file: %w", err)
	case !told:
		return s.elsewhere(id, op, content)
	}
	return lostError{r}
}

// tellFiled tells what the file of a ticket filed away here lacks, once the
// remote has taken its write as sha. That file lands in a branch as it is and has
// no next write, so anything else the remote has, merged or written on top,
// whichever tree sent it, is told. It leaves no refused mark: that is for a file
// on the board, and the filed one is not.
func (y *Syncer) tellFiled(id, sha string, content []byte) error {
	e, ok := y.Box.Pending(id)
	if !ok || !e.Filed || e.Content != string(content) || sha == "" { // "": deleted since, here
		return nil
	}
	now, err := y.Repo.ReadAt(id, sha)
	if err != nil || sameText(now, content) {
		return err
	}
	r := Report{Result: outbox.Result{ID: id, Kind: outbox.KindTicket, Op: e.Op}, Taken: true}
	if r.Winner, err = y.beatenBy(id, y.Repo.Holding(id, sha, content)); err != nil {
		return err
	}
	_, err = y.Box.SettleTold(e, false, func() error {
		if r.Kept, err = y.Box.Keep(id, content); err != nil {
			return err
		}
		return y.fileLost(r)
	})
	return err
}
