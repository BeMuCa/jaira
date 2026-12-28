// Package away keeps whether the person sits at the computer, is on the phone or
// is away: a state per project, on this machine only, in jaira's per-user
// directory. It says how much to answer. It is no consent and grants nothing.
package away

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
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
	// From is when the absence began that no session has told about yet: the one
	// that goes on, or one that is over. Zero for none.
	From time.Time `json:"away_from,omitzero"`
	// To is when it ended, zero while it goes on.
	To time.Time `json:"away_to,omitzero"`
}

// Absence is one the person came back from; the zero value is none.
type Absence struct {
	From time.Time `json:"from,omitzero"`
	To   time.Time `json:"to,omitzero"`
}

// entry is a state as it was set. From is as in Stand; To is when an absence ended
// that was followed by another state than Here.
type entry struct {
	State State     `json:"state"`
	Since time.Time `json:"since"`
	Until time.Time `json:"until,omitzero"`
	IsAll bool      `json:"all,omitempty"`
	From  time.Time `json:"from,omitzero"`
	To    time.Time `json:"to,omitzero"`
}

// file is away.json. A project's own entry stands before All.
type file struct {
	All      *entry           `json:"all,omitempty"`
	Projects map[string]entry `json:"projects,omitempty"`
}

// at is e as it stands now.
func (e entry) at(now time.Time) Stand {
	s := Stand{State: e.State, Since: e.Since, Until: e.Until, IsAll: e.IsAll, From: e.From, To: e.To}
	if !e.Until.IsZero() && !now.Before(e.Until) {
		if e.State == Away {
			s.To = e.Until
		}
		s.State, s.Since, s.Until = Here, e.Until, time.Time{}
	}
	if !s.To.IsZero() && now.Sub(s.To) > toldFor {
		s.From, s.To = time.Time{}, time.Time{}
	}
	return s
}

// isNothing says that e says no more than no entry would.
func (s Stand) isNothing() bool { return s.State == Here && s.From.IsZero() }

func (f file) of(project string, now time.Time) Stand {
	if e, ok := f.Projects[project]; ok {
		return e.at(now)
	}
	if f.All != nil {
		return f.All.at(now)
	}
	return Stand{State: Here}
}

// turned is the entry that takes a stand to state. Away again before an absence was
// told continues that one: nobody wrote in the project in between, or it was told.
func turned(s Stand, state State, until, now time.Time, isAll bool) entry {
	e := entry{State: state, Since: now, Until: until, IsAll: isAll, From: s.From, To: s.To}
	if state == s.State {
		e.Since = s.Since
	}
	switch {
	case state == Away:
		e.To = time.Time{}
		if e.From.IsZero() {
			e.From = now
		}
	case s.State == Away:
		e.To = now
	}
	return e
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
	if f.All == nil && len(f.Projects) == 0 {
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
// that ends by itself, zero for never. An absence it ends is kept to be told.
func Set(home, project string, state State, until time.Time) error {
	if !until.IsZero() {
		until = until.UTC().Truncate(time.Second)
	}
	return change(home, func(f *file, now time.Time) {
		if project != "" {
			f.Projects[project] = turned(f.of(project, now), state, until, now, false)
			return
		}
		all := turned(f.of("", now), state, until, now, true)
		for p, e := range f.Projects {
			own := turned(e.at(now), state, until, now, true)
			// One that has another absence to tell about than the rest.
			if own.From.Equal(all.From) {
				delete(f.Projects, p)
			} else {
				f.Projects[p] = own
			}
		}
		f.All = &all
	})
}

// Back brings the person back to project and returns the absence nobody was told
// about yet. That stays on file until Told, so a return cut off before it was read
// loses nothing. With isWriting only Away ends: writing is what one does on the
// phone too.
func Back(home, project string, isWriting bool) (Absence, error) {
	var was Absence
	err := change(home, func(f *file, now time.Time) {
		s := f.of(project, now)
		if s.State != Here && !(isWriting && s.State == Phone) {
			e := turned(s, Here, time.Time{}, now, false)
			f.Projects[project] = e
			s = e.at(now)
		}
		was = Absence{From: s.From, To: s.To}
	})
	if err != nil {
		return Absence{}, err
	}
	return was, nil
}

// Told takes an absence that Back returned off the file, once it was told. One that
// has begun or changed since stays.
func Told(home, project string, was Absence) error {
	return change(home, func(f *file, now time.Time) {
		s := f.of(project, now)
		if s.From.IsZero() || !s.From.Equal(was.From) || !s.To.Equal(was.To) {
			return
		}
		f.Projects[project] = entry{State: s.State, Since: s.Since, Until: s.Until, IsAll: s.IsAll}
	})
}
