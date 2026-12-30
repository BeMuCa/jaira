// Package queue decides when the heavy commands of a machine run, whatever
// repository they belong to: each starts once what its kind takes, as measured
// on earlier runs, fits into the cores and the memory that are free. A command
// without a kind is small and starts at once unless the machine is full.
//
// There is no service behind it, only files under ~/.jaira/queue and locks the
// kernel holds. Everyone in the line has a file of its own and keeps it locked
// for as long as the process lives, so an entry whose lock can be had belongs
// to nobody any more: a killed process leaves nothing anybody has to clear up.
//
//	registry.lock  held for moments, around every look at the entries; whoever
//	               finds it held by the same one for staleAfter takes it away
//	<time>-<pid>.json  one per process in the line, in the order it came
//	loads.json     what each kind of run took on this machine, by repository
//
// Who runs is written into the entries, and only under registry.lock, so two
// never take the same free cores.
package queue

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"time"
)

// Entry is one process in the line.
type Entry struct {
	PID     int       `json:"pid"`
	Ticket  string    `json:"ticket"`
	Repo    string    `json:"repo"`
	Command string    `json:"command"`
	Queued  time.Time `json:"queued_at"`
	// Started is when its command got its turn; nil while it waits.
	Started *time.Time `json:"started_at"`
	// Kind is what the caller named it: suite, video, build. Empty is small.
	Kind string `json:"kind"`
	// Expect is what it is planned with, Measured whether that comes from
	// earlier runs, Used what it takes at the moment.
	Expect   Load `json:"expected"`
	Measured bool `json:"measured"`
	Used     Load `json:"used"`
	// Steady is the least it took at any look of the last half minute, zero
	// before it ran that long: what it holds on to, without the short peaks.
	Steady Load `json:"steady"`
	// Mistaken: started as small before, and was heavy.
	Mistaken bool `json:"mistaken_for_small"`
	// Inside is the process id of the small run this one was started in.
	Inside int `json:"inside,omitempty"`
	// LimitMB is the most memory it may take: until it starts what the caller
	// asked for, 0 for the usual limit; then what holds, 0 for none.
	LimitMB int `json:"limit_mb"`
	// Check is the key its result is kept under, "" when none is kept. Two with
	// the same one run one after the other.
	Check string `json:"check,omitempty"`
	// CommandPID is the process that was started for it, 0 before that and
	// where nobody can be suspended.
	CommandPID int `json:"command_pid"`
	// Why is what it waits for.
	Why string `json:"why"`
	// away: its process is suspended, and everybody goes past it until it goes on.
	away bool
}

// Heavy says that e stands in line instead of passing it by.
func (e Entry) Heavy() bool { return e.Kind != "" || e.Mistaken }

// suspended says that Ctrl-Z or its like has stopped e. 'queue run' may be
// stopped alone: while a part of its command works on, e counts as it did.
func (e Entry) suspended() bool {
	return state(e.PID) == "T" && (e.Started == nil || e.CommandPID == 0 || !e.works())
}

// mark names the run of e in the environment of everything it starts.
func (e Entry) mark() string { return fmt.Sprintf("%d-%d", e.PID, e.Queued.UnixNano()) }

// key recognises the command of e again without keeping it: it may carry a
// password.
func (e Entry) key() string {
	sum := sha256.Sum256([]byte(e.Repo + "\n" + e.Command))
	return hex.EncodeToString(sum[:16])
}

// poll is how often somebody waiting looks whether it is their turn.
const poll = 500 * time.Millisecond

// entryName is what join calls the file of a process.
var entryName = regexp.MustCompile(`^\d{20}-\d+\.json$`)

// share is how much of the cores one run has to find free at most: a machine
// is never quite idle, and one that wants all of it would never start.
const share = 0.75

// Whoever could be next but does not fit starts all the same after this long,
// a heavy one only when no other heavy one runs: what fills the machine may be
// a program that never ends.
const (
	patience      = 10 * time.Minute
	patienceSmall = 2 * time.Minute
)

