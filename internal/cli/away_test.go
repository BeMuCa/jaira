package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/away"
	"github.com/BeMuCa/jaira/core/ticket"
)

// awayBoard is a board on a machine of its own, where nobody is away.
func awayBoard(t *testing.T) string { return soloBoard(t, webHome(t), "ada") }

func readAway(t *testing.T, dir string) awayJSON {
	t.Helper()
	out, err := runCLI(t, dir, "--json", "away")
	if err != nil {
		t.Fatalf("away --json: %v\n%s", err, out)
	}
	var got awayJSON
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	return got
}

// begunEarlier has the absence on file begin d earlier: the journal knows seconds.
func begunEarlier(t *testing.T, d time.Duration) {
	t.Helper()
	path := filepath.Join(os.Getenv("JAIRA_HOME"), "away.json")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var f map[string]any
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	for _, e := range f["projects"].(map[string]any) {
		e := e.(map[string]any)["untold"].([]any)[0].(map[string]any)
		at, err := time.Parse(time.RFC3339, e["from"].(string))
		if err != nil {
			t.Fatal(err)
		}
		e["from"] = at.Add(-d)
	}
	b, _ = json.Marshal(f)
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestAwayIsSetReadAndEndedPerProject(t *testing.T) {
	one, two := awayBoard(t), t.TempDir()
	if out, err := runCLI(t, one, "away"); err != nil || !strings.HasPrefix(out, "You are away (") {
		t.Fatalf("away: %v %q", err, out)
	}
	if got := readAway(t, one); got.State != "away" || got.IsAll {
		t.Errorf("read back: %+v", got)
	}
	// Reading changes nothing, and a folder without a board is a project too.
	if got := readAway(t, two); got.State != "here" {
		t.Errorf("another project: %+v", got)
	}
	if out, err := runCLI(t, two, "away", "phone", "--until", "2h", "--all"); err != nil || !strings.Contains(out, "on the phone (all projects) until ") {
		t.Errorf("phone --all: %v %q", err, out)
	}
	if got := readAway(t, one); got.State != "phone" || !got.IsAll || got.Until.IsZero() {
		t.Errorf("after --all: %+v", got)
	}
	if _, err := runCLI(t, two, "back", "--all"); err != nil {
		t.Fatal(err)
	}
	if got := readAway(t, one); got.State != "here" {
		t.Errorf("after back --all: %+v", got)
	}
}

func TestAwayInAWorktreeIsTheSameProject(t *testing.T) {
	dir := awayBoard(t)
	gitRun(t, dir, "commit", "--allow-empty", "-m", "first")
	tree := filepath.Join(t.TempDir(), "tree")
	gitRun(t, dir, "worktree", "add", tree)
	if _, err := runCLI(t, tree, "away"); err != nil {
		t.Fatal(err)
	}
	if got := readAway(t, dir); got.State != "away" {
		t.Errorf("the main checkout: %+v", got)
	}
}

func TestBackTellsWhatHappenedOnce(t *testing.T) {
	dir := awayBoard(t)
	id := createTicket(t, dir, "Export", "--mine")
	h := ticket.Handle(id)
	if _, err := runCLI(t, dir, "away"); err != nil {
		t.Fatal(err)
	}
	begunEarlier(t, time.Minute)
	for _, args := range [][]string{
		{"journal", "add", "done", "--ticket", id, "The export works"},
		{"journal", "add", "decided", "Short names win"},
		{"journal", "add", "stuck", "The server is down"},
		{"journal", "add", "now", "Invoices"},
		{"move", id, "--to", "human", "--question", "Which format?", "--force"},
	} {
		if out, err := runCLI(t, dir, args...); err != nil {
			t.Fatalf("%v: %v %s", args, err, out)
		}
	}
	out, err := runCLI(t, dir, "back", "--if-away")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"You were away from ", "Done:\n", "The export works", "Decided without you:\n", "Short names win", "Stuck:\n", "The server is down", "Waiting for you:\n", h + " Export (human)", "jaira journal --since "} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in\n%s", want, out)
		}
	}
	if strings.Contains(out, "Invoices") {
		t.Errorf("what is being worked on is no result:\n%s", out)
	}
	if got := readAway(t, dir); got.State != "here" {
		t.Errorf("still %+v", got)
	}
	if out, err := runCLI(t, dir, "back", "--if-away"); err != nil || out != "" {
		t.Errorf("told twice: %v %q", err, out)
	}
}

