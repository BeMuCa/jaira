// Package away keeps whether the person sits at the computer, is on the phone or
// is away: a state per project, on this machine only, in jaira's per-user
// directory. It says how much to answer. It is no consent and grants nothing.
//
// Beside it stands the mandate: a second setting the person makes per project, by
// which the teamlead accepts and merges for them. It acts only during an absence
// the person set themselves.
package away

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
)

// State is where the person is.
type State string

const (
	Here  State = "here"
	Phone State = "phone"
	Away  State = "away"
)

// toldFor is how long after its end an absence is still told: a project nobody
// opened for weeks does not greet the person with one long past.
const toldFor = 7 * 24 * time.Hour

// Stand is where the person is for one project.
type Stand struct {
	State State `json:"state"`
	// Since is when that was set, zero where nobody ever set anything.
	Since time.Time `json:"since,omitzero"`
	// Until is when it ends by itself, zero for never.
	Until time.Time `json:"until,omitzero"`
	// IsAll says that it was set for all projects at once.
	IsAll bool `json:"all"`
	// IsByPerson says that the person set this themselves, and no agent for them.
	IsByPerson bool `json:"by_person"`
	// Mandate says that the person let the teamlead accept and merge for them while
	// they are away. See IsActing.
	Mandate bool `json:"mandate"`
	// IsKept says that the person, asked whether they are back, said no: what they
	// write does not end this absence.
	IsKept bool `json:"kept"`
	// Untold are the absences no session has told about yet, oldest first. While
	// the person is away the last is the one that goes on.
	Untold []Absence `json:"untold,omitempty"`
}

// IsActing says that the mandate counts now: it is on, and the person is away by
// their own word.
func (s Stand) IsActing() bool { return s.Mandate && s.State == Away && s.IsByPerson }

// Absence is one time the person was away; To is zero while it goes on.
type Absence struct {
	From time.Time `json:"from"`
	To   time.Time `json:"to,omitzero"`
}

func (a Absence) equal(b Absence) bool { return a.From.Equal(b.From) && a.To.Equal(b.To) }

// entry is a state as it was set; Untold is as in Stand.
type entry struct {
	State State     `json:"state"`
	Since time.Time `json:"since"`
	Until time.Time `json:"until,omitzero"`
	IsAll bool      `json:"all,omitempty"`
	// IsByPerson is as in Stand.
	IsByPerson bool `json:"by_person,omitempty"`
	// IsKept is as in Stand.
	IsKept bool      `json:"kept,omitempty"`
	Untold []Absence `json:"untold,omitempty"`
}

// file is away.json. A project's own entry stands before All.
type file struct {
	All      *entry           `json:"all,omitempty"`
	Projects map[string]entry `json:"projects,omitempty"`
	// Mandates are the projects with the mandate on.
	Mandates map[string]bool `json:"mandates,omitempty"`
}

// at is e as it stands now.
func (e entry) at(now time.Time) Stand {
	s := Stand{State: e.State, Since: e.Since, Until: e.Until, IsAll: e.IsAll, IsByPerson: e.IsByPerson, IsKept: e.IsKept, Untold: slices.Clone(e.Untold)}
	if !e.Until.IsZero() && !now.Before(e.Until) {
		if e.State == Away {
			s.endAbsence(e.Until)
		}
		s.State, s.Since, s.Until, s.IsByPerson, s.IsKept = Here, e.Until, time.Time{}, false, false
	}
	s.Untold = slices.DeleteFunc(s.Untold, func(a Absence) bool { return !a.To.IsZero() && now.Sub(a.To) > toldFor })
	return s
}

func (s *Stand) endAbsence(at time.Time) {
	if n := len(s.Untold); n > 0 && s.Untold[n-1].To.IsZero() {
		s.Untold[n-1].To = at
	}
}

// isNothing says that e says no more than no entry would.
func (s Stand) isNothing() bool { return s.State == Here && len(s.Untold) == 0 }

func (f file) of(project string, now time.Time) Stand {
	s := f.whereabouts(project, now)
	s.Mandate = f.Mandates[project]
	return s
}

func (f file) whereabouts(project string, now time.Time) Stand {
	if e, ok := f.Projects[project]; ok {
		return e.at(now)
	}
	if f.All != nil {
		return f.All.at(now)
	}
	return Stand{State: Here}
}

// turned is the entry that takes a stand to state. An agent that sets again what
// the person set leaves it the person's as long as it does not last longer; their No
// to being back holds as long.
func turned(s Stand, state State, until, now time.Time, isAll, isByPerson bool) entry {
	since := now
	isLonger := !s.Until.IsZero() && (until.IsZero() || until.After(s.Until))
	isByPerson = isByPerson || state == s.State && s.IsByPerson && !isLonger
	switch {
	case state == s.State:
		since = s.Since
	case state == Away:
		s.Untold = append(s.Untold, Absence{From: now})
	case s.State == Away:
		s.endAbsence(now)
	}
	return entry{State: state, Since: since, Until: until, IsAll: isAll, IsByPerson: isByPerson && state != Here, IsKept: s.IsKept && state == Away && (isByPerson || !isLonger), Untold: s.Untold}
}

func path(home string) string { return filepath.Join(home, "away.json") }

func read(home string) (file, error) {
	var f file
	b, err := ticket.ReadAtomic(path(home))
	if errors.Is(err, fs.ErrNotExist) {
		return f, nil
	}
	if err == nil {
		err = json.Unmarshal(b, &f)
	}
	if err != nil {
		return file{}, fmt.Errorf("%s cannot be read; delete it to start over: %w", path(home), err)
	}
	return f, nil
}