// apart is how long after one small run that went out of patience the next may:
// those held back together run out of it together, and what the first one takes
// has to show before another comes on top. While small ones alone
// take share of the cores, which is as good as all of them, that is after
// patience only: most of these end, unlike what else may fill the machine.
const apart = 30 * time.Second

// steadyFor is how many seconds Entry.Steady goes back.
const steadyFor = 30

// overdue is how long a heavy run waits before small ones stop going past it.
const overdue = 5 * time.Minute

// tooLong says that e has waited for much longer than it is going to take, as
// far as earlier runs tell: it may be too light a command for the line.
func tooLong(e Entry, waited time.Duration) bool {
	return e.Measured && e.Expect.Seconds > 0 && waited >= 3*time.Duration(e.Expect.Seconds)*time.Second
}

// OutOfMemory is why Linux ended a run for lack of memory, "" when it did not.
type OutOfMemory string

const (
	OverLimit   OutOfMemory = "limit"   // it went over its own limit
	MachineFull OutOfMemory = "machine" // it was the first to go on a full machine
)

// ErrLimit is a run that never began, because what sets its memory limit failed.
var ErrLimit = errors.New("the command was not started: its memory limit could not be set")

// Slot is a place in the line, and the turn. Release gives it back.
type Slot struct {
	dir   string
	path  string
	e     Entry
	entry *os.File
	meter meter
	next  time.Time // since when nobody but the machine is in its way
	// NoLimit, unless nil, is called when the command is about to start without a
	// memory limit.
	NoLimit func()
	// OOM says afterwards whether Linux ended the command for lack of memory.
	OOM OutOfMemory
	// Stopped says afterwards that the command was stopped from outside. What
	// it exits with, 0 too, is then no result.
	Stopped bool
	// How often the command was looked at, and how often it had to share a
	// full machine then.
	looks, crowded int
	last           []Load // those of the last steadyFor seconds
	// The processor time seen while the machine was not full, and how long that was.
	freeWork    float64
	freeSeconds int
}

// Acquire joins the line in dir and returns once it is e's turn. joined is
// called with e as it is planned; waiting once, and only when it has to wait,
// with e, those ahead and the seconds that will take, -1 when nobody can say;
// slow once, when e has waited for much longer than its kind takes.
func Acquire(dir string, e Entry, joined func(Entry), waiting func(e Entry, ahead []Entry, seconds int), slow func(e Entry, waited time.Duration)) (*Slot, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	s := &Slot{dir: dir}
	readKnown(dir).expect(&e, s.meter.read())
	s.e = e
	if err := s.join(e); err != nil {
		return nil, err
	}
	joined(e)
	for told, warned := false, false; ; time.Sleep(poll) {
		line, me, err := s.try()
		if err != nil {
			s.Release()
			return nil, err
		}
		if s.e.Started != nil {
			return s, nil
		}
		if !told {
			ahead, seconds := Ahead(s.meter.last, line, me)
			waiting(s.e, ahead, seconds)
			told = true
		}
		if waited := time.Since(e.Queued); !warned && tooLong(s.e, waited) {
			slow(s.e, waited)
			warned = true
		}
	}
}

