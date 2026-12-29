package refsync

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/merge"
	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/ticket"
)

// mergeRefusedTicket merges a ticket write the remote refused into the version
// that won, writes the result to the file and queues it again, leased on the
// winner. A field or body both sides changed keeps ours, parks theirs and
// holds the ticket (outbox.Held). On any failure the file is left as it is and
// the entry stays queued.
func (y *Syncer) mergeRefusedTicket(rep *Report) {
	id := rep.ID
	fail := func(err error) { rep.Outcome, rep.Err = outbox.Failed, err }
	// another flush dealt with it: sent where the ref holds what was pushed, held
	// or refused where that one said so
	later := func() {
		rep.Outcome, rep.Err, rep.Winner = outbox.Unsent, nil, nil
		now, queued := y.Box.Pending(id)
		switch {
		case queued:
			if fields := now.Held(); len(fields) > 0 {
				rep.Outcome, rep.Fields, rep.OnFile = outbox.Held, fields, true
			}
		case y.Box.Lost(id, rep.Op, []byte(rep.Content)):
			rep.Outcome, rep.OffBoard, rep.OnFile, rep.Kept = outbox.Rejected, true, true, y.Box.Refused(id)
		case y.Repo.Had(id, []byte(rep.Content)):
			rep.Outcome = outbox.Sent
		}
	}
	if y.Store == nil {
		return
	}
	e, ok := y.Box.Pending(id)
	if !ok {
		later()
		return
	}
	refNow := func() (string, error) {
		sha, err := y.Repo.SHA(id)
		if errors.Is(err, gitref.ErrNoRef) {
			return "", nil
		}
		return sha, err
	}
	sha, err := refNow()
	// A contested write's lease may be the very write that won (outbox.Entry).
	if err == nil && sha == e.Lease && !e.Contested {
		// Not moved here: fetch once more before believing it did not move.
		if err = y.fetch(); err == nil {
			sha, err = refNow()
		}
		if err == nil && sha == e.Lease {
			if e.Content != rep.Content {
				later() // held or merged since, on that very write
				return
			}
			err = fmt.Errorf("the remote refused the push though nobody wrote the ticket: %w", rep.Err)
		}
	}
	if err != nil {
		fail(err)
		return
	}

	unlock, err := y.Store.LockTicket(id)
	if err != nil {
		fail(err)
		return
	}
	defer unlock()
	now, ok := y.Box.Pending(id)
	if !ok || now.Lease != e.Lease {
		later()
		return
	}
	e = now

	if sha == "" {
		// Marked before it leaves the queue: the next write would otherwise
		// put the ticket back without anybody having been told.
		if rep.Kept, err = y.Box.Refuse(id, []byte(e.Content)); err != nil {
			fail(err)
			return
		}
		rep.OffBoard, rep.Winner = true, nil
		// Of two sends at once one tells it.
		told, err := y.Box.SettleTold(e, true, func() error { return y.fileLost(*rep) })
		if err != nil {
			fail(fmt.Errorf("the ticket was taken off the board, and that could not be put on file: %w", err))
			return
		}
		rep.OnFile = true
		if !told {
			later()
		}
		return
	}
	theirs, sha, err := y.Repo.Read(id)
	if err != nil {
		fail(err)
		return
	}
	if t, err := parseTicket(theirs); err != nil {
		fail(fmt.Errorf("the ticket on the ref cannot be read, nothing was merged: %w", err))
		return
	} else if !strings.EqualFold(t.ID, id) {
		fail(errors.New("the ref does not carry that ticket, nothing was merged"))
		return
	}
	_, err = parseTicket([]byte(e.Content))
	if err != nil {
		fail(fmt.Errorf("the queued write cannot be read, nothing was merged: %w", err))
		return
	}

	path, onBoard := y.localPath(id)
	if !onBoard {
		path = y.Store.FiledAwayIDs()[id]
	}
	ours := []byte(e.Content)
	var file []byte
	// A mere copy of an earlier state: a conflict is written into it, because
	// 'jaira resolve' and every write after it go on from the file.
	var copyPath string
	var copied []byte
	if path != "" {
		if file, err = os.ReadFile(path); err != nil {
			fail(err)
			return
		}
		ft, err := parseTicket(file)
		if err != nil {
			fail(fmt.Errorf("%s cannot be read, nothing was merged: %w", path, err))
			return
		}
		if off, _ := y.detached(ft, e); !off {
			ours = file
		} else {
			// Not a continuation of the queued write (checked out, reverted):
			// left as it is, for 'jaira pull' to replace.
			if y.hadText(id, file) {
				copyPath, copied = path, file
			}
			path = ""
			file = nil
		}
	}

	lanes, err := lane.LoadBoard(y.Store.Root, merge.BoardOf(ours))
	if err != nil {
		fail(err)
		return
	}
	base := y.mergeBase(e, sha)
	res := &merge.Result{Merged: toLF(ours)}
	// A ref that still is the base has nothing to merge: ours stands as it is,
	// with no list entry we removed coming back.
	if !bytes.Equal(toLF(base), toLF(theirs)) {
		if res, err = merge.Merge(toLF(base), toLF(ours), toLF(theirs), lanes); err != nil {
			fail(err)
			return
		}
	}
	// A rule that picked our value would take back what the remote has accepted,
	// as for two claims at once. That is the person's to say.
	if err := holdTheirs(res, toLF(theirs)); err != nil {
		fail(err)
		return
	}
	merged, err := parseTicket(res.Merged)
	if err != nil {
		fail(err)
		return
	}
	fields, err := merged.Doc().List(merge.FieldConflicts)
	if err != nil {
		fail(err)
		return
	}
	same := len(fields) == 0 && bytes.Equal(res.Merged, toLF(theirs))

	// Merging again to the same result leaves the stamp as it is.
	if !same {
		if res.Merged, err = stampAfter(res.Merged, toLF(ours), toLF(theirs)); err != nil {
			fail(err)
			return
		}
	}
	out := res.Merged
	if bytes.Contains(ours, []byte("\r\n")) || !same && bytes.Contains(copied, []byte("\r\n")) {
		out = bytes.ReplaceAll(out, []byte("\n"), []byte("\r\n"))
	}

	if !same && copyPath != "" {
		path, file = copyPath, copied
	}
	// A ticket with no file here is only requeued, except on a conflict:
	// 'jaira resolve' needs a file.
	if path == "" && len(fields) > 0 && !onBoard && y.Store.FiledAwayIDs()[id] == "" {
		path = filepath.Join(y.Store.TicketsDir(), ticket.Filename(id, merged.Title))
		if err := os.MkdirAll(y.Store.TicketsDir(), 0o755); err != nil {
			fail(err)
			return
		}
	}
	// What is written came from a remote in part.
	if path != "" {
		if err := ticket.InBoard(y.Store.Root, path); err != nil {
			fail(err)
			return
		}
	}
	next := out
	if same {
		next = nil // nothing left to send
	}
	// The version that lost, in a file of its own: a merge takes one side's
	// value where a field holds only one. The refused write is named; a file
	// edited since is kept beside it.
	var kept []string
	unkept := func() {
		for _, k := range kept {
			_ = os.Remove(k) // nothing was merged, it is all still here
		}
		rep.Kept = ""
	}
	if !same || len(res.Notes) > 0 {
		versions := [][]byte{[]byte(e.Content)}
		if !sameText(ours, versions[0]) {
			versions = append(versions, ours)
		}
		for _, v := range versions {
			k, err := y.Box.Keep(id, v)
			if err != nil {
				unkept()
				fail(err)
				return
			}
			kept = append(kept, k)
		}
		rep.Kept = kept[0]
	}
	// The queue's lock is held over both writes: waiting for it between them
	// would leave the merge in the file beside an entry that does not know it.
	// File first: killed before the entry is changed, the next flush merges
	// again to the same result.
	untouched := true
	ok, err = y.Box.Exchange(e, next, sha, func(change func() error) error {
		if path == "" {
			return change()
		}
		// Saved since it was read above (an editor takes no lock): not written
		// over, the next flush merges what it holds now.
		now, err := os.ReadFile(path)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if untouched = bytes.Equal(now, file); !untouched {
			return nil
		}
		if bytes.Equal(file, out) {
			return change()
		}
		if err := ticket.WriteAtomic(path, out); err != nil {
			return err
		}
		err = change()
		if err == nil {
			return nil
		}
		// Never removed first: a file that is there is written over in one step.
		if file != nil {
			return errors.Join(err, ticket.WriteAtomic(path, file))
		}
		return errors.Join(err, os.Remove(path))
	})
	if err != nil {
		unkept()
		fail(err)
		return
	}
	if !ok || !untouched {
		unkept()
		later()
		return
	}
	// The merged file is no longer the version that lost to anybody.
	if y.Box.Refused(id) != "" {
		if err := y.Box.ClearRefused(id); err != nil {
			rep.Notes = append(rep.Notes, fmt.Sprintf("the refusal on record could not be lifted: %v", err))
		}
	}
	// Last: it marks the old file as a past state, which it only is once
	// nothing can put it back. The entry is changed by now, so a failure is
	// said beside what happened, not instead of it.
	if err := y.Box.Remember(id, out, file, []byte(e.Content)); err != nil {
		rep.Notes = append(rep.Notes, fmt.Sprintf("the old file could not be recorded as a past state: %v", err))
	}
	for _, n := range res.Notes {
		if !strings.HasPrefix(n, ticket.FieldUpdatedBy+":") && !strings.Contains(n, ": unioned") {
			rep.Notes = append(rep.Notes, n)
		}
	}
	if same {
		// The winner already says everything this write did.
		rep.Outcome, rep.Err, rep.Winner = outbox.Sent, nil, nil
		return
	}
	rep.Merged = true
	if len(fields) > 0 {
		rep.Outcome, rep.Fields = outbox.Held, fields
	}
}

