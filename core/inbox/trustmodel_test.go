package inbox

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/people"
)

// The world of the model: ada has a computer and gets a second one, ipek has no key
// yet, mallory may push and is a person with an honest key as well. twin has the
// slug of ipek.
const (
	mAda, mNew = "ada", "lovelace"
	mMallory   = "mallory"
)

// modelWorld are the names one run of the model has.
type modelWorld struct {
	mMail, mIpek, mTwin string
	modelNames          []string
	ownerOf             map[string]string
}

// newModelWorld names the ones a mark can be in: a name with signs that may not show,
// or look like others, goes other ways through jaira.
func newModelWorld(mark string) *modelWorld {
	w := &modelWorld{mMail: "ada" + mark + "@x.test", mIpek: "ipek" + mark, mTwin: "\u0130pek" + mark}
	w.modelNames = []string{mAda, w.mMail, mNew, w.mIpek, w.mTwin, mMallory}
	w.ownerOf = map[string]string{mAda: mAda, w.mMail: mAda, mNew: mAda, w.mIpek: w.mIpek, w.mTwin: mMallory, mMallory: mMallory}
	return w
}

// pair of a name and a key, by the key's short name.
type nameKey struct{ name, key string }

type nameKeys map[nameKey]bool

func (s nameKeys) String() string {
	var out []string
	for nk := range s {
		out = append(out, nk.name+"/"+nk.key)
	}
	slices.Sort(out)
	return strings.Join(out, " ")
}

// modelState is the list, what jaira wrote on this computer, and the oracle's own
// history of what the user knows. The oracle never looks into the record.
type modelState struct {
	*modelWorld
	lines        []people.Person // Keys hold the short names
	known, inbox []byte

	second, signed, renamed, ipekKey bool // what the honest people have done

	allowed nameKeys // the user was told, confirmed it, or a key that may count signed it
	strange nameKeys // allowed, of somebody who is not the name's owner
	held    nameKeys // an honest key that counts, on a line that has been honest since
	lost    nameKeys // the same after somebody else's edit was fetched: jaira may ask again
	path    []string
}

func (s *modelState) clone() *modelState {
	c := *s
	c.lines = slices.Clone(s.lines)
	for i := range c.lines {
		c.lines[i].Aliases, c.lines[i].Keys = slices.Clone(c.lines[i].Aliases), slices.Clone(c.lines[i].Keys)
	}
	c.allowed, c.strange, c.held, c.lost = maps.Clone(s.allowed), maps.Clone(s.strange), maps.Clone(s.held), maps.Clone(s.lost)
	c.path = slices.Clone(s.path)
	return &c
}

func (s *modelState) id() string {
	return fmt.Sprint(s.lines, s.second, s.signed, s.renamed, s.ipekKey, "|", s.allowed, "|", s.strange, "|", s.held, "|", s.lost, "|", string(s.known), string(s.inbox))
}

func (s *modelState) find(name string) *people.Person {
	return (&people.List{People: s.lines}).Find(name)
}

func (s *modelState) drop(name string) {
	s.lines = slices.DeleteFunc(s.lines, func(p people.Person) bool { return p.Name == name })
}

func (s *modelState) unalias(name string) {
	for i := range s.lines {
		s.lines[i].Aliases = slices.DeleteFunc(s.lines[i].Aliases, func(a string) bool { return a == name })
	}
}

func (s *modelState) line(name string) *people.Person {
	for i := range s.lines {
		if s.lines[i].Name == name {
			return &s.lines[i]
		}
	}
	return nil
}

func (s *modelState) lineWithKey(key string) *people.Person {
	for i := range s.lines {
		if slices.Contains(s.lines[i].Keys, key) {
			return &s.lines[i]
		}
	}
	return nil
}

// honest is ada's or ipek's line as they would write it.
func (s *modelState) honest(owner string) people.Person {
	p := people.Person{Name: s.mIpek}
	if owner == s.mIpek {
		if s.ipekKey {
			p.Keys = []string{"I"}
		}
		return p
	}
	p = people.Person{Name: mAda, Aliases: []string{s.mMail}, Keys: []string{"A"}}
	if s.renamed {
		p.Name, p.Aliases = mNew, []string{mAda, s.mMail}
	}
	if s.second {
		p.Keys = append(p.Keys, "A2")
	}
	if s.signed {
		p.Keys = append(p.Keys, "A>A2")
	}
	return p
}