// admit says what line[me] has to wait for, "" when it can start. waited is
// for how long only the machine has been in its way; blocked is true while it
// is a heavy run instead.
func admit(m Machine, line []Entry, me int, waited time.Duration) (why string, blocked bool) {
	e := line[me]
	if m.FreeMB < m.FloorMB {
		// However long it waits: what runs already needs the rest.
		return fmt.Sprintf("only %d MB of memory are free, and below %d MB nothing starts", m.FreeMB, m.FloorMB), false
	}
	if twinRuns(line, e) {
		return "the same check runs already", true
	}
	// What the heavy runs take, the small ones, and what all were seen to use.
	heavy, little, ours := 0.0, 0.0, 0.0
	mem, heavies := m.FreeMB-m.FloorMB, 0
	crowding := false        // a small one just started out of patience
	earlier := -1            // the small one that has waited longest
	around := map[int]bool{} // runs whose load is that of one inside them
	waits := map[int]bool{}  // runs that sit there until one inside them starts
	for _, l := range line {
		if l.Inside != 0 {
			around[l.Inside] = around[l.Inside] || l.Started != nil
			waits[l.Inside] = waits[l.Inside] || l.Started == nil
		}
	}
	for i, l := range line {
		if l.away {
			continue // what it holds is not free, and more it does not take
		}
		if l.Started == nil {
			// One that waits for its twin takes nothing from those behind it.
			if i < me && e.Heavy() && l.Heavy() && !twinRuns(line, l) {
				return "its turn comes after " + l.name(), true
			}
			// Only one that has looked and found no room: the others are about to.
			if i < me && earlier < 0 && !l.Heavy() && l.Why != "" {
				earlier = i
			}
			continue
		}
		if !l.Heavy() && l.Started.Sub(l.Queued) >= patienceSmall && time.Since(*l.Started) < apart {
			crowding = true
		}
		if around[l.PID] {
			continue
		}
		// One not looked at yet uses nobody knows what. Taken for its plan here,
		// it would hide as much of what programs outside the queue use.
		ours += l.Used.Cores
		if waits[l.PID] {
			l.Expect = l.Used // or the one inside waits for what waits for it
		}
		takes := max(l.Expect.Cores, l.Used.Cores)
		mem -= max(0, l.Expect.MemMB-l.Used.MemMB) // what it has is not free any more
		switch {
		case l.Heavy():
			heavies++
			heavy += takes
		default:
			little += takes
		}
	}
	taken := heavy + little
	if !e.Heavy() && little == 0 {
		taken = 0 // one small run always goes beside the heavy ones
	}
	free := max(0, float64(m.Cores)-taken-max(0, m.Busy-ours))
	if e.Heavy() {
		if heavies == 0 && waited >= patience {
			return "", false
		}
		if need := min(e.Expect.Cores, share*float64(m.Cores)); need > free {
			return fmt.Sprintf("needs %.1f cores, %.1f of %d are free", need, free, m.Cores), heavies > 0
		}
	} else {
		// blocked, because this is no waiting for the machine.
		if h := heldFor(m, line, me); h >= 0 {
			return line[h].name() + " has waited long and goes first", true
		}
		// Not for ever: that one may be frozen, which state does not see.
		if earlier >= 0 && waited < patience {
			return "its turn comes after " + line[earlier].name(), false
		}
		if waited >= patienceSmall && !crowding && (little < share*float64(m.Cores) || waited >= patience) {
			return "", false
		}
		if free <= 0 {
			return fmt.Sprintf("all %d cores are taken", m.Cores), false
		}
	}
	if need := min(e.Expect.MemMB, m.MemMB*4/5); m.MemMB > 0 && need > mem {
		return fmt.Sprintf("needs %d MB of memory, %d MB are free", need, max(0, mem)), e.Heavy() && heavies > 0
	}
	return "", false
}

// twinRuns says that the same check as e runs already.
func twinRuns(line []Entry, e Entry) bool {
	return e.Check != "" && slices.ContainsFunc(line, func(l Entry) bool { return l.Started != nil && !l.away && l.Check == e.Check })
}

// heldFor is the place in line of the overdue heavy run the small line[me] lets
// go first, -1 when there is none. Not for longer than patience: the small ones
// in its way then do not end soon.
func heldFor(m Machine, line []Entry, me int) int {
	if line[me].Heavy() || time.Since(line[me].Queued) >= patience {
		return -1
	}
	return starved(m, line)
}

