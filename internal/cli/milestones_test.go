package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/milestone"
	"github.com/BeMuCa/jaira/core/ticket"
)

// mkTicket captures one ticket and returns its handle, the way a person would
// name it on the command line.
func mkTicket(t *testing.T, dir, title string) string {
	t.Helper()
	if out, err := runCLI(t, dir, "create", title, "--goal", "g", "--context", "c", "--dod", "d"); err != nil {
		t.Fatalf("create %q: %v\n%s", title, err, out)
	}
	return firstTitledHandle(t, dir, title)
}

// milestonePath is the file of the milestone this key names, filed ones
// included, or the name-only path no file has when none is there.
func milestonePath(root, key string) string {
	if ms, err := milestone.Load(root, key); err == nil {
		return ms.Path(root)
	}
	return filepath.Join(milestone.Dir(root), key+".md")
}

// Grouping twenty tickets has to be one edit of one file — that is the whole
// reason a milestone is a file and not a field on each ticket.
func TestOneAddCallWritesOneFileForEveryTicket(t *testing.T) {
	dir := emptyStore(t)
	a := mkTicket(t, dir, "first")
	b := mkTicket(t, dir, "second")
	c := mkTicket(t, dir, "third")

	if out, err := runCLI(t, dir, "milestone", "create", "Round One"); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	out, err := runCLI(t, dir, "milestone", "add", "round-one", a, b, c)
	if err != nil {
		t.Fatalf("add: %v\n%s", err, out)
	}
	if !strings.Contains(out, "holds 3 ticket(s)") {
		t.Errorf("add did not report all three:\n%s", out)
	}
	ms, err := milestone.Load(dir, "round-one")
	if err != nil {
		t.Fatal(err)
	}
	if got := len(ms.Members()); got != 3 {
		t.Errorf("milestone holds %d tickets, want 3", got)
	}
	// And the file is the only thing that changed: no ticket file learned
	// about the milestone, because that is the cost the file exists to avoid.
	tk := ticketByHandle(t, dir, a)
	body, err := os.ReadFile(tk.Path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "round-one") {
		t.Error("the ticket file mentions the milestone; the grouping must live only in the milestone file")
	}
}

// A name lands in one stored form and the person is told, or a board grows two
// names for one round of work — the failure 'jaira tags' exists to prevent,
// happening again one directory over.
func TestCreateNormalizesTheNameAndSaysSo(t *testing.T) {
	dir := emptyStore(t)
	out, err := runCLI(t, dir, "milestone", "create", "Round One")
	if err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	if !strings.Contains(out, `Filed "Round One" as "round-one"`) {
		t.Errorf("create did not say what it filed the name as:\n%s", out)
	}
	if _, err := os.Stat(milestonePath(dir, "round-one")); err != nil {
		t.Errorf("no file at %s: %v", milestonePath(dir, "round-one"), err)
	}
	// Creating the same milestone twice is a mistake to report, not a silent
	// overwrite of a file somebody has been editing.
	if out, err := runCLI(t, dir, "milestone", "create", "round-one"); err == nil {
		t.Errorf("creating an existing milestone succeeded:\n%s", out)
	}
	// And adding to one that does not exist says how to make it, rather than
	// creating it behind your back.
	out, err = runCLI(t, dir, "milestone", "add", "round-nine", mkTicket(t, dir, "orphan"))
	if err == nil {
		t.Fatalf("add to a missing milestone succeeded:\n%s", out)
	}
	if !strings.Contains(err.Error(), "jaira milestone create round-nine") {
		t.Errorf("the refusal does not say how to make it: %v", err)
	}
}

// Nobody picks the colour, and the colour is in the milestone's own file —
// there is no second registry to keep in step with it.
func TestCreateAssignsAColourIntoTheMilestoneFile(t *testing.T) {
	dir := emptyStore(t)
	for _, name := range []string{"one", "two"} {
		if out, err := runCLI(t, dir, "milestone", "create", name); err != nil {
			t.Fatalf("create %s: %v\n%s", name, err, out)
		}
	}
	all, err := milestone.LoadAll(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 {
		t.Fatalf("board has %d milestones, want 2", len(all))
	}
	for _, ms := range all {
		if ms.Colour <= 0 || ms.Colour > 255 {
			t.Errorf("milestone %q got colour %d, want an assigned ANSI-256 value", ms.Name, ms.Colour)
		}
	}
	if all[0].Colour == all[1].Colour {
		t.Errorf("both milestones got colour %d; a free palette must not repeat", all[0].Colour)
	}
	// An explicit colour is still available, for the one case where the random
	// choice is wrong.
	if out, err := runCLI(t, dir, "milestone", "create", "three", "--color", "40"); err != nil {
		t.Fatalf("create with --color: %v\n%s", err, out)
	}
	ms, err := milestone.Load(dir, "three")
	if err != nil {
		t.Fatal(err)
	}
	if ms.Colour != 40 {
		t.Errorf("--color 40 stored %d", ms.Colour)
	}
	if out, err := runCLI(t, dir, "milestone", "create", "four", "--color", "999"); err == nil {
		t.Errorf("--color 999 was accepted:\n%s", out)
	}
}

// --milestone is how an agent narrows the board to one round of work, and it
// has to answer exactly the same question the board's own gesture does.
func TestListFiltersToAMilestoneExactly(t *testing.T) {
	dir := emptyStore(t)
	in := mkTicket(t, dir, "inside the round")
	mkTicket(t, dir, "outside the round")
	if out, err := runCLI(t, dir, "milestone", "create", "round-one", in); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}

	got := jsonCLI(t, dir, "list", "--milestone", "round-one")
	rows, _ := got["tickets"].([]any)
	if len(rows) != 1 {
		t.Fatalf("--milestone round-one listed %d tickets, want 1", len(rows))
	}
	row, _ := rows[0].(map[string]any)
	if row["title"] != "inside the round" {
		t.Errorf("listed %v, want the ticket in the milestone", row["title"])
	}
	names, _ := row["milestones"].([]any)
	if len(names) != 1 || names[0] != "round-one" {
		t.Errorf("row's milestones = %v, want [round-one]", names)
	}

	// A prefix is not a match: a milestone is a name from a closed set.
	got = jsonCLI(t, dir, "list", "--milestone", "round")
	if rows, _ := got["tickets"].([]any); len(rows) != 0 {
		t.Errorf("--milestone round matched %d tickets by prefix", len(rows))
	}
	// And a ticket in no milestone reports an empty list rather than null, so
	// an agent can iterate the field without a nil check.
	got = jsonCLI(t, dir, "list")
	for _, r := range got["tickets"].([]any) {
		row, _ := r.(map[string]any)
		if row["milestones"] == nil {
			t.Errorf("ticket %v has a null milestones field", row["title"])
		}
	}
}

// rm takes a line out and leaves the milestone standing: an empty milestone is
// still a plan.
func TestRmDropsTheLineAndKeepsTheMilestone(t *testing.T) {
	dir := emptyStore(t)
	h := mkTicket(t, dir, "only one")
	if out, err := runCLI(t, dir, "milestone", "create", "round-one", h); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	if out, err := runCLI(t, dir, "milestone", "rm", "round-one", h); err != nil {
		t.Fatalf("rm: %v\n%s", err, out)
	}
	ms, err := milestone.Load(dir, "round-one")
	if err != nil {
		t.Fatalf("rm removed the milestone itself: %v", err)
	}
	if len(ms.Members()) != 0 {
		t.Errorf("milestone still holds %v", ms.Members())
	}
	// Removing what is not there is a no-op that says so, not an error.
	out, err := runCLI(t, dir, "milestone", "rm", "round-one", h)
	if err != nil {
		t.Fatalf("second rm: %v\n%s", err, out)
	}
	if !strings.Contains(out, "Nothing to do") {
		t.Errorf("a no-op rm did not say so:\n%s", out)
	}
	// And 'ls' names it exactly as before: a milestone goes away on command
	// and never on its own, or a freshly created one would vanish the moment
	// you took its last ticket back out.
	out, err = runCLI(t, dir, "milestone", "ls")
	if err != nil {
		t.Fatalf("ls: %v\n%s", err, out)
	}
	if !strings.Contains(out, "round-one") {
		t.Errorf("ls stopped naming the emptied milestone:\n%s", out)
	}
}

