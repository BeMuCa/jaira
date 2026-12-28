package edit

import (
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

// Write changes a ticket wherever it can be written from here: its file when
// that is current, else its ref alone - no file here, or one older than the
// ref - which brings no file, leaves an old one as it is and sends at once;
// onRef says which. A rejected ticket and, with ifVersion set, another version
// than that are refused inside the write, on the ticket that is written; every
// other rule is change's. A change that returns an error writes nothing.
//
// doing and again word a write the ref refused: "<handle> changed on the remote
// while it was being <doing>; nothing was written - <again>".
func Write(s *ticket.Store, y *refsync.Syncer, id, ifVersion, doing, again string, change func(*ticket.Ticket) error) (t *ticket.Ticket, onRef bool, err error) {
	// Every check is in here, because the ticket this runs on is the one that
	// is written: what the caller read may be from before the last fetch.
	checked := func(t *ticket.Ticket) error {
		if t.Rejected.Kind != "" {
			return alreadyRejected(t)
		}
		if err := CheckVersion(t, ifVersion); err != nil {
			return err
		}
		return change(t)
	}
	cur, current, err := hasCurrentFile(s, id)
	if err != nil {
		return nil, false, err
	}
	if current {
		t, err = s.Mutate(cur.ID, checked)
		return t, false, err
	}
	if t, err = y.Rewrite(cur.ID, checked); err != nil {
		return nil, true, refWriteErr(ticket.Handle(cur.ID), doing, again, err)
	}
	return t, true, nil
}

// hasCurrentFile is the ticket id names, and whether it is written in a file
// here: not so with no file, or one older than the ref.
func hasCurrentFile(s *ticket.Store, id string) (*ticket.Ticket, bool, error) {
	cur, err := s.Load(id)
	if err != nil || cur.ReadOnly {
		return cur, false, err
	}
	// A copy left beside its filed one must not reach the ref either.
	if err := s.LeftBehind(cur); err != nil {
		return nil, false, err
	}
	return cur, !s.Newest(cur).BehindRef, nil
}
