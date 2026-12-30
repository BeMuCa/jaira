package away

import (
	"encoding/json"
	"os"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"
)

func state(t *testing.T, home, project string) Stand {
	t.Helper()
	s, err := Of(home, project)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func set(t *testing.T, home, project string, s State, until time.Time) {
	t.Helper()
	if err := Set(home, project, s, until, false); err != nil {
		t.Fatal(err)
	}
}

func back(t *testing.T, home, project string, isWriting bool) Absence {
	t.Helper()
	was := backAll(t, home, project, isWriting)
	switch len(was) {
	case 0:
		return Absence{}
	case 1:
		return was[0]
	}
	t.Fatalf("more than one absence: %+v", was)
	return Absence{}
}

func backAll(t *testing.T, home, project string, isWriting bool) []Absence {
	t.Helper()
	was, err := Back(home, project, isWriting)
	if err != nil {
		t.Fatal(err)
	}
	if again, err := Back(home, project, isWriting); err != nil || !slices.EqualFunc(again, was, Absence.equal) {
		t.Errorf("not told yet, and gone: %+v, then %+v, %v", was, again, err)
	}
	if err := Told(home, project, was); err != nil {
		t.Fatal(err)
	}
	return was
}

// shift moves every time in the file, as if it had been written d ago.
func shift(t *testing.T, home string, d time.Duration) {
	t.Helper()
	f, err := read(home)
	if err != nil {
		t.Fatal(err)
	}
	move := func(e *entry) {
		at := []*time.Time{&e.Since, &e.Until}
		for i := range e.Untold {
			at = append(at, &e.Untold[i].From, &e.Untold[i].To)
		}
		for _, at := range at {
			if !at.IsZero() {
				*at = at.Add(-d)
			}
		}
	}
	if f.All != nil {
		move(f.All)
	}
	for p, e := range f.Projects {
		move(&e)
		f.Projects[p] = e
	}
	b, _ := json.Marshal(f)
	if err := os.WriteFile(path(home), b, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestTheStateIsPerProject(t *testing.T) {
	home := t.TempDir()
	set(t, home, "/a", Away, time.Time{})
	set(t, home, "/b", Phone, time.Time{})
	for project, want := range map[string]State{"/a": Away, "/b": Phone, "/c": Here} {
		if got := state(t, home, project).State; got != want {
			t.Errorf("%s is %s, want %s", project, got, want)
		}
	}
	info, err := os.Stat(path(home))
	if err != nil {
		t.Fatal(err)
	}
	// Windows has no permission bits; there the user's profile keeps others out.
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
		t.Errorf("away.json is readable for others: %v", info.Mode())
	}
}

// Set for all, 'away' ends only where the person writes again.
func TestWritingEndsAwayInOneProjectOnly(t *testing.T) {
	home := t.TempDir()
	set(t, home, "", Away, time.Time{})
	shift(t, home, time.Hour)
	if was := back(t, home, "/a", true); was.From.IsZero() || was.To.Sub(was.From) < 59*time.Minute {
		t.Errorf("the absence handed out is %+v", was)
	}
	if s := state(t, home, "/a"); s.State != Here || len(s.Untold) != 0 {
		t.Errorf("/a after writing: %+v", s)
	}
	if s := state(t, home, "/b"); s.State != Away || !s.IsAll {
		t.Errorf("/b must stay away: %+v", s)
	}
	if was := back(t, home, "/a", true); was != (Absence{}) {
		t.Errorf("told twice: %+v", was)
	}
}

func TestWritingLeavesThePhone(t *testing.T) {
	home := t.TempDir()
	set(t, home, "/a", Phone, time.Time{})
	if was := back(t, home, "/a", true); was != (Absence{}) || state(t, home, "/a").State != Phone {
		t.Errorf("writing on the phone ended it: %+v", state(t, home, "/a"))
	}
	back(t, home, "/a", false)
	if state(t, home, "/a").State != Here {
		t.Error("back leaves the phone on")
	}
	if _, err := os.Stat(path(home)); !os.IsNotExist(err) {
		t.Errorf("a file that says nothing stays: %v", err)
	}
}

// From away onto the phone the person is reachable again: the absence is told
// there, and the phone stays.
func TestFromAwayOntoThePhone(t *testing.T) {
	home := t.TempDir()
	set(t, home, "/a", Away, time.Time{})
	shift(t, home, time.Hour)
	set(t, home, "/a", Phone, time.Time{})
	if was := back(t, home, "/a", true); was.From.IsZero() || state(t, home, "/a").State != Phone {
		t.Errorf("absence %+v, then %+v", was, state(t, home, "/a"))
	}
}

func TestUntilEndsItByItselfAndTheAbsenceIsStillTold(t *testing.T) {
	for _, project := range []string{"", "/a"} {
		home := t.TempDir()
		set(t, home, project, Away, time.Now().Add(time.Hour))
		if state(t, home, "/a").State != Away {
			t.Fatal("not away before its time is over")
		}
		shift(t, home, 2*time.Hour)
		if s := state(t, home, "/a"); s.State != Here || len(s.Untold) != 1 {
			t.Errorf("after its time: %+v", s)
		}
		if was := back(t, home, "/a", true); was.To.Sub(was.From).Round(time.Minute) != time.Hour {
			t.Errorf("the absence lasted until its time, not until now: %+v", was)
		}
	}
}

// A state set for all replaces each project's own, but no absence is lost.
func TestSetForAllKeepsWhatIsNotToldYet(t *testing.T) {
	home := t.TempDir()
	set(t, home, "/a", Away, time.Time{})
	set(t, home, "/b", Phone, time.Time{})
	shift(t, home, time.Hour)
	set(t, home, "", Away, time.Time{})
	if s := state(t, home, "/b"); s.State != Away || !s.IsAll {
		t.Errorf("/b keeps its own state: %+v", s)
	}
	set(t, home, "", Here, time.Time{})
	for _, p := range []string{"/a", "/b", "/c"} {
		if s := state(t, home, p); s.State != Here {
			t.Errorf("%s is not back: %+v", p, s)
		}
	}
	if was := back(t, home, "/a", true); was.To.Sub(was.From) < 59*time.Minute {
		t.Errorf("/a was away from before: %+v", was)
	}
	if was := back(t, home, "/c", true); was.From.IsZero() || was.To.Sub(was.From) > time.Minute {
		t.Errorf("/c was away only while all were: %+v", was)
	}
}

// What happened between two absences happened with the person there: they are never
// told as one, whatever ended the first and whatever began the second.
func TestTwoAbsencesStayTwo(t *testing.T) {
	ends := map[string]func(t *testing.T, home string){
		"until": func(t *testing.T, home string) {},
		"here":  func(t *testing.T, home string) { set(t, home, "/a", Here, time.Time{}) },
		"phone": func(t *testing.T, home string) { set(t, home, "/a", Phone, time.Time{}) },
		"all":   func(t *testing.T, home string) { set(t, home, "", Here, time.Time{}) },
	}
	for name, end := range ends {
		for _, second := range []string{"/a", ""} {
			home := t.TempDir()
			until := time.Time{}
			if name == "until" {
				until = time.Now().Add(time.Hour)
			}
			set(t, home, "/a", Away, until)
			shift(t, home, time.Hour)
			end(t, home)
			shift(t, home, time.Hour)
			set(t, home, second, Away, time.Time{})
			shift(t, home, time.Hour)
			set(t, home, second, Here, time.Time{})
			was := backAll(t, home, "/a", true)
			if len(was) != 2 {
				t.Fatalf("%s, then away for %q: %+v", name, second, was)
			}
			if gap := was[1].From.Sub(was[0].To).Round(time.Minute); gap != time.Hour {
				t.Errorf("%s, then away for %q: the hour between them is %s", name, second, gap)
			}
		}
	}
}

// The end of a project's own absence is not moved to that of the rest.
func TestAnEarlierEndSurvivesBackForAll(t *testing.T) {
	home := t.TempDir()
	set(t, home, "", Away, time.Time{})
	shift(t, home, time.Hour)
	set(t, home, "/a", Here, time.Time{})
	shift(t, home, time.Hour)
	set(t, home, "", Here, time.Time{})
	if was := back(t, home, "/a", true); was.To.Sub(was.From).Round(time.Minute) != time.Hour {
		t.Errorf("/a was away for an hour, not %+v", was)
	}
	if was := back(t, home, "/b", true); was.To.Sub(was.From).Round(time.Minute) != 2*time.Hour {
		t.Errorf("/b was away for two: %+v", was)
	}
}

func TestToldLeavesAnAbsenceThatWentOn(t *testing.T) {
	home := t.TempDir()
	set(t, home, "/a", Away, time.Time{})
	was, err := Back(home, "/a", true)
	if err != nil {
		t.Fatal(err)
	}
	set(t, home, "/a", Away, time.Time{})
	if err := Told(home, "/a", was); err != nil {
		t.Fatal(err)
	}
	if s := state(t, home, "/a"); s.State != Away || len(s.Untold) != 1 {
		t.Errorf("the absence under way was taken off: %+v", s)
	}
}

func TestAnAbsenceLongOverIsNotTold(t *testing.T) {
	home := t.TempDir()
	set(t, home, "", Away, time.Now().Add(time.Hour))
	shift(t, home, 30*24*time.Hour)
	if was := back(t, home, "/a", true); was != (Absence{}) {
		t.Errorf("told a month later: %+v", was)
	}
}

func TestADamagedFileIsNamedAndLeftAlone(t *testing.T) {
	home := t.TempDir()
	if err := os.WriteFile(path(home), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if s, err := Of(home, "/a"); err == nil || s.State != Here {
		t.Errorf("Of = %+v, %v", s, err)
	}
	if err := Set(home, "/a", Away, time.Time{}, false); err == nil {
		t.Error("overwrote a file it could not read")
	}
}

func TestManyWritersLoseNothing(t *testing.T) {
	home := t.TempDir()
	projects := []string{"/a", "/b", "/c", "/d", "/e", "/f", "/g", "/h"}
	var wg sync.WaitGroup
	for _, p := range projects {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := Set(home, p, Away, time.Time{}, false); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	for _, p := range projects {
		if state(t, home, p).State != Away {
			t.Errorf("%s was lost", p)
		}
	}
}

// The mandate counts only beside an 'away' the person set, in each of the four
// combinations, and ends with the absence; the setting itself stays.
func TestTheMandateActsOnlyWhileThePersonIsAwayByTheirOwnWord(t *testing.T) {
	for _, tc := range []struct {
		name               string
		mandate            bool
		state              State
		isByPerson, isActs bool
	}{
		{"neither", false, Here, true, false},
		{"away alone", false, Away, true, false},
		{"the mandate alone", true, Here, true, false},
		{"both", true, Away, true, true},
		{"both, away set by an agent", true, Away, false, false},
		{"on the phone", true, Phone, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			if err := SetMandate(home, "/a", tc.mandate); err != nil {
				t.Fatal(err)
			}
			if err := Set(home, "/a", tc.state, time.Time{}, tc.isByPerson); err != nil {
				t.Fatal(err)
			}
			if s := state(t, home, "/a"); s.IsActing() != tc.isActs || s.Mandate != tc.mandate {
				t.Errorf("%+v acts=%v, want %v", s, s.IsActing(), tc.isActs)
			}
			if s := state(t, home, "/b"); s.Mandate || s.IsActing() {
				t.Errorf("another project has it too: %+v", s)
			}
			if _, err := Back(home, "/a", true); err != nil {
				t.Fatal(err)
			}
			if tc.state == Phone {
				return
			}
			if s := state(t, home, "/a"); s.IsActing() || s.Mandate != tc.mandate {
				t.Errorf("back again: %+v", s)
			}
		})
	}
}

// An agent that passes the person's word on may say when it ends, and never makes
// it last longer.
func TestAnAgentNeverMakesAnAbsenceThePersons(t *testing.T) {
	soon, later := time.Now().Add(time.Hour), time.Now().Add(2*time.Hour)
	for _, tc := range []struct {
		name         string
		first, again time.Time
		isPersons    bool
	}{
		{"the same", time.Time{}, time.Time{}, true},
		{"shorter", time.Time{}, soon, true},
		{"longer", soon, later, false},
		{"without an end", soon, time.Time{}, false},
	} {
		for _, target := range []string{"/a", ""} {
			t.Run(tc.name+" for "+target, func(t *testing.T) {
				home := t.TempDir()
				if err := Set(home, target, Away, tc.first, true); err != nil {
					t.Fatal(err)
				}
				if err := Set(home, target, Away, tc.again, false); err != nil {
					t.Fatal(err)
				}
				if s := state(t, home, "/a"); s.IsByPerson != tc.isPersons {
					t.Errorf("%+v, want by person %v", s, tc.isPersons)
				}
			})
		}
	}
	home := t.TempDir()
	set(t, home, "/a", Away, time.Time{})
	if s := state(t, home, "/a"); s.IsByPerson {
		t.Errorf("an agent's is the person's: %+v", s)
	}
	if err := Set(home, "/a", Away, soon, true); err != nil {
		t.Fatal(err)
	}
	if s := state(t, home, "/a"); !s.IsByPerson {
		t.Errorf("the person's word after it is not: %+v", s)
	}
}

func TestTheMandateEndsWithUntil(t *testing.T) {
	home := t.TempDir()
	if err := SetMandate(home, "/a", true); err != nil {
		t.Fatal(err)
	}
	if err := Set(home, "/a", Away, time.Now().Add(-time.Minute), true); err != nil {
		t.Fatal(err)
	}
	if s := state(t, home, "/a"); s.IsActing() {
		t.Errorf("over, and it acts: %+v", s)
	}
}

// 1CKBK7: one state per project, all set one by one or some by --all, and each answer.
func TestAnswerIsForEveryProjectThePersonIsAwayIn(t *testing.T) {
	for _, isAll := range []bool{false, true} {
		for _, isBack := range []bool{false, true} {
			home := t.TempDir()
			if isAll {
				if err := Set(home, "", Away, time.Time{}, true); err != nil {
					t.Fatal(err)
				}
			}
			for p, s := range map[string]State{"/a": Away, "/b": Away, "/phone": Phone, "/here": Here} {
				if err := Set(home, p, s, time.Time{}, p != "/b"); err != nil {
					t.Fatal(err)
				}
			}
			if err := SetMandate(home, "/a", true); err != nil {
				t.Fatal(err)
			}
			before := map[string]Stand{}
			for _, p := range []string{"/a", "/b", "/phone", "/here", "/new"} {
				before[p] = state(t, home, p)
			}
			if err := Answer(home, isBack); err != nil {
				t.Fatal(err)
			}
			for p, was := range before {
				got := state(t, home, p)
				want := was.State
				if isBack && was.State == Away {
					want = Here
				}
				if got.State != want || got.Mandate != was.Mandate || got.IsKept != (!isBack && was.State == Away) {
					t.Errorf("all=%v back=%v %s: %+v, was %+v", isAll, isBack, p, got, was)
				}
				if !isBack && (got.IsByPerson != was.IsByPerson || got.IsActing() != was.IsActing()) {
					t.Errorf("all=%v No changed whose it is at %s: %+v, was %+v", isAll, p, got, was)
				}
			}
			if was := backAll(t, home, "/a", true); (len(was) == 1) != isBack {
				t.Errorf("all=%v back=%v: told %+v", isAll, isBack, was)
			}
			if got := state(t, home, "/a"); (got.State == Here) != isBack {
				t.Errorf("all=%v back=%v: they wrote, and it is %+v", isAll, isBack, got)
			}
		}
	}
}

func TestNoHoldsForThatAbsenceAlone(t *testing.T) {
	ends := map[string]func(home string) error{
		"back":  func(home string) error { _, err := Back(home, "/a", false); return err },
		"yes":   func(home string) error { return Answer(home, true) },
		"phone": func(home string) error { return Set(home, "/a", Phone, time.Time{}, true) },
		"all":   func(home string) error { return Set(home, "", Here, time.Time{}, true) },
	}
	for name, end := range ends {
		home := t.TempDir()
		set(t, home, "/a", Away, time.Time{})
		if err := Answer(home, false); err != nil {
			t.Fatal(err)
		}
		set(t, home, "/a", Away, time.Now().Add(time.Hour))
		if !state(t, home, "/a").IsKept {
			t.Errorf("%s: a sooner end lost the No", name)
		}
		for _, until := range []time.Time{time.Now().Add(2 * time.Hour), {}} {
			set(t, home, "/a", Away, until)
			if state(t, home, "/a").IsKept {
				t.Errorf("%s: an agent stretched the No to %v", name, until)
			}
			set(t, home, "/a", Away, time.Now().Add(time.Hour))
			if err := Answer(home, false); err != nil {
				t.Fatal(err)
			}
			if err := Set(home, "/a", Away, until, true); err != nil || !state(t, home, "/a").IsKept {
				t.Errorf("%s: the person's own later end lost the No: %v", name, err)
			}
			set(t, home, "/a", Away, time.Now().Add(time.Hour))
		}
		if err := end(home); err != nil {
			t.Fatal(err)
		}
		if got := state(t, home, "/a"); got.IsKept || got.State == Away {
			t.Errorf("%s: %+v", name, got)
		}
		set(t, home, "/a", Away, time.Time{})
		if state(t, home, "/a").IsKept {
			t.Errorf("%s: the next absence is kept too", name)
		}
	}
	home := t.TempDir()
	set(t, home, "/a", Away, time.Now().Add(time.Hour))
	if err := Answer(home, false); err != nil {
		t.Fatal(err)
	}
	shift(t, home, 2*time.Hour)
	if got := state(t, home, "/a"); got.IsKept || got.State != Here {
		t.Errorf("until is over: %+v", got)
	}
}