// starved is the place in line of the heavy run whose turn it would be, when it
// is overdue and fits beside the heavy ones that run; -1 otherwise. When it does
// not fit, small ones that wait would not help it. A running one counts with its
// plan, or with what it steadily takes above that. What the machine does at the
// moment does not count: it changes with every look, and one look is enough for
// a small one to slip in.
func starved(m Machine, line []Entry) int {
	var heavies []Entry
	next, at := -1, -1
	m.Busy, m.FreeMB = 0, m.MemMB
	for i, l := range line {
		if l.away || !l.Heavy() || l.Started == nil && (next >= 0 || twinRuns(line, l)) {
			continue
		}
		if l.Started == nil {
			next, at = len(heavies), i
		}
		l.Expect.Cores = max(l.Expect.Cores, l.Steady.Cores)
		l.Expect.MemMB = max(l.Expect.MemMB, l.Steady.MemMB)
		l.Used = Load{}
		heavies = append(heavies, l)
	}
	if next < 0 || time.Since(heavies[next].Queued) < overdue {
		return -1
	}
	if why, _ := admit(m, heavies, next, 0); why != "" {
		return -1
	}
	return at
}

// Ahead is who goes before line[me], those running included, and in how many
// seconds they are done one after the other; -1 when nobody can say. Before a
// small one that is the small ones, and the heavy one it is held back for.
func Ahead(m Machine, line []Entry, me int) (ahead []Entry, seconds int) {
	held := heldFor(m, line, me)
	running, queued, unknown := 0, 0, !line[me].Heavy()
	for i, l := range line {
		if i != held && (i == me || l.away || l.Heavy() != line[me].Heavy() || l.Started == nil && (i > me || twinRuns(line, l))) {
			continue
		}
		ahead = append(ahead, l)
		left := l.Expect.Seconds
		if l.Started != nil {
			left -= int(time.Since(*l.Started).Seconds())
			running = max(running, left)
		} else {
			queued += left
		}
		// Not measured yet, or longer at it than ever before.
		unknown = unknown || left <= 0
	}
	if unknown || len(ahead) == 0 {
		return ahead, -1
	}
	return ahead, running + queued
}

func (e Entry) name() string {
	n := e.Kind
	if n == "" {
		n = "a run"
	}
	if e.Ticket != "" {
		n += " of " + e.Ticket
	}
	return n
}

// rewrite changes something under the registry lock: change reads and says what
// to write. That is written only while the lock is still ours, else all of it
// again: somebody held up for staleAfter has read what others have changed
// since. What is left is a stop between the last look and the write itself.
func rewrite(dir string, change func() (write func() error)) error {
	for {
		unlock, still, err := registry(dir)
		if err != nil {
			return err
		}
		w := change()
		if !still() {
			unlock()
			continue
		}
		err = w()
		unlock()
		return err
	}
}

// join puts e at the end of the line.
func (s *Slot) join(e Entry) error {
	for {
		lost, err := s.joinOnce(e)
		if !lost {
			return err
		}
	}
}

// joinOnce makes the entry; lost says that the registry lock was taken away
// meanwhile and the entry with it, which was not locked yet.
func (s *Slot) joinOnce(e Entry) (lost bool, err error) {
	unlock, still, err := registry(s.dir)
	if err != nil {
		return false, err
	}
	defer unlock()
	s.path = filepath.Join(s.dir, fmt.Sprintf("%020d-%d.json", e.Queued.UnixNano(), e.PID))
	f, err := os.OpenFile(s.path, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0o600)
	if err != nil {
		return false, err
	}
	s.entry = f
	ok, err := tryLock(f)
	if err == nil && !ok {
		err = errors.New("somebody else holds it")
	}
	if err == nil {
		err = write(f, e)
	}
	if err != nil {
		f.Close()
		os.Remove(s.path)
		return false, fmt.Errorf("%s: %w", s.path, err)
	}
	if !still() && !same(f, s.path) {
		f.Close()
		return true, nil
	}
	return false, nil
}