// An absence that ended by itself is told later: what came after its end was not
// without the person, and its times name their day.
func TestBackTellsOnlyWhatFellIntoTheAbsence(t *testing.T) {
	dir := awayBoard(t)
	if _, err := runCLI(t, dir, "away", "--until", "1h"); err != nil {
		t.Fatal(err)
	}
	if _, err := runCLI(t, dir, "journal", "add", "decided", "With the person"); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(os.Getenv("JAIRA_HOME"), "away.json")
	from, to := time.Now().AddDate(0, 0, -2), time.Now().Add(-26*time.Hour)
	b, _ := json.Marshal(map[string]any{"all": map[string]any{"state": "here", "since": to, "untold": []any{map[string]any{"from": from, "to": to}}}})
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := runCLI(t, dir, "back", "--if-away")
	if err != nil {
		t.Fatal(err)
	}
	if want := "You were away from " + from.Format("2006-01-02 15:04") + " to " + to.Format("2006-01-02 15:04"); !strings.Contains(out, want) || strings.Contains(out, "With the person") {
		t.Errorf("want %q and nothing from after it:\n%s", want, out)
	}
}

// Two absences are told at once, without the time between them.
func TestBackLeavesOutTheTimeBetweenTwoAbsences(t *testing.T) {
	dir := awayBoard(t)
	do := func(args ...string) string {
		t.Helper()
		out, err := runCLI(t, dir, args...)
		if err != nil {
			t.Fatalf("%v: %v %s", args, err, out)
		}
		return out
	}
	// The journal knows seconds: what is to differ has to be one apart.
	next := func() { time.Sleep(time.Until(time.Now().Truncate(time.Second).Add(1010 * time.Millisecond))) }
	do("away")
	do("journal", "add", "decided", "First time away")
	do("away", "phone")
	next()
	do("journal", "add", "decided", "With the person")
	next()
	do("away")
	do("journal", "add", "decided", "Second time away")
	out := do("back")
	if !strings.Contains(out, "First time away") || !strings.Contains(out, "Second time away") || strings.Contains(out, "With the person") {
		t.Errorf("told:\n%s", out)
	}
	if head, _, _ := strings.Cut(out, "\n"); strings.Count(head, "from ") != 2 {
		t.Errorf("head %q names not both", head)
	}
}

func TestAwayInAWorktreeWithoutABoard(t *testing.T) {
	base := webHome(t)
	dir, tree := filepath.Join(base, "plain"), filepath.Join(base, "tree")
	gitRun(t, base, "init", "--quiet", dir)
	gitRun(t, dir, "-c", "user.name=a", "-c", "user.email=a@example.test", "commit", "--allow-empty", "-m", "first")
	gitRun(t, dir, "worktree", "add", tree)
	if _, err := runCLI(t, dir, "away"); err != nil {
		t.Fatal(err)
	}
	if got := readAway(t, tree); got.State != "away" {
		t.Errorf("in the worktree: %+v", got)
	}
}

func TestAwayRefusesWhatItCannotRead(t *testing.T) {
	dir := awayBoard(t)
	for _, args := range [][]string{{"away", "lunch"}, {"away", "--until", "soon"}, {"away", "--until", "-2h"}, {"away", "--until", "2020-01-01"}, {"away", "--until", ""}, {"back", "--all", "--if-away"}} {
		if _, err := runCLI(t, dir, args...); err == nil {
			t.Errorf("%v was taken", args)
		}
	}
	if got := readAway(t, dir); got.State != "here" {
		t.Errorf("a refused command set %+v", got)
	}
}

