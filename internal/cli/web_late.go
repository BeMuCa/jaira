package cli

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/BeMuCa/jaira/core/milestone"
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
	recordLog
}

// msRecorder is the syncer a milestone write of the page records through. It
// remembers per milestone what became of it and hands the failure on as it is:
// core/milestone saves every file before it reports one. w.mu guards it.
type msRecorder struct {
	*refsync.Syncer
	recordLog
}

func (r *msRecorder) RecordMilestone(key, file string, content []byte) error {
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

// recordLog is what one write of the page recorded, the last outcome per ID.
type recordLog struct{ wrote []lateWrite }

// lateWrite is one outcome; lost is empty when it was queued.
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

func (r *recordLog) note(id, lost string) {
	r.wrote = slices.DeleteFunc(r.wrote, func(w lateWrite) bool { return w.id == id })
	r.wrote = append(r.wrote, lateWrite{id, lost})
}

// warn puts text in front of what is held for the ticket, for a failure that is
// not the queueing's.
func (r *recordLog) warn(id, text string) {
	for _, w := range r.wrote {
		if w.id == id && w.lost != "" {
			text += " " + w.lost
		}
	}
	r.note(id, text)
}

func (r *recordLog) recorded() web.Recorded {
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

// msDone is a milestone write's error: a refusal as msErr answers it, and for a
// write that landed what it recorded. The one error it may end with although it
// happened is a ref that could not be queued (milestone.RecordError).
func (w *webSource) msDone(err error) error {
	var re *milestone.RecordError
	lost := errors.As(err, &re)
	if err != nil && !lost {
		return msErr(err)
	}
	rec := w.ms.recorded()
	if lost && rec.NotQueued == "" {
		rec.NotQueued = re.Warning() + msAdvice
	}
	if rec.Queued == nil && rec.NotQueued == "" {
		return nil
	}
	return &web.RecordedError{Recorded: rec}
}
