package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"slices"

	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/link"
	"github.com/BeMuCa/jaira/core/milestone"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// The milestone roadmap of the page. Reads compute the layout, done/total and
// member rows with the functions the terminal's layer calls (milestone.Layout,
// the link index), and every write is one of the core/milestone compositions
// the layer writes with, under the lock that serialises the page's requests.

// msErr answers a core/milestone refusal as the status it deserves: a
// malformed name 400, a milestone (or predecessor) that is not there 404, a
// taken name, a loop, a filed or ambiguous milestone 409.
func msErr(err error) error {
	var (
		in  *milestone.InputError
		pe  *milestone.PredecessorError
		ee  *milestone.ExistsError
		tw  *milestone.TwinFilesError
		fe  *milestone.FiledError
		amb *milestone.AmbiguousError
	)
	switch {
	case err == nil:
		return nil
	case errors.As(err, &in):
		return fmt.Errorf("%w: %w", err, web.ErrInvalid)
	case errors.As(err, &pe) && pe.Cycle == nil, errors.Is(err, fs.ErrNotExist):
		return fmt.Errorf("%w: %w", err, web.ErrNotFound)
	case errors.As(err, &pe), errors.As(err, &ee), errors.As(err, &tw), errors.As(err, &fe), errors.As(err, &amb):
		return fmt.Errorf("%w: %w", err, web.ErrConflict)
	}
	return webErr(err)
}

func (w *webSource) Roadmap() (*web.RoadmapData, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	all, err := milestone.LoadAll(w.root)
	if err != nil {
		return nil, err
	}
	set, err := lane.Load(w.root)
	if err != nil {
		return nil, err
	}
	tickets, err := w.s.List()
	if _, err := partial(err); err != nil {
		return nil, err
	}
	ix := link.Build(w.s, set, tickets)
	labels := milestone.Labels(all)

	grid := milestone.Layout(all, nil)
	if grid.Bubbles == nil {
		grid.Bubbles = []milestone.Bubble{}
	}
	if grid.Lanes == nil {
		grid.Lanes = []milestone.Lane{}
	}
	if grid.Arrows == nil {
		grid.Arrows = []milestone.Arrow{}
	}
	d := &web.RoadmapData{Grid: grid, Milestones: []web.RoadmapMilestone{}}
	for _, ms := range all {
		rm := web.RoadmapMilestone{
			ID: ms.ID, Name: ms.Name, Label: labels[ms.ID], Colour: ms.Colour, Goal: ms.Goal,
			Placed: ms.Placed, AfterLabels: []string{}, Members: []web.RoadmapMember{},
		}
		for _, tok := range ms.After {
			label := tok
			if id := milestone.Resolve(all, tok); id != "" {
				label = labels[id]
			}
			rm.AfterLabels = append(rm.AfterLabels, label)
		}
		var members []milestone.Member
		rm.Done, rm.Total, members = milestone.Progress(ms, ix, set)
		for _, m := range members {
			rm.Members = append(rm.Members, web.RoadmapMember{
				ID: m.ID, Handle: ticket.Handle(m.ID), Title: m.Title, Place: string(m.Place), Where: m.Where,
			})
		}
		d.Milestones = append(d.Milestones, rm)
	}
	return d, nil
}

func (w *webSource) Connectable(kind, id string) (*web.Connectable, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	slot := milestone.Slot(kind)
	switch slot {
	case milestone.SlotFar:
		id = ""
	case milestone.SlotRight, milestone.SlotBelow:
	default:
		return nil, invalid("kind is right, below or far, not %q", kind)
	}
	all, err := milestone.LoadAll(w.root)
	if err != nil {
		return nil, err
	}
	if slot != milestone.SlotFar {
		ms, err := milestone.Load(w.root, id)
		if err != nil {
			return nil, msErr(err)
		}
		id = ms.ID
	}
	labels := milestone.Labels(all)
	if slot == milestone.SlotRight {
		all = drawnAfter(all, id)
	}
	out := &web.Connectable{After: milestone.Placement(all, slot, id), Choices: []web.RoadmapChoice{}}
	for _, c := range milestone.Connectable(all, slot, id) {
		out.Choices = append(out.Choices, web.RoadmapChoice{ID: c, Label: labels[c]})
	}
	return out, nil
}

// drawnAfter is all with the predecessors of id cut to those on the roadmap,
// so the [+] beside it shares the first one that has an arrow, or starts a
// swimlane when none has: what onRoadmap would refuse is never offered.
func drawnAfter(all []*milestone.Milestone, id string) []*milestone.Milestone {
	out := slices.Clone(all)
	for i, ms := range all {
		if ms.ID != id {
			continue
		}
		cut := *ms
		cut.After = slices.DeleteFunc(slices.Clone(ms.After), func(tok string) bool {
			p := milestone.Resolve(all, tok)
			return !slices.ContainsFunc(all, func(o *milestone.Milestone) bool { return o.ID == p && o.Placed })
		})
		out[i] = &cut
	}
	return out
}

func (w *webSource) CreateMilestone(in web.MilestoneInput) (string, error) {
	defer w.begin()()
	name, err := milestone.TypedName(in.Name)
	if err != nil {
		return "", msErr(err)
	}
	if err := w.onRoadmap(in.After); err != nil {
		return "", err
	}
	ms, err := milestone.CreatePlaced(w.root, w.s, w.late, name, in.Goal, in.After)
	if ms == nil {
		return "", msErr(err)
	}
	return ms.ID, w.msDone(err)
}

// onRoadmap refuses a predecessor that was taken off the roadmap meanwhile: the
// arrow would not be drawn, and a milestone created or connected there would
// stand in a swimlane nobody chose. A name nobody carries is the write's to
// refuse. shortcut: read before the write's lock, so a 'jaira milestone set
// --no-roadmap' of another process can slip between; move into the lock if that
// ever bites.
func (w *webSource) onRoadmap(after []string) error {
	if len(after) == 0 {
		return nil
	}
	all, err := milestone.LoadAll(w.root)
	if err != nil {
		return err
	}
	ids, err := milestone.ResolveRefs(all, "", after)
	if err != nil {
		return msErr(err)
	}
	for _, m := range all {
		if !m.Placed && slices.Contains(ids, m.ID) {
			return fmt.Errorf("%s is no longer on the roadmap: %w", m.Name, web.ErrConflict)
		}
	}
	return nil
}

func (w *webSource) EditMilestone(id string, in web.MilestoneInput) error {
	defer w.begin()()
	_, _, err := milestone.EditFields(w.root, w.s, w.late, id, in.Name, in.Goal, in.After)
	return w.msDone(err)
}

func (w *webSource) ConnectMilestone(id string, after []string) error {
	defer w.begin()()
	if err := w.onRoadmap(after); err != nil {
		return err
	}
	_, err := milestone.Connect(w.root, w.s, w.late, id, after)
	return w.msDone(err)
}

func (w *webSource) NextColour(id string) error {
	defer w.begin()()
	_, err := milestone.NextColour(w.root, w.s, w.late, id)
	return w.msDone(err)
}

func (w *webSource) Unplace(id string) error {
	defer w.begin()()
	_, err := milestone.Unplace(w.root, w.s, w.late, id)
	return w.msDone(err)
}
