package refsync

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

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
	// another flush dealt with it: sent where the ref holds what was pushed
	later := func() {
		rep.Outcome, rep.Err, rep.Winner = outbox.Unsent, nil, nil
		if _, queued := y.Box.Pending(id); !queued && y.Repo.Had(id, []byte(rep.Content)) {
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
	if err == nil && sha == e.Lease {
		// Not moved here: fetch once more before believing it did not move.
		if err = y.fetch(); err == nil {
			sha, err = refNow()
		}
		if err == nil && sha == e.Lease {
			err = fmt.Errorf("the remote refused the push though nobody wrote the ticket: %w", rep.Err)
		}
	}
	if err != nil {
		fail(err)
		return
	}

	unlock, err := y.Store.Lock(id)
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
		if err := y.Box.Settle(e); err != nil {
			fail(err)
			return
		}
		rep.Gone = true
		return
	}
	theirs, sha, err := y.Repo.Read(id)
	if err != nil {
		fail(err)
		return
	}
	if _, err := parseTicket(theirs); err != nil {
		fail(fmt.Errorf("the ticket on the ref cannot be read, nothing was merged: %w", err))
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
			path = ""
			file = nil
		}
	}

	lanes, err := lane.LoadBoard(y.Store.Root, merge.BoardOf(ours))
	if err != nil {
		fail(err)
		return
	}
	res, err := merge.Merge(toLF(y.mergeBase(e)), toLF(ours), toLF(theirs), lanes)
	if err != nil {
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

	// A result that changed ours is stamped newer than both sides: a file from
	// before the merge, an old editor buffer included, is then older than it.
	// Merging again to the same result leaves the stamp as it is.
	if !same && !bytes.Equal(res.Merged, toLF(ours)) {
		stamp := time.Now().Truncate(time.Second)
		for _, side := range [][]byte{ours, theirs} {
			t, err := parseTicket(side)
			if err != nil {
				fail(err)
				return
			}
			if !t.UpdatedAt.Before(stamp) {
				stamp = t.UpdatedAt.Add(time.Millisecond)
			}
		}
		if err := merged.Doc().SetRaw(ticket.FieldUpdatedAt, ticket.FormatStamp(stamp)); err != nil {
			fail(err)
			return
		}
		res.Merged = merged.Doc().Bytes()
	}
	out := res.Merged
	if bytes.Contains(ours, []byte("\r\n")) {
		out = bytes.ReplaceAll(out, []byte("\n"), []byte("\r\n"))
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
	if err := y.Box.Remember(id, out, file, []byte(e.Content)); err != nil {
		fail(err)
		return
	}
	// File first: killed before the entry is replaced, the next flush merges
	// again to the same result.
	if path != "" && !bytes.Equal(file, out) {
		if err := ticket.WriteAtomic(path, out); err != nil {
			fail(err)
			return
		}
	}
	for _, n := range res.Notes {
		if !strings.HasPrefix(n, ticket.FieldUpdatedBy+":") && !strings.Contains(n, ": unioned") {
			rep.Notes = append(rep.Notes, n)
		}
	}
	if same {
		// The winner already says everything this write did.
		if err := y.Box.Settle(e); err != nil {
			fail(err)
			return
		}
		rep.Outcome, rep.Err, rep.Winner = outbox.Sent, nil, nil
		return
	}
	if err := y.Box.Replace(e, out, sha, e.By); err != nil {
		fail(err)
		return
	}
	rep.Merged = true
	if len(fields) > 0 {
		rep.Outcome, rep.Fields = outbox.Held, fields
	}
}

// mergeBase is the state both sides of a refused write started from: the file
// before the first unsent write where the ref has carried it (a file that came
// by 'git pull' is newer than the commit the write leased), else the leased
// commit, else nothing, which makes every differing text a conflict.
func (y *Syncer) mergeBase(e outbox.Entry) []byte {
	if b := []byte(e.Base); len(b) > 0 && (y.Repo.Had(e.ID, b) || y.Repo.Had(e.ID, toLF(b))) {
		return b
	}
	if e.Lease != "" {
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
	case r.Gone:
		line = h + " was not sent: the ticket was taken off the board; your file is unchanged"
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