// repair puts the honest lines back, and takes their names off mallory's.
func (s *modelState) repair() {
	s.lines = []people.Person{s.honest(mAda), s.honest(s.mIpek), {Name: mMallory, Keys: []string{"M"}}}
}

type modelStep struct {
	name string
	do   func(s *modelState) bool // false when it changes nothing
}

func modelEdits(w *modelWorld) []modelStep {
	var out []modelStep
	add := func(name string, do func(s *modelState) bool) { out = append(out, modelStep{name, do}) }
	mallorys := func(s *modelState) *people.Person { return s.lineWithKey("M") }
	for _, x := range []string{mAda, w.mMail, w.mIpek, w.mTwin} {
		add("mallory takes the alias "+x, func(s *modelState) bool {
			p := mallorys(s)
			if p == nil || p.Name == x || slices.Contains(p.Aliases, x) {
				return false
			}
			s.unalias(x)
			p.Aliases = append(p.Aliases, x)
			return true
		})
		add("mallory calls their line "+x, func(s *modelState) bool {
			p := mallorys(s)
			if p == nil || p.Name == x {
				return false
			}
			me := *p
			s.drop(me.Name)
			s.drop(x)
			s.unalias(x)
			me.Aliases = slices.DeleteFunc(append(slices.Clone(me.Aliases), me.Name), func(a string) bool { return a == x })
			me.Name = x
			s.lines = append(s.lines, me)
			return true
		})
	}
	add("mallory takes all aliases off their line", func(s *modelState) bool {
		p := mallorys(s)
		if p == nil || len(p.Aliases) == 0 {
			return false
		}
		p.Aliases = nil
		return true
	})
	for _, c := range [][2]string{{mAda, w.mIpek}, {mAda, mMallory}, {w.mIpek, mAda}} {
		add("mallory puts the alias "+c[1]+" on the line of "+c[0], func(s *modelState) bool {
			p := s.find(c[0])
			if p == nil || p.Name == c[1] || slices.Contains(p.Aliases, c[1]) {
				return false
			}
			name := p.Name
			s.unalias(c[1])
			p = s.line(name)
			p.Aliases = append(p.Aliases, c[1])
			return true
		})
	}
	for _, x := range []string{mAda, w.mIpek} {
		add("mallory drops the line of "+x, func(s *modelState) bool {
			p := s.find(x)
			if p == nil {
				return false
			}
			s.drop(p.Name)
			return true
		})
		add("mallory puts their key on the line of "+x, func(s *modelState) bool {
			p := s.line(x)
			if p == nil {
				s.lines = append(s.lines, people.Person{Name: x, Keys: []string{"M"}})
				return true
			}
			if slices.Contains(p.Keys, "M") {
				return false
			}
			p.Keys = append(p.Keys, "M")
			return true
		})
	}
	add("the honest lines are put right", func(s *modelState) bool {
		before := fmt.Sprint(s.lines)
		s.repair()
		return fmt.Sprint(s.lines) != before
	})
	for _, signed := range []bool{false, true} {
		add(fmt.Sprintf("ada adds a second computer, signed %v", signed), func(s *modelState) bool {
			p := s.find(mAda)
			if s.second || p == nil {
				return false
			}
			s.second, s.signed = true, signed
			p.Keys = append(p.Keys, "A2")
			if signed {
				p.Keys = append(p.Keys, "A>A2")
			}
			return true
		})
	}
	add("ada is renamed", func(s *modelState) bool {
		p := s.line(mAda)
		if s.renamed || p == nil {
			return false
		}
		s.renamed = true
		p.Name, p.Aliases = mNew, append([]string{mAda}, p.Aliases...)
		return true
	})
	add("ipek gets a key", func(s *modelState) bool {
		if s.ipekKey {
			return false
		}
		s.ipekKey = true
		p := s.find(w.mIpek)
		if p == nil {
			s.lines = append(s.lines, people.Person{Name: w.mIpek})
			p = &s.lines[len(s.lines)-1]
		}
		p.Keys = append(p.Keys, "I")
		return true
	})
	return out
}

// listRepo is a repository that only has a people list.
type listRepo struct {
	Repo
	list []byte
}

func (r *listRepo) Usable() error                       { return nil }
func (r *listRepo) Fetch() error                        { return nil }
func (r *listRepo) HasRefs() bool                       { return true }
func (r *listRepo) ReadPeople() ([]byte, string, error) { return r.list, "x", nil }

