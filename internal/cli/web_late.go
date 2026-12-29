package cli

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BeMuCa/jaira/core/milestone"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// lateRecorder queues the page's writes and remembers what became of each
// ticket and milestone. A ticket write that could not be queued is not failed:
// the file is saved by then, and an error would stop a write of several steps
// half way. w.mu guards it.
type lateRecorder struct {
	*refsync.Syncer
	wrote []lateWrite
	aside []lateWrite // see setAside
}

// begin forgets the outcomes of the request before.
func (r *lateRecorder) begin() { r.wrote, r.aside = nil, nil }

// setAside is refsync.Syncer's Kept: a write brought an old file up to the ref,
// or a delete took it, and what only that file held is in path.
func (r *lateRecorder) setAside(id, path string) {
	r.aside = append(r.aside, lateWrite{id, fmt.Sprintf("%s: its file here held changes the ticket on the remote never had; a copy is in %s.", ticket.Handle(id), path)})
}

// lateWrite is one outcome, the last per ID; lost is empty when it was queued.
type lateWrite struct{ id, lost string }

// RecordMilestone hands the failure on as it is: core/milestone saves every
// file before it reports one.
func (r *lateRecorder) RecordMilestone(key, file string, content []byte) error {
	err := r.Syncer.RecordMilestone(key, file, content)
	if err != nil {
		lost := &milestone.RecordError{Name: strings.TrimSuffix(file, "-"+key+".md"), Err: err}
		r.note(key, lost.Warning()+msAdvice)
	} else if r.Usable() == nil {
		r.note(key, "")
	}
	return err
}

// msAdvice ends the warning of a milestone that could not be queued: no push
// sends it later.
const msAdvice = ". Fix that and wait for the next fetch: if the change is gone then, make it again."

// Base also refuses a ticket in two files whose newer file is not the one
// a write goes to: the page shows the newer one, so the write would land where
// it is not seen and turn the older file into the ticket.
func (r *lateRecorder) Base(id string, file *ticket.Ticket) (*ticket.Ticket, error) {
	base, err := r.Syncer.Base(id, file)
	if err != nil || file == nil {
		return base, err
	}
	on := file
	if base != nil {
		on = base
	}
	all, err := r.Syncer.Store.List()
	if _, err := partial(err); err != nil {
		return nil, err
	}
	for _, x := range oncePerTicket(all) {
		if x.ID == id && !x.RefOnly && !x.BehindRef && x.Path != file.Path && x.UpdatedAt.After(on.UpdatedAt) {
			return nil, fmt.Errorf("%s is in two files, %s and the newer %s: remove the older one by hand, then change it again: %w",
				ticket.Handle(id), filepath.Base(file.Path), filepath.Base(x.Path), web.ErrConflict)
		}
	}
	return base, nil
}

func (r *lateRecorder) Record(id string, content []byte) error {
	return r.keep(id, r.Syncer.Record(id, content),
		"%[1]s is saved here but could not be queued for the remote: %[2]v. Fix that, then change the ticket once more: that queues all of it. It is then sent or held, and it can be held although nobody else wrote. If it is held then, 'jaira resolve %[1]s' shows both sides and 'jaira resolve %[1]s --take-ours' keeps this one and sends it.")
}

// RecordRef keeps what a write on the local ref could not queue, as Record does;
// one that was not made at all is an error.
func (r *lateRecorder) RecordRef(id string, content []byte) error {
	err := r.Syncer.RecordRef(id, content)
	if err != nil && !errors.Is(err, ticket.ErrNotRecorded) {
		return err
	}
	return r.keep(id, err, "%[1]s is saved here but could not be queued for the remote: %[2]v. It is sent with the next write that goes out.")
}

func (r *lateRecorder) RecordFiled(id string, content []byte) error {
	return r.keep(id, r.Syncer.RecordFiled(id, content),
		"%[1]s is filed away here but that could not be queued for the remote: %[2]v. Fix that, press Restore, then file it away or reject it again.")
}

func (r *lateRecorder) RecordDelete(id string) error {
	return r.keep(id, r.Syncer.RecordDelete(id),
		"%[1]s is deleted here but that could not be queued for the remote: %[2]v. Fix that, then delete it again; it is still on its ref.")
}

// keep holds the last outcome per ticket: a later write of it that is queued
// carries the whole file, so it makes up for one that was not. A board that
// sends nothing to a remote queues nothing, so it claims nothing either.
func (r *lateRecorder) keep(id string, err error, text string) error {
	if err != nil {
		r.note(id, fmt.Sprintf(text, ticket.Handle(id), err))
	} else if r.Usable() == nil {
		r.note(id, "")
	}
	return nil
}

func (r *lateRecorder) note(id, lost string) {
	r.wrote = slices.DeleteFunc(r.wrote, func(w lateWrite) bool { return w.id == id })
	r.wrote = append(r.wrote, lateWrite{id, lost})
}

// warn puts text in front of what is held for the ticket, for a failure that is
// not the queueing's.
func (r *lateRecorder) warn(id, text string) {
	for _, w := range r.wrote {
		if w.id == id && w.lost != "" {
			text += " " + w.lost
		}
	}
	r.note(id, text)
}

func (r *lateRecorder) recorded() web.Recorded {
	var rec web.Recorded
	var lost []string
	for _, w := range slices.Concat(r.wrote, r.aside) {
		if w.lost == "" {
			rec.Queued = append(rec.Queued, w.id)
			continue
		}
		if rec.Unqueued == nil {
			rec.Unqueued = map[string]string{}
		}
		rec.Unqueued[w.id] = strings.TrimSpace(rec.Unqueued[w.id] + " " + w.lost)
		lost = append(lost, w.lost)
	}
	rec.NotQueued = strings.Join(lost, " ")
	return rec
}

// saved is a write's error: err as it is, and for a write that landed
// what it recorded, which is no refusal.
func (w *webSource) saved(err error) error {
	rec := w.late.recorded()
	if err != nil || rec.Queued == nil && rec.Unqueued == nil {
		return err
	}
	return &web.RecordedError{Recorded: rec}
}

// msDone is a milestone write's error. A ref that could not be queued
// (milestone.RecordError) is none: the write is made and the record says so.
func (w *webSource) msDone(err error) error {
	var re *milestone.RecordError
	if errors.As(err, &re) {
		err = nil
	}
	return w.saved(msErr(err))
}
