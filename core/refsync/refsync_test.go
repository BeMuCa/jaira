package refsync_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

// Each side is a real clone with a real store, wired the way the CLI wires it:
// the store's recorder is the syncer, so an ordinary ticket write is what
// queues the ref write. Testing through Mutate rather than through Record
// directly is the point — the claim being made is that the existing write path
// now carries tickets to the remote, not that a new function can.
type side struct {
	store  *ticket.Store
	syncer *refsync.Syncer
	dir    string
}

func twoSides(t *testing.T) (ada, grace side, remote string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH")
	}
	root := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(root, "home"))

	bare := filepath.Join(root, "board.git")
	run(t, root, "git", "init", "--bare", "--quiet", bare)

	mk := func(name string) side {
		dir := filepath.Join(root, name)
		run(t, root, "git", "clone", "--quiet", bare, dir)
		run(t, dir, "git", "config", "user.name", name)
		run(t, dir, "git", "config", "user.email", name+"@example.test")
		return sideAt(t, dir, name)
	}
	return mk("ada"), mk("grace"), bare
}

// sideAt opens the clone in dir as the board of the person name.
func sideAt(t *testing.T, dir, name string) side {
	t.Helper()
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatalf("store at %s: %v", dir, err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatalf("init %s: %v", dir, err)
	}
	s.Actor = name
	y := refsync.New(s, "origin", name)
	s.Recorder = y
	return side{store: s, syncer: y, dir: dir}
}

// create files a ticket the way capture works: nobody owns it. A captured
// ticket belongs to no one until somebody pulls it out of the backlog, which is
// the rule pull is built on — assignee says "this is mine to work", not "I
// wrote it".
func create(t *testing.T, s side, title string) string {
	t.Helper()
	id := ticket.NewID(time.Now())
	_, err := s.store.Create(map[string]string{
		ticket.FieldID:        id,
		ticket.FieldTitle:     title,
		ticket.FieldStatus:    "backlog",
		ticket.FieldCreator:   s.store.Actor,
		ticket.FieldUpdatedBy: s.store.Actor,
	}, nil, "# "+title+"\n")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	return id
}

// An ordinary ticket write now also travels to the remote, and arrives at
// someone who has none of the writer's branches.
func TestAWriteOnTheStoreReachesTheOtherClone(t *testing.T) {
	ada, grace, _ := twoSides(t)

	id := create(t, ada, "session cookie dropped on 302")
	if _, ok := ada.syncer.Pending(id); !ok {
		t.Fatal("creating a ticket queued nothing for the remote")
	}
	reports, err := ada.syncer.Flush()
	if err != nil {
		t.Fatalf("flush: %v", err)
	}
	if len(reports) != 1 || reports[0].Outcome != outbox.Sent {
		t.Fatalf("want one sent, got %+v", reports)
	}
	if _, ok := ada.syncer.Pending(id); ok {
		t.Error("a sent write is still queued")
	}

	if err := grace.syncer.Repo.Fetch(); err != nil {
		t.Fatalf("grace fetch: %v", err)
	}
	got, _, err := grace.syncer.Repo.Read(id)
	if err != nil {
		t.Fatalf("grace read: %v", err)
	}
	if !strings.Contains(string(got), "session cookie dropped on 302") {
		t.Errorf("the ticket did not arrive:\n%s", got)
	}
	// And it arrived without any branch of Ada's being involved.
	if out := run(t, grace.dir, "git", "branch", "--list", "--all"); strings.Contains(out, "jaira") {
		t.Errorf("the ref showed up as a branch: %q", out)
	}
}

// A move made while the other side has already moved the same ticket is
// refused, and the report says who was quicker and where the ticket now is.
// "You lost" on its own would leave the user with nothing to act on.
func TestARejectedWriteNamesWhoWasQuicker(t *testing.T) {
	ada, grace, _ := twoSides(t)

	id := create(t, ada, "shared ticket")
	if _, err := ada.syncer.Flush(); err != nil {
		t.Fatalf("ada flush: %v", err)
	}

	// Grace takes the ticket over from the ref, without any branch.
	if err := grace.syncer.Repo.Fetch(); err != nil {
		t.Fatalf("grace fetch: %v", err)
	}
	content, lease, err := grace.syncer.Repo.Read(id)
	if err != nil {
		t.Fatalf("grace read: %v", err)
	}
	moved := strings.ReplaceAll(string(content), "status: backlog", "status: review")
	moved = withAssignee(moved, "grace")
	moved = strings.ReplaceAll(moved, "updated-by: ada", "updated-by: grace")
	if _, err := grace.syncer.Repo.Write(id, []byte(moved), lease); err != nil {
		t.Fatalf("grace write: %v", err)
	}

	// Ada, who knows nothing of that, writes the ticket again.
	if _, err := ada.store.Mutate(id, func(tk *ticket.Ticket) error {
		return tk.Doc().SetScalar(ticket.FieldStatus, "in-progress")
	}); err != nil {
		t.Fatalf("ada mutate: %v", err)
	}
	reports, err := ada.syncer.Flush()
	if err != nil {
		t.Fatalf("ada flush: %v", err)
	}
	if len(reports) != 1 || !reports[0].Merged {
		t.Fatalf("want one merged, got %+v", reports)
	}
	w := reports[0].Winner
	if w == nil {
		t.Fatal("a rejection with no winner tells the user nothing")
	}
	if w.UpdatedBy != "grace" && w.Assignee != "grace" {
		t.Errorf("winner is %+v, want grace", w)
	}
	if w.Status != "review" {
		t.Errorf("winner status is %q, want review", w.Status)
	}
	if line := w.Describe(); !strings.Contains(line, "grace") || !strings.Contains(line, "review") {
		t.Errorf("the line shown to the user is %q", line)
	}

	// The refused write is merged into grace's version: her lane is further
	// along and her assignee is kept, in Ada's file too.
	tk, err := ada.store.Load(id)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if tk.Status != "review" || tk.Assignee != "grace" {
		t.Errorf("the ticket is %q / %q, want grace's version merged in", tk.Status, tk.Assignee)
	}
}