// Of is where the person is for project, the root of its main checkout as
// project.Board gives it. home is jaira's per-user directory.
func Of(home, project string) (Stand, error) {
	if home == "" {
		return Stand{State: Here}, nil
	}
	f, err := read(home)
	return f.of(project, time.Now()), err
}

// change rewrites the file under its lock and leaves out what says nothing any
// more; the file goes with the last entry.
func change(home string, do func(f *file, now time.Time)) error {
	if home == "" {
		return errors.New("no home directory to keep the state in")
	}
	if err := os.MkdirAll(home, 0o755); err != nil {
		return err
	}
	unlock, err := ticket.LockFile(path(home) + ".lock")
	if err != nil {
		return err
	}
	defer unlock()
	f, err := read(home)
	if err != nil {
		return err
	}
	if f.Projects == nil {
		f.Projects = map[string]entry{}
	}
	now := time.Now().UTC().Truncate(time.Second)
	do(&f, now)
	if f.All != nil && f.All.at(now).isNothing() {
		f.All = nil
	}
	for p, e := range f.Projects {
		if f.All == nil && e.at(now).isNothing() {
			delete(f.Projects, p)
		}
	}
	if f.All == nil && len(f.Projects) == 0 && len(f.Mandates) == 0 {
		if err := os.Remove(path(home)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	return ticket.WriteAtomicPrivate(path(home), append(b, '\n'))
}

// Set puts the person into state for project, "" for all projects; until is when
// that ends by itself, zero for never; isByPerson, that the person does it and no
// agent. An absence it ends is kept to be told.
func Set(home, project string, state State, until time.Time, isByPerson bool) error {
	if !until.IsZero() {
		until = until.UTC().Truncate(time.Second)
	}
	return change(home, func(f *file, now time.Time) {
		if project != "" {
			f.Projects[project] = turned(f.of(project, now), state, until, now, false, isByPerson)
			return
		}
		all := turned(f.of("", now), state, until, now, true, isByPerson)
		for p, e := range f.Projects {
			own := turned(e.at(now), state, until, now, true, isByPerson)
			// One that has other absences to tell about than the rest, or was set by somebody else, stays.
			if own.IsByPerson == all.IsByPerson && own.IsKept == all.IsKept && slices.EqualFunc(own.Untold, all.Untold, Absence.equal) {
				delete(f.Projects, p)
			} else {
				f.Projects[p] = own
			}
		}
		f.All = &all
	})
}

// Back brings the person back to project and returns the absences nobody was
// told about yet. They stay on file until Told, so a return cut off before it was
// read loses nothing. With isWriting only Away ends: writing is what one does on the
// phone too, and it ends no absence the person said goes on.
func Back(home, project string, isWriting bool) ([]Absence, error) {
	var was []Absence
	err := change(home, func(f *file, now time.Time) {
		s := f.of(project, now)
		if s.State != Here && !(isWriting && (s.State == Phone || s.IsKept)) {
			e := turned(s, Here, time.Time{}, now, false, false)
			f.Projects[project] = e
			s = e.at(now)
		}
		was = slices.DeleteFunc(s.Untold, func(a Absence) bool { return a.To.IsZero() })
	})
	if err != nil {
		return nil, err
	}
	return was, nil
}

// Answer carries out what the person said when asked whether they are back, in every
// project they are away in. Yes ends it there and leaves what happened to be told. No
// keeps it on though they write; the mandate and who set the absence stay as they
// are. That No is theirs is the caller's to know: an agent's would let the mandate go
// on beside a person who is back.
func Answer(home string, isBack bool) error {
	return change(home, func(f *file, now time.Time) {
		answered := func(e entry) entry {
			s := e.at(now)
			if s.State != Away {
				return e
			}
			if isBack {
				return turned(s, Here, time.Time{}, now, e.IsAll, false)
			}
			e.IsKept = true
			return e
		}
		for p, e := range f.Projects {
			f.Projects[p] = answered(e)
		}
		if f.All != nil {
			all := answered(*f.All)
			f.All = &all
		}
	})
}

// In are the projects with an entry of their own that the person is away in, sorted.
// Every other is as away.json says for all.
func In(home string) ([]string, error) {
	if home == "" {
		return nil, nil
	}
	f, err := read(home)
	if err != nil {
		return nil, err
	}
	var in []string
	for p := range f.Projects {
		if f.of(p, time.Now()).State == Away {
			in = append(in, p)
		}
	}
	slices.Sort(in)
	return in, nil
}

// Told takes the absences that Back returned off the file, once they were told. One
// that has begun since stays.
func Told(home, project string, was []Absence) error {
	return change(home, func(f *file, now time.Time) {
		s := f.of(project, now)
		s.Untold = slices.DeleteFunc(s.Untold, func(a Absence) bool { return slices.ContainsFunc(was, a.equal) })
		f.Projects[project] = entry{State: s.State, Since: s.Since, Until: s.Until, IsAll: s.IsAll, IsByPerson: s.IsByPerson, IsKept: s.IsKept, Untold: s.Untold}
	})
}

// SetMandate turns the mandate for project on or off. Whether the person does it is
// the caller's to know: an agent may only turn it off.
func SetMandate(home, project string, isOn bool) error {
	return change(home, func(f *file, _ time.Time) {
		if !isOn {
			delete(f.Mandates, project)
			return
		}
		if f.Mandates == nil {
			f.Mandates = map[string]bool{}
		}
		f.Mandates[project] = true
	})
}