// try takes the turn when s fits, and writes down why it does not otherwise.
func (s *Slot) try() (line []Entry, me int, err error) {
	m := s.meter.read()
	unlock, still, err := registry(s.dir)
	if err != nil {
		return nil, 0, err
	}
	defer unlock()
	all, err := live(s.dir, s.path)
	if err != nil {
		return nil, 0, err
	}
	me = -1
	for i, l := range all {
		if l.path == s.path {
			me = i
		}
		line = append(line, l.Entry)
	}
	if me < 0 {
		return nil, 0, fmt.Errorf("%s is gone", s.path)
	}
	// Others of its kind may have been measured since it came.
	was := s.e
	readKnown(s.dir).expect(&s.e, m)
	line[me] = s.e
	now := time.Now()
	if s.next.IsZero() {
		s.next = now
	}
	why, blocked := admit(m, line, me, now.Sub(s.next))
	if blocked {
		s.next = time.Time{}
	}
	// Held up for so long that somebody took the lock: what was read is old.
	if !still() {
		return line, me, nil
	}
	if why == "" {
		s.e.Started = &now
	}
	s.e.Why = why
	line[me] = s.e
	if s.e == was {
		return line, me, nil
	}
	return line, me, write(s.entry, s.e)
}

// limitMB is the most memory the command may take: half of the machine, more
// when its kind is known to need more, or what the caller said.
func (s *Slot) limitMB() int {
	if s.e.LimitMB > 0 {
		return s.e.LimitMB
	}
	mb := s.meter.last.MemMB / 2
	if s.e.Measured {
		mb = max(mb, min(s.e.Expect.MemMB*5/4, s.meter.last.MemMB*4/5))
	}
	return mb
}

// stoppedAt is the memory to learn from a run that went over its limit. Taken
// for what it needs, the limit itself would grow with every such run.
func (s *Slot) stoppedAt() int { return s.e.LimitMB * 4 / 5 }

// limited writes down the limit that holds, 0 for none.
func (s *Slot) limited(mb int) {
	if mb == 0 && s.NoLimit != nil {
		s.NoLimit()
	}
	s.e.LimitMB = mb
	s.save()
}

// save writes the entry down for the others.
func (s *Slot) save() {
	if unlock, _, err := registry(s.dir); err == nil {
		_ = write(s.entry, s.e)
		unlock()
	}
}

// LimitMB is the limit the command ran with, 0 for none.
func (s *Slot) LimitMB() int { return s.e.LimitMB }

// report writes down what the command takes at the moment.
func (s *Slot) report(used Load) {
	since := used.Seconds - s.e.Used.Seconds
	s.looks++
	if crowded(s.meter.read(), used) {
		s.crowded++
	} else {
		s.freeWork += used.Cores * float64(since)
		s.freeSeconds += since
	}
	s.last = append(s.last, used)
	steady := Load{}
	for len(s.last) > 1 && used.Seconds-s.last[1].Seconds >= steadyFor {
		s.last = s.last[1:]
	}
	if used.Seconds-s.last[0].Seconds >= steadyFor {
		steady = used
		for _, l := range s.last {
			steady.Cores, steady.MemMB = min(steady.Cores, l.Cores), min(steady.MemMB, l.MemMB)
		}
	}
	if unlock, _, err := registry(s.dir); err == nil {
		s.e.Used, s.e.Steady = used, steady
		if !s.e.Heavy() && used.Seconds >= int(patienceSmall.Seconds()) {
			// Not what a small run is taken for: from now on it counts with
			// what it took lately, a short dip left out.
			took := Load{}
			for _, l := range s.last {
				took.Cores += l.Cores / float64(len(s.last))
				took.MemMB = max(took.MemMB, l.MemMB)
			}
			s.e.Expect, s.e.Measured = took, true
		}
		_ = write(s.entry, s.e)
		unlock()
	}
}