// The rule hangs on emptying a milestone, not on being empty: creating one
// with no tickets is exactly how a plan starts, and that file has to stay put.
func TestCreateWithNoTicketsLeavesTheFileLyingThere(t *testing.T) {
	dir := emptyStore(t)
	if out, err := runCLI(t, dir, "milestone", "create", "round-one"); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	ms, err := milestone.Load(dir, "round-one")
	if err != nil {
		t.Fatalf("an empty milestone did not survive its own creation: %v", err)
	}
	if len(ms.Members()) != 0 {
		t.Errorf("milestone holds %v, want nothing", ms.Members())
	}
	out, err := runCLI(t, dir, "milestone", "ls")
	if err != nil {
		t.Fatalf("ls: %v\n%s", err, out)
	}
	if !strings.Contains(out, "round-one") || !strings.Contains(out, "0 ticket(s)") {
		t.Errorf("ls does not name the empty milestone:\n%s", out)
	}
}

// ls is read before creating, the way 'jaira tags' is read before tagging.
func TestLsNamesEveryMilestoneWithItsCount(t *testing.T) {
	dir := emptyStore(t)
	out, err := runCLI(t, dir, "milestone", "ls")
	if err != nil {
		t.Fatalf("ls on an empty board: %v\n%s", err, out)
	}
	if !strings.Contains(out, "jaira milestone create") {
		t.Errorf("ls on an empty board does not say how to start one:\n%s", out)
	}
	h := mkTicket(t, dir, "one thing")
	if out, err := runCLI(t, dir, "milestone", "create", "round-one", h); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	out, err = runCLI(t, dir, "milestone", "ls")
	if err != nil {
		t.Fatalf("ls: %v\n%s", err, out)
	}
	if !strings.Contains(out, "round-one") || !strings.Contains(out, "1 ticket(s)") {
		t.Errorf("ls does not show the milestone and its count:\n%s", out)
	}
	j := jsonCLI(t, dir, "milestone", "ls")
	arr, _ := j["milestones"].([]any)
	if len(arr) != 1 {
		t.Fatalf("ls --json listed %d milestones, want 1", len(arr))
	}
	row, _ := arr[0].(map[string]any)
	if row["name"] != "round-one" || row["count"].(float64) != 1 {
		t.Errorf("ls --json row = %v", row)
	}
}

// A line pointing at no ticket is a dead line that looks like a plan, so the
// whole call is refused rather than half-written.
func TestAddRefusesAnIDThatNamesNothing(t *testing.T) {
	dir := emptyStore(t)
	h := mkTicket(t, dir, "real one")
	if out, err := runCLI(t, dir, "milestone", "create", "round-one"); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	out, err := runCLI(t, dir, "milestone", "add", "round-one", h, "ZZZZZZ")
	if err == nil {
		t.Fatalf("add accepted an unknown id:\n%s", out)
	}
	ms, err := milestone.Load(dir, "round-one")
	if err != nil {
		t.Fatal(err)
	}
	if len(ms.Members()) != 0 {
		t.Errorf("the refused call still wrote %v", ms.Members())
	}
}

func ticketByHandle(t *testing.T, dir, handle string) *ticket.Ticket {
	t.Helper()
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	tk, err := s.Load(handle)
	if err != nil {
		t.Fatal(err)
	}
	return tk
}

// mkDoneTicket puts a ticket straight into the terminal lane. It bypasses the
// pipeline deliberately: what is under test is filing a milestone, not how a
// ticket gets to be finished.
func mkDoneTicket(t *testing.T, dir, title string) string {
	t.Helper()
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	id := ticket.NewID(time.Now())
	if _, err := s.Create(map[string]string{
		ticket.FieldID:     id,
		ticket.FieldTitle:  title,
		ticket.FieldStatus: "done",
	}, nil, ""); err != nil {
		t.Fatal(err)
	}
	return id
}

// A milestone is filed the way a ticket is, and comes back the way a ticket
// does — with its ticket list and its colour intact, because a group restored
// as a different colour is a group nobody recognises on the board.
func TestFilingAMilestoneTakesItOffTheBoardAndRestoreBringsItBack(t *testing.T) {
	dir := emptyStore(t)
	done := mkDoneTicket(t, dir, "finished work")
	if out, err := runCLI(t, dir, "milestone", "create", "round-one", done); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	before, err := milestone.Load(dir, "round-one")
	if err != nil {
		t.Fatal(err)
	}

	// Unfinished work in it refuses the whole thing: filing a group whose work
	// is still on the board takes the plan away and leaves the work.
	open := mkTicket(t, dir, "not finished")
	if out, err := runCLI(t, dir, "milestone", "add", "round-one", open); err != nil {
		t.Fatalf("add: %v\n%s", err, out)
	}
	out, err := runCLI(t, dir, "logbook", "round-one")
	if err == nil {
		t.Fatalf("filing a milestone with unfinished work succeeded:\n%s", out)
	}
	if !strings.Contains(err.Error(), "not finished") && !strings.Contains(err.Error(), "has not reached") {
		t.Errorf("the refusal does not name what is unfinished: %v", err)
	}
	if out, err := runCLI(t, dir, "milestone", "rm", "round-one", open); err != nil {
		t.Fatalf("rm: %v\n%s", err, out)
	}

	if out, err := runCLI(t, dir, "logbook", "round-one"); err != nil {
		t.Fatalf("logbook: %v\n%s", err, out)
	}
	if _, err := milestone.Load(dir, "round-one"); err == nil {
		t.Error("the milestone is still on the board after being filed")
	}
	if out, err := runCLI(t, dir, "milestone", "ls"); err != nil {
		t.Fatalf("ls: %v\n%s", err, out)
	} else if strings.Contains(out, "round-one") {
		t.Errorf("'milestone ls' still names a filed milestone:\n%s", out)
	}
	// No card carries its colour any more: the index is built from the files
	// on the board, and the file is not on it.
	rows, _ := jsonCLI(t, dir, "list", "--lane", "done")["tickets"].([]any)
	if len(rows) == 0 {
		t.Fatal("the filed milestone's ticket is not listed, so the colour check would prove nothing")
	}
	for _, r := range rows {
		row, _ := r.(map[string]any)
		if names, _ := row["milestones"].([]any); len(names) != 0 {
			t.Errorf("ticket %v still carries %v", row["title"], names)
		}
	}
	// And the logbook says where it went, or the file is there and the list
	// denies it.
	out, err = runCLI(t, dir, "logbook")
	if err != nil {
		t.Fatalf("logbook listing: %v\n%s", err, out)
	}
	if !strings.Contains(out, filepath.Join("milestones", before.FileName())) {
		t.Errorf("the logbook listing does not name the filed milestone:\n%s", out)
	}

	// A filed milestone does not hold its name: the ID tells a new one from it.
	if out, err := runCLI(t, dir, "milestone", "create", "round-one"); err != nil {
		t.Fatalf("a filed milestone's name could not be used again: %v\n%s", err, out)
	}
	if again, err := milestone.Load(dir, "round-one"); err != nil || again.ID == before.ID {
		t.Fatalf("the new milestone has the filed one's ID: %v %+v", err, again)
	}
	if out, err := runCLI(t, dir, "milestone", "rename", "round-one", "round-two"); err != nil {
		t.Fatalf("freeing the name again: %v\n%s", err, out)
	}

	if out, err := runCLI(t, dir, "restore", before.FileName()); err != nil {
		t.Fatalf("restore: %v\n%s", err, out)
	}
	after, err := milestone.Load(dir, "round-one")
	if err != nil {
		t.Fatalf("restore did not put the milestone back on the board: %v", err)
	}
	if after.Filed() {
		t.Error("the restored milestone still says it is filed")
	}
	if after.Colour != before.Colour {
		t.Errorf("colour came back as %d, want %d", after.Colour, before.Colour)
	}
	if got := after.Members(); len(got) != 1 || got[0] != done {
		t.Errorf("ticket list came back as %v, want [%s]", got, done)
	}
	if out, err := runCLI(t, dir, "milestone", "ls"); err != nil {
		t.Fatalf("ls: %v\n%s", err, out)
	} else if !strings.Contains(out, "round-one") {
		t.Errorf("'milestone ls' does not name the restored milestone:\n%s", out)
	}
}