// Taking a ticket off the board removes its ref, and does so through the same
// queue — otherwise the last act of a finished ticket would be the only one
// needing a network.
func TestRecordDeleteTakesTheRefDown(t *testing.T) {
	ada, grace, _ := twoSides(t)

	id := create(t, ada, "finished work")
	if _, err := ada.syncer.Flush(); err != nil {
		t.Fatalf("flush: %v", err)
	}
	if err := grace.syncer.Repo.Fetch(); err != nil {
		t.Fatalf("grace fetch: %v", err)
	}
	if _, err := grace.syncer.Repo.SHA(id); err != nil {
		t.Fatalf("grace should see the ref: %v", err)
	}

	if err := ada.syncer.RecordDelete(id); err != nil {
		t.Fatalf("record delete: %v", err)
	}
	e, ok := ada.syncer.Pending(id)
	if !ok || e.Op != outbox.OpDelete {
		t.Fatalf("delete was not queued: %+v", e)
	}
	if _, err := ada.syncer.Flush(); err != nil {
		t.Fatalf("flush delete: %v", err)
	}
	if err := grace.syncer.Repo.Fetch(); err != nil {
		t.Fatalf("grace re-fetch: %v", err)
	}
	if _, err := grace.syncer.Repo.SHA(id); err == nil {
		t.Error("the ref survived on the other clone")
	}
}

// A board with no remote must keep working exactly as before: writes succeed,
// nothing is queued, and no command waits for git.
func TestABoardWithoutARemoteRecordsNothing(t *testing.T) {
	root := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(root, "home"))
	dir := filepath.Join(root, "plain")
	if err := exec.Command("mkdir", "-p", dir).Run(); err != nil {
		t.Fatal(err)
	}
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	s.Actor = "ada"
	y := refsync.New(s, "origin", "ada")
	s.Recorder = y

	id := ticket.NewID(time.Now())
	if _, err := s.Create(map[string]string{
		ticket.FieldID:     id,
		ticket.FieldTitle:  "no remote here",
		ticket.FieldStatus: "backlog",
	}, nil, "# no remote here\n"); err != nil {
		t.Fatalf("create without a repository failed: %v", err)
	}
	if _, ok := y.Pending(id); ok {
		t.Error("a directory that is not a repository queued a ref write")
	}
	reports, err := y.Flush()
	if err != nil {
		t.Fatalf("flush on a board with no remote: %v", err)
	}
	if len(reports) != 0 {
		t.Errorf("want nothing to report, got %+v", reports)
	}
}

func TestANilSyncerIsAWorkingRecorder(t *testing.T) {
	var y *refsync.Syncer
	if err := y.Record("01AAA", []byte("x")); err != nil {
		t.Errorf("nil syncer refused a write: %v", err)
	}
	if err := y.RecordDelete("01AAA"); err != nil {
		t.Errorf("nil syncer refused a delete: %v", err)
	}
	if reports, err := y.Flush(); err != nil || reports != nil {
		t.Errorf("nil syncer flush: %v %v", reports, err)
	}
	if _, ok := y.Pending("01AAA"); ok {
		t.Error("nil syncer reported a pending write")
	}
}

func TestWinnerDescribeFallsBackToSomeoneElse(t *testing.T) {
	if got := (refsync.Winner{}).Describe(); !strings.Contains(got, "someone else") {
		t.Errorf("empty winner describes as %q", got)
	}
	w := refsync.Winner{Assignee: "grace", Status: "review"}
	if got := w.Describe(); !strings.Contains(got, "grace") {
		t.Errorf("assignee-only winner describes as %q", got)
	}
}

// run returns stdout alone: git writes warnings to stderr even when it succeeds
// (core.autocrlf on Windows does), and callers use the output as a value.
func run(t *testing.T, dir, name string, args ...string) string {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(),
		"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.test",
		"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.test",
	)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s %s: %v\n%s%s", name, strings.Join(args, " "), err, out, stderr.String())
	}
	return string(out)
}

var _ ticket.WriteRecorder = (*refsync.Syncer)(nil)

var _ = gitref.Prefix

