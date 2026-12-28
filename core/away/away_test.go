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
	if err := Set(home, project, s, until); err != nil {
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
	if err := Set(home, "/a", Away, time.Time{}); err == nil {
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
			if err := Set(home, p, Away, time.Time{}); err != nil {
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