// A marked file lying on the board is the normal outcome of pulling somebody
// else's filing, not a corner case: core/refsync IncomingMilestones writes a
// filed ref over a file this tree already has. 'add' and 'rm' are the third
// door into that file, after create and logbook, and the write would not stay
// local — recordMilestone puts it on the ref, so every clone that fetches sees
// a milestone its filer took off the board being edited.
func TestAddAndRmRefuseAFiledMilestoneOnDisk(t *testing.T) {
	dir := emptyStore(t)
	member := mkTicket(t, dir, "in the group")
	other := mkTicket(t, dir, "not in it yet")
	if out, err := runCLI(t, dir, "milestone", "create", "round-one", member); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	ms, err := milestone.Load(dir, "round-one")
	if err != nil {
		t.Fatal(err)
	}
	ms.SetStatus(milestone.StatusFiled)
	if err := ms.Save(dir); err != nil {
		t.Fatal(err)
	}

	for _, verb := range []string{"add", "rm"} {
		out, err := runCLI(t, dir, "milestone", verb, "round-one", other)
		if err == nil {
			t.Fatalf("'milestone %s' edited a filed milestone:\n%s", verb, out)
		}
		// The refusal has to name the file, its mark and where the way back
		// runs — the same three things create's refusal names, because the
		// reader is standing in front of the same file.
		for _, want := range []string{milestonePath(dir, "round-one"), milestone.StatusFiled, "jaira restore round-one-"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("the %s refusal does not mention %q: %v", verb, want, err)
			}
		}
	}

	// And nothing was written: the members are as they were and the mark stands,
	// so the ref this tree records is still the filed one.
	after, err := milestone.Load(dir, "round-one")
	if err != nil {
		t.Fatal(err)
	}
	if !after.Filed() {
		t.Error("the refused call took the filed mark off the file")
	}
	if got := after.Members(); len(got) != 1 || got[0] != ticketByHandle(t, dir, member).ID {
		t.Errorf("the refused call wrote the member list as %v", got)
	}
}

// Filed in this very tree, the file is in the logbook and Load answers the same
// ErrNotExist a name nobody ever used answers with. Pointing at 'create' there
// walks the reader into create's own refusal: two steps for one answer, and the
// first one points away from the file.
func TestAddOnAMilestoneFiledInThisTreePointsAtRestore(t *testing.T) {
	dir := emptyStore(t)
	done := mkDoneTicket(t, dir, "finished work")
	other := mkTicket(t, dir, "something else")
	if out, err := runCLI(t, dir, "milestone", "create", "round-one", done); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	if out, err := runCLI(t, dir, "logbook", "round-one"); err != nil {
		t.Fatalf("logbook: %v\n%s", err, out)
	}

	out, err := runCLI(t, dir, "milestone", "add", "round-one", other)
	if err == nil {
		t.Fatalf("'milestone add' accepted a milestone that is in the logbook:\n%s", out)
	}
	if !strings.Contains(err.Error(), "jaira restore round-one-") {
		t.Errorf("the refusal does not point at the restore: %v", err)
	}
	if strings.Contains(err.Error(), "milestone create") {
		t.Errorf("the refusal still sends the reader to 'create', which refuses in turn: %v", err)
	}
	if !strings.Contains(err.Error(), "logbook") {
		t.Errorf("the refusal does not say where the file went: %v", err)
	}
}

// Three commands walk into a milestone that is filed, and the reader is
// standing in front of the same file at all three: its file is on disk and
// marked, and the only way back runs in the tree that filed it. The refusal
// used to be typed out at each door, so this measures that the three facts
// arrive whichever door was used — a door that drops one of them teaches the
// reader that it is a different problem.
func TestEveryDoorIntoAFiledMilestoneSaysTheSameThings(t *testing.T) {
	dir := emptyStore(t)
	member := mkTicket(t, dir, "in the group")
	other := mkTicket(t, dir, "not in it yet")
	if out, err := runCLI(t, dir, "milestone", "create", "round-one", member); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	ms, err := milestone.Load(dir, "round-one")
	if err != nil {
		t.Fatal(err)
	}
	ms.SetStatus(milestone.StatusFiled)
	if err := ms.Save(dir); err != nil {
		t.Fatal(err)
	}

	doors := map[string][]string{
		"add":     {"milestone", "add", "round-one", other},
		"rm":      {"milestone", "rm", "round-one", other},
		"logbook": {"logbook", "round-one"},
	}
	for door, args := range doors {
		out, err := runCLI(t, dir, args...)
		if err == nil {
			t.Fatalf("'%s' went through a filed milestone:\n%s", door, out)
		}
		for _, want := range []string{
			milestonePath(dir, "round-one"),
			milestone.StatusFiled,
			"jaira restore round-one-",
			"the tree that filed it",
		} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("the %s refusal does not mention %q: %v", door, want, err)
			}
		}
	}
}