// holdTheirs opens a conflict for every single-value field both sides changed
// where the merge kept ours, with theirs parked beside it.
func holdTheirs(res *merge.Result, theirs []byte) error {
	td, err := ticket.ParseDoc(theirs)
	if err != nil {
		return err
	}
	d, err := ticket.ParseDoc(res.Merged)
	if err != nil {
		return err
	}
	open, err := d.List(merge.FieldConflicts)
	if err != nil {
		return err
	}
	was := len(open)
	for _, key := range res.Contested {
		ours, _, oerr := d.Scalar(key)
		t, _, terr := td.Scalar(key)
		if oerr != nil || terr != nil || ours == t || slices.Contains(open, key) {
			continue // a list is united, which loses neither side's additions
		}
		if err := d.SetScalar(merge.TheirsKey(key), t); err != nil {
			return err
		}
		open = append(open, key)
		res.Notes = slices.DeleteFunc(res.Notes, func(n string) bool { return strings.HasPrefix(n, key+":") })
	}
	if len(open) == was {
		return nil
	}
	slices.Sort(open)
	if err := d.SetList(merge.FieldConflicts, open); err != nil {
		return err
	}
	res.Merged = d.Bytes()
	return nil
}

// mergeBase is the state both sides of a refused write started from: the newest
// state on the ref that is the write or one it superseded (a push landed and the
// entry was never settled), else the file before the first unsent write where
// the ref has carried it (a file that came by 'git pull' is newer than the
// commit the write leased), else the leased commit, else nothing, which makes
// every differing text a conflict. A contested write's lease says nothing: it
// may be the write that won. sha is the ref's commit.
func (y *Syncer) mergeBase(e outbox.Entry, sha string) []byte {
	states, err := y.Repo.History(e.ID, sha)
	if err == nil {
		for i := len(states) - 1; i >= 0 && states[i].SHA != e.Lease; i-- {
			if e.Continues(states[i].Content) {
				return states[i].Content
			}
		}
	}
	if b := []byte(e.Base); len(b) > 0 && (y.Repo.Had(e.ID, b) || y.Repo.Had(e.ID, toLF(b))) {
		return b
	}
	if e.Lease != "" && !e.Contested {
		if b, err := y.Repo.ReadAt(e.ID, e.Lease); err == nil {
			return b
		}
	}
	return nil
}

