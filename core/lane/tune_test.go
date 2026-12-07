package lane

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

const tuneReviewer = "---\nid: judge\nname: Judge   # the comment stays\nagentic: true\nmodel-tier: strong\noutput-produces: [review-summary]\n---\nRead the diff.\n\nSay what is wrong.\n"

// tunable writes src as a lane file and returns it parsed, as the loader would.
func tunable(t *testing.T, src string) *Lane {
	t.Helper()
	path := filepath.Join(t.TempDir(), "lane.md")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	l, err := Parse([]byte(src), path)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// A setting changes its own frontmatter line and nothing else: the prompt, the
// other keys and a comment on another line are what the person wrote.
func TestTuneWritesOnlyItsOwnLine(t *testing.T) {
	cases := []struct {
		name string
		set  func(*Lane) error
		old  string
		new  string
	}{
		{"tier", func(l *Lane) error { return SetTier(l, "cheap") }, "model-tier: strong\n", "model-tier: cheap\n"},
		{"agents up", func(l *Lane) error { return SetAgents(l, 3) }, "---\nRead", "agents: 3\n---\nRead"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			l := tunable(t, tuneReviewer)
			if err := c.set(l); err != nil {
				t.Fatal(err)
			}
			got, _ := os.ReadFile(l.Source)
			if want := strings.Replace(tuneReviewer, c.old, c.new, 1); string(got) != want {
				t.Errorf("file is\n%s\nwant\n%s", got, want)
			}
			if _, err := Parse(got, l.Source); err != nil {
				t.Errorf("the written file does not load: %v", err)
			}
		})
	}
}

// Absent means one agent, so stepping up and back down must leave no trace: a
// shipped lane is recognised by its bytes.
func TestSetAgentsBackToOneRestoresTheFile(t *testing.T) {
	l := tunable(t, tuneReviewer)
	if err := SetAgents(l, 2); err != nil {
		t.Fatal(err)
	}
	if err := SetAgents(l, 1); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(l.Source); string(got) != tuneReviewer {
		t.Errorf("file changed:\n%s", got)
	}
}

// agents above 1 is allowed on every lane, one that writes the outcome too.
func TestTuneAcceptsAgentsOnALaneThatWritesTheOutcome(t *testing.T) {
	writer := strings.Replace(tuneReviewer, "[review-summary]", "[outcome-what]", 1)
	l := tunable(t, writer)
	if err := SetAgents(l, 2); err != nil {
		t.Fatalf("SetAgents(2) on an outcome lane: %v", err)
	}
	if got, _ := os.ReadFile(l.Source); !strings.Contains(string(got), "agents: 2") {
		t.Errorf("agents: 2 was not written:\n%s", got)
	}
}

// What the loader would refuse is refused before it is written: a lane file
// that no longer parses is a lane missing from the board.
func TestTuneRefusesAndLeavesTheFileAlone(t *testing.T) {
	person := "---\nid: desk\nname: Desk\nrequires-human-exit: true\n---\n"
	cases := []struct {
		name string
		src  string
		set  func(*Lane) error
		want string
	}{
		{"agents out of range", tuneReviewer, func(l *Lane) error { return SetAgents(l, 10) }, "1 to 9"},
		{"agents zero", tuneReviewer, func(l *Lane) error { return SetAgents(l, 0) }, "1 to 9"},
		{"empty tier", tuneReviewer, func(l *Lane) error { return SetTier(l, "") }, "model-tier"},
		{"tier on a person's lane", person, func(l *Lane) error { return SetTier(l, "cheap") }, "no agent step"},
		{"agents on a person's lane", person, func(l *Lane) error { return SetAgents(l, 2) }, "no agent step"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			l := tunable(t, c.src)
			err := c.set(l)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("err = %v, want one naming %q", err, c.want)
			}
			if got, _ := os.ReadFile(l.Source); string(got) != c.src {
				t.Errorf("a refused setting changed the file:\n%s", got)
			}
		})
	}
}

// A built-in lives in the binary; there is no file to write.
func TestTuneRefusesALaneWithoutAFile(t *testing.T) {
	builtins, err := Builtins()
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range builtins {
		if !l.Agentic {
			continue
		}
		if err := SetTier(l, "cheap"); err == nil || !strings.Contains(err.Error(), "no file") {
			t.Fatalf("%s: err = %v", l.ID, err)
		}
		return
	}
}

// Two boards open on one repository set the same lane at the same moment:
// both settings must be in the file afterwards, whichever wrote last.
func TestTuneKeepsBothOfTwoWritersAtOnce(t *testing.T) {
	for range 20 {
		l := tunable(t, tuneReviewer)
		var wg sync.WaitGroup
		errs := make([]error, 2)
		wg.Add(2)
		go func() { defer wg.Done(); errs[0] = SetTier(l, "cheap") }()
		go func() { defer wg.Done(); errs[1] = SetAgents(l, 4) }()
		wg.Wait()
		if errs[0] != nil || errs[1] != nil {
			t.Fatal(errs)
		}
		b, _ := os.ReadFile(l.Source)
		got, err := Parse(b, l.Source)
		if err != nil {
			t.Fatal(err)
		}
		if got.ModelTier != "cheap" || got.Agents != 4 {
			t.Fatalf("a write was lost: tier %q, agents %d\n%s", got.ModelTier, got.Agents, b)
		}
		if _, err := os.Stat(l.Source + ".lock"); !os.IsNotExist(err) {
			t.Fatalf("the lock file was left behind: %v", err)
		}
	}
}