// Restore is the fourth writer of a milestone file, after create, add/rm and
// logbook, and it has to queue behind them: it moves the file into
// .jaira/milestones/ and then read-modify-writes it to take the "filed" line
// off, which is exactly what a concurrent 'milestone add' does to the same
// file. Without the lock one of the two writes is lost.
func TestRestoreWaitsForTheMilestoneLock(t *testing.T) {
	dir := emptyStore(t)
	done := mkDoneTicket(t, dir, "finished work")
	if out, err := runCLI(t, dir, "milestone", "create", "round-one", done); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	filedMS, err := milestone.Load(dir, "round-one")
	if err != nil {
		t.Fatal(err)
	}
	if out, err := runCLI(t, dir, "logbook", "round-one"); err != nil {
		t.Fatalf("logbook: %v\n%s", err, out)
	}

	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	unlock, err := s.Lock(milestoneLockName)
	if err != nil {
		t.Fatal(err)
	}

	restored := make(chan error, 1)
	go func() {
		_, err := runCLI(t, dir, "restore", filedMS.FileName())
		restored <- err
	}()

	select {
	case err := <-restored:
		unlock()
		t.Fatalf("restore did not wait for the milestone lock (returned %v)", err)
	case <-time.After(150 * time.Millisecond):
	}
	// The file has not moved either: the lock is taken before s.Restore, not
	// between the move and the unfiling.
	if _, err := os.Stat(filepath.Join(milestone.Dir(dir), filedMS.FileName())); !os.IsNotExist(err) {
		unlock()
		t.Fatalf("the milestone file was moved back while the lock was held (stat: %v)", err)
	}

	unlock()
	select {
	case err := <-restored:
		if err != nil {
			t.Fatalf("restore after unlock: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("restore never completed after the lock was released")
	}
	ms, err := milestone.Load(dir, "round-one")
	if err != nil {
		t.Fatalf("restore did not put the milestone back: %v", err)
	}
	if ms.Filed() {
		t.Error("the restored milestone still says it is filed")
	}
}

func TestCreateWritesGoalAndAfter(t *testing.T) {
	dir := emptyStore(t)
	// Only a milestone created without --after is told it is off the roadmap
	// and how to put it on; --after "" places it as a swimlane top.
	for _, c := range []struct {
		args []string
		hint bool
	}{
		{[]string{"api", "--goal", "Version 0.4: out", "--after", ""}, false},
		{[]string{"ui", "--after", "api"}, false},
		{[]string{"plain"}, true},
	} {
		out, err := runCLI(t, dir, append([]string{"milestone", "create"}, c.args...)...)
		if err != nil {
			t.Fatalf("create: %v\n%s", err, out)
		}
		want := "'jaira milestone set " + c.args[0] + " --after <a,b>'"
		if c.hint && !strings.Contains(out, `'--after ""'`) {
			t.Errorf("hint must name --after \"\" for the first milestone\n%s", out)
		}
		if got := strings.Contains(out, "not on the roadmap") && strings.Contains(out, want); got != c.hint {
			t.Errorf("create %v: roadmap hint shown = %v, want %v\n%s", c.args, got, c.hint, out)
		}
	}
	out, err := runCLI(t, dir, "milestone", "create", "jsonly", "--json")
	if err != nil {
		t.Fatalf("create --json: %v\n%s", err, out)
	}
	if strings.Contains(out, "not on the roadmap") {
		t.Errorf("--json must not print the roadmap hint\n%s", out)
	}
	api, _ := milestone.Load(dir, "api")
	if api.Goal != "Version 0.4: out" || !api.Placed || len(api.After) != 0 {
		t.Errorf("api: goal=%q placed=%v after=%v (--after \"\" is a swimlane top)", api.Goal, api.Placed, api.After)
	}
	ui, _ := milestone.Load(dir, "ui")
	if !ui.Placed || len(ui.After) != 1 || ui.After[0] != api.ID {
		t.Errorf("ui: placed=%v after=%v", ui.Placed, ui.After)
	}
	if plain, _ := milestone.Load(dir, "plain"); plain.Placed || plain.Goal != "" {
		t.Error("a milestone created without the flags must stay out of the layer")
	}
}

func TestCreateRefusesAnUnknownPredecessorAndWritesNothing(t *testing.T) {
	dir := emptyStore(t)
	out, err := runCLI(t, dir, "milestone", "create", "ui", "--after", "ghost")
	if err == nil {
		t.Fatalf("accepted an unknown predecessor:\n%s", out)
	}
	if code := exitCode(err); code != ExitNotFound {
		t.Errorf("exit %d, want %d", code, ExitNotFound)
	}
	if !strings.Contains(err.Error(), `no milestone "ghost"`) {
		t.Errorf("message: %v", err)
	}
	if _, err := os.Stat(milestonePath(dir, "ui")); err == nil {
		t.Error("the refused create left a file")
	}
}

func TestSetChangesGoalAndPlacement(t *testing.T) {
	dir := emptyStore(t)
	for _, n := range []string{"a", "b"} {
		if out, err := runCLI(t, dir, "milestone", "create", n); err != nil {
			t.Fatalf("create: %v\n%s", err, out)
		}
	}
	if out, err := runCLI(t, dir, "milestone", "set", "b", "--goal", "second", "--after", "a"); err != nil {
		t.Fatalf("set: %v\n%s", err, out)
	}
	a, _ := milestone.Load(dir, "a")
	b, _ := milestone.Load(dir, "b")
	if b.Goal != "second" || !b.Placed || len(b.After) != 1 || b.After[0] != a.ID {
		t.Errorf("b: goal=%q placed=%v after=%v", b.Goal, b.Placed, b.After)
	}
	if out, err := runCLI(t, dir, "milestone", "set", "b", "--no-roadmap"); err != nil {
		t.Fatalf("set --no-roadmap: %v\n%s", err, out)
	}
	if b, _ = milestone.Load(dir, "b"); b.Placed || b.Goal != "second" {
		t.Errorf("--no-roadmap must remove only the after line: placed=%v goal=%q", b.Placed, b.Goal)
	}
	if out, err := runCLI(t, dir, "milestone", "set", "b", "--goal", ""); err != nil {
		t.Fatalf("set --goal \"\": %v\n%s", err, out)
	}
	if b, _ = milestone.Load(dir, "b"); b.Goal != "" {
		t.Error("an empty --goal must remove the goal")
	}
	out, err := runCLI(t, dir, "milestone", "set", "b", "--goal", "")
	if err != nil || !strings.Contains(out, "Nothing to do") {
		t.Errorf("repeating it: %v\n%s", err, out)
	}
}

// --no-roadmap is the layer's x: the chain behind the milestone closes up, so
// an agent and a person taking the same milestone out leave the same picture.
func TestSetNoLayerHangsTheSuccessorsOnThePredecessors(t *testing.T) {
	dir := emptyStore(t)
	for _, args := range [][]string{
		{"create", "a", "--after", ""}, {"create", "b", "--after", "a"}, {"create", "c", "--after", "b"},
	} {
		if out, err := runCLI(t, dir, append([]string{"milestone"}, args...)...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	if out, err := runCLI(t, dir, "milestone", "set", "b", "--no-roadmap"); err != nil {
		t.Fatalf("set --no-roadmap: %v\n%s", err, out)
	}
	a, _ := milestone.Load(dir, "a")
	if c, _ := milestone.Load(dir, "c"); len(c.After) != 1 || c.After[0] != a.ID {
		t.Errorf("c must now come after a, got %v", c.After)
	}
}

func TestSetUsageErrors(t *testing.T) {
	dir := emptyStore(t)
	if out, err := runCLI(t, dir, "milestone", "create", "a"); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	for _, args := range [][]string{
		{"milestone", "set", "a"},
		{"milestone", "set", "a", "--after", "a", "--no-roadmap"},
	} {
		out, err := runCLI(t, dir, args...)
		if err == nil || exitCode(err) != ExitUsage {
			t.Errorf("%v: err=%v\n%s", args, err, out)
		}
	}
}

func TestSetRefusesAnUnknownPredecessorAndACycle(t *testing.T) {
	dir := emptyStore(t)
	for _, args := range [][]string{
		{"create", "a", "--after", ""}, {"create", "b", "--after", "a"}, {"create", "c", "--after", "b"},
	} {
		if out, err := runCLI(t, dir, append([]string{"milestone"}, args...)...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	_, err := runCLI(t, dir, "milestone", "set", "a", "--after", "ghost")
	if err == nil || exitCode(err) != ExitNotFound {
		t.Errorf("unknown predecessor: %v", err)
	}
	_, err = runCLI(t, dir, "milestone", "set", "a", "--after", "c")
	if err == nil || exitCode(err) != ExitValidation {
		t.Fatalf("cycle: %v", err)
	}
	if !strings.Contains(err.Error(), "a -> b -> c -> a") {
		t.Errorf("the refusal must name the cycle: %v", err)
	}
	if a, _ := milestone.Load(dir, "a"); len(a.After) != 0 {
		t.Errorf("a refused set still wrote %v", a.After)
	}
}

func TestSetRefusesAFiledMilestoneAndAMissingOne(t *testing.T) {
	dir := emptyStore(t)
	if out, err := runCLI(t, dir, "milestone", "create", "a"); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	ms, _ := milestone.Load(dir, "a")
	ms.SetStatus(milestone.StatusFiled)
	if err := ms.Save(dir); err != nil {
		t.Fatal(err)
	}
	_, err := runCLI(t, dir, "milestone", "set", "a", "--goal", "x")
	if err == nil || exitCode(err) != ExitValidation || !strings.Contains(err.Error(), "jaira restore a-") {
		t.Errorf("filed: %v", err)
	}
	_, err = runCLI(t, dir, "milestone", "set", "nope", "--goal", "x")
	if err == nil || exitCode(err) != ExitNotFound {
		t.Errorf("missing: %v", err)
	}
}

func TestLsJSONCarriesGoalAndAfterOnlyWhenSet(t *testing.T) {
	dir := emptyStore(t)
	for _, args := range [][]string{
		{"create", "top", "--goal", "g", "--after", ""}, {"create", "next", "--after", "top"}, {"create", "plain"},
	} {
		if out, err := runCLI(t, dir, append([]string{"milestone"}, args...)...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	j := jsonCLI(t, dir, "milestone", "ls")
	rows := map[string]map[string]any{}
	for _, r := range j["milestones"].([]any) {
		row := r.(map[string]any)
		rows[row["name"].(string)] = row
	}
	if rows["top"]["goal"] != "g" {
		t.Errorf("top goal: %v", rows["top"])
	}
	if a, ok := rows["top"]["after"].([]any); !ok || len(a) != 0 {
		t.Errorf("top after must be present and empty: %#v", rows["top"]["after"])
	}
	if a, _ := rows["next"]["after"].([]any); len(a) != 1 || a[0] != rows["top"]["id"] {
		t.Errorf("next after: %#v", rows["next"]["after"])
	}
	if _, ok := rows["next"]["goal"]; ok {
		t.Error("goal must be omitted when empty")
	}
	if _, ok := rows["plain"]["after"]; ok {
		t.Error("after must be absent for an unplaced milestone")
	}
	out, err := runCLI(t, dir, "milestone", "ls")
	if err != nil || !strings.Contains(out, "g") {
		t.Fatalf("ls: %v", err)
	}
}

// rename moves the milestone to its new name with everything it holds, every
// milestone that came after it names the new name, and the old name is free
// again — so a rename can be taken back.
func TestRenameMovesTheMilestoneAndItsSuccessorsFollow(t *testing.T) {
	dir := emptyStore(t)
	a := mkTicket(t, dir, "first")
	for _, args := range [][]string{
		{"create", "round-one", a, "--goal", "ship it", "--after", ""},
		{"create", "round-two", "--after", "round-one"},
		{"create", "side"},
	} {
		if out, err := runCLI(t, dir, append([]string{"milestone"}, args...)...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	one, err := milestone.Load(dir, "round-one")
	if err != nil {
		t.Fatal(err)
	}
	out, err := runCLI(t, dir, "milestone", "rename", "round-one", "First Round")
	if err != nil {
		t.Fatalf("rename: %v\n%s", err, out)
	}
	if !strings.Contains(out, `Filed "First Round" as "first-round"`) || !strings.Contains(out, `renamed to "first-round"`) {
		t.Errorf("rename does not say what it did:\n%s", out)
	}
	if _, err := os.Stat(one.Path(dir)); !os.IsNotExist(err) {
		t.Errorf("the old file is still there: %v", err)
	}
	ms, err := milestone.Load(dir, "first-round")
	if err != nil {
		t.Fatal(err)
	}
	if ms.ID != one.ID {
		t.Errorf("a rename changed the ID: %s -> %s", one.ID, ms.ID)
	}
	if ms.Goal != "ship it" || len(ms.Members()) != 1 || !ms.Placed || len(ms.After) != 0 {
		t.Errorf("first-round must keep goal, ticket and place: %s", ms.Bytes())
	}
	if two, _ := milestone.Load(dir, "round-two"); strings.Join(two.After, ",") != one.ID {
		t.Errorf("round-two must still come after the milestone by its ID, got %v", two.After)
	}
	if out, _ := runCLI(t, dir, "milestone", "ls"); strings.Contains(out, "round-one") || !strings.Contains(out, "first-round") {
		t.Errorf("ls must name only the new name:\n%s", out)
	}
	if out, _ := runCLI(t, dir, "list", "--milestone", "first-round"); !strings.Contains(out, a) {
		t.Errorf("the ticket must be found under the new name:\n%s", out)
	}

	if out, err := runCLI(t, dir, "milestone", "rename", "first-round", "round-one"); err != nil {
		t.Fatalf("renaming back: %v\n%s", err, out)
	}
	if two, _ := milestone.Load(dir, "round-two"); strings.Join(two.After, ",") != one.ID {
		t.Errorf("round-two must still come after the milestone by its ID, got %v", two.After)
	}
}

// A new name somebody has is refused and an old name that is not on the board
// is not found; the mark an older build's rename left is moved away by the
// next write.
func TestRenameRefusalsAndTheMarkOfARename(t *testing.T) {
	dir := emptyStore(t)
	for _, n := range []string{"a", "b"} {
		if out, err := runCLI(t, dir, "milestone", "create", n); err != nil {
			t.Fatalf("create %s: %v\n%s", n, err, out)
		}
	}
	for _, c := range []struct {
		args []string
		code int
		says string
	}{
		{[]string{"a", "b"}, ExitValidation, "already exists at " + milestonePath(dir, "b")},
		{[]string{"nope", "c"}, ExitNotFound, `no milestone "nope"`},
		{[]string{"a", "no/slash"}, ExitUsage, "no/slash"},
	} {
		_, err := runCLI(t, dir, append([]string{"milestone", "rename"}, c.args...)...)
		if err == nil || exitCode(err) != c.code || !strings.Contains(err.Error(), c.says) {
			t.Errorf("rename %v: want exit %d saying %q, got %v", c.args, c.code, c.says, err)
		}
	}
	if out, err := runCLI(t, dir, "milestone", "rename", "a", "a"); err != nil || !strings.Contains(out, "Nothing to do") {
		t.Errorf("rename to the same name: %v\n%s", err, out)
	}
	for _, n := range []string{"a", "b"} {
		if _, err := milestone.Load(dir, n); err != nil {
			t.Errorf("a refused rename touched %s: %v", n, err)
		}
	}

	// What a fetch of somebody's rename of "old" to "a" left here in the
	// name-keyed days: the next write moves the file away, and there is no
	// such milestone.
	if err := os.WriteFile(filepath.Join(milestone.Dir(dir), "old.md"), []byte("---\ncolor: 45\nstatus: filed\nrenamed-to: a\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	id := mkTicket(t, dir, "work")
	for _, args := range [][]string{{"milestone", "add", "old", id}, {"milestone", "rename", "old", "c"}} {
		_, err := runCLI(t, dir, args...)
		if err == nil || exitCode(err) != ExitNotFound || !strings.Contains(err.Error(), `no milestone "old"`) {
			t.Errorf("%v: want exit 5, no such milestone, got %v", args, err)
		}
	}
	// The mark is gone, so a new milestone may take the name.
	if out, err := runCLI(t, dir, "milestone", "create", "old"); err != nil {
		t.Fatalf("create over a rename's mark: %v\n%s", err, out)
	}
	if ms, _ := milestone.Load(dir, "old"); ms.Filed() {
		t.Errorf("the new milestone kept the mark: %s", ms.Bytes())
	}
}

// A milestone argument is an ID, a <name>-<ID> or a name, whichever the reader
// has; a name two milestones carry changes nothing and names both forms.
func TestMilestoneCommandsTakeIDNameIDAndName(t *testing.T) {
	dir := emptyStore(t)
	if out, err := runCLI(t, dir, "milestone", "create", "dup"); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	first, _ := milestone.Load(dir, "dup")
	twin := filepath.Join(milestone.Dir(dir), "dup-ZZZZZ9.md")
	if err := os.WriteFile(twin, []byte("---\ncolor: 99\ncreated-at: 2026-10-01T10:00:00Z\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := runCLI(t, dir, "milestone", "create", "solo"); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	solo, _ := milestone.Load(dir, "solo")
	one, two := mkTicket(t, dir, "one"), mkTicket(t, dir, "two")

	// ls names a milestone without its ID unless another shares the name
	out, err := runCLI(t, dir, "milestone", "ls")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"dup-" + first.ID, "dup-ZZZZZ9", "solo "} {
		if !strings.Contains(out, want) {
			t.Errorf("ls lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "solo-") {
		t.Errorf("ls shows a single name with its ID:\n%s", out)
	}

	// both forms are named, and nothing is written
	for _, args := range [][]string{
		{"milestone", "add", "dup", one}, {"milestone", "rm", "dup", one},
		{"milestone", "set", "dup", "--goal", "x"}, {"milestone", "rename", "dup", "other"},
	} {
		_, err := runCLI(t, dir, args...)
		if err == nil || exitCode(err) != ExitValidation || !strings.Contains(err.Error(), "dup-"+first.ID) || !strings.Contains(err.Error(), "dup-ZZZZZ9") {
			t.Errorf("%v: want exit 3 naming both forms, got %v", args, err)
		}
	}
	if got, _ := os.ReadFile(twin); strings.Contains(string(got), "goal") {
		t.Error("an ambiguous set wrote")
	}
	if _, err := runCLI(t, dir, "logbook", "dup"); err == nil || exitCode(err) != ExitValidation || !strings.Contains(err.Error(), "dup-ZZZZZ9") {
		t.Errorf("logbook dup: %v", err)
	}

	// the three forms, upper and lower case
	if out, err := runCLI(t, dir, "milestone", "add", "dup-ZZZZZ9", one, two); err != nil || !strings.Contains(out, `"dup-ZZZZZ9"`) {
		t.Errorf("name-ID: %v\n%s", err, out)
	}
	if out, err := runCLI(t, dir, "milestone", "rm", "dup-ZZZZZ9", two); err != nil || !strings.Contains(out, `removed from "dup-ZZZZZ9"`) {
		t.Errorf("rm by name-ID names the twin by its label: %v\n%s", err, out)
	}
	if out, err := runCLI(t, dir, "milestone", "add", strings.ToLower(first.ID), two); err != nil {
		t.Errorf("ID in lower case: %v\n%s", err, out)
	}
	if out, err := runCLI(t, dir, "milestone", "add", solo.ID, one); err != nil {
		t.Errorf("ID: %v\n%s", err, out)
	}
	if out, err := runCLI(t, dir, "milestone", "set", "solo", "--goal", "g"); err != nil {
		t.Errorf("name: %v\n%s", err, out)
	}
	if out, err := runCLI(t, dir, "milestone", "set", "dup-ZZZZZ9", "--goal", "g"); err != nil || !strings.Contains(out, `Milestone "dup-ZZZZZ9" updated`) {
		t.Errorf("set by name-ID names the twin by its label: %v\n%s", err, out)
	}
	// list --milestone filters: a twinned name shows both twins, name-ID one
	if out, _ := runCLI(t, dir, "list", "--milestone", "dup"); !strings.Contains(out, one) || !strings.Contains(out, two) {
		t.Errorf("list --milestone dup misses a twin's ticket:\n%s", out)
	}
	if out, _ := runCLI(t, dir, "list", "--milestone", "dup-ZZZZZ9"); !strings.Contains(out, one) || strings.Contains(out, two) {
		t.Errorf("list --milestone dup-ZZZZZ9 is not that twin alone:\n%s", out)
	}
	if out, err := runCLI(t, dir, "milestone", "rename", "ZZZZZ9", "twin"); err != nil || !strings.Contains(out, `"dup-ZZZZZ9" renamed to "twin"`) {
		t.Errorf("rename by ID: %v\n%s", err, out)
	}
	if a, _ := milestone.Load(dir, "dup"); a.ID != first.ID || len(a.Members()) != 1 || !strings.HasSuffix(a.Members()[0], two) {
		t.Errorf("the name now means the one that kept it: %+v", a)
	}

	// list --milestone: ID, name-ID and name
	for _, want := range []string{solo.ID, strings.ToLower(solo.ID), "solo-" + solo.ID, "solo"} {
		if out, _ := runCLI(t, dir, "list", "--milestone", want); !strings.Contains(out, one) {
			t.Errorf("list --milestone %s misses the ticket:\n%s", want, out)
		}
	}
	if out, _ := runCLI(t, dir, "list", "--milestone", "dup"); strings.Contains(out, one) {
		t.Errorf("list --milestone dup holds the ticket that is in twin and solo:\n%s", out)
	}
}

// Two milestones of one name are said, once per name, on stderr by every
// milestone command and by fetch, with the rename that ends it; --json carries
// it as a field; a board without twins hears nothing.
func TestTwinedMilestoneNamesAreWarnedOn(t *testing.T) {
	dir := emptyStore(t)
	if out, err := runCLI(t, dir, "milestone", "create", "dup"); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	if out, err := runCLI(t, dir, "milestone", "create", "solo"); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	_, quiet := captureStdio(t, func() { _, _ = runCLI(t, dir, "milestone", "ls") })
	if strings.Contains(quiet, "share") {
		t.Errorf("no twins, yet a warning: %q", quiet)
	}
	first, _ := milestone.Load(dir, "dup")
	twin := filepath.Join(milestone.Dir(dir), "dup-ZZZZZ9.md")
	if err := os.WriteFile(twin, []byte("---\ncolor: 99\ncreated-at: 2026-10-01T10:00:00Z\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ids := []string{first.ID, "ZZZZZ9"}
	sort.Strings(ids)
	want := `jaira: warning: 2 milestones are named "dup": dup-` + ids[0] + `, dup-` + ids[1] + ` - rename one: jaira milestone rename dup-` + ids[0] + ` <new-name>`
	for _, args := range [][]string{{"milestone", "ls"}, {"milestone", "set", "solo", "--goal", "g"}} {
		_, stderr := captureStdio(t, func() { _, _ = runCLI(t, dir, args...) })
		if strings.Count(stderr, "are named") != 1 || !strings.Contains(stderr, want) {
			t.Errorf("%v: stderr = %q, want one line %q", args, stderr, want)
		}
	}
	// Writing commands on the bare twinned name still refuse with exit 3.
	if _, err := runCLI(t, dir, "milestone", "set", "dup", "--goal", "g"); err == nil || exitCode(err) != ExitValidation {
		t.Errorf("an ambiguous set must keep refusing: %v", err)
	}
	var js string
	_, stderr := captureStdio(t, func() { js, _ = runCLI(t, dir, "milestone", "ls", "--json") })
	if !strings.Contains(js, `"milestones_twins"`) || !strings.Contains(js, "dup-ZZZZZ9") || strings.Contains(stderr, "are named") {
		t.Errorf("--json: field missing or text on stderr\nstdout: %s\nstderr: %s", js, stderr)
	}
}

// fetch says it too, in the foreground, and in its --json.
func TestFetchWarnsOnTwinnedMilestoneNames(t *testing.T) {
	ada, _ := twoBoards(t)
	for _, f := range []string{"dup-AAAAA1.md", "dup-BBBBB2.md"} {
		if err := os.MkdirAll(milestone.Dir(ada), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(milestone.Dir(ada), f), []byte("---\ncolor: 99\ncreated-at: 2026-10-01T10:00:00Z\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var out string
	_, stderr := captureStdio(t, func() { out, _ = runCLI(t, ada, "fetch") })
	if !strings.Contains(stderr, "jaira milestone rename dup-AAAAA1 <new-name>") {
		t.Errorf("fetch stderr lacks the warning: %q\n%s", stderr, out)
	}
	_, stderr = captureStdio(t, func() { out, _ = runCLI(t, ada, "fetch", "--json") })
	if !strings.Contains(out, `"milestones_twins"`) || strings.Contains(stderr, "are named") {
		t.Errorf("fetch --json: stdout %s stderr %q", out, stderr)
	}
}

// One milestone ID in two files — a rename's old copy beside a hand-edited
// file under the new name (8TT890): every milestone write exits 3 naming both
// files and what to do, and leaves both as they were.
func TestMilestoneWritesRefuseOneIDInTwoFiles(t *testing.T) {
	dir := emptyStore(t)
	if out, err := runCLI(t, dir, "milestone", "create", "q4"); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	ms, _ := milestone.Load(dir, "q4")
	old, err := os.ReadFile(ms.Path(dir))
	if err != nil {
		t.Fatal(err)
	}
	renamed := "q5-" + ms.ID + ".md"
	edited := string(old) + "\n<!-- edited by hand -->\n"
	if err := os.WriteFile(filepath.Join(milestone.Dir(dir), renamed), []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	id := mkTicket(t, dir, "work")
	for _, args := range [][]string{
		{"milestone", "add", ms.ID, id}, {"milestone", "rm", ms.ID, id},
		{"milestone", "set", ms.ID, "--goal", "x"}, {"milestone", "rename", ms.ID, "q6"},
		{"milestone", "create", "other"},
	} {
		_, err := runCLI(t, dir, args...)
		code, reason := classify(err)
		if code != ExitValidation || reason != "milestone_twin_files" {
			t.Errorf("%v: exit %d (%s), want 3 milestone_twin_files: %v", args, code, reason, err)
			continue
		}
		for _, want := range []string{ms.FileName(), renamed, "delete the other"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%v: refusal lacks %q: %v", args, want, err)
			}
		}
	}
	if b, _ := os.ReadFile(ms.Path(dir)); string(b) != string(old) {
		t.Errorf("the old file changed:\n%s", b)
	}
	if b, _ := os.ReadFile(filepath.Join(milestone.Dir(dir), renamed)); string(b) != edited {
		t.Errorf("the file under the new name changed:\n%s", b)
	}
	if _, err := milestone.Load(dir, "other"); err == nil {
		t.Error("create wrote a milestone despite the refusal")
	}
}

// logbook and restore take the milestone lock themselves rather than going
// through milestone.Edit, and refuse one ID in two files the same way: logbook
// files neither, and restore puts the file back in the logbook, still filed.
func TestLogbookAndRestoreRefuseOneIDInTwoFiles(t *testing.T) {
	dir := emptyStore(t)
	if out, err := runCLI(t, dir, "milestone", "create", "q4"); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	ms, _ := milestone.Load(dir, "q4")
	old, err := os.ReadFile(ms.Path(dir))
	if err != nil {
		t.Fatal(err)
	}
	twin := filepath.Join(milestone.Dir(dir), "q5-"+ms.ID+".md")
	if err := os.WriteFile(twin, append(old, "\n<!-- edited by hand -->\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = runCLI(t, dir, "logbook", ms.ID)
	if code, reason := classify(err); code != ExitValidation || reason != "milestone_twin_files" || !strings.Contains(err.Error(), "q5-"+ms.ID+".md") {
		t.Fatalf("logbook beside a twin: exit %d (%s), want 3 naming both: %v", code, reason, err)
	}
	for _, p := range []string{ms.Path(dir), twin} {
		if b, err := os.ReadFile(p); err != nil || milestone.FromBytes(filepath.Base(p), b).Filed() {
			t.Errorf("%s was filed or went: %v", filepath.Base(p), err)
		}
	}

	// Without the twin the milestone files; a file of its ID that turns up on
	// the board meanwhile keeps the restore from bringing it back.
	if err := os.Remove(twin); err != nil {
		t.Fatal(err)
	}
	if out, err := runCLI(t, dir, "logbook", ms.ID); err != nil {
		t.Fatalf("logbook: %v\n%s", err, out)
	}
	logged, _ := filepath.Glob(filepath.Join(dir, ".jaira", "logbook", "*", "milestones", ms.FileName()))
	if len(logged) != 1 {
		t.Fatalf("logbook copy: %v", logged)
	}
	if err := os.WriteFile(twin, old, 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = runCLI(t, dir, "restore", ms.FileName())
	if code, _ := classify(err); code != ExitNotFound || !strings.Contains(err.Error(), "q5-"+ms.ID+".md") {
		t.Fatalf("restore beside a file of its ID: exit %d, want %d naming q5: %v", code, ExitNotFound, err)
	}
	if b, err := os.ReadFile(logged[0]); err != nil || !milestone.FromBytes(ms.FileName(), b).Filed() {
		t.Errorf("the restored file is not back in the logbook, filed: %v\n%s", err, b)
	}
	if _, err := os.Stat(ms.Path(dir)); !os.IsNotExist(err) {
		t.Errorf("a copy of the restored file is on the board: %v", err)
	}
	if b, _ := os.ReadFile(twin); string(b) != string(old) {
		t.Errorf("the twin on the board changed:\n%s", b)
	}
}

// A restore beside a twin pair puts an old-format file (q4.md, from before
// IDs) back in the logbook too, although Migrate has already moved it to its
// ID name on the board by the time the twins are found.
func TestRestoreOfAnOldFormatFileBesideATwinGoesBackToTheLogbook(t *testing.T) {
	dir := emptyStore(t)
	if out, err := runCLI(t, dir, "milestone", "create", "q5"); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	ms, _ := milestone.Load(dir, "q5")
	b, err := os.ReadFile(ms.Path(dir))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(milestone.Dir(dir), "q6-"+ms.ID+".md"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	logDir := filepath.Join(dir, ".jaira", "logbook", "me-2026-01-01", "milestones")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		t.Fatal(err)
	}
	logged := filepath.Join(logDir, "q4.md")
	if err := os.WriteFile(logged, []byte("---\ncolor: 45\nstatus: filed\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadDir(milestone.Dir(dir))

	_, err = runCLI(t, dir, "restore", "q4.md")
	if code, reason := classify(err); code != ExitValidation || reason != "milestone_twin_files" {
		t.Fatalf("restore beside a twin: exit %d (%s), want 3: %v", code, reason, err)
	}
	if b, err := os.ReadFile(logged); err != nil || !milestone.FromBytes("q4.md", b).Filed() {
		t.Errorf("q4.md is not back in the logbook, filed: %v\n%s", err, b)
	}
	if after, _ := os.ReadDir(milestone.Dir(dir)); len(after) != len(before) {
		t.Errorf("the board's milestone files changed: %d before, %d after", len(before), len(after))
	}
	if out, err := runCLI(t, dir, "restore", "q4.md"); err == nil || strings.Contains(err.Error(), "not in the archive") {
		t.Errorf("a second restore does not find q4.md in the logbook: %v\n%s", err, out)
	}
}

// A stale copy under the old name beside a renamed milestone is the catch-up's
// to clear, not a twin: restore clears it and goes ahead, as every other
// milestone write does.
func TestRestoreClearsAStaleCopyBesideARenamedMilestone(t *testing.T) {
	ada, _ := twoBoards(t)
	if out, err := runAndSend(t, ada, "milestone", "create", "a1"); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	ms, _ := milestone.Load(ada, "a1")
	stale, err := os.ReadFile(ms.Path(ada))
	if err != nil {
		t.Fatal(err)
	}
	if out, err := runAndSend(t, ada, "milestone", "rename", "a1", "z9"); err != nil {
		t.Fatalf("rename: %v\n%s", err, out)
	}
	if err := os.WriteFile(ms.Path(ada), stale, 0o644); err != nil {
		t.Fatal(err)
	}
	logDir := filepath.Join(ada, ".jaira", "logbook", "me-2026-01-01", "milestones")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(logDir, "q4.md"), []byte("---\ncolor: 45\nstatus: filed\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := runCLI(t, ada, "restore", "q4.md"); err != nil {
		t.Fatalf("restore beside a stale copy: %v\n%s", err, out)
	}
	if _, err := os.Stat(ms.Path(ada)); !os.IsNotExist(err) {
		t.Errorf("the stale copy %s is still on disk: %v", ms.FileName(), err)
	}
	if q4, err := milestone.Load(ada, "q4"); err != nil || q4.Filed() {
		t.Errorf("q4 is not back on the board: %v", err)
	}
}

// A refused restore puts back the bytes it took from the logbook, although
// the catch-up removed the restored file as the old name of a renamed
// milestone before the twin refused.
func TestARefusedRestoreKeepsTheLogbookCopyTheCatchUpRemoved(t *testing.T) {
	ada, _ := twoBoards(t)
	if out, err := runAndSend(t, ada, "milestone", "create", "a1"); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	ms, _ := milestone.Load(ada, "a1")
	stale, err := os.ReadFile(ms.Path(ada))
	if err != nil {
		t.Fatal(err)
	}
	if out, err := runAndSend(t, ada, "milestone", "rename", "a1", "z9"); err != nil {
		t.Fatalf("rename: %v\n%s", err, out)
	}
	z9, _ := milestone.Load(ada, "z9")
	cur, err := os.ReadFile(z9.Path(ada))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(milestone.Dir(ada), "hand-"+ms.ID+".md"), append(cur, "\n<!-- by hand -->\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	logDir := filepath.Join(ada, ".jaira", "logbook", "me-2026-01-01", "milestones")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		t.Fatal(err)
	}
	logged := filepath.Join(logDir, ms.FileName())
	if err := os.WriteFile(logged, stale, 0o644); err != nil {
		t.Fatal(err)
	}

	_, err = runCLI(t, ada, "restore", ms.FileName())
	if code, reason := classify(err); code != ExitValidation || reason != "milestone_twin_files" {
		t.Fatalf("restore beside a twin: exit %d (%s), want 3: %v", code, reason, err)
	}
	if b, err := os.ReadFile(logged); err != nil || string(b) != string(stale) {
		t.Errorf("the logbook copy is not what the restore took: %v\n%s", err, b)
	}
	if _, err := os.Stat(ms.Path(ada)); !os.IsNotExist(err) {
		t.Errorf("%s is on the board: %v", ms.FileName(), err)
	}
}

// A board file that already carries the restored file's ID, under another
// name, refuses the restore before the file leaves the logbook: the restore
// would make the pair itself.
func TestRestoreRefusesAnIDAlreadyOnTheBoard(t *testing.T) {
	dir := emptyStore(t)
	if out, err := runCLI(t, dir, "milestone", "create", "z9"); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	ms, _ := milestone.Load(dir, "z9")
	logDir := filepath.Join(dir, ".jaira", "logbook", "me-2026-01-01", "milestones")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		t.Fatal(err)
	}
	logged := filepath.Join(logDir, "a1-"+ms.ID+".md")
	body := []byte("---\ncolor: 45\nstatus: filed\n---\n\n<!-- older -->\n")
	if err := os.WriteFile(logged, body, 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := runCLI(t, dir, "restore", filepath.Base(logged))
	if code, _ := classify(err); code != ExitNotFound || !strings.Contains(err.Error(), ms.FileName()) {
		t.Fatalf("restore of an ID on the board: exit %d, want %d naming %s: %v", code, ExitNotFound, ms.FileName(), err)
	}
	if b, err := os.ReadFile(logged); err != nil || string(b) != string(body) {
		t.Errorf("the logbook copy changed or went: %v\n%s", err, b)
	}
	if _, err := os.Stat(filepath.Join(milestone.Dir(dir), filepath.Base(logged))); !os.IsNotExist(err) {
		t.Errorf("the restored file is on the board: %v", err)
	}
}

// A board file of the ID that cannot be read refuses the restore all the
// same: it is found by its name.
func TestRestoreRefusesAnUnreadableFileOfItsID(t *testing.T) {
	// chmod 0 makes a file unreadable only on POSIX: on Windows os.Chmod
	// flips the read-only attribute and the file still reads.
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs POSIX permission bits and a user that is not root")
	}
	dir := emptyStore(t)
	if out, err := runCLI(t, dir, "milestone", "create", "z9"); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	ms, _ := milestone.Load(dir, "z9")
	logDir := filepath.Join(dir, ".jaira", "logbook", "me-2026-01-01", "milestones")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		t.Fatal(err)
	}
	logged := filepath.Join(logDir, "a1-"+ms.ID+".md")
	if err := os.WriteFile(logged, []byte("---\ncolor: 45\nstatus: filed\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(ms.Path(dir), 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(ms.Path(dir), 0o644) })
	_, err := runCLI(t, dir, "restore", filepath.Base(logged))
	if code, _ := classify(err); code != ExitNotFound || !strings.Contains(err.Error(), ms.FileName()) {
		t.Fatalf("restore beside an unreadable file of its ID: exit %d, want %d naming %s: %v", code, ExitNotFound, ms.FileName(), err)
	}
	if _, err := os.Stat(logged); err != nil {
		t.Errorf("the logbook copy went: %v", err)
	}
}

// An old-format board file (q4.md) is a file of the ID its name gives: a
// restore of q4-<that ID>.md refuses, and the board file stays.
func TestRestoreRefusesBesideAnOldFormatFileOfItsID(t *testing.T) {
	dir := emptyStore(t)
	_, id, _ := milestone.FileIdentity("q4")
	board := filepath.Join(milestone.Dir(dir), "q4.md")
	if err := os.MkdirAll(milestone.Dir(dir), 0o755); err != nil {
		t.Fatal(err)
	}
	live := []byte("---\ncolor: 3\n---\n")
	if err := os.WriteFile(board, live, 0o644); err != nil {
		t.Fatal(err)
	}
	logDir := filepath.Join(dir, ".jaira", "logbook", "me-2026-01-01", "milestones")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		t.Fatal(err)
	}
	logged := filepath.Join(logDir, "q4-"+id+".md")
	if err := os.WriteFile(logged, []byte("---\ncolor: 45\nstatus: filed\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := runCLI(t, dir, "restore", filepath.Base(logged))
	if code, _ := classify(err); code != ExitNotFound || !strings.Contains(err.Error(), "q4.md") {
		t.Fatalf("restore beside an old-format file of its ID: exit %d, want %d naming q4.md: %v", code, ExitNotFound, err)
	}
	if b, err := os.ReadFile(board); err != nil || string(b) != string(live) {
		t.Errorf("the board's q4.md changed or went: %v\n%s", err, b)
	}
	if _, err := os.Stat(logged); err != nil {
		t.Errorf("the logbook copy went: %v", err)
	}
}

// An un-migrated `renamed-to:` marker under the old name is no milestone:
// it must not refuse a restore of the ID its name gives (8TT890).
func TestRestoreBesideAnOldRenamedToMarkerIsNotRefused(t *testing.T) {
	dir := emptyStore(t)
	_, id, _ := milestone.FileIdentity("q4")
	if err := os.MkdirAll(milestone.Dir(dir), 0o755); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(milestone.Dir(dir), "q4.md")
	if err := os.WriteFile(marker, []byte("---\nrenamed-to: q5\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	logDir := filepath.Join(dir, ".jaira", "logbook", "me-2026-01-01", "milestones")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		t.Fatal(err)
	}
	logged := filepath.Join(logDir, "q4-"+id+".md")
	if err := os.WriteFile(logged, []byte("---\ncolor: 45\nstatus: filed\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := runCLI(t, dir, "restore", filepath.Base(logged)); err != nil {
		t.Fatalf("restore beside a renamed-to marker refused: %v", err)
	}
	if _, err := os.Stat(logged); !os.IsNotExist(err) {
		t.Errorf("the logbook copy is still there: %v", err)
	}
	ms, err := milestone.Load(dir, id)
	if err != nil || ms == nil || ms.Filed() {
		t.Errorf("q4 not back on the board: %+v %v", ms, err)
	}
}

// A removal writes the milestones that came after it too, and each one the
// queue lost is named.
func TestSetNoRoadmapNamesEveryMilestoneNotQueued(t *testing.T) {
	ada, _ := twoBoards(t)
	t.Setenv("JAIRA_USER", "ada")
	run := func(args ...string) string {
		return stderrOf(t, func() {
			if out, err := runCLI(t, ada, append([]string{"milestone"}, args...)...); err != nil {
				t.Fatalf("%v: %v\n%s", args, err, out)
			}
		})
	}
	place := func() {
		// Sent, so that breakQueue finds the queue folder empty.
		for _, args := range [][]string{{"a", "--after", ""}, {"b", "--after", "a"}, {"c", "--after", "a"}} {
			if out, err := runAndSend(t, ada, append([]string{"milestone", "set"}, args...)...); err != nil {
				t.Fatalf("%v: %v\n%s", args, err, out)
			}
		}
	}
	for _, n := range []string{"a", "b", "c"} {
		run("create", n)
	}
	place()
	if said := run("set", "a", "--no-roadmap"); strings.Contains(said, "could not be queued") {
		t.Errorf("a queued removal says %q", said)
	}
	for _, asJSON := range []bool{false, true} {
		place()
		repair := breakQueue(t, ada, "milestone-ids")
		args := []string{"set", "a", "--no-roadmap"}
		if asJSON {
			args = append(args, "--json")
		}
		said := run(args...)
		repair()
		want := []string{`milestone "a"`, `milestone "b"`, `milestone "c"`}
		if asJSON {
			want = []string{`"milestone":"a"`, `milestone \"b\"`, `milestone \"c\"`}
		}
		for _, w := range want {
			if !strings.Contains(said, w) {
				t.Errorf("json=%v: %q lacks %s", asJSON, said, w)
			}
		}
	}
}

// A milestone line whose ticket is gone — no file, no ref, not filed — is
// still a line rm takes out, by full id or by handle in any case, and the
// output says the ticket was missing. An argument that names neither a ticket
// nor a line of the milestone is still refused: that is a typo, not a cleanup.
func TestRmTakesOutALineWhoseTicketIsGone(t *testing.T) {
	const gone = "01M4GMPVZQQHCG7HXEBXAK881R"
	for _, arg := range []string{gone, "AK881R", "ak881r"} {
		t.Run(arg, func(t *testing.T) {
			dir := emptyStore(t)
			h := mkTicket(t, dir, "still here")
			if out, err := runCLI(t, dir, "milestone", "create", "round-one", h); err != nil {
				t.Fatalf("create: %v\n%s", err, out)
			}
			ms, err := milestone.Load(dir, "round-one")
			if err != nil {
				t.Fatal(err)
			}
			appendLine(t, ms.Path(dir), "- "+gone)

			out, err := runCLI(t, dir, "milestone", "rm", "round-one", arg, h)
			if err != nil {
				t.Fatalf("rm %s: exit %d: %v\n%s", arg, exitCode(err), err, out)
			}
			if !strings.Contains(out, "AK881R") || !strings.Contains(out, "missing") {
				t.Errorf("rm did not say the ticket was missing:\n%s", out)
			}
			ms, err = milestone.Load(dir, "round-one")
			if err != nil {
				t.Fatal(err)
			}
			if got := ms.Members(); len(got) != 0 {
				t.Errorf("milestone still holds %v", got)
			}

			// The same gone line named twice is one missing id, not two.
			appendLine(t, ms.Path(dir), "- "+gone)
			got := jsonCLI(t, dir, "milestone", "rm", "round-one", gone, "ak881r")
			if m, _ := got["missing"].([]any); len(m) != 1 {
				t.Errorf("missing = %v, want the one id once", got["missing"])
			}

			out, err = runCLI(t, dir, "milestone", "rm", "round-one", "ZZZZZZ")
			if exitCode(err) != ExitValidation {
				t.Errorf("rm of a name that is neither ticket nor line: exit %d, want %d\n%s", exitCode(err), ExitValidation, out)
			}
		})
	}
}

// A gone line that shares its handle with an existing ticket outside the
// milestone is still what rm <handle> takes out; the existing ticket is
// untouched and the line is reported missing.
func TestRmTakesOutAGoneLineWhoseHandleAnotherTicketCarries(t *testing.T) {
	dir := emptyStore(t)
	h := mkTicket(t, dir, "other ticket")
	keep := mkTicket(t, dir, "keep")
	paths, _ := filepath.Glob(filepath.Join(dir, ".jaira", "tickets", "*"+strings.ToUpper(h)+"-*.md"))
	if len(paths) != 1 {
		t.Fatalf("ticket file for %s: %v", h, paths)
	}
	id := filepath.Base(paths[0])[:26]
	gone := "00000000000000000000" + id[20:] // same handle, another id
	if out, err := runCLI(t, dir, "milestone", "create", "round-one", keep); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	ms, err := milestone.Load(dir, "round-one")
	if err != nil {
		t.Fatal(err)
	}
	appendLine(t, ms.Path(dir), "- "+gone)

	out, err := runCLI(t, dir, "milestone", "rm", "round-one", h)
	if err != nil {
		t.Fatalf("rm %s: exit %d: %v\n%s", h, exitCode(err), err, out)
	}
	if !strings.Contains(out, "missing") {
		t.Errorf("rm did not say the ticket was missing:\n%s", out)
	}
	ms, err = milestone.Load(dir, "round-one")
	if err != nil {
		t.Fatal(err)
	}
	if got := ms.Members(); len(got) != 1 || got[0] == gone {
		t.Errorf("milestone holds %v, want only the kept ticket", got)
	}
}

// A ticket file that is there but does not parse is not gone: rm refuses,
// names the read error and leaves the line.
func TestRmNamesTheReadErrorOfAnUnreadableTicket(t *testing.T) {
	for _, broken := range []string{"no frontmatter at all\n", "---\nid: [\n---\n"} {
		dir := emptyStore(t)
		h := mkTicket(t, dir, "broken one")
		if out, err := runCLI(t, dir, "milestone", "create", "round-one", h); err != nil {
			t.Fatalf("create: %v\n%s", err, out)
		}
		paths, _ := filepath.Glob(filepath.Join(dir, ".jaira", "tickets", "*"+strings.ToUpper(h)+"-*.md"))
		if len(paths) != 1 {
			t.Fatalf("ticket file for %s: %v", h, paths)
		}
		id := filepath.Base(paths[0])[:26]
		if err := os.WriteFile(paths[0], []byte(broken), 0o644); err != nil {
			t.Fatal(err)
		}
		for _, arg := range []string{h, id} {
			out, err := runCLI(t, dir, "milestone", "rm", "round-one", arg)
			if exitCode(err) != ExitValidation || strings.Contains(out+fmt.Sprint(err), "no file, no ref") {
				t.Errorf("rm %s of an unreadable ticket: exit %d: %v\n%s", arg, exitCode(err), err, out)
			}
			if !strings.Contains(fmt.Sprint(err), "cannot read") {
				t.Errorf("rm %s did not name the read error: %v", arg, err)
			}
		}
		ms, err := milestone.Load(dir, "round-one")
		if err != nil {
			t.Fatal(err)
		}
		if got := ms.Members(); len(got) != 1 {
			t.Errorf("milestone holds %v, want the line kept", got)
		}
	}
}

// appendLine writes one line at the end of a file, the way a hand edit or an
// older build leaves a milestone line behind.
func appendLine(t *testing.T, path, line string) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString(line + "\n"); err != nil {
		t.Fatal(err)
	}
}