// TicketLine says what happened to a ticket write that did not simply go out,
// for every place that reports a flush; "" for the outcomes each words itself.
func (r Report) TicketLine() string {
	if r.Kind != outbox.KindTicket {
		return ""
	}
	h := ticket.Handle(r.ID)
	var line string
	switch {
	case r.Outcome == outbox.Held:
		// A bare resolve only shows the sides: name the flags that settle.
		// Short: the board's footer draws this too.
		settle := fmt.Sprintf("'jaira resolve %[1]s' shows both sides, 'jaira resolve %[1]s --take-ours' keeps yours and sends it, 'jaira resolve %[1]s --take-theirs' takes theirs", h)
		line = fmt.Sprintf("%s is held, not sent: %s changed on both sides; %s", h, strings.Join(r.Fields, ", "), settle)
		if r.Filed != "" {
			// Filed is a bare file name, so how it was filed is not known here.
			// logbook refuses an unfinished ticket; restore takes a rejection
			// off, and reject without --force is refused.
			line = fmt.Sprintf("%[1]s is held, not sent: %[2]s changed on both sides; it is filed away (if rejected, note the reason and kind first): 'jaira restore %[3]s', %[4]s, then 'jaira reject %[1]s --why \"reason\" --force' if it was rejected (a person's call; add '--kind obsolete' or '--duplicate-of <id>' if it had that), 'jaira logbook %[1]s' if finished, else 'jaira archive %[1]s'",
				h, strings.Join(r.Fields, ", "), r.Filed, settle)
		}
	case r.Merged:
		line = h + ": someone else wrote it first; your change was merged into theirs and goes out with the next send"
	case r.OffBoard:
		line = h + " was not sent: the ticket was taken off the board; your file is unchanged, and after 'jaira fetch' the next write puts the ticket back"
	case r.Outcome == outbox.Sent && len(r.Notes) > 0:
		line = h + ": someone else wrote it first and their version already says the rest; nothing more is sent"
	case r.Outcome == outbox.Rejected && r.Op == outbox.OpDelete:
		line = h + " was not taken off the board: someone else wrote it first, and it stays with their change"
	default:
		return ""
	}
	if len(r.Notes) > 0 {
		line += " (" + strings.Join(r.Notes, "; ") + ")"
	}
	return line
}