// The reconciliation the board shows: one story per ticket, merged field by
// field, not "whichever side is newer". This is the case that proves it — the
// local file is newer, and it still must not drag the ticket back out of
// review.
func TestReconcileMergesFieldByFieldRatherThanTakingTheNewerSide(t *testing.T) {
	ada, grace, _ := twoSides(t)
	lanes, err := lane.Load(ada.store.Root)
	if err != nil {
		t.Fatalf("lanes: %v", err)
	}

	id := create(t, ada, "shared ticket")
	if _, err := ada.syncer.Flush(); err != nil {
		t.Fatalf("ada flush: %v", err)
	}

	// Grace moves it forward to review on the ref, and adds a tag.
	if err := grace.syncer.Repo.Fetch(); err != nil {
		t.Fatalf("grace fetch: %v", err)
	}
	content, lease, err := grace.syncer.Repo.Read(id)
	if err != nil {
		t.Fatalf("grace read: %v", err)
	}
	// Their write is deliberately older by the clock, and further along the
	// lane chain. That is the whole point of the case.
	theirs := strings.ReplaceAll(string(content), "status: backlog", "status: review")
	theirs = withTag(t, theirs, "concurrency")
	theirs = olderStamp(theirs)
	if _, err := grace.syncer.Repo.Write(id, []byte(theirs), lease); err != nil {
		t.Fatalf("grace write: %v", err)
	}

	// Ada, later in wall-clock time, only adds a tag of her own locally.
	if _, err := ada.store.Mutate(id, func(tk *ticket.Ticket) error {
		return tk.Doc().SetList(ticket.FieldTags, []string{"cli"})
	}); err != nil {
		t.Fatalf("ada mutate: %v", err)
	}
	mine, _, err := ada.syncer.Repo.ReadNewest(id)
	if err != nil {
		t.Fatal(err)
	}
	f, err := ada.store.LoadFile(id)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f.Path, mine, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := ada.syncer.Repo.Fetch(); err != nil {
		t.Fatalf("ada fetch: %v", err)
	}

	got, err := ada.syncer.Reconcile(id, lanes)
	if err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	text := string(got.Content)
	if !strings.Contains(text, "status: review") {
		t.Errorf("a newer local write dragged the ticket back out of review:\n%s", text)
	}
	if !strings.Contains(text, "concurrency") || !strings.Contains(text, "cli") {
		t.Errorf("tags were not unioned:\n%s", text)
	}
	if got.RefOnly {
		t.Error("a ticket with a local file was reported as ref-only")
	}
}

// A ticket that arrived on a ref alone is shown as such: it is in no branch
// this clone has, which is the situation the feature exists for.
func TestReconcileMarksATicketThatIsInNoBranchHere(t *testing.T) {
	ada, grace, _ := twoSides(t)
	lanes, err := lane.Load(grace.store.Root)
	if err != nil {
		t.Fatalf("lanes: %v", err)
	}

	id := create(t, ada, "assigned to grace")
	if _, err := ada.syncer.Flush(); err != nil {
		t.Fatalf("flush: %v", err)
	}
	if err := grace.syncer.Repo.Fetch(); err != nil {
		t.Fatalf("fetch: %v", err)
	}

	got, err := grace.syncer.Reconcile(id, lanes)
	if err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	if !got.RefOnly {
		t.Error("a ticket present only on the ref was not marked ref-only")
	}
	if !strings.Contains(string(got.Content), "assigned to grace") {
		t.Errorf("the ref-only ticket came back empty:\n%s", got.Content)
	}
	if got.Unsent {
		t.Error("a ticket this clone never wrote was marked unsent")
	}
}

// An unsent write is a card marker, not an error: the ticket is written here
// and has not left the machine.
func TestReconcileMarksAnUnsentWrite(t *testing.T) {
	ada, _, _ := twoSides(t)
	lanes, err := lane.Load(ada.store.Root)
	if err != nil {
		t.Fatalf("lanes: %v", err)
	}
	id := create(t, ada, "not sent yet")

	got, err := ada.syncer.Reconcile(id, lanes)
	if err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	if !got.Unsent {
		t.Error("a queued write was not marked unsent")
	}
	if got.RefOnly {
		t.Error("a local ticket was marked ref-only")
	}
}

