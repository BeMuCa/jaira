package cli

import (
	"fmt"
	"slices"
	"strings"

	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// lateRecorder queues the page's ticket writes and remembers what became of
// each instead of failing one that could not be queued: the file is saved by
// then, and an error would stop a write of several steps half way. w.mu guards
// it.
type lateRecorder struct {
	*refsync.Syncer
	wrote []lateWrite
}

// lateWrite is one ticket's outcome; lost is empty when it was queued.
type lateWrite struct{ id, lost string }

func (r *lateRecorder) Record(id string, content []byte) error {
	return r.keep(id, r.Syncer.Record(id, content),
		"%[1]s is saved here but could not be queued for the remote: %[2]v. Fix that, then change the ticket once more: that sends all of it. If it is held then, 'jaira resolve %[1]s' settles it.")
}

func (r *lateRecorder) RecordFiled(id string, content []byte) error {
	return r.keep(id, r.Syncer.RecordFiled(id, content),
		"%[1]s is filed away here but that could not be queued for the remote: %[2]v. Fix that, restore the ticket, run 'jaira pull %[1]s', then file it away or reject it again.")
}

func (r *lateRecorder) RecordDelete(id string) error {
	return r.keep(id, r.Syncer.RecordDelete(id),
		"%[1]s is deleted here but that could not be queued for the remote: %[2]v. Fix that, then run 'jaira pull %[1]s' and delete it again.")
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
	for _, w := range r.wrote {
		if w.lost == "" {
			rec.Queued = append(rec.Queued, w.id)
			continue
		}
		if rec.Unqueued == nil {
			rec.Unqueued = map[string]string{}
		}
		rec.Unqueued[w.id] = w.lost
		lost = append(lost, w.lost)
	}
	rec.NotQueued = strings.Join(lost, " ")
	return rec
}

// saved is a ticket write's error: err as it is, and for a write that landed
// what it recorded, which is no refusal.
func (w *webSource) saved(err error) error {
	rec := w.late.recorded()
	if err != nil || rec.Queued == nil && rec.Unqueued == nil {
		return err
	}
	return &web.RecordedError{Recorded: rec}
}