func TestParseUntil(t *testing.T) {
	now := time.Date(2026, 12, 28, 18, 0, 0, 0, time.Local)
	for in, want := range map[string]time.Time{
		"90m":              now.Add(90 * time.Minute),
		"3d":               now.AddDate(0, 0, 3),
		"18:30":            time.Date(2026, 12, 28, 18, 30, 0, 0, time.Local),
		"7:30":             time.Date(2026, 12, 29, 7, 30, 0, 0, time.Local),
		"2026-12-29":       time.Date(2026, 12, 29, 0, 0, 0, 0, time.Local),
		"2026-12-29 08:15": time.Date(2026, 12, 29, 8, 15, 0, 0, time.Local),
	} {
		if got, err := parseUntil(in, now); err != nil || !got.Equal(want) {
			t.Errorf("%q = %v, %v; want %v", in, got, err, want)
		}
	}
}

func TestOnlyThePersonSaysThatTheyStayAway(t *testing.T) {
	for name, who := range callers {
		t.Run(name, func(t *testing.T) {
			dir := awayBoard(t)
			mustCLI(t, dir, "away")
			callAs(t, name)
			_, err := runCLI(t, dir, "back", "--answer", "no")
			if _, reason := classify(err); who.isPerson != (err == nil) || err != nil && reason != "person_only" {
				t.Errorf("no: %v", err)
			}
			mustCLI(t, dir, "back", "--if-away")
			if got := readAway(t, dir); (got.State == away.Away) != who.isPerson || got.IsKept != who.isPerson {
				t.Errorf("they wrote: %+v", got)
			}
		})
	}
}

func TestAwayForAllIsEverywhereWithOneKnownProject(t *testing.T) {
	dir := awayBoard(t)
	for _, c := range []struct {
		args         []string
		isEverywhere bool
	}{{[]string{"away"}, false}, {[]string{"away", "--all"}, true}} {
		mustCLI(t, dir, c.args...)
		if got := readAway(t, dir); got.IsAwayEverywhere != c.isEverywhere {
			t.Errorf("%v: %+v", c.args, got)
		}
		mustCLI(t, dir, "back", "--all")
	}
}

func TestTheAnswerNamesAndEndsEveryAbsence(t *testing.T) {
	base := webHome(t)
	ada, bo, cy := soloBoard(t, base, "ada"), soloBoard(t, base, "bo"), soloBoard(t, base, "cy")
	for _, dir := range []string{ada, bo, cy} {
		mustCLI(t, dir, "projects", "add", dir)
	}
	if got := readAway(t, ada); len(got.AwayIn) != 0 || got.IsAwayEverywhere {
		t.Errorf("away in none: %+v", got)
	}
	mustCLI(t, ada, "away", "--all")
	if got := readAway(t, ada); len(got.AwayIn) != 3 || !got.IsAwayEverywhere {
		t.Errorf("away in all: %+v", got)
	}
	mustCLI(t, bo, "away", "phone")
	if got := readAway(t, ada); !slices.Equal(got.AwayIn, []string{"ada", "cy"}) || got.IsAwayEverywhere {
		t.Errorf("away in two: %+v", got)
	}
	if out, err := runCLI(t, ada, "back", "--answer", "yes"); err != nil || !strings.Contains(out, "You were away from") {
		t.Errorf("not told: %v %s", err, out)
	}
	if a, b, c := readAway(t, ada).State, readAway(t, bo).State, readAway(t, cy).State; a != away.Here || b != away.Phone || c != away.Here {
		t.Errorf("after yes: %s %s %s", a, b, c)
	}
	for _, bad := range [][]string{{"--answer", "maybe"}, {"--answer", "yes", "--all"}, {"--answer", "yes", "--if-away"}} {
		if _, err := runCLI(t, ada, append([]string{"back"}, bad...)...); exitCode(err) != ExitUsage {
			t.Errorf("%v: %v", bad, err)
		}
	}
}