// olderStamp rewrites the updated-at line in place, so the fixture stays a
// valid ticket rather than a file with a stray line after the body.
func olderStamp(doc string) string {
	out := make([]string, 0, 32)
	for _, line := range strings.Split(doc, "\n") {
		if strings.HasPrefix(line, "updated-at:") {
			line = "updated-at: 2026-09-01T10:00:00Z"
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

// withTag puts one tag on a ticket file, whatever shape the tags field has, and
// fails the test rather than silently changing nothing — a fixture that quietly
// does not set up its own case proves nothing.
func withTag(t *testing.T, doc, tag string) string {
	t.Helper()
	if strings.Contains(doc, "tags: []") {
		return strings.Replace(doc, "tags: []", "tags:\n  - "+tag, 1)
	}
	if i := strings.Index(doc, "\ntags:\n"); i >= 0 {
		return doc[:i+len("\ntags:\n")] + "  - " + tag + "\n" + doc[i+len("\ntags:\n"):]
	}
	// No tags field at all: add one inside the frontmatter, after the id.
	marker := "\nstatus:"
	i := strings.Index(doc, marker)
	if i < 0 {
		t.Fatalf("fixture has no status line to anchor tags to:\n%s", doc)
	}
	return doc[:i] + "\ntags:\n  - " + tag + doc[i:]
}

// The mechanism the whole design rests on: two people try to take the same
// ticket, exactly one gets it, and the loser is left with no file at all.
func TestOnlyOneCloneCanPullATicket(t *testing.T) {
	ada, grace, _ := twoSides(t)

	// Ada files the ticket and it reaches the remote. Nobody has claimed it.
	id := create(t, ada, "cookie dropped on 302")
	if _, err := ada.syncer.Flush(); err != nil {
		t.Fatalf("ada flush: %v", err)
	}

	// A third clone would be the honest fixture, but two suffice: grace pulls
	// it, and ada — who still holds the pre-pull ref — pulls too.
	if err := ada.syncer.Repo.Fetch(); err != nil {
		t.Fatalf("ada fetch: %v", err)
	}
	got, err := grace.syncer.Pull(id, false)
	if err != nil {
		t.Fatalf("grace pull: %v", err)
	}
	if got.AlreadyHere || got.Winner != nil {
		t.Fatalf("grace's pull did not take the ticket: %+v", got)
	}
	if _, err := os.Stat(got.Path); err != nil {
		t.Fatalf("grace has no file: %v", err)
	}
	tk, err := grace.store.Load(id)
	if err != nil {
		t.Fatalf("grace cannot load it: %v", err)
	}
	if tk.Assignee != "grace" {
		t.Errorf("the pull did not make it grace's: assignee %q", tk.Assignee)
	}

	// Ada already has the file because she created it; the case worth testing
	// is a clone that does not. Remove hers first, then pull with the stale
	// ref she still holds.
	adaTicket, err := ada.store.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(adaTicket.Path); err != nil {
		t.Fatal(err)
	}
	lost, err := ada.syncer.Pull(id, false)
	if !errors.Is(err, refsync.ErrTaken) {
		t.Fatalf("ada's pull should have been refused as taken, got %v", err)
	}
	if lost.Winner == nil || (lost.Winner.Assignee != "grace" && lost.Winner.UpdatedBy != "grace") {
		t.Errorf("the loser was not told who has it: %+v", lost.Winner)
	}
	// And the loser holds nothing: this is the duplicate the design exists to
	// make impossible.
	if _, err := ada.store.Load(id); err == nil {
		t.Error("the loser of the race ended up with a ticket file anyway")
	}
}

// A repeated pull is a successful no-op, like moving a ticket to the lane it is
// already in: commands here are safe to retry.
func TestPullingATicketYouAlreadyHaveIsANoOp(t *testing.T) {
	ada, grace, _ := twoSides(t)
	id := create(t, ada, "already here")
	if _, err := ada.syncer.Flush(); err != nil {
		t.Fatalf("flush: %v", err)
	}
	first, err := grace.syncer.Pull(id, false)
	if err != nil {
		t.Fatalf("first pull: %v", err)
	}
	second, err := grace.syncer.Pull(id, false)
	if err != nil {
		t.Fatalf("second pull: %v", err)
	}
	if !second.AlreadyHere {
		t.Error("a repeated pull was not reported as a no-op")
	}
	if second.Path != first.Path {
		t.Errorf("the second pull moved the file: %q then %q", first.Path, second.Path)
	}
}

// withAssignee sets the assignee on a ticket file whether or not it has one
// yet, because a captured ticket has none.
func withAssignee(doc, who string) string {
	out := make([]string, 0, 32)
	done := false
	for _, line := range strings.Split(doc, "\n") {
		if strings.HasPrefix(line, "assignee:") {
			line, done = "assignee: "+who, true
		}
		if !done && strings.HasPrefix(line, "status:") {
			out = append(out, "assignee: "+who)
			done = true
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

// fileOnRef captures a ticket the way a board with a remote does it: the ticket
// goes to its ref and the local file goes away again, so it exists nowhere
// until somebody pulls it. This mirrors what the create command does in
// production (see cli.fileOnRefOnly) and is what the pull rules are about.
func fileOnRef(t *testing.T, s side, title string) string {
	t.Helper()
	id := create(t, s, title)
	if _, err := s.syncer.Flush(); err != nil {
		t.Fatalf("flush: %v", err)
	}
	tk, err := s.store.Load(id)
	if err != nil {
		t.Fatalf("load after create: %v", err)
	}
	if err := os.Remove(tk.Path); err != nil {
		t.Fatalf("removing the local file: %v", err)
	}
	return id
}

// The other half of pull: while a ticket names somebody, nobody else can take
// it, and only handing it back opens it up again.
func TestReleaseHandsTheTicketBack(t *testing.T) {
	ada, grace, _ := twoSides(t)
	id := fileOnRef(t, ada, "hand it back")
	if _, err := grace.syncer.Pull(id, false); err != nil {
		t.Fatalf("grace pull: %v", err)
	}

	// Ada cannot release grace's ticket for him.
	if _, err := ada.syncer.Release(id, false); !errors.Is(err, refsync.ErrTaken) {
		t.Fatalf("ada released somebody else's ticket: %v", err)
	}

	got, err := grace.syncer.Release(id, false)
	if err != nil {
		t.Fatalf("grace release: %v", err)
	}
	if got.Removed == "" {
		t.Error("the file was left behind, which is the duplicate this rules out")
	}
	if _, err := grace.store.Load(id); err == nil {
		t.Error("grace still has the ticket file after releasing it")
	}

	// And now it is anybody's again.
	if err := ada.syncer.Repo.Fetch(); err != nil {
		t.Fatalf("ada fetch: %v", err)
	}
	taken, err := ada.syncer.Pull(id, false)
	if err != nil {
		t.Fatalf("ada could not pull a released ticket: %v", err)
	}
	if taken.Winner != nil || taken.AlreadyHere {
		t.Errorf("ada's pull of a released ticket: %+v", taken)
	}
	tk, err := ada.store.Load(id)
	if err != nil {
		t.Fatalf("ada has no file: %v", err)
	}
	if tk.Assignee != "ada" {
		t.Errorf("assignee is %q after ada pulled it", tk.Assignee)
	}
}

// Assigning a ticket to somebody reserves it for them: they must still pull it
// themselves, and until they do — or hand it back — nobody else can.
func TestAnAssignedTicketIsReservedForItsAssignee(t *testing.T) {
	ada, grace, _ := twoSides(t)
	id := create(t, ada, "for grace")
	if _, err := ada.store.Mutate(id, func(tk *ticket.Ticket) error {
		return tk.Doc().SetScalar(ticket.FieldAssignee, "grace")
	}); err != nil {
		t.Fatalf("assign: %v", err)
	}
	if _, err := ada.syncer.Flush(); err != nil {
		t.Fatalf("flush: %v", err)
	}
	// Assigning it does not make it hers to hold: the file goes to the ref and
	// away from here, exactly as capture does on a board with a remote.
	assigned, err := ada.store.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(assigned.Path); err != nil {
		t.Fatal(err)
	}

	// Ada, who wrote it, cannot take it back by pulling.
	if _, err := ada.syncer.Pull(id, false); !errors.Is(err, refsync.ErrTaken) {
		t.Fatalf("the assigner pulled a ticket they had given away: %v", err)
	}
	// Grace can, and only then does it exist on his disk.
	if _, err := grace.store.Load(id); err == nil {
		t.Fatal("the ticket materialised at grace without him pulling it")
	}
	got, err := grace.syncer.Pull(id, false)
	if err != nil {
		t.Fatalf("grace could not pull the ticket assigned to him: %v", err)
	}
	if got.Winner != nil {
		t.Errorf("grace was refused his own ticket: %+v", got.Winner)
	}
}

// Taking a ticket from somebody has to leave a trace. Their board still says
// the ticket is theirs until they fetch, so the note on the ticket is the only
// place they can read why it stopped being.
func TestStealingRecordsWhoItWasTakenFrom(t *testing.T) {
	ada, grace, _ := twoSides(t)
	id := fileOnRef(t, ada, "contested")

	if _, err := grace.syncer.Pull(id, false); err != nil {
		t.Fatalf("grace pull: %v", err)
	}
	got, err := ada.syncer.Pull(id, true)
	if err != nil {
		t.Fatalf("ada steal: %v", err)
	}
	if got.TakenFrom != "grace" {
		t.Errorf("the steal did not record who it was taken from: %q", got.TakenFrom)
	}
	tk, err := ada.store.Load(id)
	if err != nil {
		t.Fatalf("ada has no file after stealing: %v", err)
	}
	if tk.Assignee != "ada" {
		t.Errorf("assignee is %q after the steal", tk.Assignee)
	}
	if !strings.Contains(tk.Body, "took this ticket over from grace") {
		t.Errorf("no note on the ticket about the take-over:\n%s", tk.Body)
	}
	// And the note is on the ref too, which is the copy grace will fetch.
	onRef, _, err := grace.syncer.Repo.Read(id)
	if err == nil && !strings.Contains(string(onRef), "took this ticket over from grace") {
		if err := grace.syncer.Repo.Fetch(); err != nil {
			t.Fatalf("grace fetch: %v", err)
		}
		onRef, _, err = grace.syncer.Repo.Read(id)
		if err != nil {
			t.Fatalf("grace read: %v", err)
		}
		if !strings.Contains(string(onRef), "took this ticket over from grace") {
			t.Errorf("the ref grace fetches carries no trace of the take-over:\n%s", onRef)
		}
	}
}

// A pull by the person the ticket is already assigned to leaves the record of
// who handed it over alone: the assignee did not change.
func TestAPullByTheHolderKeepsWhoHandedItOver(t *testing.T) {
	ada, grace, _ := twoSides(t)
	id := createSent(t, ada, "handed to grace")
	assign(t, ada, id, "grace")
	if _, err := grace.syncer.Pull(id, false); err != nil {
		t.Fatalf("grace pull: %v", err)
	}
	tk, err := grace.store.Load(id)
	if err != nil {
		t.Fatalf("grace has no file after pulling: %v", err)
	}
	if tk.Assignee != "grace" || tk.AssignedBy != "ada" {
		t.Errorf("after grace's pull assignee %q, assigned-by %q; want grace, handed over by ada", tk.Assignee, tk.AssignedBy)
	}

	// The holder is stored under an alias of the puller's name: the same
	// person, so the pull must not restamp who handed the ticket over.
	aliased := createSent(t, ada, "handed to gracie")
	assign(t, ada, aliased, "gracie")
	grace.syncer.IsMine = func(who string) bool { return who == "grace" || who == "gracie" }
	if _, err := grace.syncer.Pull(aliased, false); err != nil {
		t.Fatalf("grace pull under an alias: %v", err)
	}
	tk, err = grace.store.Load(aliased)
	if err != nil {
		t.Fatalf("grace has no file after pulling the aliased ticket: %v", err)
	}
	if tk.Assignee != "grace" || tk.AssignedBy != "ada" {
		t.Errorf("after grace's pull of a ticket held as gracie: assignee %q, assigned-by %q; want grace, handed over by ada", tk.Assignee, tk.AssignedBy)
	}
}

// One clone takes a ticket off the board while another still has the file. The
// vanished ref is the signal, and it has to survive the very fetch that
// notices it — otherwise the report is silent exactly when it matters.
func TestATicketTakenOffTheBoardElsewhereIsReportedHere(t *testing.T) {
	ada, grace, _ := twoSides(t)
	id := fileOnRef(t, ada, "finished elsewhere")

	if _, err := grace.syncer.Pull(id, false); err != nil {
		t.Fatalf("grace pull: %v", err)
	}
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatalf("grace fetch: %v", err)
	}
	if d, err := grace.syncer.Departed(); err != nil || len(d) != 0 {
		t.Fatalf("nothing has left the board yet: %+v, %v", d, err)
	}

	// Ada takes it over and files it away. Filing does NOT remove the ref —
	// the ticket file is only in her branch, and taking the shared copy down
	// too would hide the ticket from everybody until that branch is merged.
	if _, err := ada.syncer.Pull(id, true); err != nil {
		t.Fatalf("ada steal: %v", err)
	}
	if _, err := ada.store.Archive(id); err != nil {
		t.Fatalf("ada archive: %v", err)
	}
	if _, err := ada.syncer.Flush(); err != nil {
		t.Fatalf("ada flush: %v", err)
	}
	if _, err := ada.syncer.Repo.SHA(id); err != nil {
		t.Fatalf("filing a ticket away removed its ref: %v", err)
	}
	// The ref goes when the ticket has landed somewhere everybody can see,
	// which is the snapshot run's job. Done here directly, because what is
	// under test is the report, not who deletes.
	lease, err := ada.syncer.Repo.SHA(id)
	if err != nil {
		t.Fatal(err)
	}
	if err := ada.syncer.Repo.Delete(id, lease); err != nil {
		t.Fatalf("removing the ref: %v", err)
	}

	// Grace's fetch must both notice and keep noticing.
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatalf("grace re-fetch: %v", err)
	}
	departed, err := grace.syncer.Departed()
	if err != nil {
		t.Fatalf("departed: %v", err)
	}
	if len(departed) != 1 || departed[0].ID != id {
		t.Fatalf("the ticket that left the board was not reported: %+v", departed)
	}
	if departed[0].Path == "" {
		t.Error("the report does not say which file is still here")
	}
	// A second fetch must not lose it: it is unfinished business until the
	// person deals with it.
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatalf("grace third fetch: %v", err)
	}
	if d, err := grace.syncer.Departed(); err != nil || len(d) != 1 {
		t.Errorf("the report went silent on the next fetch: %+v, %v", d, err)
	}
	// And once it is dealt with, it stops being reported.
	grace.syncer.ForgetDeparted(id)
	if d, err := grace.syncer.Departed(); err != nil || len(d) != 0 {
		t.Errorf("still reported after being dealt with: %+v, %v", d, err)
	}
}

// Listing the refs can fail for a moment — a lock, a broken packed-refs. Read
// as "no refs", that failure would report every ticket this clone has ever
// seen as taken off the board elsewhere. It has to come back as an error, and
// the seen record has to survive it so the report is right again afterwards.
func TestDepartedReportsAFailedRefListingAsAnErrorNotAsDepartures(t *testing.T) {
	ada, grace, _ := twoSides(t)
	id := fileOnRef(t, ada, "still on the board")
	if _, err := grace.syncer.Pull(id, false); err != nil {
		t.Fatalf("grace pull: %v", err)
	}
	if _, err := grace.syncer.Incoming(); err != nil {
		t.Fatalf("grace fetch: %v", err)
	}

	packed := filepath.Join(grace.dir, ".git", "packed-refs")
	before, _ := os.ReadFile(packed) // absent is fine
	if err := os.WriteFile(packed, append(append([]byte{}, before...), []byte("not a ref line\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := grace.syncer.Departed()
	if err == nil {
		t.Fatalf("a failed ref listing was not reported as an error; departures: %+v", d)
	}
	if len(d) != 0 {
		t.Errorf("a failed ref listing reported departures: %+v", d)
	}

	if err := os.WriteFile(packed, before, 0o644); err != nil {
		t.Fatal(err)
	}
	if d, err := grace.syncer.Departed(); err != nil || len(d) != 0 {
		t.Errorf("after the listing works again: %+v, %v", d, err)
	}
}

// Keeping a ref alive until the ticket lands has a cost: a branch nobody ever
// merges keeps its ref for ever. That has to be visible, or the board carries
// a finished ticket nobody can account for.
func TestAFinishedTicketThatNeverLandedIsReported(t *testing.T) {
	ada, _, _ := twoSides(t)
	id := create(t, ada, "finished but never pushed")
	if _, err := ada.syncer.Flush(); err != nil {
		t.Fatalf("flush: %v", err)
	}
	if _, err := ada.store.Archive(id); err != nil {
		t.Fatalf("archive: %v", err)
	}
	if _, err := ada.syncer.Flush(); err != nil {
		t.Fatalf("flush after archive: %v", err)
	}
	// Filing does not remove the ref, which is the behaviour this report exists
	// to keep honest.
	if _, err := ada.syncer.Repo.SHA(id); err != nil {
		t.Fatalf("filing removed the ref: %v", err)
	}

	landing := []string{"refs/heads/master"}
	// Within the grace period there is nothing to say: a review takes time.
	if got := ada.syncer.Stranded(landing, time.Hour); len(got) != 0 {
		t.Errorf("reported inside the grace period: %+v", got)
	}
	// Past it, it is named, with how long it has been waiting.
	got := ada.syncer.Stranded(landing, time.Nanosecond)
	if len(got) != 1 || got[0].ID != id {
		t.Fatalf("a finished ticket that never landed was not reported: %+v", got)
	}
	if got[0].Path == "" {
		t.Error("the report does not say which file it is")
	}
	// And with no landing branch resolved there is nothing to be late for.
	if none := ada.syncer.Stranded(nil, time.Nanosecond); len(none) != 0 {
		t.Errorf("reported with no landing branch configured: %+v", none)
	}
}

// A ticket filed away here is off this board on purpose, and its ref outlives
// the filing — it goes only when the ticket lands. Without this, the logbook
// hands every finished ticket straight back as a card.
func TestAFiledTicketDoesNotComeBackAsARefCard(t *testing.T) {
	ada, _, _ := twoSides(t)
	id := create(t, ada, "finished and filed")
	if _, err := ada.syncer.Flush(); err != nil {
		t.Fatalf("flush: %v", err)
	}

	// On the board while it is a ticket here.
	before, err := ada.store.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if !listed(before, id) {
		t.Fatal("the ticket is not on the board before filing")
	}

	if _, err := ada.store.Archive(id); err != nil {
		t.Fatalf("archive: %v", err)
	}
	// The ref is still there — that is the design, it goes when the ticket
	// lands — so this is exactly the case that used to bring it back.
	if _, err := ada.syncer.Repo.SHA(id); err != nil {
		t.Fatalf("the ref should outlive the filing: %v", err)
	}

	after, err := ada.store.List()
	if err != nil {
		t.Fatalf("list after filing: %v", err)
	}
	if listed(after, id) {
		t.Error("a filed ticket came back onto the board as a ref card")
	}
}

func listed(ts []*ticket.Ticket, id string) bool {
	for _, t := range ts {
		if t.ID == id {
			return true
		}
	}
	return false
}

// A file behind its ref is brought up to it by a pull. With a write that has
// not been sent, the ref cannot contain it: the pull puts the queued write back
// instead, and keeps what the file held.
func TestPullPutsAnUnsentWriteBackOverAnOldFile(t *testing.T) {
	ada, _, _ := twoSides(t)
	id := create(t, ada, "unsent and stale")
	// A write stamps updated-at, which create leaves out; the ref needs one
	// for there to be anything to be older than.
	if _, err := ada.store.Mutate(id, func(*ticket.Ticket) error { return nil }); err != nil {
		t.Fatalf("mutate: %v", err)
	}
	if _, err := ada.syncer.Flush(); err != nil {
		t.Fatalf("flush: %v", err)
	}
	tk, err := ada.store.Mutate(id, func(tk *ticket.Ticket) error {
		return ticket.AppendNote(tk.Doc(), "not sent yet", time.Now(), "ada")
	})
	if err != nil {
		t.Fatalf("mutate: %v", err)
	}
	raw, _, err := ada.syncer.Repo.ReadNewest(id)
	if err != nil {
		t.Fatal(err)
	}
	stale := olderStamp(string(raw))
	if err := os.WriteFile(tk.Path, []byte(stale), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := ada.syncer.Pull(id, false)
	if err != nil || !got.Restored {
		t.Fatalf("pull did not restore the unsent write: %+v %v", got, err)
	}
	if now, _ := os.ReadFile(tk.Path); string(now) != string(raw) {
		t.Errorf("not the unsent write:\n%s", now)
	}
	if kept, _ := os.ReadFile(got.Kept); string(kept) != stale {
		t.Errorf("the replaced file was not kept: %q", kept)
	}
}

// A ref-only ticket whose ref has not moved is not read or decoded again, and a
// ref that moved is.
func TestExtraSkipsUnchangedRefs(t *testing.T) {
	ada, _, _ := twoSides(t)
	id := fileOnRef(t, ada, "on its ref")

	list := func() string {
		out, err := ada.syncer.Extra(map[string]bool{})
		if err != nil {
			t.Fatal(err)
		}
		var titles []string
		for _, x := range out {
			titles = append(titles, x.Title)
		}
		return strings.Join(titles, ";")
	}
	if got := list(); got != "on its ref" {
		t.Fatalf("first Extra = %q", got)
	}
	dec0, _ := ticket.Counts()
	if got := list(); got != "on its ref" {
		t.Fatalf("second Extra = %q", got)
	}
	if dec1, _ := ticket.Counts(); dec1 != dec0 {
		t.Fatalf("an unchanged ref was decoded again: %d decodes", dec1-dec0)
	}

	content, sha, err := ada.syncer.Repo.Read(id)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ada.syncer.Repo.Write(id, []byte(strings.Replace(string(content), "on its ref", "ref changed", 1)), sha); err != nil {
		t.Fatalf("rewrite ref: %v", err)
	}
	if got := list(); got != "ref changed" {
		t.Fatalf("a changed ref did not show: %q", got)
	}
}

// A second Extra call keeps the order of the first even when one ref moved:
// the order is by ticket id, not by which refs were re-read.
func TestExtraKeepsOrderWhenOneRefMoved(t *testing.T) {
	ada, _, _ := twoSides(t)
	a := fileOnRef(t, ada, "first on its ref")
	b := fileOnRef(t, ada, "second on its ref")
	if a > b {
		a, b = b, a
	}

	list := func() []string {
		out, err := ada.syncer.Extra(map[string]bool{})
		if err != nil {
			t.Fatal(err)
		}
		var ids []string
		for _, x := range out {
			ids = append(ids, x.ID)
		}
		return ids
	}
	first := list()
	if len(first) != 2 || first[0] != a || first[1] != b {
		t.Fatalf("first Extra = %v, want [%s %s]", first, a, b)
	}

	content, sha, err := ada.syncer.Repo.Read(a)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ada.syncer.Repo.Write(a, []byte(strings.Replace(string(content), "on its ref", "moved", 1)), sha); err != nil {
		t.Fatalf("rewrite ref: %v", err)
	}
	if second := list(); len(second) != 2 || second[0] != a || second[1] != b {
		t.Fatalf("second Extra = %v, want the same order %v", second, first)
	}
}

// A cached ref-only ticket whose ref moves to a commit with no ticket file is
// dropped, not served from the cache.
func TestExtraDropsCachedTicketWhoseRefLostItsFile(t *testing.T) {
	ada, _, _ := twoSides(t)
	id := fileOnRef(t, ada, "on its ref")
	if out, err := ada.syncer.Extra(map[string]bool{}); err != nil || len(out) != 1 {
		t.Fatalf("first Extra = %d tickets, err %v", len(out), err)
	}

	empty := strings.TrimSpace(run(t, ada.dir, "git", "hash-object", "-t", "tree", "/dev/null"))
	c := strings.TrimSpace(run(t, ada.dir, "git", "commit-tree", empty, "-m", "x"))
	run(t, ada.dir, "git", "update-ref", gitref.RefName(id), c)

	if out, err := ada.syncer.Extra(map[string]bool{}); err != nil || len(out) != 0 {
		t.Fatalf("Extra after the ref lost its file = %d tickets, err %v; want 0", len(out), err)
	}
}

// Flush lists the outbox a second time after tidying milestone entries. A
// failed second listing is an error, not an empty queue: read as empty, it
// skips the merge of a refused milestone write, and the next fetch overwrites
// that edit with the teammate's version.
func TestFlushReportsAFailedSecondOutboxListing(t *testing.T) {
	ada, _, _ := twoSides(t)
	id := create(t, ada, "queued while the outbox cannot be read")

	calls := 0
	broken := errors.New("outbox unreadable")
	restore := refsync.SetListBox(func(b *outbox.Box) ([]outbox.Entry, error) {
		calls++
		if calls == 3 { // Flush's own, tidyMilestoneEntries', then the second
			return nil, broken
		}
		return b.List()
	})
	reports, err := ada.syncer.Flush()
	restore()
	if !errors.Is(err, broken) {
		t.Fatalf("a failed second listing was not reported: err %v, reports %+v", err, reports)
	}
	if calls != 3 {
		t.Fatalf("the outbox was listed %d times, want 3: the test no longer hits the second listing", calls)
	}
	if _, ok := ada.syncer.Pending(id); !ok {
		t.Fatal("the queued write was dropped although nothing was sent")
	}

	reports, err = ada.syncer.Flush()
	if err != nil || len(reports) != 1 || reports[0].Outcome != outbox.Sent {
		t.Fatalf("after the outbox reads again: %+v, %v", reports, err)
	}
}