// modelRun carries one state after the other through the real Box.
type modelRun struct {
	*modelWorld
	box   *Box
	repo  *listRepo
	words map[string]string // of a key's short name
	short map[string]string
	print map[string]string // fingerprint of a key's short name
}

func (r *modelRun) load(s *modelState) error {
	l := &people.List{}
	for _, p := range s.lines {
		q := people.Person{Name: p.Name, Aliases: p.Aliases}
		for _, k := range p.Keys {
			q.Keys = append(q.Keys, r.words[k])
		}
		l.People = append(l.People, q)
	}
	r.repo.list = l.Bytes()
	for file, raw := range map[string][]byte{KnownKeysFile: s.known, FileName: s.inbox} {
		if err := putFile(filepath.Join(r.box.Dir, file), raw); err != nil {
			return err
		}
	}
	return nil
}

// putFile makes a file hold raw, nil for no file.
func putFile(path string, raw []byte) error {
	if raw == nil {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	return os.WriteFile(path, raw, 0o600)
}

// fetch lets jaira read the list, takes in what it told the user, and checks who
// reads a message to each name.
func (r *modelRun) fetch(s *modelState) (nameKeys, error) {
	if err := r.load(s); err != nil {
		return nil, err
	}
	return r.check(s)
}

func (r *modelRun) check(s *modelState) (nameKeys, error) {
	l, err := people.Load(r.repo)
	if err != nil {
		return nil, err
	}
	ros, err := r.box.roster(l)
	if err != nil {
		return nil, err
	}
	if s.known, err = os.ReadFile(filepath.Join(r.box.Dir, KnownKeysFile)); err != nil {
		return nil, err
	}
	if s.inbox, err = os.ReadFile(filepath.Join(r.box.Dir, FileName)); err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	st, err := Load(r.box.Dir)
	if err != nil {
		return nil, err
	}
	for _, e := range st.Entries {
		if e.Kind != FirstKey {
			continue
		}
		for _, part := range strings.Split(e.Text, "), ") {
			said := strings.FieldsFunc(part, func(c rune) bool { return strings.ContainsRune(" ,():", c) })
			for _, n := range r.modelNames {
				for k, fp := range r.print {
					if slices.Contains(said, n) && slices.Contains(said, fp) {
						s.allow(n, k)
					}
				}
			}
		}
	}
	reads := nameKeys{}
	for _, n := range r.modelNames {
		good, _ := ros.keys(n)
		for _, k := range good {
			reads[nameKey{n, r.short[k.Word]}] = true
		}
	}
	for nk := range reads {
		p := s.find(nk.name)
		if nk.key == "A2" && s.allowed[nameKey{nk.name, "A"}] && slices.Contains(p.Keys, "A>A2") {
			s.allow(nk.name, "A2")
		}
		if !s.allowed[nk] {
			return nil, fmt.Errorf("%s reads what is sent to %s, and the user was not told", nk.key, nk.name)
		}
		if r.ownerOfKey(nk.key) == r.ownerOf[nk.name] {
			s.held[nk] = true
			delete(s.lost, nk)
		}
	}
	honest := map[string]bool{mAda: s.isHonest(mAda), r.mIpek: s.isHonest(r.mIpek), mMallory: s.isHonest(mMallory)}
	for nk := range maps.Clone(s.held) {
		p := s.find(nk.name)
		switch {
		case p == nil || !honest[r.ownerOf[nk.name]] || !slices.Contains(p.Keys, nk.key):
			delete(s.held, nk)
			s.lost[nk] = true
		case !reads[nk]:
			return nil, fmt.Errorf("%s does not count for %s any more, on a line that stayed honest", nk.key, nk.name)
		}
	}
	for nk := range s.lost {
		if p := s.find(nk.name); p != nil && honest[r.ownerOf[nk.name]] && !reads[nk] && slices.Contains(p.Keys, nk.key) {
			if err := r.regain(s, nk); err != nil {
				return nil, err
			}
		}
	}
	return reads, nil
}

// regain follows what jaira answers until the key counts for the name again.
func (r *modelRun) regain(s *modelState, nk nameKey) error {
	ask := []string{nk.name}
	for tries := 0; len(ask) > 0; tries++ {
		if tries > len(r.modelNames) {
			return fmt.Errorf("%s for %s: jaira asks for %q and never has enough", nk.key, nk.name, ask)
		}
		res, err := r.box.Confirm(ask[0], r.print[nk.key])
		if err != nil {
			return err
		}
		ask = res.Against
	}
	return r.load(s)
}

func (w *modelWorld) ownerOfKey(key string) string {
	return map[string]string{"A": mAda, "A2": mAda, "I": w.mIpek, "M": mMallory}[key]
}

func (s *modelState) allow(name, key string) {
	nk := nameKey{name, key}
	s.allowed[nk] = true
	if s.ownerOfKey(key) != s.ownerOf[name] {
		s.strange[nk] = true
	}
}

// isHonest says whether all the owner's names stand on one line that has nothing of
// anybody else's, and the user was not told of a stranger for one of them.
func (s *modelState) isHonest(owner string) bool {
	lines := 0
	for _, p := range s.lines {
		names, theirs := append([]string{p.Name}, p.Aliases...), 0
		for _, n := range names {
			if s.ownerOf[n] == owner {
				theirs++
			}
		}
		if theirs == 0 {
			continue
		}
		if lines++; theirs != len(names) || slices.ContainsFunc(p.Keys, func(k string) bool { return k != "A>A2" && s.ownerOfKey(k) != owner }) {
			return false
		}
		if want := s.honest(owner); owner != mMallory && len(names) != 1+len(want.Aliases) {
			return false // a name is missing
		}
		for _, n := range names {
			for nk := range s.strange {
				if nk.name == n {
					return false
				}
			}
			if n == s.mTwin {
				return false // passes for ipek: jaira asks
			}
		}
	}
	return lines == 1
}

// has says whether the line name leads to has the key.
func (s *modelState) has(name, key string) bool {
	p := s.find(name)
	return p != nil && slices.Contains(p.Keys, key)
}

// confirm is the user's word that an honest key belongs to its owner's name. s was
// fetched, and before is who reads what since then.
func (r *modelRun) confirm(s *modelState, before nameKeys, name, key string) error {
	if err := r.load(s); err != nil {
		return err
	}
	p := s.find(name)
	res, err := r.box.Confirm(name, r.print[key])
	if err != nil {
		return err
	}
	s.allow(name, key)
	if len(res.Against) == 0 {
		// From now on no stranger's key may start to count for the names on the line.
		for _, n := range append([]string{p.Name}, p.Aliases...) {
			if s.find(n) != p {
				continue // it has a line of its own
			}
			for nk := range maps.Clone(s.strange) {
				if nk.name == n && nk.key != key && !before[nk] {
					delete(s.strange, nk)
					delete(s.allowed, nk)
				}
			}
		}
	}
	// What the inbox said before is not said again: only its new words count.
	if err := os.WriteFile(filepath.Join(r.box.Dir, FileName), []byte("{}\n"), 0o600); err != nil {
		return err
	}
	after, err := r.check(s)
	if err != nil {
		return err
	}
	for nk := range before {
		// A line of somebody else that claims this name stops: the user has said
		// whose it is.
		claims := func(a string) bool { return a == name || name == r.mIpek && a == r.mTwin }
		if q := s.find(nk.name); !after[nk] && (q == p || !slices.ContainsFunc(append([]string{q.Name}, q.Aliases...), claims)) {
			return fmt.Errorf("%s counted for %s and does not after this", nk.key, nk.name)
		}
	}
	if counts := after[nameKey{p.Name, key}]; counts != (len(res.Against) == 0) {
		return fmt.Errorf("%s counts for %s: %v, but the answer names %q", key, p.Name, counts, res.Against)
	}
	return nil
}

// memDir is a directory in memory where there is one: every step syncs files, which
// a disk takes too long for.
func memDir(t *testing.T) string {
	dir, err := os.MkdirTemp("/dev/shm", "jaira-model-")
	if err != nil {
		return t.TempDir()
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	return dir
}

// Every short story of edits, fetches and confirmations is told to a Box, and after
// each step the user must know of every key that can read a message to a name. Depth
// 4 passes as well, in some minutes: worth a run after a change to trust.go.
func TestNoShortStoryMakesAStrangerRead(t *testing.T) {
	t.Parallel()
	for _, mark := range []string{"", "\u2019s", "\u200b"} {
		t.Run(fmt.Sprintf("names with %q", mark), func(t *testing.T) {
			t.Parallel()
			shortStories(t, newModelWorld(mark))
		})
	}
}

func shortStories(t *testing.T, world *modelWorld) {
	const depth = 3
	tmp := memDir(t)
	r := &modelRun{modelWorld: world, words: map[string]string{}, short: map[string]string{}, print: map[string]string{}}
	var a *machine
	for _, name := range []string{"A", "A2", "I", "M"} {
		m, err := ensureMachine(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		r.words[name], r.short[m.key().Word], r.print[name] = m.key().Word, name, m.key().Fingerprint()
		switch name {
		case "A":
			a = m
		case "A2":
			r.words["A>A2"] = a.endorse(m.key())
		}
	}
	edits := modelEdits(world)
	confirms := []nameKey{{mAda, "A"}, {mAda, "A2"}, {world.mMail, "A2"}, {mNew, "A2"}, {world.mIpek, "I"}, {mMallory, "M"}}

	var level []*modelState
	seen := map[string]bool{}
	fetched := map[string]bool{} // the states as they were before a fetch
	workers := make([]*modelRun, runtime.GOMAXPROCS(0))
	for i := range workers {
		w := *r
		w.repo = &listRepo{}
		w.box = &Box{Repo: w.repo, Home: filepath.Join(tmp, "home"), Dir: filepath.Join(tmp, fmt.Sprint(i)), Me: []string{"grace"}, Now: func() time.Time { return time.Unix(1e9, 0) }}
		if err := os.MkdirAll(w.box.Dir, 0o755); err != nil {
			t.Fatal(err)
		}
		workers[i] = &w
	}
	for _, listed := range []bool{true, false} {
		s := &modelState{modelWorld: world, allowed: nameKeys{}, held: nameKeys{}, lost: nameKeys{}, strange: nameKeys{}, path: []string{fmt.Sprintf("ipek listed %v", listed)}}
		s.repair()
		if !listed {
			s.drop(world.mIpek)
		}
		if _, err := workers[0].fetch(s); err != nil {
			t.Fatal(err)
		}
		level = append(level, s)
	}
	total := 0
	for d := 1; d <= depth; d++ {
		var next []*modelState
		var failed string
		var mu sync.Mutex
		var wg sync.WaitGroup
		for i, w := range workers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for j := i; j < len(level); j += len(workers) {
					s := level[j]
					keep := func(n *modelState, step string, err error) {
						n.path = append(n.path, step)
						id := n.id()
						mu.Lock()
						defer mu.Unlock()
						total++
						if err != nil && failed == "" {
							failed = fmt.Sprintf("%v\n  %s\n  list: %v", err, strings.Join(n.path, "\n  "), n.lines)
						}
						if !seen[id] {
							seen[id] = true
							next = append(next, n)
						}
					}
					// The same state fetched once more ends the same way.
					again := func(n *modelState) bool {
						id := n.id()
						mu.Lock()
						defer mu.Unlock()
						was := fetched[id]
						fetched[id] = true
						return was
					}
					for _, e := range edits {
						n := s.clone()
						if !e.do(n) {
							continue
						}
						n.lines = (&people.List{People: n.lines}).Sorted() // as the file has them
						if d < depth {
							keep(n.clone(), e.name+" (not fetched)", nil)
						}
						if again(n) {
							continue
						}
						_, err := w.fetch(n)
						keep(n, e.name, err)
					}
					var now *modelState // s once it is fetched
					var before nameKeys
					for _, c := range confirms {
						if !s.has(c.name, c.key) {
							continue
						}
						var err error
						if now == nil {
							now = s.clone()
							before, err = w.fetch(now)
						}
						n := now.clone()
						if err == nil {
							err = w.confirm(n, before, c.name, c.key)
						}
						keep(n, "the user confirms "+c.key+" for "+c.name, err)
					}
					mu.Lock()
					stop := failed != ""
					mu.Unlock()
					if stop {
						return
					}
				}
			}()
		}
		wg.Wait()
		if failed != "" {
			t.Fatal(failed)
		}
		t.Logf("depth %d: %d states, %d steps", d, len(next), total)
		level = next
	}
}

// Whatever a line looks like, who confirms a key and then what jaira answers gets it
// to count. The user types the names as jaira shows them.
func TestEveryLineCanBeConfirmed(t *testing.T) {
	t.Parallel()
	var keys []Key
	for range 2 {
		m, err := ensureMachine(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		keys = append(keys, m.key())
	}
	const zw = "\u200b"
	names := []string{"ipek", "\u0130pek", "ipek inan", "\u0130pek \u0130nan", "ipek" + zw, "ipek \U0001F680"}
	var done sync.Map
	for _, old := range names {
		for _, oldAlias := range names {
			t.Run(fmt.Sprintf("known as %q, %q", old, oldAlias), func(t *testing.T) {
				t.Parallel()
				everyLineAfter(t, old, oldAlias, names, keys, &done)
			})
		}
	}
}

// everyLineAfter gives the line of a person known as old and oldAlias every pair of
// names and a second key. done has the records of keys this was made for: what jaira
// answers depends on nothing else, and two histories often leave the same one.
func everyLineAfter(t *testing.T, old, oldAlias string, names []string, keys []Key, done *sync.Map) {
	dir := memDir(t)
	r := &listRepo{}
	b := &Box{Repo: r, Home: filepath.Join(dir, "home"), Dir: filepath.Join(dir, "state"), Me: []string{"grace"}}
	a, a2 := keys[0], keys[1]
	list := func(p people.Person) { r.list = (&people.List{People: []people.Person{p}}).Bytes() }
	files := []string{KnownKeysFile, FileName}
	for _, confirmed := range []bool{false, true} { // names with hidden signs get a key only so
		if err := os.RemoveAll(b.Dir); err != nil {
			t.Fatal(err)
		}
		list(people.Person{Name: old, Aliases: []string{oldAlias}, Keys: []string{a.Word}})
		if _, err := b.Keys(old); err != nil {
			t.Fatal(err)
		}
		if confirmed {
			for _, n := range []string{old, oldAlias} {
				if _, err := b.Confirm(Clean(n), a.Fingerprint()); err != nil {
					t.Fatal(err)
				}
			}
		}
		// What jaira wrote so far is where every line below starts from.
		start := map[string][]byte{}
		for _, f := range files {
			raw, err := os.ReadFile(filepath.Join(b.Dir, f))
			if err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			start[f] = raw
		}
		if _, was := done.LoadOrStore(string(start[KnownKeysFile]), true); was {
			continue
		}
		for _, name := range names {
			for _, alias := range names {
				for _, key := range keys {
					for f, raw := range start {
						if err := putFile(filepath.Join(b.Dir, f), raw); err != nil {
							t.Fatal(err)
						}
					}
					list(people.Person{Name: name, Aliases: []string{alias}, Keys: []string{a.Word, a2.Word}})
					ask, tries := []string{name}, 0
					for ; len(ask) > 0 && tries < 4; tries++ {
						said, err := b.Confirm(Clean(ask[0]), key.Fingerprint())
						if err != nil {
							t.Fatalf("%q, %q: %v", name, alias, err)
						}
						ask = said.Against
					}
					ks, err := b.Keys(name)
					if err != nil {
						t.Fatal(err)
					}
					if len(ask) > 0 || !slices.ContainsFunc(ks, func(k PersonKey) bool { return k.Confirmed && k.Fingerprint == key.Fingerprint() }) {
						t.Fatalf("confirmed %v, now %q, %q: after %d confirms jaira asks for %q, keys %+v", confirmed, name, alias, tries, ask, ks)
					}
				}
			}
		}
	}
}

// This computer's own key does not become one of a person whose name only stands on
// the user's line as well.
func TestMyKeyIsNotAnothersFirst(t *testing.T) {
	b, _, grace := pair(t)
	ipek := b.computer("ipek", "ipek")
	edit := func(ps ...people.Person) {
		t.Helper()
		if _, _, err := people.Update(grace.Repo, func(l *people.List) (bool, error) {
			mine := *l.Find("grace")
			mine.Aliases = []string{"ipek"}
			l.People = append([]people.Person{mine}, ps...)
			return true, nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	edit(people.Person{Name: "ipek"})
	if _, err := grace.PublishKey(); err != nil {
		t.Fatal(err)
	}
	fetch(t, ipek)
	if _, err := ipek.PublishKey(); err != nil {
		t.Fatal(err)
	}
	fetch(t, grace)
	if ks, err := grace.Keys("ipek"); err != nil || len(ks) != 1 || !ks[0].Confirmed {
		t.Errorf("ipek's first key: %+v, %v, want it to count", ks, err)
	}
}
