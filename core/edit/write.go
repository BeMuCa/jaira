package edit

import (
	"errors"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

// Write changes a ticket for the web page. One with a file here goes through the
// store, which brings an older file up with the write. One that lives only on its
// ref is written there at once (refsync.Syncer.Rewrite), so that the page answers
// with what the remote said and not with a write that waits; no file is made. A
// rejected ticket and, with ifVersion set, another version than that are refused
// inside the write, on the ticket that is written; every other rule is change's.
// A change that returns an error writes nothing.
//
// doing and again word a write the ref refused: "<handle> changed on the remote
// while it was being <doing>; nothing was written - <again>".
func Write(s *ticket.Store, y *refsync.Syncer, id, ifVersion, doing, again string, change func(*ticket.Ticket) error) (*ticket.Ticket, error) {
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
	cur, err := LoadFresh(s, y, id, doing, again)
	if err != nil {
		return nil, err
	}
	if !cur.RefOnly {
		return s.Mutate(cur.ID, checked)
	}
	t, err := y.Rewrite(cur.ID, checked)
	if err != nil {
		return nil, refWriteErr(ticket.Handle(cur.ID), doing, again, err)
	}
	return t, nil
}

// LoadFresh is the ticket id names, for a write that is judged by what the person
// was shown. A file older than its ref was shown as the ref had it, so the remote
// is asked first: a teammate's write since then has to refuse this one. Without a
// network the state here is the newest there is; the write waits, and its send
// brings the two together. doing and again are as for Write.
func LoadFresh(s *ticket.Store, y *refsync.Syncer, id, doing, again string) (*ticket.Ticket, error) {
	t, err := s.Load(id)
	if err != nil || !t.BehindRef {
		return t, err
	}
	if err := y.FetchBehind(t.ID); err != nil && !errors.Is(err, gitref.ErrOffline) && !errors.Is(err, gitref.ErrNoRepo) {
		return nil, refWriteErr(ticket.Handle(t.ID), doing, again, err)
	}
	return s.Load(t.ID)
}
