package queue

import (
	"encoding/json"
	"maps"
	"path/filepath"
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
)

// known is loads.json: what the runs on this machine have taken so far.
type known struct {
	// Kinds is from when a kind was one thing for all repositories. It is only
	// read, for a repository that has not measured the kind itself.
	Kinds map[string]Load `json:"kinds,omitempty"`
	// Repos is what each kind took in each repository, by the path of it.
	Repos map[string]map[string]dated `json:"repos"`
	// Commands are those started as small that were not, by Entry.key.
	Commands map[string]dated `json:"commands"`
}

type dated struct {
	Load
	At time.Time `json:"at"`
}

// maxCommands bounds the file: a script in a temporary folder has a new name
// every time.
const maxCommands = 200

// keep is how long a repository's measurement stays without a new one, or every
// clone in a temporary folder would stay. Whether the folder is still there is
// not asked: on a network drive that hangs, the whole line would.
const keep = 30 * 24 * time.Hour

// start is what a named run is taken for before the first one was measured:
// enough that no second heavy one runs beside it.
func start(m Machine) Load { return Load{Cores: share * float64(m.Cores), MemMB: m.MemMB / 4} }

// small is what a run without a kind is taken for.
var small = Load{Cores: 1, MemMB: 512}

// heavy says that l is too much for a run to pass by the line with.
func heavy(l Load, m Machine) bool {
	return l.Seconds >= 30 && l.Cores >= max(1.5, float64(m.Cores)/2) || m.MemMB > 0 && l.MemMB >= m.MemMB/4
}

// brief is how many seconds a run takes at most that says little about the next
// one: the tests may all have come out of a cache.
const brief = 5

// readKnown never fails: a file nobody can read is measured anew.
func readKnown(dir string) (k known) {
	if b, err := ticket.ReadAtomic(filepath.Join(dir, "loads.json")); err == nil {
		_ = json.Unmarshal(b, &k)
	}
	if k.Kinds == nil {
		k.Kinds = map[string]Load{}
	}
	if k.Repos == nil {
		k.Repos = map[string]map[string]dated{}
	}
	if k.Commands == nil {
		k.Commands = map[string]dated{}
	}
	return k
}

func (k known) write(dir string) error {
	for repo, kinds := range k.Repos {
		maps.DeleteFunc(kinds, func(_ string, l dated) bool { return !l.At.IsZero() && time.Since(l.At) > keep })
		if len(kinds) == 0 {
			delete(k.Repos, repo)
		}
	}
	b, err := json.MarshalIndent(k, "", "  ")
	if err != nil {
		return err
	}
	return ticket.WriteAtomicPrivate(filepath.Join(dir, "loads.json"), append(b, '\n'))
}

// kinds is the most each kind took in any repository.
func (k known) kinds() map[string]Load {
	most := map[string]Load{}
	for _, kinds := range k.Repos {
		for kind, l := range kinds {
			was, ok := most[kind]
			most[kind] = Load{Cores: max(l.Cores, was.Cores), MemMB: max(l.MemMB, was.MemMB), Seconds: max(l.Seconds, was.Seconds),
				Assumed: l.Assumed && (was.Assumed || !ok), MemAssumed: l.MemAssumed && (was.MemAssumed || !ok)}
		}
	}
	for kind, l := range k.Kinds {
		if _, ok := most[kind]; !ok {
			most[kind] = l
		}
	}
	return most
}

// expect fills in what e is going to take.
func (k known) expect(e *Entry, m Machine) {
	if e.Kind != "" {
		if l, ok := k.Repos[e.Repo][e.Kind]; ok {
			e.Expect, e.Measured = l.Load, true
			return
		}
		if e.Expect, e.Measured = k.Kinds[e.Kind]; !e.Measured {
			e.Expect = start(m)
		} else if least := start(m).Cores; e.Expect.Cores < least {
			// The small runs of another repository may have lowered it.
			e.Expect.Cores, e.Expect.Assumed = least, true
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
// more, and so can one on a crowded machine: planned with the little they were
// given, ever more of a kind would start side by side.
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
	whole, long := clean && !crowded, took.Seconds > brief
	// An assumed number is one until a long run has shown it: what that took
	// counts as it is, unless the run may have been cut short below it. Memory
	// above the number was really taken, however brief the run.
	l.Assumed, l.MemAssumed = l.Assumed || !e.Measured, l.MemAssumed || !e.Measured
	if l.Assumed && long && (whole || took.Cores >= l.Cores) {
		l.Cores, l.Assumed = took.Cores, false
	}
	if l.MemAssumed && (long && clean || took.MemMB >= l.MemMB) { // on a full machine too
		l.MemMB, l.MemAssumed = took.MemMB, false
	}
	l.Cores = towards(l.Cores, took.Cores, whole)
	l.MemMB = int(towards(float64(l.MemMB), float64(took.MemMB), whole))
	if clean {
		l.Seconds = took.Seconds
		if e.Measured && e.Expect.Seconds > 0 {
			l.Seconds = (e.Expect.Seconds + took.Seconds + 1) / 2
		}
	}
	if e.Kind != "" {
		if k.Repos[e.Repo] == nil {
			k.Repos[e.Repo] = map[string]dated{}
		}
		k.Repos[e.Repo][e.Kind] = dated{l, time.Now()}
		return
	}
	if !e.Mistaken {
		l = took // the assumption for small runs is no measurement
	}
	if !heavy(l, m) {
		delete(k.Commands, e.key())
		return
	}
	k.Commands[e.key()] = dated{l, time.Now()}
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
