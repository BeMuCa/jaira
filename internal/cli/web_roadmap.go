package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"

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

// msDone drops the one error a milestone write may end with although it
// happened: the file was saved and only its ref could not be queued, which the
// push then reports.
func msDone(err error) error {
	var re *milestone.RecordError
	if errors.As(err, &re) {
		return nil
	}
	return msErr(err)
}

// roadmapName is a name typed on the page, filed the way 'jaira milestone
// create' files it.
func roadmapName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return "", invalid("a milestone needs a name")
	}
	n, _, err := milestone.NormalizeName(name)
	if err != nil {
		return "", invalid("%v", err)
	}
	return n, nil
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

	grid := milestone.Layout(all)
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
		for _, id := range ms.Members() {
			rm.Total++
			if ix.Satisfied(id) {
				rm.Done++
			}
			ref, _ := ix.Lookup(id)
			m := web.RoadmapMember{ID: id, Handle: ticket.Handle(id), Title: ref.Title, Place: string(ref.Place)}
			switch ref.Place {
			case link.PlaceBoard, link.PlaceRef:
				m.Where = ref.Lane
				if ln, ok := set.Get(ref.Lane); ok {
					m.Where = ln.Name
				}
			case link.PlaceLogbook:
				m.Where = "logbook"
			case link.PlaceArchive:
				m.Where = "archived"
			case link.PlaceRejected:
				m.Where = "rejected"
			default:
				m.Where = "not on this board"
			}
			rm.Members = append(rm.Members, m)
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
	out := &web.Connectable{After: milestone.Placement(all, slot, id), Choices: []web.RoadmapChoice{}}
	for _, c := range milestone.Connectable(all, slot, id) {
		out.Choices = append(out.Choices, web.RoadmapChoice{ID: c, Label: labels[c]})
	}
	return out, nil
}

func (w *webSource) CreateMilestone(in web.MilestoneInput) (string, error) {
	defer w.begin()()
	name, err := roadmapName(in.Name)
	if err != nil {
		return "", err
	}
	ms, err := milestone.CreatePlaced(w.root, w.s, w.y, name, in.Goal, in.After)
	if err = msDone(err); err != nil {
		return "", err
	}
	return ms.ID, nil
}

func (w *webSource) EditMilestone(id string, in web.MilestoneInput) error {
	defer w.begin()()
	// A name left as it stood is the file's own and is not normalized, so
	// only a blank one is refused here; EditFields judges the rest.
	if strings.TrimSpace(in.Name) == "" {
		return invalid("a milestone needs a name")
	}
	_, _, err := milestone.EditFields(w.root, w.s, w.y, id, in.Name, in.Goal, in.After)
	return msDone(err)
}

func (w *webSource) ConnectMilestone(id string, after []string) error {
	defer w.begin()()
	if len(after) == 0 {
		return invalid("name the milestones it comes after")
	}
	_, err := milestone.Connect(w.root, w.s, w.y, id, after)
	return msDone(err)
}

func (w *webSource) NextColour(id string) error {
	defer w.begin()()
	_, err := milestone.NextColour(w.root, w.s, w.y, id)
	return msDone(err)
}

func (w *webSource) Unplace(id string) error {
	defer w.begin()()
	_, err := milestone.Unplace(w.root, w.s, w.y, id)
	return msDone(err)
}
