package queue

import (
	"encoding/json"
	"path/filepath"
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
)

// known is loads.json: what the runs on this machine have taken so far.
type known struct {
	Kinds map[string]Load `json:"kinds"`
	// Commands are those started as small that were not, by Entry.key.
	Commands map[string]mistaken `json:"commands"`
}

type mistaken struct {
	Load
	At time.Time `json:"at"`
}

// maxCommands bounds the file: a script in a temporary folder has a new name
// every time.
const maxCommands = 200

// start is what a named run is taken for before the first one was measured:
// enough that no second heavy one runs beside it.
func start(m Machine) Load { return Load{Cores: share * float64(m.Cores), MemMB: m.MemMB / 4} }

// small is what a run without a kind is taken for.
var small = Load{Cores: 1, MemMB: 512}

// heavy says that l is too much for a run to pass by the line with.
func heavy(l Load, m Machine) bool {
	return l.Seconds >= 30 && l.Cores >= max(1.5, float64(m.Cores)/2) || m.MemMB > 0 && l.MemMB >= m.MemMB/4
}

// readKnown never fails: a file nobody can read is measured anew.
func readKnown(dir string) (k known) {
	if b, err := ticket.ReadAtomic(filepath.Join(dir, "loads.json")); err == nil {
		_ = json.Unmarshal(b, &k)
	}
	if k.Kinds == nil {
		k.Kinds = map[string]Load{}
	}
	if k.Commands == nil {
		k.Commands = map[string]mistaken{}
	}
	return k
}

func (k known) write(dir string) error {
	b, err := json.MarshalIndent(k, "", "  ")
	if err != nil {
		return err
	}
	return ticket.WriteAtomicPrivate(filepath.Join(dir, "loads.json"), append(b, '\n'))
}

// expect fills in what e is going to take.
func (k known) expect(e *Entry, m Machine) {
	if e.Kind != "" {
		e.Expect, e.Measured = k.Kinds[e.Kind]
		if !e.Measured {
			e.Expect = start(m)
		}
		return
	}
	c, ok := k.Commands[e.key()]
	e.Expect, e.Measured, e.Mistaken = c.Load, ok, ok
	if !ok {
		e.Expect = small
	}
}

// crowded says that a run taking used shares a machine without a free core: it
// gets what is left then, not what it wants. One that fills it alone does not.
func crowded(m Machine, used Load) bool {
	return m.Busy >= 0.9*float64(m.Cores) && used.Cores < share*float64(m.Cores)
}

// learn takes in what e took. More counts at once, less only by a quarter. A
// run that failed or was stopped may have ended early, so it can only show
// more, and so can the cores of one on a crowded machine: planned with the
// little they were given, ever more of a kind would start side by side.
func (k known) learn(e Entry, took Load, m Machine, clean, crowded bool) {
	if e.Kind != "" && !e.Measured && !clean {
		return // the start value is no measurement
	}
	l := e.Expect
	towards := func(old, new float64, whole bool) float64 {
		switch {
		case new >= old:
			return new
		case !whole:
			return old
		}
		return old - (old-new)/4
	}
	whole := clean && !crowded
	l.Assumed = (l.Assumed || !e.Measured) && !whole && took.Cores < l.Cores
	if whole && (e.Expect.Assumed || !e.Measured) {
		l.Cores = took.Cores
	}
	l.Cores = towards(l.Cores, took.Cores, whole)
	if !e.Measured {
		l.MemMB = took.MemMB
	}
	l.MemMB = int(towards(float64(l.MemMB), float64(took.MemMB), clean))
	if clean {
		l.Seconds = took.Seconds
		if e.Measured && e.Expect.Seconds > 0 {
			l.Seconds = (e.Expect.Seconds + took.Seconds + 1) / 2
		}
	}
	if e.Kind != "" {
		k.Kinds[e.Kind] = l
		return
	}
	if !e.Mistaken {
		l = took // the assumption for small runs is no measurement
	}
	if !heavy(l, m) {
		delete(k.Commands, e.key())
		return
	}
	k.Commands[e.key()] = mistaken{l, time.Now()}
	for len(k.Commands) > maxCommands {
		oldest := ""
		for c, v := range k.Commands {
			if oldest == "" || v.At.Before(k.Commands[oldest].At) {
				oldest = c
			}
		}
		delete(k.Commands, oldest)
	}
}