// learn keeps what the command took for the next one of its kind.
func (s *Slot) learn(took Load, clean bool) {
	if s.looks == 0 { // over before the first one
		s.looks++
		if crowded(s.meter.read(), took) {
			s.crowded++
		}
	}
	_ = rewrite(s.dir, func() func() error {
		k := readKnown(s.dir)
		k.expect(&s.e, s.meter.last) // others may have ended meanwhile
		crowded := 2*s.crowded > s.looks
		if !crowded && s.freeSeconds > 0 {
			// The time it had to share a full machine does not make it lighter.
			// Nor heavier: what is left out are light looks, more than peaks.
			took.Cores = max(took.Cores, min(s.e.Expect.Cores, s.freeWork/float64(s.freeSeconds)))
		}
		k.learn(s.e, took, s.meter.last, clean, crowded)
		return func() error { return k.write(s.dir) }
	})
}

// Release leaves the line. Closing the file is what lets go of the lock.
func (s *Slot) Release() {
	unlock, _, err := registry(s.dir)
	s.entry.Close()
	os.Remove(s.path)
	if err == nil {
		unlock()
	}
}

// Status is the machine as it is now, the most each kind of run takes on it, and
// what it takes in each repository.
func Status(dir string) (m Machine, kinds map[string]Load, repos map[string]map[string]Load) {
	k := readKnown(dir)
	repos = map[string]map[string]Load{}
	for repo, of := range k.Repos {
		repos[repo] = map[string]Load{}
		for kind, l := range of {
			repos[repo][kind] = l.Load
		}
	}
	return new(meter).read(), k.kinds(), repos
}

// List returns everybody in the line in dir, those running first.
func List(dir string) ([]Entry, error) {
	out := []Entry{}
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return out, nil
	}
	unlock, _, err := registry(dir)
	if err != nil {
		return nil, err
	}
	defer unlock()
	line, err := live(dir, "")
	if err != nil {
		return nil, err
	}
	for _, l := range line {
		out = append(out, l.Entry)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Started != nil && out[j].Started == nil })
	return out, nil
}

type located struct {
	Entry
	path string
}

// live reads the line in order and removes the entries whose process is gone.
// own is the caller's entry, which is not probed. The registry lock has to be
// held: an entry just made and not locked yet would be taken for a dead one.
func live(dir, own string) ([]located, error) {
	files, err := os.ReadDir(dir) // sorted by name, which is by arrival
	if err != nil {
		return nil, err
	}
	var out []located
	for _, de := range files {
		// Only entries: whatever else nobody holds is not a dead process.
		if !entryName.MatchString(de.Name()) {
			continue
		}
		p := filepath.Join(dir, de.Name())
		if p != own {
			f, err := os.OpenFile(p, os.O_RDWR, 0)
			if err != nil {
				return nil, err
			}
			dead, err := tryLock(f)
			f.Close()
			if err != nil {
				return nil, fmt.Errorf("%s: %w", p, err)
			}
			if dead {
				os.Remove(p)
				continue
			}
		}
		l := located{path: p}
		// One that does not parse still has a living process behind it, so it
		// keeps its place, only without a name.
		if b, err := os.ReadFile(p); err == nil {
			_ = json.Unmarshal(b, &l.Entry)
		}
		l.away = p != own && l.suspended()
		if l.away && l.Started == nil {
			l.Why = "it is suspended, and the others go past it"
		}
		out = append(out, l)
	}
	return out, nil
}

// same says that path is still the file f has open.
func same(f *os.File, path string) bool {
	a, errA := f.Stat()
	b, errB := os.Stat(path)
	return errA == nil && errB == nil && os.SameFile(a, b)
}

func write(f *os.File, e Entry) error {
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	if err := f.Truncate(0); err != nil {
		return err
	}
	_, err = f.WriteAt(append(b, '\n'), 0)
	return err
}
